package httpx

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}
	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "objet valide", body: `{"name":"agora"}`},
		{name: "corps vide", body: ``, wantErr: true},
		{name: "JSON cassé", body: `{"name":`, wantErr: true},
		{name: "champ inconnu", body: `{"name":"a","admin":true}`, wantErr: true},
		{name: "deux objets", body: `{"name":"a"}{"name":"b"}`, wantErr: true},
		{name: "corps trop gros", body: `{"name":"` + strings.Repeat("a", MaxBodyBytes) + `"}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(tt.body))
			var p payload
			err := DecodeJSON(httptest.NewRecorder(), r, &p)
			if (err != nil) != tt.wantErr {
				t.Fatalf("DecodeJSON() erreur = %v, erreur attendue = %v", err, tt.wantErr)
			}
		})
	}
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteError(rec, http.StatusBadRequest, "invalide", map[string]string{"title": "obligatoire"})

	if rec.Code != http.StatusBadRequest {
		t.Errorf("statut = %d, attendu 400", rec.Code)
	}
	var body ErrorBody
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "invalide" || body.Fields["title"] != "obligatoire" {
		t.Errorf("corps inattendu : %+v", body)
	}
}

func TestRecover(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boum") }), Recover(log), Logger(log))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("statut = %d, attendu 500", rec.Code)
	}
}

func TestLoggerRecordsStatus(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	h := Logger(log)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/the", nil))
	if !strings.Contains(buf.String(), "status=418") {
		t.Errorf("le journal devrait contenir le statut 418 : %s", buf.String())
	}
}

func TestRequireServiceKey(t *testing.T) {
	ok := func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }
	tests := []struct {
		name       string
		configured string
		sent       string
		want       int
	}{
		{name: "bonne clé", configured: "secret", sent: "secret", want: http.StatusNoContent},
		{name: "mauvaise clé", configured: "secret", sent: "autre", want: http.StatusUnauthorized},
		{name: "clé absente", configured: "secret", sent: "", want: http.StatusUnauthorized},
		{name: "aucune clé configurée", configured: "", sent: "", want: http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil)
			if tt.sent != "" {
				r.Header.Set("X-Service-Key", tt.sent)
			}
			rec := httptest.NewRecorder()
			RequireServiceKey(tt.configured, ok)(rec, r)
			if rec.Code != tt.want {
				t.Errorf("statut = %d, attendu %d", rec.Code, tt.want)
			}
		})
	}
}
