//go:build integration

// Tests d'intégration sur un vrai MongoDB (testcontainers). Lancement : go test -tags=integration ./...
package member

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var testDB *mongo.Database

func TestMain(m *testing.M) {
	os.Exit(runWithMongo(m))
}

func runWithMongo(m *testing.M) int {
	ctx := context.Background()

	// MONGO_TEST_URI permet de viser un MongoDB déjà lancé (installation locale, service de CI)
	// au lieu de démarrer un conteneur. La base de test est supprimée et recréée par chaque test.
	if uri := os.Getenv("MONGO_TEST_URI"); uri != "" {
		return runTests(m, uri)
	}

	container, err := mongodb.Run(ctx, "mongo:8")
	if err != nil {
		fmt.Fprintf(os.Stderr, "démarrage de MongoDB impossible (Docker est-il lancé ?) : %v\n", err)
		return 1
	}
	defer func() {
		if err := container.Terminate(context.Background()); err != nil {
			fmt.Fprintf(os.Stderr, "arrêt du conteneur : %v\n", err)
		}
	}()
	uri, err := container.ConnectionString(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return runTests(m, uri)
}

func runTests(m *testing.M, uri string) int {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = client.Disconnect(context.Background()) }()
	testDB = client.Database("agora_members_test")
	return m.Run()
}

// taken lit le nombre de places prises pour un événement.
func taken(t *testing.T, repo *MongoRepository, eventID string) int {
	t.Helper()
	st, err := repo.SeatStats(t.Context(), []string{eventID})
	if err != nil {
		t.Fatal(err)
	}
	return st[0].Taken
}

func newMongoRepo(t *testing.T) *MongoRepository {
	t.Helper()
	if err := testDB.Drop(t.Context()); err != nil {
		t.Fatal(err)
	}
	repo := NewMongoRepository(testDB)
	if err := repo.EnsureIndexes(t.Context()); err != nil {
		t.Fatal(err)
	}
	return repo
}

func sampleCredentials(email string) Credentials {
	return Credentials{
		Member: Member{
			Email: email, FirstName: "Camille", LastName: "Martin",
			Interests: []string{"finance"}, CreatedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
		},
		PasswordHash: []byte("hash"),
	}
}

