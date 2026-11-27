package ratelimit

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time                { return c.t }
func (c *clock) advance(d time.Duration)       { c.t = c.t.Add(d) }
func newClock() *clock                         { return &clock{t: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)} }
func allowed(l *FailureLimiter, k string) bool { _, ok := l.Allow(k); return ok }

func TestBlocksAfterMaxFailuresThenRecovers(t *testing.T) {
	c := newClock()
	l := NewFailureLimiter(3, 15*time.Minute, c.now)

	for i := range 3 {
		if !allowed(l, "a@exemple.test") {
			t.Fatalf("tentative %d refusée trop tôt", i+1)
		}
		l.Fail("a@exemple.test")
		c.advance(time.Minute)
	}
	wait, ok := l.Allow("a@exemple.test")
	if ok {
		t.Fatal("la 4e tentative doit être refusée")
	}
	// Premier échec à 9:00, on est à 9:03 : il reste 12 minutes.
	if wait != 12*time.Minute {
		t.Errorf("attente = %v, attendu 12m", wait)
	}
	if !allowed(l, "b@exemple.test") {
		t.Error("une autre adresse ne doit pas être bloquée")
	}

	c.advance(12 * time.Minute)
	if !allowed(l, "a@exemple.test") {
		t.Error("le plus ancien échec est sorti de la fenêtre : la tentative doit être permise")
	}
}

func TestResetClearsFailures(t *testing.T) {
	c := newClock()
	l := NewFailureLimiter(2, time.Hour, c.now)
	l.Fail("a")
	l.Fail("a")
	if allowed(l, "a") {
		t.Fatal("doit être bloqué")
	}
	l.Reset("a")
	if !allowed(l, "a") {
		t.Error("après une connexion réussie, l'historique repart de zéro")
	}
}

func TestMemoryIsBounded(t *testing.T) {
	c := newClock()
	l := NewFailureLimiter(5, time.Minute, c.now)
	for i := range maxKeys {
		l.Fail(fmt.Sprintf("k%d", i))
	}
	c.advance(2 * time.Minute)
	l.Fail("nouvelle")
	if len(l.failures) != 1 {
		t.Errorf("%d clés en mémoire, les clés expirées doivent être purgées", len(l.failures))
	}
}

func TestConcurrentUse(t *testing.T) {
	l := NewFailureLimiter(1000, time.Hour, time.Now)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 20 {
				l.Fail("même-clé")
				l.Allow("même-clé")
			}
		})
	}
	wg.Wait()
	if allowed(l, "même-clé") {
		t.Error("1000 échecs enregistrés : la clé doit être bloquée")
	}
}
