package member

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/selim38/agora/services/members/internal/httpx"
)

// fakeAuth accepte l'en-tête « Authorization: Bearer jeton-<id> » produit par fakeTokens.
type fakeAuth struct{}

type ctxKey struct{}

func (fakeAuth) RequireMember(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer jeton-")
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, "authentification requise", nil)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	}
}

func memberIDFromCtx(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ctxKey{}).(string)
	return id, ok
}

const testServiceKey = "cle-de-service"

func newTestServer(t *testing.T) (*httptest.Server, testEnv) {
	t.Helper()
	env := newTestEnv()
	mux := http.NewServeMux()
	NewHandler(env.svc, fakeAuth{}, memberIDFromCtx, testServiceKey).Register(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, env
}

func call(t *testing.T, method, url, token string, body any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if s, ok := body.(string); ok {
		buf.WriteString(s)
	} else if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func decodeBody[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestHandlerSignUpAndLogin(t *testing.T) {
	srv, _ := newTestServer(t)

	resp := call(t, http.MethodPost, srv.URL+"/members", "", validSignUp())
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("inscription : statut %d, attendu 201", resp.StatusCode)
	}
	session := decodeBody[Session](t, resp)
	if session.Token == "" || session.Member.Email != "camille.martin@exemple.test" {
		t.Errorf("session inattendue : %+v", session)
	}

	// Le hash du mot de passe ne doit jamais apparaître dans une réponse.
	resp = call(t, http.MethodPost, srv.URL+"/auth/login", "", LoginInput{Email: "camille.martin@exemple.test", Password: "un-mot-de-passe-solide"})
	raw := decodeBody[map[string]any](t, resp)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("connexion : statut %d", resp.StatusCode)
	}
	if strings.Contains(strings.ToLower(jsonString(t, raw)), "password") {
		t.Errorf("la réponse contient un champ de mot de passe : %v", raw)
	}

	tests := []struct {
		name   string
		method string
		path   string
		body   any
		want   int
	}{
		{name: "doublon d'e-mail", method: http.MethodPost, path: "/members", body: validSignUp(), want: http.StatusConflict},
		{name: "inscription invalide", method: http.MethodPost, path: "/members", body: SignUpInput{Email: "x"}, want: http.StatusBadRequest},
		{name: "inscription JSON cassé", method: http.MethodPost, path: "/members", body: `{`, want: http.StatusBadRequest},
		// Le champ est inconnu de SignUpInput : on ne se déclare pas administrateur en créant son compte.
		{name: "inscription qui se déclare administrateur", method: http.MethodPost, path: "/members",
			body: `{"email":"pirate@exemple.test","password":"un-mot-de-passe-solide","firstName":"Pi","lastName":"Rate","isAdmin":true}`,
			want: http.StatusBadRequest},
		{name: "mauvais mot de passe", method: http.MethodPost, path: "/auth/login", body: LoginInput{Email: "camille.martin@exemple.test", Password: "faux-mot-de-passe"}, want: http.StatusUnauthorized},
		{name: "connexion JSON cassé", method: http.MethodPost, path: "/auth/login", body: `pas du json`, want: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if resp := call(t, tt.method, srv.URL+tt.path, "", tt.body); resp.StatusCode != tt.want {
				t.Errorf("statut = %d, attendu %d", resp.StatusCode, tt.want)
			}
		})
	}
}

