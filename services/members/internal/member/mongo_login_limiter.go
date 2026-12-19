package member

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoLoginLimiter bloque une clé (ici : une adresse e-mail) après max échecs dans la fenêtre window.
//
// Les échecs sont rangés dans MongoDB, pas en mémoire : toutes les instances du service les voient,
// donc la limite est la même quel que soit l'instance qui reçoit la requête (voir docs/adr/011).
//
// Allow puis Fail ne forment pas une opération atomique : des requêtes simultanées peuvent passer
// toutes ensemble avant que le premier échec soit écrit. La limite peut donc être dépassée du nombre
// de requêtes en vol, ce qui reste sans commune mesure avec « 5 essais par instance ».
type MongoLoginLimiter struct {
	failures *mongo.Collection
	max      int
	window   time.Duration
	now      func() time.Time
}

// loginFailureDocument est un échec de connexion. La clé est l'e-mail : le document est supprimé
// par MongoDB à la fin de la fenêtre (index TTL), il ne s'accumule pas.
type loginFailureDocument struct {
	Key string    `bson:"key"`
	At  time.Time `bson:"at"`
}

// NewMongoLoginLimiter crée un limiteur. Exemple : 5 échecs en 15 minutes.
func NewMongoLoginLimiter(db *mongo.Database, maxFailures int, window time.Duration, now func() time.Time) *MongoLoginLimiter {
	return &MongoLoginLimiter{failures: db.Collection("login_failures"), max: maxFailures, window: window, now: now}
}

// EnsureIndexes crée l'index de la requête d'Allow et l'index TTL qui purge les vieux échecs.
func (l *MongoLoginLimiter) EnsureIndexes(ctx context.Context) error {
	_, err := l.failures.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "key", Value: 1}, {Key: "at", Value: 1}}},
		// TTL : un échec ne compte plus une fois sorti de la fenêtre, MongoDB le supprime alors
		// (son moniteur passe toutes les 60 s : Allow filtre aussi sur la date, voir plus bas).
		{Keys: bson.D{{Key: "at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(int32(l.window.Seconds()))},
	})
	if err != nil {
		return fmt.Errorf("index des échecs de connexion : %w", err)
	}
	return nil
}

// Allow indique si une tentative est permise ; sinon, le temps à attendre.
func (l *MongoLoginLimiter) Allow(ctx context.Context, key string) (time.Duration, bool, error) {
	now := l.now()
	// Le filtre sur la date est nécessaire en plus du TTL : MongoDB ne supprime les documents
	// expirés qu'une fois par minute, un échec périmé ne doit pas bloquer entre-temps.
	cursor, err := l.failures.Find(ctx,
		bson.D{{Key: "key", Value: key}, {Key: "at", Value: bson.D{{Key: "$gt", Value: now.Add(-l.window)}}}},
		options.Find().SetSort(bson.D{{Key: "at", Value: 1}}).SetLimit(int64(l.max)))
	if err != nil {
		return 0, false, fmt.Errorf("lecture des échecs : %w", err)
	}
	var recent []loginFailureDocument
	if err := cursor.All(ctx, &recent); err != nil {
		return 0, false, fmt.Errorf("lecture des échecs : %w", err)
	}
	if len(recent) < l.max {
		return 0, true, nil
	}
	// Bloqué jusqu'à ce que le plus ancien échec sorte de la fenêtre.
	return recent[0].At.Add(l.window).Sub(now), false, nil
}

// Fail enregistre un échec.
func (l *MongoLoginLimiter) Fail(ctx context.Context, key string) error {
	if _, err := l.failures.InsertOne(ctx, loginFailureDocument{Key: key, At: l.now()}); err != nil {
		return fmt.Errorf("enregistrement d'un échec : %w", err)
	}
	return nil
}

// Reset efface l'historique après une connexion réussie.
func (l *MongoLoginLimiter) Reset(ctx context.Context, key string) error {
	if _, err := l.failures.DeleteMany(ctx, bson.D{{Key: "key", Value: key}}); err != nil {
		return fmt.Errorf("remise à zéro des échecs : %w", err)
	}
	return nil
}
