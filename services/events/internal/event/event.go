// Package event contient le domaine « événement » : modèle, règles métier, stockage et API HTTP.
package event

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Event est un événement business publié dans l'agenda.
// L'identifiant est une chaîne opaque : le reste du code ignore qu'il s'agit d'un ObjectID MongoDB.
type Event struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
	Venue       string    `json:"venue"`
	City        string    `json:"city"`
	Capacity    int       `json:"capacity"`
	Tags        []string  `json:"tags"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Input est ce qu'un client peut envoyer pour créer ou modifier un événement.
// ID, CreatedAt et UpdatedAt n'y figurent pas : c'est le serveur qui les décide.
type Input struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
	Venue       string    `json:"venue"`
	City        string    `json:"city"`
	Capacity    int       `json:"capacity"`
	Tags        []string  `json:"tags"`
}

// ListFilter restreint la liste des événements.
type ListFilter struct {
	From time.Time // si non nul : seulement les événements qui commencent à partir de cette date
	Tag  string    // si non vide : seulement les événements portant ce tag
	IDs  []string  // si non nil : seulement ces événements ; un identifiant inconnu est ignoré
}

// Erreurs métier. Les couches supérieures les reconnaissent avec errors.Is, sans connaître MongoDB.
var (
	ErrNotFound  = errors.New("événement introuvable")
	ErrInvalidID = errors.New("identifiant d'événement invalide")
)

// ValidationError liste les champs refusés, pour que le client puisse les afficher un par un.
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