func jsonString(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestHandlerProtectedRoutes(t *testing.T) {
	srv, env := newTestServer(t)
	session, err := env.svc.SignUp(t.Context(), validSignUp())
	if err != nil {
		t.Fatal(err)
	}
	token := session.Token

	for _, path := range []string{"/me", "/me/registrations", "/me/recommendations"} {
		if resp := call(t, http.MethodGet, srv.URL+path, "", nil); resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("GET %s sans jeton : statut %d, attendu 401", path, resp.StatusCode)
		}
	}

	t.Run("profil", func(t *testing.T) {
		resp := call(t, http.MethodGet, srv.URL+"/me", token, nil)
		if m := decodeBody[Member](t, resp); m.ID != session.Member.ID || m.IsAdmin {
			t.Errorf("profil inattendu : %+v", m)
		}
	})

	t.Run("profil d'un membre supprimé", func(t *testing.T) {
		if resp := call(t, http.MethodGet, srv.URL+"/me", "jeton-inconnu", nil); resp.StatusCode != http.StatusNotFound {
			t.Errorf("statut = %d, attendu 404", resp.StatusCode)
		}
	})

	t.Run("inscription à un événement", func(t *testing.T) {
		resp := call(t, http.MethodPost, srv.URL+"/me/registrations", token, map[string]string{"eventId": "atelier"})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("statut = %d, attendu 201", resp.StatusCode)
		}
		resp = call(t, http.MethodGet, srv.URL+"/me/registrations", token, nil)
		if regs := decodeBody[[]Registration](t, resp); len(regs) != 1 || regs[0].EventID != "atelier" {
			t.Errorf("inscriptions = %+v", regs)
		}
		resp = call(t, http.MethodGet, srv.URL+"/events/atelier/seats", "", nil)
		if seats := decodeBody[map[string]any](t, resp); seats["taken"] != float64(1) {
			t.Errorf("places = %v", seats)
		}
	})

	errorCases := []struct {
		name   string
		method string
		path   string
		body   any
		want   int
	}{
		{name: "déjà inscrit", method: http.MethodPost, path: "/me/registrations", body: map[string]string{"eventId": "atelier"}, want: http.StatusConflict},
		{name: "événement passé", method: http.MethodPost, path: "/me/registrations", body: map[string]string{"eventId": "passe"}, want: http.StatusConflict},
		{name: "événement inconnu", method: http.MethodPost, path: "/me/registrations", body: map[string]string{"eventId": "inconnu"}, want: http.StatusNotFound},
		{name: "eventId manquant", method: http.MethodPost, path: "/me/registrations", body: map[string]string{}, want: http.StatusBadRequest},
		{name: "corps invalide", method: http.MethodPost, path: "/me/registrations", body: `[]`, want: http.StatusBadRequest},
		{name: "désinscription", method: http.MethodDelete, path: "/me/registrations/atelier", want: http.StatusNoContent},
		{name: "désinscription en double", method: http.MethodDelete, path: "/me/registrations/atelier", want: http.StatusNotFound},
	}
	for _, tt := range errorCases {
		t.Run(tt.name, func(t *testing.T) {
			if resp := call(t, tt.method, srv.URL+tt.path, token, tt.body); resp.StatusCode != tt.want {
				t.Errorf("statut = %d, attendu %d", resp.StatusCode, tt.want)
			}
		})
	}

	t.Run("recommandations", func(t *testing.T) {
		env.svc.WithRecommender(&fakeRecommender{source: "local", recs: []Recommendation{{EventID: "atelier", Reason: "ia"}}})
		resp := call(t, http.MethodGet, srv.URL+"/me/recommendations", token, nil)
		res := decodeBody[RecommendationResult](t, resp)
		if len(res.Recommendations) != 1 || res.Recommendations[0].EventID != "atelier" {
			t.Errorf("recommandations = %+v", res)
		}
	})

	t.Run("service events indisponible : 503", func(t *testing.T) {
		env.events.err = ErrEventsUnavailable
		defer func() { env.events.err = nil }()
		resp := call(t, http.MethodPost, srv.URL+"/me/registrations", token, map[string]string{"eventId": "atelier"})
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("statut = %d, attendu 503", resp.StatusCode)
		}
		if resp := call(t, http.MethodGet, srv.URL+"/me/recommendations", token, nil); resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("recommandations : statut = %d, attendu 503", resp.StatusCode)
		}
	})

	t.Run("panne de la base : 500 générique", func(t *testing.T) {
		env.repo.err = errDatabaseDown
		defer func() { env.repo.err = nil }()
		for _, path := range []string{"/me", "/me/registrations"} {
			resp := call(t, http.MethodGet, srv.URL+path, token, nil)
			if resp.StatusCode != http.StatusInternalServerError {
				t.Errorf("%s : statut = %d, attendu 500", path, resp.StatusCode)
			}
		}
		if resp := call(t, http.MethodGet, srv.URL+"/events/atelier/seats", "", nil); resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("places : statut = %d", resp.StatusCode)
		}
		if resp := call(t, http.MethodDelete, srv.URL+"/me/registrations/atelier", token, nil); resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("désinscription : statut = %d", resp.StatusCode)
		}
	})
}

