package member

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoRepository stocke les membres, leurs inscriptions et le compteur de places par événement.
// Le service members a sa propre base : il ne lit jamais la base du service events.
type MongoRepository struct {
	members       *mongo.Collection
	registrations *mongo.Collection
	seats         *mongo.Collection
}

// NewMongoRepository crée le repository sur la base donnée.
func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{
		members:       db.Collection("members"),
		registrations: db.Collection("registrations"),
		seats:         db.Collection("seats"),
	}
}

type memberDocument struct {
	ID           bson.ObjectID `bson:"_id"`
	Email        string        `bson:"email"`
	PasswordHash []byte        `bson:"passwordHash"`
	FirstName    string        `bson:"firstName"`
	LastName     string        `bson:"lastName"`
	Company      string        `bson:"company"`
	Interests    []string      `bson:"interests"`
	CreatedAt    time.Time     `bson:"createdAt"`
}

func (d memberDocument) toMember() Member {
	interests := d.Interests
	if interests == nil {
		interests = []string{}
	}
	return Member{
		ID: d.ID.Hex(), Email: d.Email, FirstName: d.FirstName, LastName: d.LastName,
		Company: d.Company, Interests: interests, CreatedAt: d.CreatedAt.UTC(),
	}
}

type registrationDocument struct {
	MemberID     string    `bson:"memberId"`
	EventID      string    `bson:"eventId"`
	RegisteredAt time.Time `bson:"registeredAt"`
}

// seatsDocument compte les places prises pour un événement (_id = identifiant de l'événement).
type seatsDocument struct {
	EventID string `bson:"_id"`
	Taken   int    `bson:"taken"`
}

// EnsureIndexes crée les index, dont deux index uniques qui portent des règles métier :
// une adresse e-mail par compte, une inscription par membre et par événement.
func (r *MongoRepository) EnsureIndexes(ctx context.Context) error {
	if _, err := r.members.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return fmt.Errorf("index members : %w", err)
	}
	if _, err := r.registrations.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "memberId", Value: 1}, {Key: "eventId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "memberId", Value: 1}, {Key: "registeredAt", Value: -1}}},
	}); err != nil {
		return fmt.Errorf("index registrations : %w", err)
	}
	return nil
}

// CreateMember insère un membre. Un doublon d'e-mail est détecté par l'index unique,
// ce qui reste correct même si deux inscriptions arrivent en même temps.
func (r *MongoRepository) CreateMember(ctx context.Context, c Credentials) (Member, error) {
	doc := memberDocument{
		ID: bson.NewObjectID(), Email: c.Member.Email, PasswordHash: c.PasswordHash,
		FirstName: c.Member.FirstName, LastName: c.Member.LastName, Company: c.Member.Company,
		Interests: c.Member.Interests, CreatedAt: c.Member.CreatedAt,
	}
	if doc.Interests == nil {
		doc.Interests = []string{}
	}
	if _, err := r.members.InsertOne(ctx, doc); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return Member{}, ErrEmailTaken
		}
		return Member{}, fmt.Errorf("insertion du membre : %w", err)
	}
	return doc.toMember(), nil
}

// GetCredentialsByEmail lit un membre et son hash de mot de passe.
func (r *MongoRepository) GetCredentialsByEmail(ctx context.Context, email string) (Credentials, error) {
	var doc memberDocument
	err := r.members.FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Credentials{}, ErrNotFound
	}
	if err != nil {
		return Credentials{}, fmt.Errorf("lecture du membre : %w", err)
	}
	return Credentials{Member: doc.toMember(), PasswordHash: doc.PasswordHash}, nil
}

// GetMember lit un membre par identifiant.
func (r *MongoRepository) GetMember(ctx context.Context, id string) (Member, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Member{}, ErrInvalidID
	}
	var doc memberDocument
	err = r.members.FindOne(ctx, bson.D{{Key: "_id", Value: oid}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Member{}, ErrNotFound
	}
	if err != nil {
		return Member{}, fmt.Errorf("lecture du membre : %w", err)
	}
	return doc.toMember(), nil
}

