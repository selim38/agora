package broker

import (
	"net"
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"

	"github.com/selim38/agora/services/members/internal/member"
)

// startNATS lance un vrai serveur NATS dans le processus de test, sans Docker.
func startNATS(t *testing.T, port int) *server.Server {
	t.Helper()
	srv, err := server.NewServer(&server.Options{Host: "127.0.0.1", Port: port, JetStream: true, StoreDir: t.TempDir(), NoLog: true, NoSigs: true})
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
	return srv
}

func connect(t *testing.T, url string) *Publisher {
	t.Helper()
	p, err := Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

var promotion = member.Promotion{MemberID: "m1", EventID: "e1", At: time.Date(2026, 9, 1, 8, 0, 0, 0, time.UTC)}

func TestPublishPromotion(t *testing.T) {
	p := connect(t, startNATS(t, server.RANDOM_PORT).ClientURL())
	again := promotion
	again.At = again.At.Add(time.Hour)

	// La première est publiée deux fois, comme après un arrêt du relais entre la publication et la marque.
	for _, promo := range []member.Promotion{promotion, promotion, again} {
		if err := p.PublishPromotion(t.Context(), promo); err != nil {
			t.Fatal(err)
		}
	}

	stream, err := p.js.Stream(t.Context(), Stream)
	if err != nil {
		t.Fatal(err)
	}
	if n := stream.CachedInfo().State.Msgs; n != 2 {
		t.Errorf("%d messages, attendu 2 : le doublon est écarté, la seconde promotion du même membre non", n)
	}
	msg, err := stream.GetMsg(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"memberId":"m1","eventId":"e1","assignedAt":"2026-09-01T08:00:00Z"}`
	if msg.Subject != SeatAssignedSubject || string(msg.Data) != want {
		t.Errorf("message = %s %s, attendu %s %s", msg.Subject, msg.Data, SeatAssignedSubject, want)
	}
}

// members démarre sans NATS, et la publication aboutit dès que le serveur répond.
func TestPublishAfterNATSComesBack(t *testing.T) {
	srv := startNATS(t, server.RANDOM_PORT)
	url, port := srv.ClientURL(), srv.Addr().(*net.TCPAddr).Port
	srv.Shutdown()
	srv.WaitForShutdown()

	p := connect(t, url)
	startNATS(t, port)
	deadline := time.Now().Add(20 * time.Second)
	for {
		err := p.PublishPromotion(t.Context(), promotion)
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("NATS est revenu, la publication échoue encore : %v", err)
		}
	}
}
