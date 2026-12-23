// Package metrics expose les métriques Prometheus du service : débit, erreurs et durée de chaque
// route HTTP, les faits métier, et l'état du runtime Go et du processus (voir docs/adr/010).
//
// metrics.go est dupliqué dans chaque service, comme httpx et telemetry (voir docs/adr/001) ;
// business.go est propre à members.
package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// UnmatchedRoute étiquette les requêtes qu'aucune route n'a acceptées. Utiliser le chemin réel
// créerait une série par URL essayée : un robot qui en teste mille ferait exploser la mémoire.
const UnmatchedRoute = "unmatched"

// NewRegistry crée un registre propre au service, avec les métriques du runtime Go (goroutines,
// ramasse-miettes) et du processus (CPU, mémoire). Un registre explicite plutôt que le registre
// global : les tests en créent un neuf et ne se gênent pas.
func NewRegistry() *prometheus.Registry {
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
	return reg
}

// Handler sert les métriques du registre au format texte de Prometheus.
func Handler(g prometheus.Gatherer) http.Handler {
	return promhttp.HandlerFor(g, promhttp.HandlerOpts{})
}

// HTTP mesure les requêtes entrantes dans un histogramme. Son compteur (_count) donne le débit,
// filtré sur code=~"5.." il donne les erreurs, et ses seaux donnent les centiles de latence.
type HTTP struct {
	duration *prometheus.HistogramVec
}

// NewHTTP crée l'histogramme http_request_duration_seconds et l'enregistre dans reg.
func NewHTTP(reg prometheus.Registerer) *HTTP {
	return &HTTP{
		duration: promauto.With(reg).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Durée des requêtes HTTP, par motif de route et statut.",
			Buckets: prometheus.DefBuckets, // de 5 ms à 10 s
		}, []string{"route", "code"}),
	}
}

// Middleware mesure chaque requête. Il doit envelopper le routeur et le middleware Recover :
// le routeur renseigne r.Pattern sur la requête qu'on lui passe, et Recover écrit la 500 d'une
// panique, qu'on veut compter. Les contrôles de santé et /metrics, appelés par des automates
// toutes les quelques secondes, ne sont pas mesurés.
func (m *HTTP) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/healthz", "/readyz", "/metrics":
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		route := r.Pattern // « GET /events/{id} », vide si aucune route ne correspond
		if route == "" {
			route = UnmatchedRoute
		}
		m.duration.WithLabelValues(route, strconv.Itoa(rec.status)).Observe(time.Since(start).Seconds())
	})
}

// statusRecorder retient le statut HTTP écrit par le handler (200 s'il n'en écrit aucun).
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
