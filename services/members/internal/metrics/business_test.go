package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestBusinessCounters(t *testing.T) {
	tests := []struct {
		name   string
		record func(*Business)
		series string
	}{
		{"place réservée", (*Business).SeatReserved, `agora_seats_assigned_total{via="reservation"}`},
		{"place attribuée depuis la liste", (*Business).SeatPromoted, `agora_seats_assigned_total{via="waitlist"}`},
		{"entrée en liste d'attente", (*Business).WaitlistJoined, `agora_waitlist_joins_total`},
		{"demande à Claude", (*Business).ClaudeAsked, `agora_claude_recommendations_total`},
		{"repli sur l'algorithme local", (*Business).ClaudeFellBack, `agora_claude_fallbacks_total`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := prometheus.NewRegistry()
			business := NewBusiness(reg)
			if got := scrape(t, reg); !strings.Contains(got, tt.series+" 0\n") {
				t.Errorf("%s doit exister à 0 dès le démarrage :\n%s", tt.series, got)
			}

			tt.record(business)

			got := scrape(t, reg)
			if !strings.Contains(got, tt.series+" 1\n") {
				t.Errorf("%s doit valoir 1 :\n%s", tt.series, got)
			}
			if n := strings.Count(got, " 1\n"); n != 1 {
				t.Errorf("%d séries ont avancé, une seule attendue :\n%s", n, got)
			}
		})
	}
}

// scrape renvoie ce que Prometheus lirait.
func scrape(t *testing.T, reg *prometheus.Registry) string {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler(reg).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	return rec.Body.String()
}
