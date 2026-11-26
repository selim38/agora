// Package recommend propose des événements à un membre.
//
// Deux moteurs implémentent member.Recommender :
//   - Local : un score simple et déterministe fondé sur les centres d'intérêt (toujours disponible) ;
//   - Claude : un LLM qui lit les descriptions et justifie ses choix (si une clé API est configurée),
//     avec repli automatique sur Local en cas de panne.
package recommend

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/agora-demo/agora/services/members/internal/member"
)

// Local recommande les événements qui partagent le plus de thèmes avec les centres d'intérêt du membre.
type Local struct{}

// Recommend implémente member.Recommender.
func (Local) Recommend(_ context.Context, m member.Member, _ []string, upcoming []member.EventInfo) ([]member.Recommendation, string, error) {
	type scored struct {
		ev     member.EventInfo
		shared []string
	}
	var matches []scored
	for _, ev := range upcoming {
		var shared []string
		for _, tag := range ev.Tags {
			if slices.Contains(m.Interests, tag) {
				shared = append(shared, tag)
			}
		}
		if len(shared) > 0 {
			matches = append(matches, scored{ev: ev, shared: shared})
		}
	}
	// Le plus de thèmes communs d'abord ; à égalité, le plus proche dans le temps.
	sort.SliceStable(matches, func(i, j int) bool {
		if len(matches[i].shared) != len(matches[j].shared) {
			return len(matches[i].shared) > len(matches[j].shared)
		}
		return matches[i].ev.StartsAt.Before(matches[j].ev.StartsAt)
	})

	recs := make([]member.Recommendation, 0, member.MaxRecommendations)
	for _, s := range matches {
		if len(recs) == member.MaxRecommendations {
			break
		}
		recs = append(recs, member.Recommendation{
			EventID: s.ev.ID,
			Reason:  fmt.Sprintf("En lien avec vos centres d'intérêt : %s.", strings.Join(s.shared, ", ")),
		})
	}

	// Sans correspondance (ou sans centres d'intérêt), on propose les prochains événements.
	if len(recs) == 0 {
		soonest := slices.Clone(upcoming)
		sort.SliceStable(soonest, func(i, j int) bool { return soonest[i].StartsAt.Before(soonest[j].StartsAt) })
		for _, ev := range soonest {
			if len(recs) == member.MaxRecommendations {
				break
			}
			recs = append(recs, member.Recommendation{EventID: ev.ID, Reason: "Parmi les prochains rendez-vous de l'agenda."})
		}
	}
	return recs, "local", nil
}
