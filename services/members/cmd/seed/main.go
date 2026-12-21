// Commande seed : crée le compte de démonstration et une salle crédible pour chaque événement à venir
// (participants fictifs, un événement complet avec liste d'attente). Elle est idempotente.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"

	"github.com/selim38/agora/services/members/internal/auth"
	"github.com/selim38/agora/services/members/internal/config"
	"github.com/selim38/agora/services/members/internal/eventsclient"
	"github.com/selim38/agora/services/members/internal/member"
)

// Compte de démonstration documenté dans le README. Il n'existe que dans les bases locales.
const (
	demoEmail    = "demo@agora.test"
	demoPassword = "agora-demo-2026" //nolint:gosec // identifiant de démonstration public, documenté dans le README
	// Compte d'administration de démonstration : aucune route ne crée d'administrateur, seul le seed le fait.
	adminEmail    = "admin@agora.test"
	adminPassword = "agora-admin-2026" //nolint:gosec // identifiant de démonstration public, documenté dans le README
	attendees     = 160
)

// Taux de remplissage des événements à venir, dans l'ordre chronologique. Le plus petit événement
// est en plus rempli à 100 % avec une liste d'attente, pour montrer ce cas dans l'interface.
var fillRates = []float64{0.72, 0.38, 0.86, 0.55, 0.93, 0.24, 0.64, 0.47, 0.81, 0.33, 0.58, 0.69}

var (
	firstNames = []string{"Claire", "Thomas", "Inès", "Lucas", "Sofia", "Hugo", "Léa", "Mehdi", "Anna", "Julien",
		"Nora", "Paul", "Elena", "Marc", "Chloé", "Yanis", "Laura", "Tom", "Amira", "Luc"}
	lastNames = []string{"Muller", "Schmit", "Weber", "Da Silva", "Hoffmann", "Martin", "Klein", "Bernard", "Wagner",
		"Ferreira", "Thill", "Dubois", "Kremer", "Lambert", "Reuter", "Moreau"}
	companies = []string{"Atelier Nord", "Vallée Conseil", "Studio Pierre", "Ponts & Données", "Maison Lys",
		"Terre Neuve Finance", "Collectif Rive", "Groupe Alzette", ""}
	themes = []string{"finance", "ia", "tech", "networking", "startup", "rse", "pme", "stratégie", "rh", "cybersécurité"}
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "members-seed")
	if err := run(logger); err != nil {
		logger.Error("échec du seed", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(context.Background()) }()

	repo := member.NewMongoRepository(client.Database(cfg.MongoDB))
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}
	events := eventsclient.New(cfg.EventsAPIURL)
	// Avant le compte de démo : une base remplie par une version précédente du seed reçoit quand même
	// son administrateur.
	if err := createAdmin(ctx, repo); err != nil {
		return err
	}
	svc := member.NewService(repo, events, auth.NewTokens(cfg.JWTSecret, cfg.TokenTTL, cfg.RefreshTokenTTL, time.Now), time.Now, bcrypt.DefaultCost)

	session, err := svc.SignUp(ctx, member.SignUpInput{
		Email: demoEmail, Password: demoPassword,
		FirstName: "Camille", LastName: "Démo", Company: "Atelier Nord",
		Interests: []string{"finance", "ia", "networking"},
	})
	switch {
	case errors.Is(err, member.ErrEmailTaken):
		logger.Info("données de démonstration déjà présentes, rien à faire")
		return nil
	case err != nil:
		return err
	}
	demoID := session.Member.ID

	upcoming, err := events.ListUpcoming(ctx)
	if err != nil {
		return fmt.Errorf("lecture de l'agenda : %w", err)
	}
	ids, err := createAttendees(ctx, repo)
	if err != nil {
		return err
	}
	if err := fillRooms(ctx, svc, upcoming, ids, demoID); err != nil {
		return err
	}
	logger.Info("données de démonstration créées", "membres", len(ids)+1, "evenements", len(upcoming))
	return nil
}

// createAdmin crée le compte d'administration s'il n'existe pas encore.
func createAdmin(ctx context.Context, repo *member.MongoRepository) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = repo.CreateMember(ctx, member.Credentials{
		Member: member.Member{
			Email: adminEmail, FirstName: "Alex", LastName: "Admin", Company: "Agora",
			Interests: []string{}, CreatedAt: time.Now().UTC(), IsAdmin: true,
		},
		PasswordHash: hash,
	})
	if err != nil && !errors.Is(err, member.ErrEmailTaken) {
		return fmt.Errorf("compte d'administration : %w", err)
	}
	return nil
}

// createAttendees crée les participants fictifs. Ils ne se connectent jamais : un seul hash d'un
// mot de passe aléatoire suffit, ce qui évite 160 calculs bcrypt.
func createAttendees(ctx context.Context, repo *member.MongoRepository) ([]string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, attendees)
	for i := range attendees {
		m, err := repo.CreateMember(ctx, member.Credentials{
			Member: member.Member{
				Email:     fmt.Sprintf("participant-%03d@agora.test", i+1),
				FirstName: firstNames[i%len(firstNames)],
				LastName:  lastNames[(i*7)%len(lastNames)],
				Company:   companies[(i*5)%len(companies)],
				Interests: []string{themes[i%len(themes)], themes[(i*3+1)%len(themes)]},
				CreatedAt: time.Now().UTC().AddDate(0, 0, -(i % 200)),
			},
			PasswordHash: hash,
		})
		if err != nil {
			return nil, fmt.Errorf("participant %d : %w", i+1, err)
		}
		ids = append(ids, m.ID)
	}
	return ids, nil
}

// fillRooms inscrit les participants en passant par le service : les places et la liste d'attente
// respectent exactement les mêmes règles que pour un vrai membre.
func fillRooms(ctx context.Context, svc *member.Service, upcoming []member.EventInfo, ids []string, demoID string) error {
	if len(upcoming) == 0 {
		return nil
	}
	smallest := slices.MinFunc(upcoming, func(a, b member.EventInfo) int { return a.Capacity - b.Capacity })

	for n, ev := range upcoming {
		target := int(float64(ev.Capacity) * fillRates[n%len(fillRates)])
		waiting := 0
		if ev.ID == smallest.ID {
			target, waiting = ev.Capacity, 4
		}
		offset := n * 13 // chaque salle a son propre public
		for k := 0; k < target+waiting && k < len(ids); k++ {
			id := ids[(offset+k)%len(ids)]
			if _, err := svc.Register(ctx, id, ev.ID, true); err != nil {
				return fmt.Errorf("inscription à %q : %w", ev.Title, err)
			}
		}
	}

	// Le compte de démo : deux places réservées et une place en liste d'attente.
	booked := 0
	for _, ev := range upcoming {
		if ev.ID == smallest.ID || booked == 2 {
			continue
		}
		if _, err := svc.Register(ctx, demoID, ev.ID, false); err == nil {
			booked++
		}
	}
	if _, err := svc.Register(ctx, demoID, smallest.ID, true); err != nil {
		return fmt.Errorf("liste d'attente du compte de démo : %w", err)
	}
	return nil
}
