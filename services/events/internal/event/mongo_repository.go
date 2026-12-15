package event

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoRepository stocke les événements dans la collection « events ».
// C'est le seul fichier du service qui connaît MongoDB.
type MongoRepository struct {
	coll *mongo.Collection
}

// NewMongoRepository crée un repository sur la base donnée.
func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{coll: db.Collection("events")}
}

// document est la forme stockée en base. Elle reste privée au paquet.
type document struct {
	ID          bson.ObjectID `bson:"_id"`
	Title       string        `bson:"title"`
	Description string        `bson:"description"`
	StartsAt    time.Time     `bson:"startsAt"`
	EndsAt      time.Time     `bson:"endsAt"`
	Venue       string        `bson:"venue"`
	City        string        `bson:"city"`
	Capacity    int           `bson:"capacity"`
	Tags        []string      `bson:"tags"`
	CreatedAt   time.Time     `bson:"createdAt"`
	UpdatedAt   time.Time     `bson:"updatedAt"`
}

func toDocument(e Event, id bson.ObjectID) document {
	tags := e.Tags
	if tags == nil {
		tags = []string{}
	}
	return document{
		ID: id, Title: e.Title, Description: e.Description,
		StartsAt: e.StartsAt, EndsAt: e.EndsAt, Venue: e.Venue, City: e.City,
		Capacity: e.Capacity, Tags: tags, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt,
	}
}

func (d document) toEvent() Event {
	tags := d.Tags
	if tags == nil {
		tags = []string{} // en JSON : [] plutôt que null, plus simple pour le frontend
	}
	return Event{
		ID: d.ID.Hex(), Title: d.Title, Description: d.Description,
		StartsAt: d.StartsAt.UTC(), EndsAt: d.EndsAt.UTC(), Venue: d.Venue, City: d.City,
		Capacity: d.Capacity, Tags: tags, CreatedAt: d.CreatedAt.UTC(), UpdatedAt: d.UpdatedAt.UTC(),
	}
}

func parseID(id string) (bson.ObjectID, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return bson.ObjectID{}, ErrInvalidID
	}
	return oid, nil
}

// EnsureIndexes crée les index utiles aux requêtes de liste. L'opération est idempotente.
func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "startsAt", Value: 1}}},                          // tri et filtre « à venir »
		{Keys: bson.D{{Key: "tags", Value: 1}, {Key: "startsAt", Value: 1}}}, // filtre par tag, trié par date
	})
	if err != nil {
		return fmt.Errorf("création des index : %w", err)
	}
	return nil
}

// Create insère un événement et renvoie sa version avec identifiant.
func (r *MongoRepository) Create(ctx context.Context, e Event) (Event, error) {
	doc := toDocument(e, bson.NewObjectID())
	if _, err := r.coll.InsertOne(ctx, doc); err != nil {
		return Event{}, fmt.Errorf("insertion de l'événement : %w", err)
	}
	return doc.toEvent(), nil
}

// GetByID lit un événement.
func (r *MongoRepository) GetByID(ctx context.Context, id string) (Event, error) {
	oid, err := parseID(id)
	if err != nil {
		return Event{}, err
	}
	var doc document
	err = r.coll.FindOne(ctx, bson.D{{Key: "_id", Value: oid}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Event{}, ErrNotFound
	}
	if err != nil {
		return Event{}, fmt.Errorf("lecture de l'événement : %w", err)
	}
	return doc.toEvent(), nil
}

// List renvoie les événements filtrés, triés par date de début croissante.
func (r *MongoRepository) List(ctx context.Context, f ListFilter) ([]Event, error) {
	filter := bson.D{}
	if !f.From.IsZero() {
		filter = append(filter, bson.E{Key: "startsAt", Value: bson.D{{Key: "$gte", Value: f.From}}})
	}
	if f.Tag != "" {
		filter = append(filter, bson.E{Key: "tags", Value: f.Tag})
	}
	if f.IDs != nil {
		oids := make([]bson.ObjectID, 0, len(f.IDs))
		for _, id := range f.IDs {
			oid, err := parseID(id)
			if err != nil {
				return nil, err
			}
			oids = append(oids, oid)
		}
		filter = append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$in", Value: oids}}})
	}
	opts := options.Find().SetSort(bson.D{{Key: "startsAt", Value: 1}})

	cur, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("liste des événements : %w", err)
	}
	var docs []document
	if err := cur.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("lecture de la liste : %w", err)
	}
	events := make([]Event, 0, len(docs))
	for _, d := range docs {
		events = append(events, d.toEvent())
	}
	return events, nil
}

// Update remplace un événement existant.
func (r *MongoRepository) Update(ctx context.Context, e Event) (Event, error) {
	oid, err := parseID(e.ID)
	if err != nil {
		return Event{}, err
	}
	doc := toDocument(e, oid)
	res, err := r.coll.ReplaceOne(ctx, bson.D{{Key: "_id", Value: oid}}, doc)
	if err != nil {
		return Event{}, fmt.Errorf("mise à jour de l'événement : %w", err)
	}
	if res.MatchedCount == 0 {
		return Event{}, ErrNotFound
	}
	return doc.toEvent(), nil
}

// Delete supprime un événement.
func (r *MongoRepository) Delete(ctx context.Context, id string) error {
	oid, err := parseID(id)
	if err != nil {
		return err
	}
	res, err := r.coll.DeleteOne(ctx, bson.D{{Key: "_id", Value: oid}})
	if err != nil {
		return fmt.Errorf("suppression de l'événement : %w", err)
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
