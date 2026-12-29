package httpx

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"
)

// Middleware enveloppe un handler pour lui ajouter un comportement.
type Middleware func(http.Handler) http.Handler

// Chain applique les middlewares dans l'ordre de lecture : le premier est le plus externe.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// statusRecorder retient le statut HTTP écrit par le handler, pour le journal.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Logger journalise chaque requête : méthode, chemin, statut et durée.
func Logger(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			log.Info("requête",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"duration_ms", time.Since(start).Milliseconds(),
			)
		})
	}
}

// Recover transforme une panique en réponse 500 au lieu de couper la connexion.
func Recover(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					log.Error("panique pendant la requête", "panic", v, "path", r.URL.Path)
					WriteError(w, http.StatusInternalServerError, "erreur interne", nil)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// RequireServiceKey réserve un handler aux autres services, qui présentent une clé partagée dans
// l'en-tête X-Service-Key. Si aucune clé n'est configurée, l'accès est toujours refusé : on préfère
// fermer par défaut.
func RequireServiceKey(key string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-Service-Key")
		// Comparaison en temps constant : la durée ne révèle pas combien de caractères sont justes.
		if key == "" || subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
			WriteError(w, http.StatusUnauthorized, "clé de service manquante ou invalide", nil)
			return
		}
		next(w, r)
	}
}
