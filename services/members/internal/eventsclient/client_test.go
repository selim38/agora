package eventsclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/agora-demo/agora/services/members/internal/member"
)

// Un faux service events, servi par httptest : on teste le vrai client HTTP sans lancer events.
func fakeEvents(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.PathValue("id") {
		case "ok":
			_, _ = w.Write([]byte(`{"id":"ok","title":"Atelier","startsAt":"2026-12-10T08:00:00Z","capacity":20,"tags":["tech"],"venue":"ignoré"}`))
		case "absent":
			http.Error(w, `{"error":"introuvable"}`, http.StatusNotFound)
		case "mal-forme":
			http.Error(w, `{"error":"invalide"}`, http.StatusBadRequest)
		case "json":
			_, _ = w.Write([]byte(`{pas du json`))
		case "lent":
			time.Sleep(4 * time.Second)
		default:
			http.Error(w, "panne", http.StatusInternalServerError)
		}
	})
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("upcoming") != "true" {
			t.Errorf("le client doit demander les événements à venir")
		}
		_, _ = w.Write([]byte(`[{"id":"a","title":"A"},{"id":"b","title":"B"}]`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestGetEvent(t *testing.T) {
	c := New(fakeEvents(t).URL)

	ev, err := c.GetEvent(t.Context(), "ok")
	if err != nil {
		t.Fatal(err)
	}
	if ev.Title != "Atelier" || ev.Capacity != 20 || ev.StartsAt.IsZero() || ev.Tags[0] != "tech" {
		t.Errorf("événement mal décodé : %+v", ev)
	}

	tests := []struct {
		id   string
		want error
	}{
		{id: "absent", want: member.ErrEventNotFound},
		{id: "mal-forme", want: member.ErrEventNotFound},
		{id: "panne", want: member.ErrEventsUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			if _, err := c.GetEvent(t.Context(), tt.id); !errors.Is(err, tt.want) {
				t.Errorf("erreur = %v, attendu %v", err, tt.want)
			}
		})
	}

	t.Run("réponse illisible", func(t *testing.T) {
		if _, err := c.GetEvent(t.Context(), "json"); err == nil {
			t.Error("une réponse invalide doit produire une erreur")
		}
	})
}

func TestTimeoutAndUnreachable(t *testing.T) {
	if testing.Short() {
		t.Skip("test lent (délai de 3 s)")
	}
	c := New(fakeEvents(t).URL)
	if _, err := c.GetEvent(t.Context(), "lent"); !errors.Is(err, member.ErrEventsUnavailable) {
		t.Errorf("délai dépassé : erreur = %v, ErrEventsUnavailable attendue", err)
	}

	down := New("http://127.0.0.1:1")
	if _, err := down.GetEvent(t.Context(), "ok"); !errors.Is(err, member.ErrEventsUnavailable) {
		t.Errorf("service injoignable : erreur = %v, ErrEventsUnavailable attendue", err)
	}
}

func TestListUpcoming(t *testing.T) {
	c := New(fakeEvents(t).URL)
	events, err := c.ListUpcoming(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[1].ID != "b" {
		t.Errorf("liste inattendue : %+v", events)
	}
}
