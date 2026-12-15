package event

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

// fixedNow est l'heure « actuelle » de tous les tests : les résultats ne dépendent pas du jour où on les lance.
var fixedNow = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func newTestService() (*Service, *fakeRepository) {
	repo := newFakeRepository()
	return NewService(repo, func() time.Time { return fixedNow }), repo
}

func validInput() Input {
	return Input{
		Title:       "Petit-déjeuner fintech",
		Description: "Échanges autour du paiement instantané.",
		StartsAt:    fixedNow.Add(48 * time.Hour),
		EndsAt:      fixedNow.Add(50 * time.Hour),
		Venue:       "Halle des Tanneurs",
		City:        "Luxembourg",
		Capacity:    40,
		Tags:        []string{"finance", "networking"},
	}
}

func TestCreateValidation(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*Input)
		wantField string // champ attendu en erreur ; vide si l'entrée est valide
	}{
		{name: "entrée valide", mutate: func(*Input) {}},
		{name: "titre vide", mutate: func(in *Input) { in.Title = "   " }, wantField: "title"},
		{name: "titre trop court", mutate: func(in *Input) { in.Title = "AB" }, wantField: "title"},
		{name: "titre trop long", mutate: func(in *Input) { in.Title = strings.Repeat("é", 121) }, wantField: "title"},
		{name: "titre de 120 caractères accentués", mutate: func(in *Input) { in.Title = strings.Repeat("é", 120) }},
		{name: "début manquant", mutate: func(in *Input) { in.StartsAt = time.Time{} }, wantField: "startsAt"},
		{name: "fin manquante", mutate: func(in *Input) { in.EndsAt = time.Time{} }, wantField: "endsAt"},
		{name: "fin avant le début", mutate: func(in *Input) { in.EndsAt = in.StartsAt.Add(-time.Hour) }, wantField: "endsAt"},
		{name: "fin égale au début", mutate: func(in *Input) { in.EndsAt = in.StartsAt }, wantField: "endsAt"},
		{name: "lieu manquant", mutate: func(in *Input) { in.Venue = "" }, wantField: "venue"},
		{name: "ville manquante", mutate: func(in *Input) { in.City = "" }, wantField: "city"},
		{name: "capacité nulle", mutate: func(in *Input) { in.Capacity = 0 }, wantField: "capacity"},
		{name: "capacité négative", mutate: func(in *Input) { in.Capacity = -5 }, wantField: "capacity"},
		{name: "trop de tags", mutate: func(in *Input) {
			in.Tags = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
		}, wantField: "tags"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, _ := newTestService()
			in := validInput()
			tt.mutate(&in)

			_, err := svc.Create(context.Background(), in)

			if tt.wantField == "" {
				if err != nil {
					t.Fatalf("erreur inattendue : %v", err)
				}
				return
			}
			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("erreur = %v, ValidationError attendue", err)
			}
			if _, ok := verr.Fields[tt.wantField]; !ok {
				t.Errorf("champ %q absent de l'erreur : %v", tt.wantField, verr.Fields)
			}
		})
	}
}

func TestCreateSetsServerFieldsAndNormalizes(t *testing.T) {
	svc, repo := newTestService()
	in := validInput()
	in.Title = "  Petit-déjeuner fintech  "
	in.Tags = []string{" Finance", "finance", "", "TECH"}
	paris := time.FixedZone("Paris", 3600)
	in.StartsAt = time.Date(2026, 12, 3, 8, 30, 0, 123456789, paris)
	in.EndsAt = in.StartsAt.Add(2 * time.Hour)

	e, err := svc.Create(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}

	if e.ID == "" {
		t.Error("l'identifiant doit être attribué")
	}
	if !e.CreatedAt.Equal(fixedNow) || !e.UpdatedAt.Equal(fixedNow) {
		t.Errorf("dates serveur = %v / %v, attendu %v", e.CreatedAt, e.UpdatedAt, fixedNow)
	}
	if e.Title != "Petit-déjeuner fintech" {
		t.Errorf("titre non nettoyé : %q", e.Title)
	}
	if want := []string{"finance", "tech"}; !slices.Equal(e.Tags, want) {
		t.Errorf("tags = %v, attendu %v", e.Tags, want)
	}
	if e.StartsAt.Location() != time.UTC || e.StartsAt.Nanosecond() != 123000000 {
		t.Errorf("date de début non normalisée en UTC à la milliseconde : %v", e.StartsAt)
	}
	if len(repo.events) != 1 {
		t.Errorf("le repository devrait contenir 1 événement, il en contient %d", len(repo.events))
	}
}

