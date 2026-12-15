//go:build integration

// Tests d'intégration : ils lancent un vrai MongoDB dans Docker grâce à testcontainers.
// Lancement : go test -tags=integration ./...
package event

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// testDB est partagée par tous les tests du paquet : un seul conteneur, démarré une fois.
var testDB *mongo.Database

func TestMain(m *testing.M) {
	os.Exit(runWithMongo(m))
}

func runWithMongo(m *testing.M) int {
	ctx := context.Background()

	// MONGO_TEST_URI permet de viser un MongoDB déjà lancé (installation locale, service de CI)
	// au lieu de démarrer un conteneur. La base de test est supprimée et recréée par chaque test.
	if uri := os.Getenv("MONGO_TEST_URI"); uri != "" {
		return runTests(m, uri)
	}

	container, err := mongodb.Run(ctx, "mongo:8")
	if err != nil {
		fmt.Fprintf(os.Stderr, "démarrage de MongoDB impossible (Docker est-il lancé ?) : %v\n", err)
		return 1
	}
	// Le conteneur est arrêté même si des tests échouent.
	defer func() {
		if err := container.Terminate(context.Background()); err != nil {
			fmt.Fprintf(os.Stderr, "arrêt du conteneur : %v\n", err)
		}
	}()

	uri, err := container.ConnectionString(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return runTests(m, uri)
}

func runTests(m *testing.M, uri string) int {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() { _ = client.Disconnect(context.Background()) }()

	testDB = client.Database("agora_events_test")
	return m.Run()
}

// newMongoRepo vide la collection : chaque test part d'une base propre.
func newMongoRepo(t *testing.T) *MongoRepository {
	t.Helper()
	ctx := t.Context()
	if err := testDB.Collection("events").Drop(ctx); err != nil {
		t.Fatal(err)
	}
	repo := NewMongoRepository(testDB)
	if err := repo.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	return repo
}

func sampleEvent(title string, startsAt time.Time, tags ...string) Event {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	return Event{
		Title: title, Description: "Description", Venue: "Halle des Tanneurs", City: "Luxembourg",
		StartsAt: startsAt, EndsAt: startsAt.Add(2 * time.Hour), Capacity: 50, Tags: tags,
		CreatedAt: now, UpdatedAt: now,
	}
}

func TestMongoCreateAndGet(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	start := time.Date(2026, 12, 10, 8, 30, 0, 0, time.UTC)

	created, err := repo.Create(ctx, sampleEvent("Petit-déjeuner", start, "finance"))
	if err != nil {
		t.Fatal(err)
	}
	if len(created.ID) != 24 {
		t.Fatalf("identifiant inattendu : %q", created.ID)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Petit-déjeuner" || !got.StartsAt.Equal(start) || got.Tags[0] != "finance" {
		t.Errorf("relecture incorrecte : %+v", got)
	}
}

func TestMongoEmptyTagsAreNotNull(t *testing.T) {
	repo := newMongoRepo(t)
	created, err := repo.Create(t.Context(), sampleEvent("Sans tag", time.Now().UTC()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetByID(t.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Tags == nil {
		t.Error("Tags doit valoir [] et non nil")
	}
}

func TestMongoNotFoundAndInvalidID(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	missing := "000000000000000000000099"

	if _, err := repo.GetByID(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetByID : %v, ErrNotFound attendue", err)
	}
	if _, err := repo.Update(ctx, Event{ID: missing}); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update : %v, ErrNotFound attendue", err)
	}
	if err := repo.Delete(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete : %v, ErrNotFound attendue", err)
	}
	if _, err := repo.GetByID(ctx, "pas-un-id"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("GetByID : %v, ErrInvalidID attendue", err)
	}
}

func TestMongoListSortAndFilters(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	ids := map[string]string{}
	for _, e := range []Event{
		sampleEvent("C", base.Add(72*time.Hour), "tech"),
		sampleEvent("A", base.Add(-24*time.Hour), "tech"),
		sampleEvent("B", base.Add(24*time.Hour), "finance"),
	} {
		created, err := repo.Create(ctx, e)
		if err != nil {
			t.Fatal(err)
		}
		ids[created.Title] = created.ID
	}

	titles := func(f ListFilter) string {
		events, err := repo.List(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		s := ""
		for _, e := range events {
			s += e.Title
		}
		return s
	}

	if got := titles(ListFilter{}); got != "ABC" {
		t.Errorf("tri par date : %q, attendu ABC", got)
	}
	if got := titles(ListFilter{From: base}); got != "BC" {
		t.Errorf("à venir : %q, attendu BC", got)
	}
	if got := titles(ListFilter{Tag: "tech"}); got != "AC" {
		t.Errorf("par tag : %q, attendu AC", got)
	}
	if got := titles(ListFilter{From: base, Tag: "tech"}); got != "C" {
		t.Errorf("à venir et par tag : %q, attendu C", got)
	}
	if got := titles(ListFilter{IDs: []string{ids["C"], ids["A"], "000000000000000000000099"}}); got != "AC" {
		t.Errorf("par identifiants : %q, attendu AC (inconnu ignoré, tri par date)", got)
	}
	if got := titles(ListFilter{IDs: []string{ids["C"], ids["A"]}, From: base}); got != "C" {
		t.Errorf("par identifiants et à venir : %q, attendu C", got)
	}
	if got := titles(ListFilter{IDs: []string{}}); got != "" {
		t.Errorf("liste d'identifiants vide : %q, aucun événement attendu", got)
	}
	if _, err := repo.List(ctx, ListFilter{IDs: []string{"pas-un-id"}}); !errors.Is(err, ErrInvalidID) {
		t.Errorf("identifiant mal formé : %v, ErrInvalidID attendue", err)
	}
}

func TestMongoUpdateAndDelete(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	created, err := repo.Create(ctx, sampleEvent("Atelier", time.Now().UTC().Truncate(time.Millisecond)))
	if err != nil {
		t.Fatal(err)
	}

	created.Capacity = 120
	if _, err := repo.Update(ctx, created); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Capacity != 120 {
		t.Errorf("capacité = %d, attendu 120", got.Capacity)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetByID(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("après suppression : %v, ErrNotFound attendue", err)
	}
}

func TestMongoIndexesExist(t *testing.T) {
	repo := newMongoRepo(t)
	specs, err := repo.coll.Indexes().ListSpecifications(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// _id + startsAt + tags/startsAt
	if len(specs) != 3 {
		t.Errorf("%d index trouvés, 3 attendus", len(specs))
	}
}
