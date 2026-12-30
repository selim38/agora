package apiclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/selim38/agora/services/notifications/internal/notification"
)

// platform joue events et members : mêmes routes, mêmes réponses.
func platform(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != "e1" {
			http.Error(w, `{"error":"événement introuvable"}`, http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"id":"e1","title":"Afterwork","startsAt":"2026-12-03T17:00:00Z","venue":"Salle Europe","city":"Luxembourg","capacity":40}`))
	})
	mux.HandleFunc("GET /internal/members/{id}/contact", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Service-Key") != "cle" {
			http.Error(w, `{"error":"clé de service manquante ou invalide"}`, http.StatusUnauthorized)
			return
		}
		if r.PathValue("id") != "m1" {
			http.Error(w, `{"error":"membre introuvable"}`, http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"email":"alice@agora.test","firstName":"Alice"}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestEvent(t *testing.T) {
	c := New(platform(t).URL, "", "")

	got, err := c.Event(t.Context(), "e1")
	want := notification.Event{Title: "Afterwork", StartsAt: time.Date(2026, 12, 3, 17, 0, 0, 0, time.UTC), Venue: "Salle Europe", City: "Luxembourg"}
	if err != nil || got != want {
		t.Errorf("événement = %+v, %v ; attendu %+v", got, err, want)
	}
	if _, err := c.Event(t.Context(), "supprime"); !errors.Is(err, notification.ErrNotFound) {
		t.Errorf("événement supprimé : %v, attendu ErrNotFound", err)
	}
}

func TestContact(t *testing.T) {
	url := platform(t).URL
	tests := []struct {
		name, key, memberID string
		want                notification.Contact
		wantErr, wantGone   bool
	}{
		{name: "membre connu", key: "cle", memberID: "m1", want: notification.Contact{Email: "alice@agora.test", FirstName: "Alice"}},
		{name: "membre supprimé : définitif", key: "cle", memberID: "m2", wantErr: true, wantGone: true},
		{name: "mauvaise clé : à réessayer, le membre existe peut-être", key: "autre", memberID: "m1", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := New("", url, tt.key).Contact(t.Context(), tt.memberID)

			if (err != nil) != tt.wantErr || errors.Is(err, notification.ErrNotFound) != tt.wantGone {
				t.Errorf("erreur = %v", err)
			}
			if got != tt.want {
				t.Errorf("contact = %+v, attendu %+v", got, tt.want)
			}
		})
	}
}
