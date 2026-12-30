// Package notification décide s'il faut écrire au membre dont une place vient d'être attribuée, et quoi.
package notification

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// SeatAssigned est l'annonce publiée par members : une place attribuée depuis la liste d'attente.
type SeatAssigned struct {
	MemberID   string    `json:"memberId"`
	EventID    string    `json:"eventId"`
	AssignedAt time.Time `json:"assignedAt"`
}

// ID identifie l'annonce : la même, publiée deux fois, a le même identifiant.
func (a SeatAssigned) ID() string {
	return fmt.Sprintf("%s-%s-%d", a.MemberID, a.EventID, a.AssignedAt.UnixMilli())
}

// Contact est ce que members donne d'un membre pour lui écrire.
type Contact struct {
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
}

// Event est ce que l'e-mail dit d'un événement.
type Event struct {
	Title    string    `json:"title"`
	StartsAt time.Time `json:"startsAt"`
	Venue    string    `json:"venue"`
	City     string    `json:"city"`
}

// Erreurs définitives : réessayer donnerait le même résultat.
var (
	ErrNotFound = errors.New("introuvable")
	ErrRejected = errors.New("adresse refusée par le serveur d'e-mail")
)

// Platform lit ce que l'annonce ne contient pas. Un membre ou un événement supprimé donne ErrNotFound.
type Platform interface {
	Contact(ctx context.Context, memberID string) (Contact, error)
	Event(ctx context.Context, eventID string) (Event, error)
}

// Mailer envoie un e-mail. Une adresse refusée donne ErrRejected.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}

// Journal retient les annonces déjà traitées, pour qu'un doublon n'envoie pas un second e-mail.
type Journal interface {
	WasSent(ctx context.Context, id string) (bool, error)
	MarkSent(ctx context.Context, id string) error
}

// Notifier écrit aux membres promus.
type Notifier struct {
	platform Platform
	mailer   Mailer
	journal  Journal
	webURL   string
	now      func() time.Time
}

// NewNotifier crée le notificateur. webURL est l'adresse publique du site, pour le lien de l'e-mail.
func NewNotifier(platform Platform, mailer Mailer, journal Journal, webURL string, now func() time.Time) *Notifier {
	return &Notifier{platform: platform, mailer: mailer, journal: journal, webURL: webURL, now: now}
}

// Notify traite une annonce. Une erreur signifie « à réessayer plus tard » ; nil, que l'annonce est close,
// que l'e-mail soit parti ou qu'il n'ait plus lieu d'être.
func (n *Notifier) Notify(ctx context.Context, a SeatAssigned) error {
	log := slog.With("annonce", a.ID())

	sent, err := n.journal.WasSent(ctx, a.ID())
	if err != nil {
		return err
	}
	if sent {
		log.InfoContext(ctx, "annonce déjà traitée, aucun nouvel e-mail")
		return nil
	}

	message, err := n.compose(ctx, a)
	if err == nil {
		err = n.mailer.Send(ctx, message)
	}
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrRejected), errors.Is(err, errStarted):
		log.WarnContext(ctx, "annonce abandonnée", "raison", err)
		return nil
	case err != nil:
		return err
	}

	// L'e-mail est parti : renvoyer une erreur ici le ferait partir une seconde fois.
	if err := n.journal.MarkSent(ctx, a.ID()); err != nil {
		log.WarnContext(ctx, "e-mail envoyé mais non noté : un doublon de l'annonce en enverrait un autre", "err", err)
	}
	log.InfoContext(ctx, "e-mail envoyé")
	return nil
}

// errStarted : après une longue panne, annoncer une place pour un événement passé n'aiderait personne.
var errStarted = errors.New("l'événement a déjà commencé")

func (n *Notifier) compose(ctx context.Context, a SeatAssigned) (Message, error) {
	event, err := n.platform.Event(ctx, a.EventID)
	if err != nil {
		return Message{}, fmt.Errorf("événement : %w", err)
	}
	if !event.StartsAt.After(n.now()) {
		return Message{}, errStarted
	}
	contact, err := n.platform.Contact(ctx, a.MemberID)
	if err != nil {
		return Message{}, fmt.Errorf("membre : %w", err)
	}
	return seatAssignedMessage(a.ID(), contact, event, n.webURL), nil
}
