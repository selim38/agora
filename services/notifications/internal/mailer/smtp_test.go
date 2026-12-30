package mailer

import (
	"errors"
	"io"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/selim38/agora/services/notifications/internal/notification"
)

// serve joue un serveur SMTP pour une connexion, avec la réponse voulue à RCPT TO, et renvoie le message reçu.
func serve(t *testing.T, rcptReply string) (addr string, received <-chan string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0") //nolint:noctx // serveur de test, fermé par Cleanup
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	messages := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		text := textproto.NewConn(conn)
		_ = text.PrintfLine("220 test")
		for {
			line, err := text.ReadLine()
			if err != nil {
				return
			}
			switch verb, _, _ := strings.Cut(line, " "); verb {
			case "RCPT":
				_ = text.PrintfLine("%s", rcptReply)
			case "DATA":
				_ = text.PrintfLine("354 allez-y")
				data, _ := io.ReadAll(text.DotReader())
				messages <- string(data)
				_ = text.PrintfLine("250 reçu")
			default:
				_ = text.PrintfLine("250 ok")
			}
		}
	}()
	return listener.Addr().String(), messages
}

func newSender(addr string) *SMTP {
	return New(addr, &mail.Address{Name: "Agora", Address: "bonjour@agora.test"}, time.Now)
}

func TestSend(t *testing.T) {
	addr, received := serve(t, "250 ok")

	err := newSender(addr).Send(t.Context(), notification.Message{
		ID:      "m1-e1-1",
		To:      notification.Contact{Email: "zoe@agora.test", FirstName: "Zoé"},
		Subject: "Une place : été\r\nBcc: intrus@agora.test",
		Body:    "Bonjour Zoé,\n\nÀ bientôt.\n",
	})
	if err != nil {
		t.Fatal(err)
	}

	msg, err := mail.ReadMessage(strings.NewReader(<-received))
	if err != nil {
		t.Fatal(err)
	}
	if got := msg.Header.Get("Bcc"); got != "" {
		t.Errorf("le sujet a ajouté un en-tête Bcc : %q", got)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || !strings.HasPrefix(subject, "Une place : été") {
		t.Errorf("sujet = %q, %v", subject, err)
	}
	to, err := msg.Header.AddressList("To")
	if err != nil || len(to) != 1 || to[0].Name != "Zoé" || to[0].Address != "zoe@agora.test" {
		t.Errorf("destinataire = %v, %v", to, err)
	}
	if got := msg.Header.Get("Message-ID"); got != "<m1-e1-1@agora>" {
		t.Errorf("Message-ID = %q", got)
	}
	body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
	if err != nil || strings.ReplaceAll(string(body), "\r\n", "\n") != "Bonjour Zoé,\n\nÀ bientôt.\n" {
		t.Errorf("corps = %q, %v", body, err)
	}
}

func TestSendFailures(t *testing.T) {
	unknown, _ := serve(t, "550 adresse inconnue")
	full, _ := serve(t, "452 boîte pleine")
	tests := []struct {
		name, addr   string
		wantRejected bool
	}{
		{"adresse inconnue : refus définitif", unknown, true},
		{"boîte pleine : à réessayer", full, false},
		{"serveur arrêté : à réessayer", "127.0.0.1:1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := newSender(tt.addr).Send(t.Context(), notification.Message{To: notification.Contact{Email: "a@agora.test"}})
			if err == nil || errors.Is(err, notification.ErrRejected) != tt.wantRejected {
				t.Errorf("erreur = %v, définitive attendue : %v", err, tt.wantRejected)
			}
		})
	}
}
