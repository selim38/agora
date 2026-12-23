package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Business compte les faits métier que les routes HTTP ne montrent pas : une promotion est l'effet du
// DELETE d'un autre membre, et un repli des recommandations répond 200 comme un succès.
//
// Aucune étiquette ne porte un membre ou un événement : chaque valeur créerait une série.
type Business struct {
	reserved        prometheus.Counter
	promoted        prometheus.Counter
	waitlistJoins   prometheus.Counter
	claudeRequests  prometheus.Counter
	claudeFallbacks prometheus.Counter
}

// NewBusiness crée les compteurs métier et les enregistre dans reg.
func NewBusiness(reg prometheus.Registerer) *Business {
	factory := promauto.With(reg)
	seats := factory.NewCounterVec(prometheus.CounterOpts{
		Name: "agora_seats_assigned_total",
		Help: "Places attribuées, par réservation directe ou depuis la liste d'attente.",
	}, []string{"via"})
	return &Business{
		// Choisir les étiquettes ici crée les deux séries à 0 dès le démarrage : une série qui
		// n'apparaît qu'au premier événement fausse rate() et les alertes.
		reserved: seats.WithLabelValues("reservation"),
		promoted: seats.WithLabelValues("waitlist"),
		waitlistJoins: factory.NewCounter(prometheus.CounterOpts{
			Name: "agora_waitlist_joins_total",
			Help: "Demandes ajoutées à une liste d'attente.",
		}),
		// Deux compteurs plutôt qu'une étiquette succès/échec : le taux de repli est leur rapport.
		claudeRequests: factory.NewCounter(prometheus.CounterOpts{
			Name: "agora_claude_recommendations_total",
			Help: "Recommandations demandées à l'API Claude, repli compris.",
		}),
		claudeFallbacks: factory.NewCounter(prometheus.CounterOpts{
			Name: "agora_claude_fallbacks_total",
			Help: "Recommandations demandées à l'API Claude et rendues par l'algorithme local.",
		}),
	}
}

// SeatReserved compte une place obtenue directement.
func (b *Business) SeatReserved() { b.reserved.Inc() }

// SeatPromoted compte une place obtenue depuis la liste d'attente.
func (b *Business) SeatPromoted() { b.promoted.Inc() }

// WaitlistJoined compte une entrée en liste d'attente.
func (b *Business) WaitlistJoined() { b.waitlistJoins.Inc() }

// ClaudeAsked compte une demande de recommandations à l'API Claude.
func (b *Business) ClaudeAsked() { b.claudeRequests.Inc() }

// ClaudeFellBack compte une demande que l'API Claude n'a pas pu satisfaire.
func (b *Business) ClaudeFellBack() { b.claudeFallbacks.Inc() }
