package event

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/selim38/agora/services/events/internal/httpx"
)

const testAdminKey = "cle-de-test"

// newTestServer monte le vrai routeur avec le service branché sur le faux repository.
func newTestServer(t *testing.T) (*httptest.Server, *Service, *fakeRepository) {
	t.Helper()
	svc, repo := newTestService()
	mux := http.NewServeMux()
	NewHandler(svc, testAdminKey).Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, svc, repo
}

func doRequest(t *testing.T, method, url string, body any, admin bool) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if s, ok := body.(string); ok {
			buf.WriteString(s)
		} else if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if admin {
		req.Header.Set("X-Admin-Key", testAdminKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func decode[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("décodage de la réponse : %v", err)
	}
	return v
}

func TestHandlerCreate(t *testing.T) {
	srv, _, _ := newTestServer(t)

	t.Run("201 avec Location", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, srv.URL+"/events", validInput(), true)
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("statut = %d, attendu 201", resp.StatusCode)
		}
		e := decode[Event](t, resp)
		if resp.Header.Get("Location") != "/events/"+e.ID {
			t.Errorf("Location = %q", resp.Header.Get("Location"))
		}
	})

	t.Run("401 sans clé d'administration", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, srv.URL+"/events", validInput(), false)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("statut = %d, attendu 401", resp.StatusCode)
		}
	})

	t.Run("400 avec le détail des champs", func(t *testing.T) {
		in := validInput()
		in.Title = ""
		resp := doRequest(t, http.MethodPost, srv.URL+"/events", in, true)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("statut = %d, attendu 400", resp.StatusCode)
		}
		body := decode[httpx.ErrorBody](t, resp)
		if body.Fields["title"] == "" {
			t.Errorf("le champ title devrait être signalé : %+v", body)
		}
	})

	t.Run("400 sur JSON invalide", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, srv.URL+"/events", `{"title":`, true)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("statut = %d, attendu 400", resp.StatusCode)
		}
	})

	t.Run("400 sur champ inconnu", func(t *testing.T) {
		resp := doRequest(t, http.MethodPost, srv.URL+"/events", `{"title":"Test","id":"forcé"}`, true)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("statut = %d, attendu 400", resp.StatusCode)
		}
	})
}

func TestHandlerListAndGet(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	ctx := t.Context()

	past := validInput()
	past.Title = "Conférence passée"
	past.StartsAt = fixedNow.Add(-48 * time.Hour)
	past.EndsAt = past.StartsAt.Add(time.Hour)
	if _, err := svc.Create(ctx, past); err != nil {
		t.Fatal(err)
	}
	upcoming, err := svc.Create(ctx, validInput())
	if err != nil {
		t.Fatal(err)
	}

	t.Run("liste complète", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, srv.URL+"/events", nil, false)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("statut = %d", resp.StatusCode)
		}
		if got := decode[[]Event](t, resp); len(got) != 2 {
			t.Errorf("%d événements, 2 attendus", len(got))
		}
	})

	t.Run("à venir et filtrés par tag", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, srv.URL+"/events?upcoming=true&tag=finance", nil, false)
		got := decode[[]Event](t, resp)
		if len(got) != 1 || got[0].ID != upcoming.ID {
			t.Errorf("résultat inattendu : %+v", got)
		}
	})

	t.Run("liste vide renvoie [] et non null", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, srv.URL+"/events?tag=inexistant", nil, false)
		raw := decode[json.RawMessage](t, resp)
		if string(bytes.TrimSpace(raw)) != "[]" {
			t.Errorf("corps = %s, attendu []", raw)
		}
	})

	t.Run("lecture groupée par identifiants", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, srv.URL+"/events?ids="+upcoming.ID+",000000000000000000000099", nil, false)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("statut = %d", resp.StatusCode)
		}
		if got := decode[[]Event](t, resp); len(got) != 1 || got[0].ID != upcoming.ID {
			t.Errorf("résultat inattendu : %+v", got)
		}
	})

	t.Run("400 si un identifiant de la liste est invalide ou vide", func(t *testing.T) {
		for _, ids := range []string{"pas-un-id", upcoming.ID + ",", ""} {
			resp := doRequest(t, http.MethodGet, srv.URL+"/events?ids="+ids, nil, false)
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("ids=%q : statut = %d, attendu 400", ids, resp.StatusCode)
			}
		}
	})

	t.Run("400 au-delà de 50 identifiants, champ ids signalé", func(t *testing.T) {
		ids := strings.Repeat(upcoming.ID+",", MaxIDs) + upcoming.ID
		resp := doRequest(t, http.MethodGet, srv.URL+"/events?ids="+ids, nil, false)
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("statut = %d, attendu 400", resp.StatusCode)
		}
		if body := decode[httpx.ErrorBody](t, resp); body.Fields["ids"] == "" {
			t.Errorf("le champ ids devrait être signalé : %+v", body)
		}
	})

	t.Run("détail", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, srv.URL+"/events/"+upcoming.ID, nil, false)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("statut = %d", resp.StatusCode)
		}
		if got := decode[Event](t, resp); got.Title != upcoming.Title {
			t.Errorf("titre = %q", got.Title)
		}
	})

	t.Run("404 si introuvable", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, srv.URL+"/events/000000000000000000000099", nil, false)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("statut = %d, attendu 404", resp.StatusCode)
		}
	})

	t.Run("400 si identifiant invalide", func(t *testing.T) {
		resp := doRequest(t, http.MethodGet, srv.URL+"/events/pas-un-id", nil, false)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("statut = %d, attendu 400", resp.StatusCode)
		}
	})
}

