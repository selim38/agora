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

// Registration est l'inscription d'un membre à un événement.
// L'événement appartient au service events : on ne garde ici que son identifiant.
type Registration struct {
	MemberID     string    `json:"memberId"`
	EventID      string    `json:"eventId"`
	RegisteredAt time.Time `json:"registeredAt"`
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
)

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
