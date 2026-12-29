// Package member contient le domaine « membre » : compte, authentification et inscriptions aux événements.
package member

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Member est un membre du réseau, tel qu'on l'expose. Le hash du mot de passe n'en fait pas partie :
// il ne peut donc pas fuiter par erreur dans une réponse JSON.
type Member struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	FirstName string    `json:"firstName"`
	LastName  string    `json:"lastName"`
	Company   string    `json:"company"`
	Interests []string  `json:"interests"`
	CreatedAt time.Time `json:"createdAt"`
	// IsAdmin ouvre l'administration de l'agenda dans web. Aucune route ne le modifie : seule la
	// commande seed crée un administrateur.
	IsAdmin bool `json:"isAdmin"`
}

// Contact est ce qu'un autre service a besoin de savoir pour écrire à un membre, et rien de plus.
type Contact struct {
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
}

// Credentials associe un membre au hash de son mot de passe. Usage interne uniquement.
type Credentials struct {
	Member       Member
	PasswordHash []byte
}

// SignUpInput est ce qu'un visiteur envoie pour créer son compte.
type SignUpInput struct {
	Email     string   `json:"email"`
	Password  string   `json:"password"`
	FirstName string   `json:"firstName"`
	LastName  string   `json:"lastName"`
	Company   string   `json:"company"`
	Interests []string `json:"interests"`
}

// LoginInput est ce qu'un membre envoie pour se connecter.
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RefreshToken est un jeton de rafraîchissement tel qu'on le stocke : son empreinte, jamais le jeton.
type RefreshToken struct {
	Hash      string
	MemberID  string
	ExpiresAt time.Time
}

// Statuts d'une inscription.
const (
	StatusConfirmed  = "confirmed"  // place réservée
	StatusWaitlisted = "waitlisted" // sur la liste d'attente
)

// Registration est l'inscription d'un membre à un événement, confirmée ou en liste d'attente.
// L'événement appartient au service events : on ne garde ici que son identifiant.
type Registration struct {
	MemberID     string    `json:"memberId"`
	EventID      string    `json:"eventId"`
	RegisteredAt time.Time `json:"registeredAt"`
	Status       string    `json:"status"`
	Position     int       `json:"position,omitempty"` // rang dans la liste d'attente (1 = la prochaine place libérée)
	// PromotedAt est la date à laquelle la place a été attribuée depuis la liste d'attente ;
	// zéro (et absent du JSON) pour une inscription directe.
	PromotedAt time.Time `json:"promotedAt,omitzero"`
}

// WaitlistEntry est une demande en liste d'attente. La plus ancienne est servie en premier.
type WaitlistEntry struct {
	MemberID string
	EventID  string
	JoinedAt time.Time
}

// SeatStats résume l'occupation d'un événement.
type SeatStats struct {
	EventID  string `json:"eventId"`
	Taken    int    `json:"taken"`
	Waitlist int    `json:"waitlist"`
}

// EventInfo est la vue minimale d'un événement dont le service members a besoin.
type EventInfo struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"startsAt"`
	City        string    `json:"city"`
	Capacity    int       `json:"capacity"`
	Tags        []string  `json:"tags"`
}

// Erreurs métier, traduites en statuts HTTP par le handler.
var (
	ErrNotFound           = errors.New("membre introuvable")
	ErrInvalidID          = errors.New("identifiant de membre invalide")
	ErrEmailTaken         = errors.New("un compte existe déjà avec cette adresse e-mail")
	ErrInvalidCredentials = errors.New("adresse e-mail ou mot de passe incorrect")
	ErrEventNotFound      = errors.New("événement introuvable")
	ErrEventPast          = errors.New("cet événement a déjà commencé")
	ErrEventFull          = errors.New("cet événement est complet")
	ErrAlreadyRegistered  = errors.New("vous êtes déjà inscrit à cet événement")
	ErrNotRegistered      = errors.New("vous n'êtes pas inscrit à cet événement")
	ErrEventsUnavailable  = errors.New("le service des événements est indisponible")
	ErrAlreadyWaitlisted  = errors.New("vous êtes déjà sur la liste d'attente de cet événement")
	ErrWaitlistEmpty      = errors.New("liste d'attente vide")
	ErrTooManyAttempts    = errors.New("trop de tentatives de connexion")
	// ErrInvalidRefreshToken couvre le jeton inconnu, expiré, révoqué ou déjà utilisé, sans dire lequel.
	ErrInvalidRefreshToken = errors.New("session expirée : reconnectez-vous")
)

// TooManyAttemptsError indique combien de temps attendre avant de réessayer de se connecter.
type TooManyAttemptsError struct {
	RetryAfter time.Duration
}

func (e *TooManyAttemptsError) Error() string {
	minutes := int(e.RetryAfter.Round(time.Minute).Minutes())
	if minutes < 1 {
		minutes = 1
	}
	return fmt.Sprintf("trop de tentatives de connexion : réessayez dans %d min", minutes)
}

// Is permet errors.Is(err, ErrTooManyAttempts).
func (e *TooManyAttemptsError) Is(target error) bool { return target == ErrTooManyAttempts }

// ValidationError liste les champs refusés.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s : %s", k, e.Fields[k]))
	}
	return "données invalides (" + strings.Join(parts, ", ") + ")"
}