func TestMongoMembers(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()

	created, err := repo.CreateMember(ctx, sampleCredentials("camille@exemple.test"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateMember(ctx, sampleCredentials("camille@exemple.test")); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("doublon : %v, ErrEmailTaken attendue", err)
	}

	c, err := repo.GetCredentialsByEmail(ctx, "camille@exemple.test")
	if err != nil || string(c.PasswordHash) != "hash" || c.Member.ID != created.ID {
		t.Errorf("GetCredentialsByEmail = %+v, %v", c, err)
	}
	if _, err := repo.GetCredentialsByEmail(ctx, "inconnu@exemple.test"); !errors.Is(err, ErrNotFound) {
		t.Errorf("e-mail inconnu : %v", err)
	}

	m, err := repo.GetMember(ctx, created.ID)
	if err != nil || m.Email != "camille@exemple.test" || m.Interests[0] != "finance" || m.IsAdmin {
		t.Errorf("GetMember = %+v, %v", m, err)
	}

	admin := sampleCredentials("admin@exemple.test")
	admin.Member.IsAdmin = true
	createdAdmin, err := repo.CreateMember(ctx, admin)
	if err != nil {
		t.Fatal(err)
	}
	if m, err := repo.GetMember(ctx, createdAdmin.ID); err != nil || !m.IsAdmin {
		t.Errorf("administrateur relu = %+v, %v", m, err)
	}
	if _, err := repo.GetMember(ctx, "000000000000000000000099"); !errors.Is(err, ErrNotFound) {
		t.Errorf("membre absent : %v", err)
	}
	if _, err := repo.GetMember(ctx, "abc"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("identifiant invalide : %v", err)
	}
}

func TestMongoRegistrations(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

	for i, ev := range []string{"e1", "e2"} {
		if err := repo.AddRegistration(ctx, Registration{MemberID: "m1", EventID: ev, RegisteredAt: t0.Add(time.Duration(i) * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.AddRegistration(ctx, Registration{MemberID: "m1", EventID: "e1", RegisteredAt: t0}); !errors.Is(err, ErrAlreadyRegistered) {
		t.Errorf("doublon : %v, ErrAlreadyRegistered attendue", err)
	}

	regs, err := repo.ListRegistrations(ctx, "m1")
	if err != nil {
		t.Fatal(err)
	}
	if len(regs) != 2 || regs[0].EventID != "e2" {
		t.Errorf("les plus récentes d'abord : %+v", regs)
	}
	for _, r := range regs {
		if !r.PromotedAt.IsZero() {
			t.Errorf("inscription directe relue avec une date de promotion : %+v", r)
		}
	}

	promotedAt := t0.Add(5 * time.Hour)
	if err := repo.AddRegistration(ctx, Registration{MemberID: "m2", EventID: "e1", RegisteredAt: promotedAt, PromotedAt: promotedAt}); err != nil {
		t.Fatal(err)
	}
	if regs, err := repo.ListRegistrations(ctx, "m2"); err != nil || len(regs) != 1 || !regs[0].PromotedAt.Equal(promotedAt) {
		t.Errorf("la date de promotion doit être relue : %+v, %v", regs, err)
	}

	if err := repo.RemoveRegistration(ctx, "m1", "e1"); err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveRegistration(ctx, "m1", "e1"); !errors.Is(err, ErrNotRegistered) {
		t.Errorf("seconde suppression : %v", err)
	}
}

func TestMongoSeats(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()

	if n := taken(t, repo, "e1"); n != 0 {
		t.Fatalf("aucune réservation : %d", n)
	}
	for range 2 {
		if err := repo.ReserveSeat(ctx, "e1", 2); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.ReserveSeat(ctx, "e1", 2); !errors.Is(err, ErrEventFull) {
		t.Errorf("troisième place sur 2 : %v, ErrEventFull attendue", err)
	}
	if err := repo.ReleaseSeat(ctx, "e1"); err != nil {
		t.Fatal(err)
	}
	if n := taken(t, repo, "e1"); n != 1 {
		t.Errorf("places prises = %d, attendu 1", n)
	}
	for range 3 {
		if err := repo.ReleaseSeat(ctx, "e1"); err != nil {
			t.Fatal(err)
		}
	}
	if n := taken(t, repo, "e1"); n != 0 {
		t.Errorf("le compteur ne doit pas devenir négatif : %d", n)
	}
}

// TestMongoSeatsConcurrent prouve que la réservation atomique tient sous la concurrence :
// 50 réservations simultanées pour 10 places donnent exactement 10 succès.
func TestMongoSeatsConcurrent(t *testing.T) {
	repo := newMongoRepo(t)
	const capacity, attempts = 10, 50

	var ok, full atomic.Int32
	var wg sync.WaitGroup
	for range attempts {
		wg.Go(func() {
			switch err := repo.ReserveSeat(t.Context(), "concert", capacity); {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, ErrEventFull):
				full.Add(1)
			default:
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
	wg.Wait()

	if ok.Load() != capacity || full.Load() != attempts-capacity {
		t.Errorf("%d réservations acceptées et %d refusées, attendu %d et %d", ok.Load(), full.Load(), capacity, attempts-capacity)
	}
	if n := taken(t, repo, "concert"); n != capacity {
		t.Errorf("compteur = %d, attendu %d", n, capacity)
	}
}

func TestMongoWaitlist(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

	for i, m := range []string{"m1", "m2", "m3"} {
		if err := repo.JoinWaitlist(ctx, WaitlistEntry{MemberID: m, EventID: "e1", JoinedAt: t0.Add(time.Duration(i) * time.Minute)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.JoinWaitlist(ctx, WaitlistEntry{MemberID: "m1", EventID: "e1", JoinedAt: t0}); !errors.Is(err, ErrAlreadyWaitlisted) {
		t.Errorf("doublon : %v", err)
	}

	regs, err := repo.ListWaitlist(ctx, "m3")
	if err != nil || len(regs) != 1 || regs[0].Position != 3 || regs[0].Status != StatusWaitlisted {
		t.Fatalf("rang de m3 = %+v, %v", regs, err)
	}

	first, err := repo.PopWaitlist(ctx, "e1")
	if err != nil || first.MemberID != "m1" {
		t.Fatalf("la plus ancienne demande d'abord : %+v, %v", first, err)
	}
	if regs, _ := repo.ListWaitlist(ctx, "m3"); regs[0].Position != 2 {
		t.Errorf("m3 doit passer au rang 2 : %+v", regs)
	}

	if err := repo.LeaveWaitlist(ctx, "m2", "e1"); err != nil {
		t.Fatal(err)
	}
	if err := repo.LeaveWaitlist(ctx, "m2", "e1"); !errors.Is(err, ErrNotRegistered) {
		t.Errorf("second retrait : %v", err)
	}
	if _, err := repo.PopWaitlist(ctx, "e1"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.PopWaitlist(ctx, "e1"); !errors.Is(err, ErrWaitlistEmpty) {
		t.Errorf("liste vide : %v", err)
	}
}

func TestMongoOutbox(t *testing.T) {
	ctx := t.Context()
	repo := newMongoRepo(t)
	t0 := time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)
	older := Promotion{MemberID: "m2", EventID: "e1", At: t0}
	newer := Promotion{MemberID: "m1", EventID: "e1", At: t0.Add(time.Hour)}

	if err := repo.AddRegistration(ctx, Registration{MemberID: "m3", EventID: "e1", RegisteredAt: t0}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []Promotion{newer, older} {
		if err := repo.AddRegistration(ctx, Registration{MemberID: p.MemberID, EventID: p.EventID, RegisteredAt: p.At, PromotedAt: p.At}); err != nil {
			t.Fatal(err)
		}
	}
	expect := func(step string, limit int, want ...Promotion) {
		t.Helper()
		if got, err := repo.PendingPromotions(ctx, limit); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s : %+v, %v ; attendu %+v", step, got, err, want)
		}
	}
	mark := func(p Promotion) {
		t.Helper()
		if err := repo.MarkPromotionPublished(ctx, p); err != nil {
			t.Fatal(err)
		}
	}

	expect("les promotions seulement, dans l'ordre", 10, older, newer)
	expect("limite respectée", 1, older)
	mark(older)
	expect("une promotion publiée sort de la boîte", 10, newer)
	if regs, err := repo.ListRegistrations(ctx, "m2"); err != nil || len(regs) != 1 || !regs[0].PromotedAt.Equal(older.At) {
		t.Errorf("la promotion publiée garde sa date : %+v, %v", regs, err)
	}

	mark(Promotion{MemberID: newer.MemberID, EventID: newer.EventID, At: t0})
	expect("marquer une promotion précédente ne touche pas la suivante", 10, newer)
	if err := repo.RemoveRegistration(ctx, newer.MemberID, newer.EventID); err != nil {
		t.Fatal(err)
	}
	expect("la place rendue n'est plus à annoncer", 10)
}

// TestMongoPopWaitlistConcurrent : 20 désinscriptions simultanées ne promeuvent jamais deux fois la même personne.
func TestMongoPopWaitlistConcurrent(t *testing.T) {
	repo := newMongoRepo(t)
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	for i := range 10 {
		if err := repo.JoinWaitlist(t.Context(), WaitlistEntry{MemberID: fmt.Sprintf("m%d", i), EventID: "e1", JoinedAt: t0.Add(time.Duration(i) * time.Second)}); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	got := map[string]int{}
	var empty atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			e, err := repo.PopWaitlist(t.Context(), "e1")
			if errors.Is(err, ErrWaitlistEmpty) {
				empty.Add(1)
				return
			}
			if err != nil {
				t.Errorf("erreur inattendue : %v", err)
				return
			}
			mu.Lock()
			got[e.MemberID]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if len(got) != 10 || empty.Load() != 10 {
		t.Errorf("%d membres promus (attendu 10), %d appels sur liste vide (attendu 10)", len(got), empty.Load())
	}
	for m, n := range got {
		if n != 1 {
			t.Errorf("%s promu %d fois", m, n)
		}
	}
}

func TestMongoSeatStats(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	for range 3 {
		if err := repo.ReserveSeat(ctx, "e1", 10); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.JoinWaitlist(ctx, WaitlistEntry{MemberID: "m1", EventID: "e2", JoinedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	stats, err := repo.SeatStats(ctx, []string{"e2", "e1", "inconnu"})
	if err != nil {
		t.Fatal(err)
	}
	want := []SeatStats{{EventID: "e2", Taken: 0, Waitlist: 1}, {EventID: "e1", Taken: 3}, {EventID: "inconnu"}}
	if len(stats) != 3 || stats[0] != want[0] || stats[1] != want[1] || stats[2] != want[2] {
		t.Errorf("occupation = %+v, attendu %+v (dans l'ordre demandé)", stats, want)
	}
}

func TestMongoRefreshTokens(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	save := func(hash string, expiresAt time.Time) {
		t.Helper()
		if err := repo.SaveRefreshToken(ctx, RefreshToken{Hash: hash, MemberID: "membre-1", ExpiresAt: expiresAt}); err != nil {
			t.Fatal(err)
		}
	}
	save("valide", now.Add(time.Hour))
	save("expire", now) // échu à l'instant now : refusé même si MongoDB ne l'a pas encore purgé
	save("revoque", now.Add(time.Hour))
	if err := repo.DeleteRefreshToken(ctx, "revoque"); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteRefreshToken(ctx, "jamais-vu"); err != nil {
		t.Errorf("révoquer un jeton absent ne doit pas échouer : %v", err)
	}

	tests := []struct {
		name    string
		hash    string
		wantErr error
	}{
		{name: "jeton valide", hash: "valide"},
		{name: "même jeton rejoué", hash: "valide", wantErr: ErrInvalidRefreshToken},
		{name: "jeton expiré", hash: "expire", wantErr: ErrInvalidRefreshToken},
		{name: "jeton révoqué", hash: "revoque", wantErr: ErrInvalidRefreshToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := repo.ConsumeRefreshToken(ctx, tt.hash, now)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && id != "membre-1" {
				t.Errorf("membre = %q", id)
			}
		})
	}

	specs, err := repo.refreshTokens.Indexes().ListSpecifications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ttl bool
	for _, spec := range specs {
		ttl = ttl || (spec.ExpireAfterSeconds != nil && *spec.ExpireAfterSeconds == 0)
	}
	if !ttl {
		t.Error("index TTL absent : les jetons expirés resteraient en base")
	}
}

// Deux requêtes présentent le même jeton au même instant : une seule doit obtenir une session.
func TestMongoRefreshTokenConcurrentUse(t *testing.T) {
	repo := newMongoRepo(t)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	if err := repo.SaveRefreshToken(t.Context(), RefreshToken{Hash: "partage", MemberID: "membre-1", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}

	var wins atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := repo.ConsumeRefreshToken(t.Context(), "partage", now); err == nil {
				wins.Add(1)
			} else if !errors.Is(err, ErrInvalidRefreshToken) {
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
	wg.Wait()
	if got := wins.Load(); got != 1 {
		t.Errorf("%d requêtes ont consommé le même jeton, une seule attendue", got)
	}
}

// newLimiters crée n limiteurs (n instances du service) sur une base vierge ; l'horloge de départ est l'heure réelle, car l'index TTL
// de MongoDB supprimerait tout échec daté trop loin dans le passé.
func newLimiters(t *testing.T, maxFailures int, window time.Duration, n int) (*clockStub, []*MongoLoginLimiter) {
	t.Helper()
	if err := testDB.Drop(t.Context()); err != nil {
		t.Fatal(err)
	}
	c := &clockStub{t: time.Now().Truncate(time.Second)} // MongoDB garde la milliseconde
	limiters := make([]*MongoLoginLimiter, n)
	for i := range limiters {
		limiters[i] = NewMongoLoginLimiter(testDB, maxFailures, window, c.now)
	}
	if err := limiters[0].EnsureIndexes(t.Context()); err != nil {
		t.Fatal(err)
	}
	return c, limiters
}

type clockStub struct{ t time.Time }

func (c *clockStub) now() time.Time          { return c.t }
func (c *clockStub) advance(d time.Duration) { c.t = c.t.Add(d) }

func mustAllow(t *testing.T, l *MongoLoginLimiter, key string) (time.Duration, bool) {
	t.Helper()
	wait, ok, err := l.Allow(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	return wait, ok
}

func mustFail(t *testing.T, l *MongoLoginLimiter, key string) {
	t.Helper()
	if err := l.Fail(t.Context(), key); err != nil {
		t.Fatal(err)
	}
}

func TestLoginLimiterBlocksThenRecovers(t *testing.T) {
	c, ls := newLimiters(t, 3, 15*time.Minute, 1)
	l := ls[0]
	for i := range 3 {
		if _, ok := mustAllow(t, l, "a@exemple.test"); !ok {
			t.Fatalf("tentative %d refusée trop tôt", i+1)
		}
		mustFail(t, l, "a@exemple.test")
		c.advance(time.Minute)
	}
	wait, ok := mustAllow(t, l, "a@exemple.test")
	if ok {
		t.Fatal("la 4e tentative doit être refusée")
	}
	// Premier échec il y a 3 minutes : il reste 12 minutes.
	if wait != 12*time.Minute {
		t.Errorf("attente = %v, attendu 12m", wait)
	}
	if _, ok := mustAllow(t, l, "b@exemple.test"); !ok {
		t.Error("une autre adresse ne doit pas être bloquée")
	}
	c.advance(12 * time.Minute)
	if _, ok := mustAllow(t, l, "a@exemple.test"); !ok {
		t.Error("le plus ancien échec est sorti de la fenêtre : la tentative doit être permise")
	}
}

func TestLoginLimiterReset(t *testing.T) {
	_, ls := newLimiters(t, 2, time.Hour, 1)
	l := ls[0]
	mustFail(t, l, "a")
	mustFail(t, l, "a")
	mustFail(t, l, "b")
	if _, ok := mustAllow(t, l, "a"); ok {
		t.Fatal("doit être bloqué")
	}
	if err := l.Reset(t.Context(), "a"); err != nil {
		t.Fatal(err)
	}
	if _, ok := mustAllow(t, l, "a"); !ok {
		t.Error("après une connexion réussie, l'historique repart de zéro")
	}
	mustFail(t, l, "b")
	if _, ok := mustAllow(t, l, "b"); ok {
		t.Error("la remise à zéro de « a » ne doit pas toucher « b »")
	}
}

// C'est la raison d'être du ticket : deux instances du service (deux limiteurs sur la même base)
// comptent les échecs ensemble. Avec l'ancien limiteur en mémoire, chacune aurait laissé passer 3 essais.
func TestLoginLimiterIsSharedBetweenInstances(t *testing.T) {
	_, ls := newLimiters(t, 3, time.Hour, 2)
	mustFail(t, ls[0], "a")
	mustFail(t, ls[1], "a")
	mustFail(t, ls[0], "a")
	if _, ok := mustAllow(t, ls[1], "a"); ok {
		t.Error("3 échecs répartis sur 2 instances doivent bloquer la clé sur les deux")
	}
}

// Un échec sorti de la fenêtre ne bloque plus, même si MongoDB ne l'a pas encore supprimé (son moniteur TTL
// ne passe qu'une fois par minute) : le document est ici toujours en base.
func TestLoginLimiterIgnoresExpiredFailuresStillInBase(t *testing.T) {
	c, ls := newLimiters(t, 1, 10*time.Minute, 1)
	mustFail(t, ls[0], "a")
	c.advance(11 * time.Minute)
	if _, ok := mustAllow(t, ls[0], "a"); !ok {
		t.Error("l'échec a plus de 10 minutes : il ne doit plus compter")
	}
	n, err := ls[0].failures.CountDocuments(t.Context(), bson.D{})
	if err != nil || n != 1 {
		t.Fatalf("le document doit encore être en base pour que ce test prouve quelque chose : %d, %v", n, err)
	}
}

func TestLoginLimiterConcurrentFailures(t *testing.T) {
	_, ls := newLimiters(t, 1000, time.Hour, 2)
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Go(func() {
			if err := ls[i%2].Fail(t.Context(), "même-clé"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	n, err := ls[0].failures.CountDocuments(t.Context(), bson.D{{Key: "key", Value: "même-clé"}})
	if err != nil || n != 40 {
		t.Errorf("%d échecs enregistrés (%v), attendu 40", n, err)
	}
}

func TestLoginLimiterTTLIndex(t *testing.T) {
	_, ls := newLimiters(t, 5, 15*time.Minute, 1)
	specs, err := ls[0].failures.Indexes().ListSpecifications(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range specs {
		if s.ExpireAfterSeconds != nil && *s.ExpireAfterSeconds == 900 {
			return
		}
	}
	t.Errorf("index TTL de 900 s absent : %+v", specs)
}