func TestHandlerUpdateAndDelete(t *testing.T) {
	srv, svc, _ := newTestServer(t)
	created, err := svc.Create(t.Context(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	url := srv.URL + "/events/" + created.ID

	t.Run("401 sans clé", func(t *testing.T) {
		if resp := doRequest(t, http.MethodPut, url, validInput(), false); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("PUT statut = %d, attendu 401", resp.StatusCode)
		}
		if resp := doRequest(t, http.MethodDelete, url, nil, false); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("DELETE statut = %d, attendu 401", resp.StatusCode)
		}
	})

	t.Run("PUT 200", func(t *testing.T) {
		in := validInput()
		in.Capacity = 80
		resp := doRequest(t, http.MethodPut, url, in, true)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("statut = %d, attendu 200", resp.StatusCode)
		}
		if got := decode[Event](t, resp); got.Capacity != 80 {
			t.Errorf("capacité = %d, attendu 80", got.Capacity)
		}
	})

	t.Run("PUT 400 sur données invalides", func(t *testing.T) {
		in := validInput()
		in.City = ""
		if resp := doRequest(t, http.MethodPut, url, in, true); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("statut = %d, attendu 400", resp.StatusCode)
		}
	})

	t.Run("PUT 400 sur JSON invalide", func(t *testing.T) {
		if resp := doRequest(t, http.MethodPut, url, `pas du json`, true); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("statut = %d, attendu 400", resp.StatusCode)
		}
	})

	t.Run("PUT 404", func(t *testing.T) {
		resp := doRequest(t, http.MethodPut, srv.URL+"/events/000000000000000000000099", validInput(), true)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("statut = %d, attendu 404", resp.StatusCode)
		}
	})

	t.Run("DELETE 204 puis 404", func(t *testing.T) {
		if resp := doRequest(t, http.MethodDelete, url, nil, true); resp.StatusCode != http.StatusNoContent {
			t.Fatalf("statut = %d, attendu 204", resp.StatusCode)
		}
		if resp := doRequest(t, http.MethodDelete, url, nil, true); resp.StatusCode != http.StatusNotFound {
			t.Errorf("statut = %d, attendu 404", resp.StatusCode)
		}
	})
}

func TestHandlerInternalErrorIsHidden(t *testing.T) {
	srv, _, repo := newTestServer(t)
	repo.err = errDatabaseDown

	resp := doRequest(t, http.MethodGet, srv.URL+"/events", nil, false)
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("statut = %d, attendu 500", resp.StatusCode)
	}
	if body := decode[httpx.ErrorBody](t, resp); body.Error != "erreur interne" {
		t.Errorf("le détail technique ne doit pas fuiter : %q", body.Error)
	}
}
