// Package broker publie les faits du service members dans NATS JetStream (voir docs/adr/012).
package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/selim38/agora/services/members/internal/member"
)

const (
	// Stream garde les messages sur disque jusqu'à ce que les consommateurs les lisent.
	Stream = "AGORA_SEATS"
	// SeatAssignedSubject est le sujet d'une place attribuée depuis la liste d'attente.
	SeatAssignedSubject = "agora.seat.assigned"

	publishTimeout = 5 * time.Second
	// Au-delà d'une semaine, prévenir un membre n'a plus d'intérêt : le stream reste borné.
	retention = 7 * 24 * time.Hour
)

// seatAssigned est le message publié, un contrat entre services : on peut y ajouter un champ, pas en
// renommer un. Il ne porte que des identifiants ; les données personnelles restent dans members.
type seatAssigned struct {
	MemberID   string    `json:"memberId"`
	EventID    string    `json:"eventId"`
	AssignedAt time.Time `json:"assignedAt"`
}

// Publisher publie dans JetStream.
type Publisher struct {
	conn *nats.Conn
	js   jetstream.JetStream
}

// Connect prépare la connexion. NATS peut être injoignable : le client réessaie sans fin en arrière-plan,
// et members démarre quand même. Une erreur signale seulement une mauvaise configuration.
func Connect(url string) (*Publisher, error) {
	conn, err := nats.Connect(url, nats.Name("members"), nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1))
	if err != nil {
		return nil, fmt.Errorf("connexion NATS : %w", err)
	}
	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("JetStream : %w", err)
	}
	return &Publisher{conn: conn, js: js}, nil
}

// Close ferme la connexion.
func (p *Publisher) Close() { p.conn.Close() }

// PublishPromotion publie une promotion et attend que JetStream confirme l'avoir écrite.
//
// Le stream est déclaré à chaque appel : c'est idempotent, les promotions sont rares, et il est ainsi
// recréé si NATS a perdu ses données. L'identifiant du message permet à JetStream d'écarter un doublon.
func (p *Publisher) PublishPromotion(ctx context.Context, promo member.Promotion) error {
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	if _, err := p.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name: Stream, Subjects: []string{SeatAssignedSubject}, MaxAge: retention,
	}); err != nil {
		return fmt.Errorf("déclaration du stream : %w", err)
	}
	body, err := json.Marshal(seatAssigned{MemberID: promo.MemberID, EventID: promo.EventID, AssignedAt: promo.At})
	if err != nil {
		return err
	}
	id := fmt.Sprintf("%s-%s-%d", promo.MemberID, promo.EventID, promo.At.UnixMilli())
	if _, err := p.js.Publish(ctx, SeatAssignedSubject, body, jetstream.WithMsgID(id)); err != nil {
		return fmt.Errorf("envoi à JetStream : %w", err)
	}
	return nil
}
