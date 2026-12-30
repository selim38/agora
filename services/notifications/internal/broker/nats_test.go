package broker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/selim38/agora/services/notifications/internal/notification"
)

// connect lance un vrai serveur NATS dans le processus de test, sans Docker, et s'y connecte.
func connect(t *testing.T) *Client {
	t.Helper()
	srv, err := server.NewServer(&server.Options{Host: "127.0.0.1", Port: server.RANDOM_PORT, JetStream: true, StoreDir: t.TempDir(), NoLog: true, NoSigs: true})
	if err != nil {
		t.Fatal(err)
	}
	go srv.Start()
	t.Cleanup(func() {
		srv.Shutdown()
		srv.WaitForShutdown()
	})
	if !srv.ReadyForConnections(10 * time.Second) {
		t.Fatal("NATS ne démarre pas")
	}
	c, err := Connect(srv.ClientURL(), 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

// publish fait ce que fait members : déclarer le stream, puis publier.
func publish(t *testing.T, c *Client, body string) {
	t.Helper()
	if _, err := c.js.CreateOrUpdateStream(t.Context(), jetstream.StreamConfig{Name: stream, Subjects: []string{subject}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.js.Publish(t.Context(), subject, []byte(body)); err != nil {
		t.Fatal(err)
	}
}

// start lance la lecture et renvoie les annonces reçues. stop attend la fin du traitement en cours.
func start(t *testing.T, c *Client, handle func(attempt int) error) (received <-chan notification.SeatAssigned, stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	seats := make(chan notification.SeatAssigned, 10)
	done := make(chan struct{})
	go func() {
		defer close(done)
		attempt := 0
		c.Run(ctx, func(_ context.Context, seat notification.SeatAssigned) error {
			attempt++
			seats <- seat
			return handle(attempt)
		})
	}()
	return seats, func() {
		cancel()
		<-done
	}
}

func receive(t *testing.T, seats <-chan notification.SeatAssigned) notification.SeatAssigned {
	t.Helper()
	select {
	case seat := <-seats:
		return seat
	case <-time.After(10 * time.Second):
		t.Fatal("aucune annonce reçue")
		return notification.SeatAssigned{}
	}
}

func succeed(int) error { return nil }

const first, second = `{"memberId":"m1","eventId":"e1","assignedAt":"2026-09-01T08:00:00Z"}`, `{"memberId":"m2","eventId":"e1","assignedAt":"2026-09-01T09:00:00Z"}`

func TestRunStartsBeforeTheFirstAnnouncement(t *testing.T) {
	c := connect(t)
	seats, stop := start(t, c, succeed)
	defer stop()

	publish(t, c, first)

	want := notification.SeatAssigned{MemberID: "m1", EventID: "e1", AssignedAt: time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)}
	if got := receive(t, seats); got != want {
		t.Errorf("annonce = %+v, attendu %+v", got, want)
	}
}

func TestRunRetriesAFailedAnnouncement(t *testing.T) {
	c := connect(t)
	publish(t, c, first)
	seats, stop := start(t, c, func(attempt int) error {
		if attempt == 1 {
			return errors.New("members en panne")
		}
		return nil
	})
	defer stop()

	if a, b := receive(t, seats), receive(t, seats); a != b {
		t.Errorf("annonces %+v puis %+v, attendu deux fois la même", a, b)
	}
}

func TestRunSkipsAnUnreadableAnnouncement(t *testing.T) {
	c := connect(t)
	publish(t, c, "pas du JSON")
	publish(t, c, first)
	seats, stop := start(t, c, succeed)
	defer stop()

	if got := receive(t, seats); got.MemberID != "m1" {
		t.Errorf("annonce = %+v, attendu celle de m1", got)
	}
}

func TestRunResumesWhereItStopped(t *testing.T) {
	c := connect(t)
	publish(t, c, first)
	seats, stop := start(t, c, succeed)
	receive(t, seats)
	stop()

	publish(t, c, second) // service arrêté
	seats, stop = start(t, c, succeed)
	defer stop()

	if got := receive(t, seats); got.MemberID != "m2" {
		t.Errorf("annonce = %+v, attendu celle de m2 : la première est acquittée, la seconde a attendu", got)
	}
}

func TestJournal(t *testing.T) {
	c := connect(t)
	id := notification.SeatAssigned{MemberID: "m1", EventID: "e1", AssignedAt: time.Unix(1, 0)}.ID()

	for _, want := range []bool{false, true} {
		got, err := c.WasSent(t.Context(), id)
		if err != nil || got != want {
			t.Fatalf("WasSent = %v, %v ; attendu %v", got, err, want)
		}
		if err := c.MarkSent(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
}
