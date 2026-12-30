// Package mailer envoie des e-mails en texte brut par SMTP.
package mailer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"time"

	"github.com/selim38/agora/services/notifications/internal/notification"
)

const timeout = 5 * time.Second

// SMTP implémente notification.Mailer.
type SMTP struct {
	addr string
	from *mail.Address
	now  func() time.Time
}

// New crée un expéditeur. addr est l'adresse « hôte:port » du serveur.
func New(addr string, from *mail.Address, now func() time.Time) *SMTP {
	return &SMTP{addr: addr, from: from, now: now}
}

// Send remet un message au serveur. smtp.SendMail ferait presque la même chose, mais sans délai maximal :
// un serveur muet bloquerait toutes les annonces suivantes.
func (s *SMTP) Send(ctx context.Context, m notification.Message) error {
	body, err := s.encode(m)
	if err != nil {
		return fmt.Errorf("mise en forme de l'e-mail : %w", err)
	}
	host, _, err := net.SplitHostPort(s.addr)
	if err != nil {
		return err
	}
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", s.addr)
	if err != nil {
		return fmt.Errorf("serveur d'e-mail : %w", err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("serveur d'e-mail : %w", err)
	}
	if err := client.Mail(s.from.Address); err != nil {
		return fmt.Errorf("expéditeur : %w", err)
	}
	if err := client.Rcpt(m.To.Email); err != nil {
		// 5xx est un refus définitif ; 4xx (boîte pleine, serveur chargé) mérite un nouvel essai.
		var refusal *textproto.Error
		if errors.As(err, &refusal) && refusal.Code >= 500 {
			return fmt.Errorf("%w (code %d)", notification.ErrRejected, refusal.Code)
		}
		return fmt.Errorf("destinataire : %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("envoi : %w", err)
	}
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("envoi : %w", err)
	}
	// Le serveur accepte le message ici : après, une erreur ne doit plus provoquer un second envoi.
	if err := w.Close(); err != nil {
		return fmt.Errorf("envoi : %w", err)
	}
	_ = client.Quit()
	return nil
}

// encode écrit les en-têtes et le corps. Un titre d'événement est une saisie : l'encodage MIME empêche
// qu'un saut de ligne y ajoute un en-tête.
func (s *SMTP) encode(m notification.Message) ([]byte, error) {
	var b bytes.Buffer
	to := mail.Address{Name: m.To.FirstName, Address: m.To.Email}
	for _, h := range [][2]string{
		{"From", s.from.String()},
		{"To", to.String()},
		{"Subject", mime.QEncoding.Encode("utf-8", m.Subject)},
		{"Date", s.now().Format(time.RFC1123Z)},
		{"Message-ID", "<" + m.ID + "@agora>"},
		{"MIME-Version", "1.0"},
		{"Content-Type", "text/plain; charset=utf-8"},
		{"Content-Transfer-Encoding", "quoted-printable"},
	} {
		b.WriteString(h[0] + ": " + h[1] + "\r\n")
	}
	b.WriteString("\r\n")
	w := quotedprintable.NewWriter(&b)
	if _, err := w.Write([]byte(m.Body)); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
