// Package broker lit les annonces de members dans NATS JetStream et y tient le journal des envois
// (voir docs/adr/012 et 014).
package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/selim38/agora/services/notifications/internal/notification"
)

const (
	// Le stream appartient à members, qui le déclare en publiant : ces deux noms sont un contrat entre services.
	stream  = "AGORA_SEATS"
	subject = "agora.seat.assigned"

	// Le nom durable fait retenir à NATS où en est la lecture, même service arrêté. Plusieurs instances
	// qui le partagent se répartissent les annonces.
	durable = "notifications"

	journalBucket = "AGORA_NOTIFICATIONS_SENT"
	// Autant que les annonces dans le stream : passé ce délai, aucun doublon ne peut plus arriver.
	journalTTL = 7 * 24 * time.Hour

	// Plus court que le délai d'acquittement de NATS (30 s) : une annonce n'est jamais traitée deux fois à la fois.
	handleTimeout = 15 * time.Second
)

// Client lit les annonces et tient le journal.
type Client struct {
	conn       *nats.Conn
	js         jetstream.JetStream
	retryDelay time.Duration
}

// Connect prépare la connexion. NATS peut être injoignable : le client réessaie sans fin en arrière-plan.
// retryDelay est l'attente avant de représenter une annonce qui a échoué, ou de relire un NATS en panne.
func Connect(url string, retryDelay time.Duration) (*Client, error) {
	conn, err := nats.Connect(url, nats.Name("notifications"), nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1))
	if err != nil {
		return nil, fmt.Errorf("connexion NATS : %w", err)
	}
	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("JetStream : %w", err)
	}
	return &Client{conn: conn, js: js, retryDelay: retryDelay}, nil
}

// Close ferme la connexion.
func (c *Client) Close() { c.conn.Close() }

// Run traite les annonces une par une, jusqu'à l'annulation de ctx. L'annonce en cours est alors menée à
// son terme : l'interrompre entre l'envoi et sa note au journal enverrait l'e-mail deux fois.
func (c *Client) Run(ctx context.Context, handle func(context.Context, notification.SeatAssigned) error) {
	for {
		err := c.consume(ctx, handle)
		if ctx.Err() != nil {
			return
		}
		// Le stream n'existe pas tant que members n'a rien publié : ce n'est pas une panne.
		if !errors.Is(err, jetstream.ErrStreamNotFound) {
			slog.WarnContext(ctx, "lecture des annonces interrompue, nouvel essai", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(c.retryDelay):
		}
	}
}

// consume lit les annonces jusqu'à la première erreur de NATS. Le consommateur est déclaré à chaque appel :
// c'est idempotent, et il est ainsi recréé si NATS a perdu ses données.
func (c *Client) consume(ctx context.Context, handle func(context.Context, notification.SeatAssigned) error) error {
	consumer, err := c.js.CreateOrUpdateConsumer(ctx, stream, jetstream.ConsumerConfig{
		Durable: durable, FilterSubject: subject, AckPolicy: jetstream.AckExplicitPolicy,
	})
	if err != nil {
		return fmt.Errorf("déclaration du consommateur : %w", err)
	}
	for {
		msg, err := consumer.Next(jetstream.FetchContext(ctx))
		if errors.Is(err, nats.ErrTimeout) {
			continue // aucune annonce pendant l'attente
		}
		if err != nil {
			return fmt.Errorf("lecture : %w", err)
		}
		if err := c.process(context.WithoutCancel(ctx), msg, handle); err != nil {
			return fmt.Errorf("acquittement : %w", err)
		}
	}
}

// process traite une annonce, puis dit à NATS de l'oublier ou de la représenter. Il n'y a pas de nombre
// maximal d'essais : une annonce qui échoue toujours disparaît avec la rétention du stream, au bout de 7 jours.
func (c *Client) process(ctx context.Context, msg jetstream.Msg, handle func(context.Context, notification.SeatAssigned) error) error {
	ctx, cancel := context.WithTimeout(ctx, handleTimeout)
	defer cancel()

	var seat notification.SeatAssigned
	if err := json.Unmarshal(msg.Data(), &seat); err != nil {
		slog.ErrorContext(ctx, "annonce illisible, abandonnée", "err", err)
		return msg.Term()
	}
	if err := handle(ctx, seat); err != nil {
		slog.WarnContext(ctx, "annonce non traitée, nouvel essai plus tard", "annonce", seat.ID(), "err", err)
		return msg.NakWithDelay(c.retryDelay)
	}
	return msg.Ack()
}

// WasSent indique si l'e-mail de cette annonce est déjà parti.
func (c *Client) WasSent(ctx context.Context, id string) (bool, error) {
	kv, err := c.journal(ctx)
	if err != nil {
		return false, err
	}
	_, err = kv.Get(ctx, id)
	if errors.Is(err, jetstream.ErrKeyNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lecture du journal : %w", err)
	}
	return true, nil
}

// MarkSent note que l'e-mail de cette annonce est parti.
func (c *Client) MarkSent(ctx context.Context, id string) error {
	kv, err := c.journal(ctx)
	if err != nil {
		return err
	}
	if _, err := kv.Put(ctx, id, nil); err != nil {
		return fmt.Errorf("écriture du journal : %w", err)
	}
	return nil
}

func (c *Client) journal(ctx context.Context) (jetstream.KeyValue, error) {
	kv, err := c.js.CreateOrUpdateKeyValue(ctx, jetstream.KeyValueConfig{Bucket: journalBucket, TTL: journalTTL})
	if err != nil {
		return nil, fmt.Errorf("déclaration du journal : %w", err)
	}
	return kv, nil
}
