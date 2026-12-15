package event

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

// Repository est le contrat de stockage dont le service a besoin.
// En Go, on déclare l'interface du côté de celui qui l'utilise : le service décrit ce qu'il attend,
// MongoRepository le satisfait sans le déclarer, et les tests fournissent un faux en mémoire.
type Repository interface {
	Create(ctx context.Context, e Event) (Event, error)
	GetByID(ctx context.Context, id string) (Event, error)
	List(ctx context.Context, f ListFilter) ([]Event, error)
	Update(ctx context.Context, e Event) (Event, error)
	Delete(ctx context.Context, id string) error
}

// Service porte les règles métier des événements.
type Service struct {
	repo Repository
	now  func() time.Time // horloge injectée : les tests fixent l'heure au lieu de dépendre de l'heure réelle
}

// NewService crée un service. Passer time.Now en production.
func NewService(repo Repository, now func() time.Time) *Service {
	return &Service{repo: repo, now: now}
}

// Limites métier.
const (
	TitleMinLen = 3
	TitleMaxLen = 120
	MaxTags     = 10
	// MaxIDs borne une lecture groupée : sans plafond, un client ferait grossir à volonté l'URL
	// et le filtre envoyé à MongoDB. Une page n'affiche jamais autant d'événements.
	MaxIDs = 50
)

// ListQuery décrit une demande de liste côté API.
type ListQuery struct {
	UpcomingOnly bool
	Tag          string
	IDs          []string // nil : pas de filtre par identifiant
}

// Create valide puis enregistre un nouvel événement.
func (s *Service) Create(ctx context.Context, in Input) (Event, error) {
	in = normalize(in)
	if err := validate(in); err != nil {
		return Event{}, err
	}
	now := s.clock()
	e := fromInput(in)
	e.CreatedAt, e.UpdatedAt = now, now
	return s.repo.Create(ctx, e)
}

// Get renvoie un événement par son identifiant.
func (s *Service) Get(ctx context.Context, id string) (Event, error) {
	return s.repo.GetByID(ctx, id)
}

// List renvoie les événements triés par date de début.
func (s *Service) List(ctx context.Context, q ListQuery) ([]Event, error) {
	if len(q.IDs) > MaxIDs {
		return nil, &ValidationError{Fields: map[string]string{"ids": "50 identifiants au maximum"}}
	}
	f := ListFilter{Tag: strings.ToLower(strings.TrimSpace(q.Tag)), IDs: q.IDs}
	if q.UpcomingOnly {
		f.From = s.clock()
	}
	return s.repo.List(ctx, f)
}

// Update remplace les champs modifiables d'un événement existant.
func (s *Service) Update(ctx context.Context, id string, in Input) (Event, error) {
	in = normalize(in)
	if err := validate(in); err != nil {
		return Event{}, err
	}
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return Event{}, err
	}
	e := fromInput(in)
	e.ID = existing.ID
	e.CreatedAt = existing.CreatedAt
	e.UpdatedAt = s.clock()
	return s.repo.Update(ctx, e)
}

// Delete supprime un événement.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// clock renvoie l'heure courante en UTC, tronquée à la milliseconde comme MongoDB la stocke.
func (s *Service) clock() time.Time {
	return s.now().UTC().Truncate(time.Millisecond)
}

func fromInput(in Input) Event {
	return Event{
		Title:       in.Title,
		Description: in.Description,
		StartsAt:    in.StartsAt,
		EndsAt:      in.EndsAt,
		Venue:       in.Venue,
		City:        in.City,
		Capacity:    in.Capacity,
		Tags:        in.Tags,
	}
}

// normalize nettoie les données avant validation : espaces, fuseau horaire, tags.
func normalize(in Input) Input {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.Venue = strings.TrimSpace(in.Venue)
	in.City = strings.TrimSpace(in.City)
	in.StartsAt = in.StartsAt.UTC().Truncate(time.Millisecond)
	in.EndsAt = in.EndsAt.UTC().Truncate(time.Millisecond)
	in.Tags = normalizeTags(in.Tags)
	return in
}

// normalizeTags met les tags en minuscules, retire les vides et les doublons, en gardant l'ordre.
func normalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func validate(in Input) error {
	fields := map[string]string{}

	switch n := utf8.RuneCountInString(in.Title); {
	case n == 0:
		fields["title"] = "obligatoire"
	case n < TitleMinLen || n > TitleMaxLen:
		fields["title"] = "doit contenir entre 3 et 120 caractères"
	}
	if in.StartsAt.IsZero() {
		fields["startsAt"] = "obligatoire"
	}
	if in.EndsAt.IsZero() {
		fields["endsAt"] = "obligatoire"
	} else if !in.StartsAt.IsZero() && !in.EndsAt.After(in.StartsAt) {
		fields["endsAt"] = "doit être postérieure à la date de début"
	}
	if in.Venue == "" {
		fields["venue"] = "obligatoire"
	}
	if in.City == "" {
		fields["city"] = "obligatoire"
	}
	if in.Capacity <= 0 {
		fields["capacity"] = "doit être strictement positive"
	}
	if len(in.Tags) > MaxTags {
		fields["tags"] = "10 tags au maximum"
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}
