package member

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

var errBrokerDown = errors.New("file injoignable")

// fakePublisher retient ce qui est publié, après avoir échoué failures fois.
type fakePublisher struct {
	published []Promotion
	failures  int
}

func (f *fakePublisher) PublishPromotion(_ context.Context, p Promotion) error {
	if f.failures > 0 {
		f.failures--
		return errBrokerDown
	}
	f.published = append(f.published, p)
	return nil
}

// promote remplit « atelier » (2 places), met m3 en attente, puis libère la place de m1.
func promote(t *testing.T, env testEnv) {
	t.Helper()
	for _, id := range []string{"m1", "m2", "m3"} {
		if _, err := env.svc.Register(t.Context(), id, "atelier", true); err != nil {
			t.Fatal(err)
		}
	}
	if err := env.svc.Unregister(t.Context(), "m1", "atelier"); err != nil {
		t.Fatal(err)
	}
}

func TestPromotionRelay(t *testing.T) {
	want := Promotion{MemberID: "m3", EventID: "atelier", At: fixedNow}

	tests := []struct {
		name     string
		failures int                       // échecs de la file avant qu'elle ne réponde
		before   func(*testing.T, testEnv) // avant le premier passage du relais
		between  func(testEnv)             // entre les deux passages
		wantErr  error                     // au premier passage
		want     []Promotion
	}{
		{
			name: "seule la promotion est annoncée, une seule fois",
			want: []Promotion{want},
		},
		{
			name:     "file en panne : l'annonce part au passage suivant",
			failures: 1,
			wantErr:  errBrokerDown,
			want:     []Promotion{want},
		},
		{
			name:    "publiée mais pas marquée : annoncée deux fois plutôt que perdue",
			before:  func(_ *testing.T, env testEnv) { env.repo.markErr = errDatabaseDown },
			between: func(env testEnv) { env.repo.markErr = nil },
			wantErr: errDatabaseDown,
			want:    []Promotion{want, want},
		},
		{
			name: "place rendue avant l'annonce : rien à annoncer",
			before: func(t *testing.T, env testEnv) {
				if err := env.svc.Unregister(t.Context(), "m3", "atelier"); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env, publisher := newTestEnv(), &fakePublisher{failures: tt.failures}
			promote(t, env)
			relay := NewPromotionRelay(env.repo, publisher)

			if tt.before != nil {
				tt.before(t, env)
			}
			if err := relay.flush(t.Context()); !errors.Is(err, tt.wantErr) {
				t.Fatalf("premier passage : %v, attendu %v", err, tt.wantErr)
			}
			if tt.between != nil {
				tt.between(env)
			}
			if err := relay.flush(t.Context()); err != nil {
				t.Fatalf("second passage : %v", err)
			}
			if !slices.Equal(publisher.published, tt.want) {
				t.Errorf("annonces = %+v, attendu %+v", publisher.published, tt.want)
			}
		})
	}
}

// Run survit à une erreur et s'arrête avec son contexte, sans quoi l'arrêt du service resterait bloqué.
func TestPromotionRelayRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		env, publisher := newTestEnv(), &fakePublisher{failures: 1}
		promote(t, env)
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			defer close(done)
			NewPromotionRelay(env.repo, publisher).Run(ctx, time.Second)
		}()

		time.Sleep(2 * time.Second) // deux passages : la file échoue, puis répond
		synctest.Wait()
		if len(publisher.published) != 1 {
			t.Errorf("%d annonce(s) après le retour de la file, attendu 1", len(publisher.published))
		}
		cancel()
		<-done
	})
}
