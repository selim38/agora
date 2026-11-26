// Commande seed : remplit la base avec des événements de démonstration fictifs.
// Elle est idempotente : si la collection contient déjà des événements, elle ne fait rien.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/agora-demo/agora/services/events/internal/config"
	"github.com/agora-demo/agora/services/events/internal/event"
)

// demo décrit un événement relatif à aujourd'hui : les données restent crédibles quel que soit le jour.
type demo struct {
	title, description, venue, city string
	daysFromNow, startHour, hours   int
	capacity                        int
	tags                            []string
}

var demos = []demo{
	{"Petit-déjeuner : financer sa croissance en 2027", "Trois dirigeants racontent leur première levée de fonds et répondent aux questions de la salle.", "Halle des Tanneurs", "Luxembourg", 3, 8, 2, 60, []string{"finance", "startup", "networking"}},
	{"Atelier : l'IA générative au service des PME", "Atelier pratique : automatiser la rédaction, la veille et le support client sans équipe technique.", "Espace Cardinal", "Esch-sur-Alzette", 5, 14, 3, 25, []string{"ia", "tech", "pme"}},
	{"Afterwork des nouveaux membres", "Rencontrer les membres arrivés ce trimestre, dans une ambiance détendue.", "Le Comptoir du Plateau", "Luxembourg", 6, 18, 3, 80, []string{"networking"}},
	{"Conférence : cybersécurité, ce qui change pour les dirigeants", "Directive NIS2, assurance cyber, gestion de crise : un tour d'horizon pour décideurs non techniciens.", "Auditorium Belvédère", "Metz", 9, 9, 4, 150, []string{"cybersécurité", "tech", "réglementation"}},
	{"Table ronde : recruter des profils tech en 2027", "Marque employeur, télétravail transfrontalier et salaires : retours d'expérience de responsables RH.", "Maison des Entrepreneurs", "Luxembourg", 12, 12, 2, 40, []string{"rh", "tech"}},
	{"Déjeuner des directeurs financiers", "Un déjeuner à huis clos entre directeurs financiers pour échanger sur la trésorerie et les taux.", "Cercle du Parc", "Luxembourg", 14, 12, 2, 20, []string{"finance"}},
	{"Matinale : la RSE comme levier commercial", "Comment des entreprises de taille moyenne ont fait de leur bilan carbone un argument de vente.", "Halle des Tanneurs", "Luxembourg", 17, 8, 2, 70, []string{"rse", "stratégie"}},
	{"Hackathon : services publics numériques", "48 heures pour prototyper des services utiles aux citoyens, en équipes mixtes.", "Campus Lumière", "Esch-sur-Alzette", 20, 9, 9, 120, []string{"tech", "innovation", "startup"}},
	{"Conférence : immobilier de bureau après le télétravail", "Taux d'occupation, flex office et nouvelles attentes des salariés : où va le marché ?", "Auditorium Belvédère", "Metz", 24, 17, 2, 140, []string{"immobilier", "stratégie"}},
	{"Atelier : réussir son pitch en 3 minutes", "Structure, chiffres clés et prise de parole : chaque participant repart avec un pitch retravaillé.", "Espace Cardinal", "Bruxelles", 27, 10, 3, 18, []string{"startup", "communication"}},
	{"Soirée : les entreprises familiales et la transmission", "Témoignages croisés de cédants et de repreneurs, suivis d'un cocktail.", "Cercle du Parc", "Luxembourg", 33, 18, 3, 90, []string{"pme", "stratégie", "networking"}},
	{"Conférence : données et conformité, le guide pratique", "RGPD, hébergement des données et contrats avec les sous-traitants, expliqués avec des cas concrets.", "Maison des Entrepreneurs", "Strasbourg", 40, 9, 3, 100, []string{"réglementation", "tech"}},
	// Événements passés : ils n'apparaissent pas dans l'agenda « à venir » mais rendent l'historique crédible.
	{"Rétrospective : bilan économique de l'année", "Les économistes de nos membres livrent leur lecture de l'année écoulée.", "Auditorium Belvédère", "Luxembourg", -4, 9, 3, 200, []string{"finance", "stratégie"}},
	{"Afterwork : clôture de la saison d'automne", "Dernier afterwork de la saison, ouvert à tous les membres.", "Le Comptoir du Plateau", "Luxembourg", -10, 18, 3, 100, []string{"networking"}},
	{"Atelier : prospecter sur les réseaux professionnels", "Méthodes de prospection sociale qui respectent vos interlocuteurs.", "Espace Cardinal", "Metz", -18, 14, 2, 30, []string{"communication", "pme"}},
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", "events-seed")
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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(context.Background()) }()

	repo := event.NewMongoRepository(client.Database(cfg.MongoDB))
	if err := repo.EnsureIndexes(ctx); err != nil {
		return err
	}
	existing, err := repo.List(ctx, event.ListFilter{})
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		logger.Info("la base contient déjà des événements, rien à faire", "count", len(existing))
		return nil
	}

	// On passe par le service : les données de démo respectent les mêmes règles que l'API.
	svc := event.NewService(repo, time.Now)
	today := time.Now().In(time.UTC).Truncate(24 * time.Hour)
	for _, d := range demos {
		start := today.AddDate(0, 0, d.daysFromNow).Add(time.Duration(d.startHour) * time.Hour)
		_, err := svc.Create(ctx, event.Input{
			Title: d.title, Description: d.description, Venue: d.venue, City: d.city,
			StartsAt: start, EndsAt: start.Add(time.Duration(d.hours) * time.Hour),
			Capacity: d.capacity, Tags: d.tags,
		})
		if err != nil {
			return fmt.Errorf("événement %q : %w", d.title, err)
		}
	}
	logger.Info("événements de démonstration créés", "count", len(demos))
	return nil
}
