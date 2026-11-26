package recommend

import (
	"slices"
	"testing"
	"time"

	"github.com/agora-demo/agora/services/members/internal/member"
)

var day0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func ev(id string, days int, tags ...string) member.EventInfo {
	return member.EventInfo{ID: id, Title: "Événement " + id, StartsAt: day0.AddDate(0, 0, days), Tags: tags}
}

func ids(recs []member.Recommendation) []string {
	out := make([]string, 0, len(recs))
	for _, r := range recs {
		out = append(out, r.EventID)
	}
	return out
}

func TestLocalRanksBySharedInterestsThenDate(t *testing.T) {
	m := member.Member{Interests: []string{"finance", "ia", "networking"}}
	upcoming := []member.EventInfo{
		ev("sport", 1, "sport"),
		ev("finance-tard", 20, "finance"),
		ev("finance-tot", 5, "finance"),
		ev("double", 30, "finance", "ia"),
		ev("triple", 40, "finance", "ia", "networking"),
	}
	recs, source, err := Local{}.Recommend(t.Context(), m, nil, upcoming)
	if err != nil {
		t.Fatal(err)
	}
	if source != "local" {
		t.Errorf("source = %q", source)
	}
	if want := []string{"triple", "double", "finance-tot"}; !slices.Equal(ids(recs), want) {
		t.Errorf("ordre = %v, attendu %v", ids(recs), want)
	}
	if recs[1].Reason != "En lien avec vos centres d'intérêt : finance, ia." {
		t.Errorf("raison = %q", recs[1].Reason)
	}
}

func TestLocalFallsBackToSoonest(t *testing.T) {
	m := member.Member{Interests: []string{"astronomie"}}
	upcoming := []member.EventInfo{ev("c", 9), ev("a", 1), ev("d", 12), ev("b", 3)}
	recs, _, err := Local{}.Recommend(t.Context(), m, nil, upcoming)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(ids(recs), want) {
		t.Errorf("repli = %v, attendu %v", ids(recs), want)
	}
	if upcoming[0].ID != "c" || upcoming[1].ID != "a" {
		t.Error("la liste reçue ne doit pas être modifiée")
	}
}

func TestLocalEmpty(t *testing.T) {
	recs, _, err := Local{}.Recommend(t.Context(), member.Member{}, nil, nil)
	if err != nil || len(recs) != 0 {
		t.Errorf("recs = %v, err = %v", recs, err)
	}
}
