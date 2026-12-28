package member

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// Promotion est l'attribution d'une place à un membre qui était en liste d'attente.
type Promotion struct {
	MemberID string
	EventID  string
	At       time.Time
}

// Outbox est la boîte d'envoi : les promotions enregistrées mais pas encore publiées.
type Outbox interface {
	// PendingPromotions renvoie les promotions à publier, les plus anciennes d'abord.
	PendingPromotions(ctx context.Context, limit int) ([]Promotion, error)
	MarkPromotionPublished(ctx context.Context, p Promotion) error
}

// PromotionPublisher annonce une promotion aux autres services (voir le paquet broker).
type PromotionPublisher interface {
	PublishPromotion(ctx context.Context, p Promotion) error
}

// relayBatch borne le nombre de promotions lues à chaque passage ; le reste attend le suivant.
const relayBatch = 100

// PromotionRelay publie ce que contient la boîte d'envoi. La désinscription qui provoque une promotion
// n'attend donc jamais la file de messages, et une panne de celle-ci ne perd rien (voir docs/adr/012).
type PromotionRelay struct {
	outbox    Outbox
	publisher PromotionPublisher
}

// NewPromotionRelay crée le relais.
func NewPromotionRelay(outbox Outbox, publisher PromotionPublisher) *PromotionRelay {
	return &PromotionRelay{outbox: outbox, publisher: publisher}
}

// Run vide la boîte d'envoi à intervalle régulier, jusqu'à l'annulation de ctx.
func (r *PromotionRelay) Run(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.flush(ctx); err != nil && ctx.Err() == nil {
				slog.WarnContext(ctx, "annonce des places attribuées, nouvel essai au prochain passage", "err", err)
			}
		}
	}
}

// flush publie puis marque, dans cet ordre : un arrêt entre les deux republie la promotion, alors que
// l'ordre inverse la perdrait. Il s'arrête à la première erreur, car les suivantes échoueraient aussi.
func (r *PromotionRelay) flush(ctx context.Context) error {
	pending, err := r.outbox.PendingPromotions(ctx, relayBatch)
	if err != nil {
		return err
	}
	for _, p := range pending {
		if err := r.publisher.PublishPromotion(ctx, p); err != nil {
			return fmt.Errorf("publication : %w", err)
		}
		if err := r.outbox.MarkPromotionPublished(ctx, p); err != nil {
			return err
		}
	}
	return nil
}
