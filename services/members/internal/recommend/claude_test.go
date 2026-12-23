package recommend

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/selim38/agora/services/members/internal/member"
)

// fakeAnthropic imite l'API Messages : on teste le vrai SDK, sans appel réseau ni coût.
func fakeAnthropic(t *testing.T, status int, body string, seen *atomic.Value) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if seen != nil {
			seen.Store(string(raw))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func message(stopReason, text string) string {
	b, _ := json.Marshal(map[string]any{
		"id": "msg_test", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
		"stop_reason": stopReason,
		"content":     []map[string]any{{"type": "text", "text": text}},
		"usage":       map[string]any{"input_tokens": 10, "output_tokens": 10},
	})
	return string(b)
}

// countingMetrics compte les appels, sans Prometheus.
type countingMetrics struct{ asked, fellBack int }

func (c *countingMetrics) ClaudeAsked()    { c.asked++ }
func (c *countingMetrics) ClaudeFellBack() { c.fellBack++ }

func newTestClaude(url string, metrics Metrics) *Claude {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewClaude("cle-de-test", "claude-opus-5-5", Local{}, metrics, log, option.WithBaseURL(url), option.WithMaxRetries(0))
}

var (
	testMember   = member.Member{FirstName: "Camille", Email: "camille@exemple.test", Company: "Atelier Nord", Interests: []string{"ia"}}
	testUpcoming = []member.EventInfo{ev("e1", 2, "ia"), ev("e2", 4, "finance")}
)

func TestClaudeRecommend(t *testing.T) {
	var seen atomic.Value
	answer := `{"recommendations":[{"eventId":"e2","reason":"Vous dirigez une PME qui lève des fonds."}]}`
	srv := fakeAnthropic(t, http.StatusOK, message("end_turn", answer), &seen)

	var metrics countingMetrics
	recs, source, err := newTestClaude(srv.URL, &metrics).Recommend(t.Context(), testMember, nil, testUpcoming)
	if err != nil {
		t.Fatal(err)
	}
	if want := (countingMetrics{asked: 1}); metrics != want {
		t.Errorf("compteurs = %+v, attendu %+v", metrics, want)
	}
	if source != "claude" || len(recs) != 1 || recs[0].EventID != "e2" {
		t.Errorf("résultat = %+v (source %s)", recs, source)
	}

	req := seen.Load().(string)
	for _, want := range []string{`"claude-opus-5-5"`, `"json_schema"`, `"effort":"low"`, `"fallbacks":"default"`, "Atelier Nord", "e1"} {
		if !strings.Contains(req, want) {
			t.Errorf("la requête devrait contenir %s : %s", want, req)
		}
	}
	// Minimisation des données : ni nom ni e-mail envoyés au fournisseur d'IA.
	for _, secret := range []string{"Camille", "camille@exemple.test"} {
		if strings.Contains(req, secret) {
			t.Errorf("la requête ne doit pas contenir %q", secret)
		}
	}
}

func TestClaudeFallsBackToLocal(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{name: "erreur serveur", status: http.StatusInternalServerError, body: `{"type":"error","error":{"type":"api_error","message":"panne"}}`},
		{name: "limite de débit", status: http.StatusTooManyRequests, body: `{"type":"error","error":{"type":"rate_limit_error","message":"trop de requêtes"}}`},
		{name: "refus", status: http.StatusOK, body: message("refusal", "")},
		{name: "JSON invalide", status: http.StatusOK, body: message("end_turn", "pas du json")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := fakeAnthropic(t, tt.status, tt.body, nil)
			var metrics countingMetrics
			recs, source, err := newTestClaude(srv.URL, &metrics).Recommend(t.Context(), testMember, nil, testUpcoming)
			if err != nil {
				t.Fatal(err)
			}
			if source != "local" || len(recs) == 0 || recs[0].EventID != "e1" {
				t.Errorf("repli attendu sur l'algorithme local : %+v (source %s)", recs, source)
			}
			if want := (countingMetrics{asked: 1, fellBack: 1}); metrics != want {
				t.Errorf("compteurs = %+v, attendu %+v", metrics, want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("ééééé", 3); got != "ééé…" {
		t.Errorf("truncate = %q", got)
	}
	if got := truncate("court", 10); got != "court" {
		t.Errorf("truncate = %q", got)
	}
}
