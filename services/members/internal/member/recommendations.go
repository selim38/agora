package member

import (
	"context"
	"slices"
)

// RecommendationResult est la réponse de GET /me/recommendations.
type RecommendationResult struct {
	Source          string           `json:"source"` // « claude » ou « local »
	Recommendations []Recommendation `json:"recommendations"`
}

// MaxRecommendations borne le nombre d'événements proposés.
const MaxRecommendations = 3

// Recommendations propose au membre des événements à venir auxquels il n'est pas encore inscrit.
func (s *Service) Recommendations(ctx context.Context, memberID string) (RecommendationResult, error) {
	m, err := s.repo.GetMember(ctx, memberID)
	if err != nil {
		return RecommendationResult{}, err
	}
	regs, err := s.Registrations(ctx, memberID) // confirmées et en attente : on ne propose ni les unes ni les autres
	if err != nil {
		return RecommendationResult{}, err
	}
	upcoming, err := s.events.ListUpcoming(ctx)
	if err != nil {
		return RecommendationResult{}, err
	}

	registered := make([]string, 0, len(regs))
	for _, r := range regs {
		registered = append(registered, r.EventID)
	}
	candidates := make([]EventInfo, 0, len(upcoming))
	for _, ev := range upcoming {
		if !slices.Contains(registered, ev.ID) {
			candidates = append(candidates, ev)
		}
	}
	empty := RecommendationResult{Source: "local", Recommendations: []Recommendation{}}
	if len(candidates) == 0 || s.recommender == nil {
		return empty, nil
	}

	recs, source, err := s.recommender.Recommend(ctx, m, registered, candidates)
	if err != nil {
		return RecommendationResult{}, err
	}
	// On ne fait pas confiance aveuglément au recommandeur : seuls des candidats réels, sans doublon.
	valid := make([]Recommendation, 0, MaxRecommendations)
	for _, rec := range recs {
		known := slices.ContainsFunc(candidates, func(ev EventInfo) bool { return ev.ID == rec.EventID })
		dup := slices.ContainsFunc(valid, func(v Recommendation) bool { return v.EventID == rec.EventID })
		if known && !dup && len(valid) < MaxRecommendations {
			valid = append(valid, rec)
		}
	}
	return RecommendationResult{Source: source, Recommendations: valid}, nil
}

// WithRecommender branche un moteur de recommandation sur le service.
func (s *Service) WithRecommender(r Recommender) *Service {
	s.recommender = r
	return s
}
