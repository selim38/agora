//go:build integration

// Tests d'intégration sur un vrai MongoDB (testcontainers). Lancement : go test -tags=integration ./...
package member

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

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
	testDB = client.Database("agora_members_test")
	return m.Run()
}

func newMongoRepo(t *testing.T) *MongoRepository {
	t.Helper()
	if err := testDB.Drop(t.Context()); err != nil {
		t.Fatal(err)
	}
	repo := NewMongoRepository(testDB)
	if err := repo.EnsureIndexes(t.Context()); err != nil {
		t.Fatal(err)
	}
	return repo
}

func sampleCredentials(email string) Credentials {
	return Credentials{
		Member: Member{
			Email: email, FirstName: "Camille", LastName: "Martin",
			Interests: []string{"finance"}, CreatedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
		},
		PasswordHash: []byte("hash"),
	}
}

func TestMongoMembers(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()

	created, err := repo.CreateMember(ctx, sampleCredentials("camille@exemple.test"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateMember(ctx, sampleCredentials("camille@exemple.test")); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("doublon : %v, ErrEmailTaken attendue", err)
	}

	c, err := repo.GetCredentialsByEmail(ctx, "camille@exemple.test")
	if err != nil || string(c.PasswordHash) != "hash" || c.Member.ID != created.ID {
		t.Errorf("GetCredentialsByEmail = %+v, %v", c, err)
	}
	if _, err := repo.GetCredentialsByEmail(ctx, "inconnu@exemple.test"); !errors.Is(err, ErrNotFound) {
		t.Errorf("e-mail inconnu : %v", err)
	}

	m, err := repo.GetMember(ctx, created.ID)
	if err != nil || m.Email != "camille@exemple.test" || m.Interests[0] != "finance" {
		t.Errorf("GetMember = %+v, %v", m, err)
	}
	if _, err := repo.GetMember(ctx, "000000000000000000000099"); !errors.Is(err, ErrNotFound) {
		t.Errorf("membre absent : %v", err)
	}
	if _, err := repo.GetMember(ctx, "abc"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("identifiant invalide : %v", err)
	}
}

func TestMongoRegistrations(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

	for i, ev := range []string{"e1", "e2"} {
		if err := repo.AddRegistration(ctx, Registration{MemberID: "m1", EventID: ev, RegisteredAt: t0.Add(time.Duration(i) * time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.AddRegistration(ctx, Registration{MemberID: "m1", EventID: "e1", RegisteredAt: t0}); !errors.Is(err, ErrAlreadyRegistered) {
		t.Errorf("doublon : %v, ErrAlreadyRegistered attendue", err)
	}

	regs, err := repo.ListRegistrations(ctx, "m1")
	if err != nil {
		t.Fatal(err)
	}
	if len(regs) != 2 || regs[0].EventID != "e2" {
		t.Errorf("les plus récentes d'abord : %+v", regs)
	}

	if err := repo.RemoveRegistration(ctx, "m1", "e1"); err != nil {
		t.Fatal(err)
	}
	if err := repo.RemoveRegistration(ctx, "m1", "e1"); !errors.Is(err, ErrNotRegistered) {
		t.Errorf("seconde suppression : %v", err)
	}
}

func TestMongoSeats(t *testing.T) {
	repo := newMongoRepo(t)
	ctx := t.Context()

	if taken, err := repo.SeatsTaken(ctx, "e1"); err != nil || taken != 0 {
		t.Fatalf("aucune réservation : %d, %v", taken, err)
	}
	for range 2 {
		if err := repo.ReserveSeat(ctx, "e1", 2); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.ReserveSeat(ctx, "e1", 2); !errors.Is(err, ErrEventFull) {
		t.Errorf("troisième place sur 2 : %v, ErrEventFull attendue", err)
	}
	if err := repo.ReleaseSeat(ctx, "e1"); err != nil {
		t.Fatal(err)
	}
	if taken, _ := repo.SeatsTaken(ctx, "e1"); taken != 1 {
		t.Errorf("places prises = %d, attendu 1", taken)
	}
	for range 3 {
		if err := repo.ReleaseSeat(ctx, "e1"); err != nil {
			t.Fatal(err)
		}
	}
	if taken, _ := repo.SeatsTaken(ctx, "e1"); taken != 0 {
		t.Errorf("le compteur ne doit pas devenir négatif : %d", taken)
	}
}

// TestMongoSeatsConcurrent prouve que la réservation atomique tient sous la concurrence :
// 50 réservations simultanées pour 10 places donnent exactement 10 succès.
func TestMongoSeatsConcurrent(t *testing.T) {
	repo := newMongoRepo(t)
	const capacity, attempts = 10, 50

	var ok, full atomic.Int32
	var wg sync.WaitGroup
	for range attempts {
		wg.Go(func() {
			switch err := repo.ReserveSeat(t.Context(), "concert", capacity); {
			case err == nil:
				ok.Add(1)
			case errors.Is(err, ErrEventFull):
				full.Add(1)
			default:
				t.Errorf("erreur inattendue : %v", err)
			}
		})
	}
	wg.Wait()

	if ok.Load() != capacity || full.Load() != attempts-capacity {
		t.Errorf("%d réservations acceptées et %d refusées, attendu %d et %d", ok.Load(), full.Load(), capacity, attempts-capacity)
	}
	if taken, _ := repo.SeatsTaken(t.Context(), "concert"); taken != capacity {
		t.Errorf("compteur = %d, attendu %d", taken, capacity)
	}
}