func TestHandlerWaitlistAndSeats(t *testing.T) {
	srv, env := newTestServer(t)
	ctx := t.Context()
	for _, m := range []string{"m1", "m2"} {
		if _, err := env.svc.Register(ctx, m, "atelier", false); err != nil {
			t.Fatal(err)
		}
	}

	resp := call(t, http.MethodPost, srv.URL+"/me/registrations", "jeton-m3", map[string]string{"eventId": "atelier"})
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("complet sans liste d'attente : statut %d, attendu 409", resp.StatusCode)
	}
	resp = call(t, http.MethodPost, srv.URL+"/me/registrations", "jeton-m3", map[string]any{"eventId": "atelier", "waitlist": true})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("liste d'attente : statut %d, attendu 201", resp.StatusCode)
	}
	if reg := decodeBody[Registration](t, resp); reg.Status != StatusWaitlisted || reg.Position != 1 {
		t.Errorf("inscription = %+v", reg)
	}
	resp = call(t, http.MethodPost, srv.URL+"/me/registrations", "jeton-m3", map[string]any{"eventId": "atelier", "waitlist": true})
	if resp.StatusCode != http.StatusConflict {
		t.Errorf("seconde demande : statut %d, attendu 409", resp.StatusCode)
	}

	resp = call(t, http.MethodGet, srv.URL+"/seats?eventIds=atelier,passe", "", nil)
	stats := decodeBody[[]SeatStats](t, resp)
	if len(stats) != 2 || stats[0].Taken != 2 || stats[0].Waitlist != 1 || stats[1].Taken != 0 {
		t.Errorf("occupation = %+v", stats)
	}
	resp = call(t, http.MethodGet, srv.URL+"/events/atelier/seats", "", nil)
	if one := decodeBody[SeatStats](t, resp); one.Waitlist != 1 {
		t.Errorf("occupation = %+v", one)
	}
	many := make([]string, MaxSeatStatsIDs+1)
	for i := range many {
		many[i] = "e" + strconv.Itoa(i)
	}
	if resp := call(t, http.MethodGet, srv.URL+"/seats?eventIds="+strings.Join(many, ","), "", nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("101 identifiants : statut %d, attendu 400", resp.StatusCode)
	}
}

// Le frontend distingue une place attribuée depuis la liste d'attente par la seule présence de promotedAt.
func TestHandlerPromotedAt(t *testing.T) {
	srv, env := newTestServer(t)
	ctx := t.Context()
	for _, m := range []string{"m1", "m2"} {
		if _, err := env.svc.Register(ctx, m, "atelier", false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := env.svc.Register(ctx, "m3", "atelier", true); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.Unregister(ctx, "m1", "atelier"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		token string
		want  bool
	}{
		{name: "inscription directe : champ absent", token: "jeton-m2", want: false},
		{name: "place attribuée depuis la liste : champ présent", token: "jeton-m3", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := call(t, http.MethodGet, srv.URL+"/me/registrations", tt.token, nil)
			regs := decodeBody[[]map[string]any](t, resp)
			if len(regs) != 1 {
				t.Fatalf("inscriptions = %v", regs)
			}
			if _, got := regs[0]["promotedAt"]; got != tt.want {
				t.Errorf("promotedAt présent = %v, attendu %v : %v", got, tt.want, regs[0])
			}
		})
	}
}

func TestHandlerTooManyAttempts(t *testing.T) {
	srv, env := newTestServer(t)
	env.svc.WithLoginLimiter(&fakeLimiter{n: 0})
	resp := call(t, http.MethodPost, srv.URL+"/auth/login", "", LoginInput{Email: "a@exemple.test", Password: "x"})
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("statut = %d, attendu 429", resp.StatusCode)
	}
	if got := resp.Header.Get("Retry-After"); got != "601" {
		t.Errorf("Retry-After = %q, attendu 601", got)
	}
}