// AddRegistration enregistre une inscription ; l'index unique refuse les doublons.
func (r *MongoRepository) AddRegistration(ctx context.Context, reg Registration) error {
	_, err := r.registrations.InsertOne(ctx, registrationDocument(reg))
	if mongo.IsDuplicateKeyError(err) {
		return ErrAlreadyRegistered
	}
	if err != nil {
		return fmt.Errorf("insertion de l'inscription : %w", err)
	}
	return nil
}

// RemoveRegistration supprime une inscription.
func (r *MongoRepository) RemoveRegistration(ctx context.Context, memberID, eventID string) error {
	res, err := r.registrations.DeleteOne(ctx, bson.D{{Key: "memberId", Value: memberID}, {Key: "eventId", Value: eventID}})
	if err != nil {
		return fmt.Errorf("suppression de l'inscription : %w", err)
	}
	if res.DeletedCount == 0 {
		return ErrNotRegistered
	}
	return nil
}

// ListRegistrations renvoie les inscriptions d'un membre, les plus récentes d'abord.
func (r *MongoRepository) ListRegistrations(ctx context.Context, memberID string) ([]Registration, error) {
	cur, err := r.registrations.Find(ctx,
		bson.D{{Key: "memberId", Value: memberID}},
		options.Find().SetSort(bson.D{{Key: "registeredAt", Value: -1}}),
	)
	if err != nil {
		return nil, fmt.Errorf("liste des inscriptions : %w", err)
	}
	var docs []registrationDocument
	if err := cur.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("lecture des inscriptions : %w", err)
	}
	out := make([]Registration, 0, len(docs))
	for _, d := range docs {
		out = append(out, Registration{MemberID: d.MemberID, EventID: d.EventID, RegisteredAt: d.RegisteredAt.UTC()})
	}
	return out, nil
}

// ReserveSeat prend une place en une seule opération atomique :
// « incrémente taken seulement si taken < capacité ». Deux membres qui réservent la dernière place
// en même temps ne peuvent pas l'obtenir tous les deux : MongoDB applique les mises à jour
// d'un même document l'une après l'autre.
func (r *MongoRepository) ReserveSeat(ctx context.Context, eventID string, capacity int) error {
	// 1. Le compteur existe (créé à 0 la première fois).
	_, err := r.seats.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: eventID}},
		bson.D{{Key: "$setOnInsert", Value: bson.D{{Key: "taken", Value: 0}}}},
		options.UpdateOne().SetUpsert(true),
	)
	// Deux upserts simultanés : le second échoue sur la clé dupliquée, mais le document existe. On continue.
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("initialisation du compteur de places : %w", err)
	}

	// 2. Incrément conditionnel.
	res, err := r.seats.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: eventID}, {Key: "taken", Value: bson.D{{Key: "$lt", Value: capacity}}}},
		bson.D{{Key: "$inc", Value: bson.D{{Key: "taken", Value: 1}}}},
	)
	if err != nil {
		return fmt.Errorf("réservation de la place : %w", err)
	}
	if res.MatchedCount == 0 {
		return ErrEventFull
	}
	return nil
}

// ReleaseSeat rend une place, sans jamais descendre sous zéro.
func (r *MongoRepository) ReleaseSeat(ctx context.Context, eventID string) error {
	_, err := r.seats.UpdateOne(ctx,
		bson.D{{Key: "_id", Value: eventID}, {Key: "taken", Value: bson.D{{Key: "$gt", Value: 0}}}},
		bson.D{{Key: "$inc", Value: bson.D{{Key: "taken", Value: -1}}}},
	)
	if err != nil {
		return fmt.Errorf("libération de la place : %w", err)
	}
	return nil
}

// SeatsTaken renvoie le nombre de places prises (0 si personne ne s'est encore inscrit).
func (r *MongoRepository) SeatsTaken(ctx context.Context, eventID string) (int, error) {
	var doc seatsDocument
	err := r.seats.FindOne(ctx, bson.D{{Key: "_id", Value: eventID}}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("lecture du compteur de places : %w", err)
	}
	return doc.Taken, nil
}