func TestList(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	mk := func(title string, offset time.Duration, tags ...string) string {
		in := validInput()
		in.Title, in.Tags = title, tags
		in.StartsAt = fixedNow.Add(offset)
		in.EndsAt = in.StartsAt.Add(time.Hour)
		e, err := svc.Create(ctx, in)
		if err != nil {
			t.Fatal(err)
		}
		return e.ID
	}
	past := mk("Passé", -72*time.Hour, "tech")
	nextWeek := mk("Dans une semaine", 7*24*time.Hour, "finance")
	tomorrow := mk("Demain", 24*time.Hour, "tech")
	const unknown = "000000000000000000000099"

	tests := []struct {
		name  string
		query ListQuery
		want  []string
	}{
		{name: "tous, triés par date", query: ListQuery{}, want: []string{"Passé", "Demain", "Dans une semaine"}},
		{name: "à venir seulement", query: ListQuery{UpcomingOnly: true}, want: []string{"Demain", "Dans une semaine"}},
		{name: "par tag, insensible à la casse", query: ListQuery{Tag: " TECH "}, want: []string{"Passé", "Demain"}},
		{name: "à venir et par tag", query: ListQuery{UpcomingOnly: true, Tag: "tech"}, want: []string{"Demain"}},
		{name: "tag inconnu", query: ListQuery{Tag: "sport"}, want: []string{}},
		{name: "par identifiants, triés par date et non dans l'ordre demandé", query: ListQuery{IDs: []string{nextWeek, past}}, want: []string{"Passé", "Dans une semaine"}},
		{name: "identifiant inconnu ignoré", query: ListQuery{IDs: []string{tomorrow, unknown}}, want: []string{"Demain"}},
		{name: "identifiant en double compté une fois", query: ListQuery{IDs: []string{tomorrow, tomorrow}}, want: []string{"Demain"}},
		{name: "par identifiants et à venir", query: ListQuery{IDs: []string{past, tomorrow}, UpcomingOnly: true}, want: []string{"Demain"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events, err := svc.List(ctx, tt.query)
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0, len(events))
			for _, e := range events {
				got = append(got, e.Title)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("List() = %v, attendu %v", got, tt.want)
			}
		})
	}
}

func TestListByIDsRejectsBadRequests(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()

	t.Run("identifiant mal formé", func(t *testing.T) {
		if _, err := svc.List(ctx, ListQuery{IDs: []string{"pas-un-id"}}); !errors.Is(err, ErrInvalidID) {
			t.Errorf("erreur = %v, ErrInvalidID attendue", err)
		}
	})

	t.Run("plus de 50 identifiants", func(t *testing.T) {
		ids := slices.Repeat([]string{"000000000000000000000001"}, MaxIDs+1)
		var verr *ValidationError
		if _, err := svc.List(ctx, ListQuery{IDs: ids}); !errors.As(err, &verr) || verr.Fields["ids"] == "" {
			t.Errorf("erreur = %v, ValidationError sur ids attendue", err)
		}
	})

	t.Run("50 identifiants acceptés", func(t *testing.T) {
		ids := slices.Repeat([]string{"000000000000000000000001"}, MaxIDs)
		if _, err := svc.List(ctx, ListQuery{IDs: ids}); err != nil {
			t.Errorf("erreur inattendue : %v", err)
		}
	})
}

func TestUpdate(t *testing.T) {
	ctx := context.Background()

	t.Run("met à jour et conserve la date de création", func(t *testing.T) {
		svc, _ := newTestService()
		created, err := svc.Create(ctx, validInput())
		if err != nil {
			t.Fatal(err)
		}
		later := fixedNow.Add(time.Hour)
		svc.now = func() time.Time { return later }

		in := validInput()
		in.Title = "Petit-déjeuner fintech (complet)"
		updated, err := svc.Update(ctx, created.ID, in)
		if err != nil {
			t.Fatal(err)
		}
		if updated.Title != in.Title || updated.ID != created.ID {
			t.Errorf("mise à jour incorrecte : %+v", updated)
		}
		if !updated.CreatedAt.Equal(fixedNow) || !updated.UpdatedAt.Equal(later) {
			t.Errorf("dates = %v / %v", updated.CreatedAt, updated.UpdatedAt)
		}
	})

	t.Run("événement introuvable", func(t *testing.T) {
		svc, _ := newTestService()
		_, err := svc.Update(ctx, "000000000000000000000099", validInput())
		if !errors.Is(err, ErrNotFound) {
			t.Errorf("erreur = %v, ErrNotFound attendue", err)
		}
	})

	t.Run("validation avant lecture", func(t *testing.T) {
		svc, _ := newTestService()
		in := validInput()
		in.Capacity = 0
		_, err := svc.Update(ctx, "000000000000000000000099", in)
		var verr *ValidationError
		if !errors.As(err, &verr) {
			t.Errorf("erreur = %v, ValidationError attendue", err)
		}
	})
}

func TestGetAndDelete(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	created, err := svc.Create(ctx, validInput())
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Get(ctx, created.ID)
	if err != nil || got.Title != created.Title {
		t.Fatalf("Get() = %+v, %v", got, err)
	}
	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("après suppression, erreur = %v, ErrNotFound attendue", err)
	}
	if err := svc.Delete(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("double suppression, erreur = %v, ErrNotFound attendue", err)
	}
}

func TestRepositoryErrorsArePropagated(t *testing.T) {
	svc, repo := newTestService()
	repo.err = errDatabaseDown
	if _, err := svc.Create(context.Background(), validInput()); !errors.Is(err, errDatabaseDown) {
		t.Errorf("erreur = %v, la panne du repository doit remonter", err)
	}
}

func TestValidationErrorMessage(t *testing.T) {
	err := &ValidationError{Fields: map[string]string{"title": "obligatoire", "capacity": "doit être strictement positive"}}
	want := "données invalides (capacity : doit être strictement positive, title : obligatoire)"
	if err.Error() != want {
		t.Errorf("Error() = %q, attendu %q", err.Error(), want)
	}
}
