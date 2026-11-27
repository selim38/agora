// Package ratelimit limite les échecs répétés d'une même clé (ici : une adresse e-mail) sur une fenêtre glissante.
//
// L'état est en mémoire : il suffit pour une instance du service. Avec plusieurs instances derrière
// un load balancer, il faudrait un stockage partagé (Redis) pour que la limite soit commune.
package ratelimit

import (
	"sync"
	"time"
)

// maxKeys borne la mémoire : au-delà, les clés expirées sont purgées.
const maxKeys = 10_000

// FailureLimiter bloque une clé après Max échecs dans la fenêtre Window.
type FailureLimiter struct {
	max      int
	window   time.Duration
	now      func() time.Time
	mu       sync.Mutex
	failures map[string][]time.Time
}

// NewFailureLimiter crée un limiteur. Exemple : 5 échecs en 15 minutes.
func NewFailureLimiter(maxFailures int, window time.Duration, now func() time.Time) *FailureLimiter {
	return &FailureLimiter{max: maxFailures, window: window, now: now, failures: map[string][]time.Time{}}
}

// Allow indique si une tentative est permise ; sinon, le temps à attendre.
func (l *FailureLimiter) Allow(key string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	recent := l.prune(key, now)
	if len(recent) < l.max {
		return 0, true
	}
	// Bloqué jusqu'à ce que le plus ancien échec sorte de la fenêtre.
	return recent[0].Add(l.window).Sub(now), false
}

// Fail enregistre un échec.
func (l *FailureLimiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.failures[key] = append(l.prune(key, now), now)
	if len(l.failures) > maxKeys {
		for k := range l.failures {
			l.prune(k, now)
		}
	}
}

// Reset efface l'historique après une connexion réussie.
func (l *FailureLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

// prune retire les échecs sortis de la fenêtre. À appeler verrou pris.
func (l *FailureLimiter) prune(key string, now time.Time) []time.Time {
	list := l.failures[key]
	i := 0
	for i < len(list) && !list[i].After(now.Add(-l.window)) {
		i++
	}
	list = list[i:]
	if len(list) == 0 {
		delete(l.failures, key)
		return nil
	}
	l.failures[key] = list
	return list
}