func TestHandlerRefreshAndLogout(t *testing.T) {
	srv, _ := newTestServer(t)
	resp := call(t, http.MethodPost, srv.URL+"/members", "", validSignUp())
	session := decodeBody[Session](t, resp)

	resp = call(t, http.MethodPost, srv.URL+"/auth/refresh", "", map[string]string{"refreshToken": session.RefreshToken})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rafraîchissement : statut %d, attendu 200", resp.StatusCode)
	}
	next := decodeBody[Session](t, resp)
	if next.Token == "" || next.RefreshToken == "" || next.RefreshToken == session.RefreshToken {
		t.Fatalf("nouvelle session inattendue : %+v", next)
	}

	tests := []struct {
		name string
		path string
		body any
		want int
	}{
		{name: "jeton déjà utilisé", path: "/auth/refresh", body: map[string]string{"refreshToken": session.RefreshToken}, want: http.StatusUnauthorized},
		{name: "rafraîchissement JSON cassé", path: "/auth/refresh", body: `{`, want: http.StatusBadRequest},
		{name: "déconnexion", path: "/auth/logout", body: map[string]string{"refreshToken": next.RefreshToken}, want: http.StatusNoContent},
		{name: "jeton révoqué par la déconnexion", path: "/auth/refresh", body: map[string]string{"refreshToken": next.RefreshToken}, want: http.StatusUnauthorized},
		{name: "déconnexion répétée", path: "/auth/logout", body: map[string]string{"refreshToken": next.RefreshToken}, want: http.StatusNoContent},
		{name: "déconnexion JSON cassé", path: "/auth/logout", body: `pas du json`, want: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if resp := call(t, http.MethodPost, srv.URL+tt.path, "", tt.body); resp.StatusCode != tt.want {
				t.Errorf("statut = %d, attendu %d", resp.StatusCode, tt.want)
			}
		})
	}
}

func TestHandlerContact(t *testing.T) {
	srv, env := newTestServer(t)
	session, err := env.svc.SignUp(t.Context(), validSignUp())
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		memberID string
		header   string
		value    string
		want     int
		wantBody string
	}{
		{name: "bonne clé : le contact et rien d'autre du profil", memberID: session.Member.ID, header: "X-Service-Key", value: testServiceKey,
			want: http.StatusOK, wantBody: `{"email":"camille.martin@exemple.test","firstName":"Camille"}`},
		{name: "membre inconnu", memberID: "inconnu", header: "X-Service-Key", value: testServiceKey, want: http.StatusNotFound},
		{name: "mauvaise clé", memberID: session.Member.ID, header: "X-Service-Key", value: "autre", want: http.StatusUnauthorized},
		// Un membre connecté ne lit pas l'adresse d'un autre, ni même la sienne, par cette route.
		{name: "jeton de membre au lieu de la clé", memberID: session.Member.ID, header: "Authorization", value: "Bearer " + session.Token, want: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/internal/members/"+tt.memberID+"/contact", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set(tt.header, tt.value)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != tt.want {
				t.Fatalf("statut = %d, attendu %d", resp.StatusCode, tt.want)
			}
			if tt.wantBody == "" {
				return
			}
			if got := jsonString(t, decodeBody[json.RawMessage](t, resp)); got != tt.wantBody {
				t.Errorf("corps = %s, attendu %s", got, tt.wantBody)
			}
		})
	}
}
