package metrics

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/selim38/agora/services/members/internal/httpx"
)

// server monte la chaîne de main.go : métriques, puis Recover, puis le routeur.
func server(t *testing.T) (http.Handler, *prometheus.Registry) {
	t.Helper()
	reg := prometheus.NewRegistry()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /me/registrations/{eventId}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("eventId") == "absent" {
			w.WriteHeader(http.StatusNotFound)
		}
	})
	mux.HandleFunc("GET /panic", func(http.ResponseWriter, *http.Request) { panic("boum") })
	mux.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	mux.Handle("GET /metrics", Handler(reg))
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	return httpx.Chain(mux, NewHTTP(reg).Middleware, httpx.Recover(quiet)), reg
}

func TestMiddlewareLabelsRequests(t *testing.T) {
	tests := []struct {
		name, method, path, route, code string
	}{
		{"route connue : le motif, pas l'URL", http.MethodGet, "/me/registrations/abc123", "GET /me/registrations/{eventId}", "200"},
		{"statut écrit par le handler", http.MethodGet, "/me/registrations/absent", "GET /me/registrations/{eventId}", "404"},
		{"URL inconnue regroupée", http.MethodGet, "/wp-admin/install.php", UnmatchedRoute, "404"},
		{"méthode refusée regroupée", http.MethodDelete, "/me/registrations/abc123", UnmatchedRoute, "405"},
		{"panique comptée comme 500", http.MethodGet, "/panic", "GET /panic", "500"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, reg := server(t)
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, nil))

			if got := observations(t, reg, tt.route, tt.code); got != 1 {
				t.Errorf("%d observation(s) pour route=%q code=%q, 1 attendue ; séries : %v", got, tt.route, tt.code, series(t, reg))
			}
		})
	}
}

func TestMiddlewareSkipsProbesAndMetrics(t *testing.T) {
	h, reg := server(t)
	for _, path := range []string{"/healthz", "/metrics"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	}
	if s := series(t, reg); len(s) != 0 {
		t.Errorf("séries %v, aucune attendue", s)
	}
}

func TestHandlerServesPrometheusText(t *testing.T) {
	h, _ := server(t)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/me/registrations/abc123", nil))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))

	want := `http_request_duration_seconds_count{code="200",route="GET /me/registrations/{eventId}"} 1`
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
		t.Errorf("statut %d, corps sans %q :\n%s", rec.Code, want, rec.Body.String())
	}
}

func TestNewRegistryIncludesRuntimeMetrics(t *testing.T) {
	families, err := NewRegistry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		if f.GetName() == "go_goroutines" {
			return
		}
	}
	t.Error("go_goroutines absent du registre")
}

// observations renvoie le nombre de requêtes mesurées pour une route et un statut.
func observations(t *testing.T, reg *prometheus.Registry, route, code string) uint64 {
	t.Helper()
	families, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		for _, m := range f.GetMetric() {
			labels := map[string]string{}
			for _, l := range m.GetLabel() {
				labels[l.GetName()] = l.GetValue()
			}
			if labels["route"] == route && labels["code"] == code {
				return m.GetHistogram().GetSampleCount()
			}
		}
	}
	return 0
}

// series liste les couples route/statut mesurés, pour les messages d'erreur.
func series(t *testing.T, reg *prometheus.Registry) []string {
	t.Helper()
	families, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range families {
		for _, m := range f.GetMetric() {
			var parts []string
			for _, l := range m.GetLabel() {
				parts = append(parts, l.GetName()+"="+l.GetValue())
			}
			out = append(out, strings.Join(parts, ","))
		}
	}
	return out
}
