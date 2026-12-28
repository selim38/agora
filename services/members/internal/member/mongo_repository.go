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
	waitlist      *mongo.Collection
	refreshTokens *mongo.Collection
}

// NewMongoRepository crée le repository sur la base donnée.
func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{
		members:       db.Collection("members"),
		registrations: db.Collection("registrations"),
		seats:         db.Collection("seats"),
		waitlist:      db.Collection("waitlist"),
		refreshTokens: db.Collection("refresh_tokens"),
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
	// omitempty : seuls les administrateurs portent le champ, les comptes existants se relisent sans migration.
	IsAdmin bool `bson:"isAdmin,omitempty"`
}

func (d memberDocument) toMember() Member {
	interests := d.Interests
	if interests == nil {
		interests = []string{}
	}
	return Member{
		ID: d.ID.Hex(), Email: d.Email, FirstName: d.FirstName, LastName: d.LastName,
		Company: d.Company, Interests: interests, CreatedAt: d.CreatedAt.UTC(), IsAdmin: d.IsAdmin,
	}
}

type registrationDocument struct {
	MemberID     string    `bson:"memberId"`
	EventID      string    `bson:"eventId"`
	RegisteredAt time.Time `bson:"registeredAt"`
	// Pointeur : le champ n'existe que pour une place attribuée depuis la liste d'attente.
	// Les inscriptions enregistrées avant lui se relisent donc sans migration.
	PromotedAt *time.Time `bson:"promotedAt,omitempty"`
	// Boîte d'envoi : vrai tant que la promotion n'est pas publiée, absent ensuite. Le champ est dans
	// l'inscription, et non dans une collection à part, pour être écrit avec elle sans transaction.
	Unpublished bool `bson:"unpublished,omitempty"`
}

type waitlistDocument struct {
	MemberID string    `bson:"memberId"`
	EventID  string    `bson:"eventId"`
	JoinedAt time.Time `bson:"joinedAt"`
}

// refreshTokenDocument est un jeton de rafraîchissement, rangé sous son empreinte (_id).
type refreshTokenDocument struct {
	Hash      string    `bson:"_id"`
	MemberID  string    `bson:"memberId"`
	ExpiresAt time.Time `bson:"expiresAt"`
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
		// Index partiel : il ne contient que la boîte d'envoi, presque toujours vide et lue en continu.
		{Keys: bson.D{{Key: "promotedAt", Value: 1}}, Options: options.Index().SetPartialFilterExpression(bson.D{{Key: "unpublished", Value: true}})},
	}); err != nil {
		return fmt.Errorf("index registrations : %w", err)
	}
	if _, err := r.waitlist.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "memberId", Value: 1}, {Key: "eventId", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "eventId", Value: 1}, {Key: "joinedAt", Value: 1}}}, // file d'attente : la plus ancienne d'abord
	}); err != nil {
		return fmt.Errorf("index waitlist : %w", err)
	}
	// Index TTL : MongoDB supprime lui-même les jetons expirés (expireAfterSeconds 0 = à la date expiresAt).
	if _, err := r.refreshTokens.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "expiresAt", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	}); err != nil {
		return fmt.Errorf("index refresh_tokens : %w", err)
	}
	return nil
}

// CreateMember insère un membre. Un doublon d'e-mail est détecté par l'index unique,
// ce qui reste correct même si deux inscriptions arrivent en même temps.
func (r *MongoRepository) CreateMember(ctx context.Context, c Credentials) (Member, error) {
	doc := memberDocument{
		ID: bson.NewObjectID(), Email: c.Member.Email, PasswordHash: c.PasswordHash,
		FirstName: c.Member.FirstName, LastName: c.Member.LastName, Company: c.Member.Company,
		Interests: c.Member.Interests, CreatedAt: c.Member.CreatedAt, IsAdmin: c.Member.IsAdmin,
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

// SaveRefreshToken enregistre l'empreinte d'un jeton de rafraîchissement.
func (r *MongoRepository) SaveRefreshToken(ctx context.Context, t RefreshToken) error {
	if _, err := r.refreshTokens.InsertOne(ctx, refreshTokenDocument(t)); err != nil {
		return fmt.Errorf("enregistrement du jeton de rafraîchissement : %w", err)
	}
	return nil
}

// ConsumeRefreshToken supprime et renvoie le jeton en une seule opération (findAndModify) : de deux requêtes
// simultanées avec le même jeton, une seule le trouve. La condition sur expiresAt reste nécessaire,
// car MongoDB ne passe supprimer les documents expirés qu'une fois par minute.
func (r *MongoRepository) ConsumeRefreshToken(ctx context.Context, hash string, now time.Time) (string, error) {
	var doc refreshTokenDocument
	err := r.refreshTokens.FindOneAndDelete(ctx, bson.D{
		{Key: "_id", Value: hash},
		{Key: "expiresAt", Value: bson.D{{Key: "$gt", Value: now}}},
	}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return "", ErrInvalidRefreshToken
	}
	if err != nil {
		return "", fmt.Errorf("lecture du jeton de rafraîchissement : %w", err)
	}
	return doc.MemberID, nil
}

// DeleteRefreshToken révoque un jeton ; un jeton absent n'est pas une erreur.
func (r *MongoRepository) DeleteRefreshToken(ctx context.Context, hash string) error {
	if _, err := r.refreshTokens.DeleteOne(ctx, bson.D{{Key: "_id", Value: hash}}); err != nil {
		return fmt.Errorf("révocation du jeton de rafraîchissement : %w", err)
	}
	return nil
}

// AddRegistration enregistre une inscription ; l'index unique refuse les doublons.
func (r *MongoRepository) AddRegistration(ctx context.Context, reg Registration) error {
	doc := registrationDocument{MemberID: reg.MemberID, EventID: reg.EventID, RegisteredAt: reg.RegisteredAt}
	if !reg.PromotedAt.IsZero() {
		doc.PromotedAt = &reg.PromotedAt
		doc.Unpublished = true
	}
	_, err := r.registrations.InsertOne(ctx, doc)
	if mongo.IsDuplicateKeyError(err) {
		return ErrAlreadyRegistered
	}
	if err != nil {
		return fmt.Errorf("insertion de l'inscription : %w", err)
	}
	return nil
}

// PendingPromotions lit la boîte d'envoi, les promotions les plus anciennes d'abord.
func (r *MongoRepository) PendingPromotions(ctx context.Context, limit int) ([]Promotion, error) {
	cur, err := r.registrations.Find(ctx,
		bson.D{{Key: "unpublished", Value: true}},
		options.Find().SetSort(bson.D{{Key: "promotedAt", Value: 1}}).SetLimit(int64(limit)),
	)
	if err != nil {
		return nil, fmt.Errorf("lecture de la boîte d'envoi : %w", err)
	}
	var docs []registrationDocument
	if err := cur.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("lecture de la boîte d'envoi : %w", err)
	}
	out := make([]Promotion, 0, len(docs))
	for _, d := range docs {
		out = append(out, Promotion{MemberID: d.MemberID, EventID: d.EventID, At: d.PromotedAt.UTC()})
	}
	return out, nil
}

// MarkPromotionPublished retire une promotion de la boîte d'envoi. La date fait partie du filtre : si le
// membre a rendu la place puis été promu à nouveau, cette seconde promotion reste à publier.
func (r *MongoRepository) MarkPromotionPublished(ctx context.Context, p Promotion) error {
	_, err := r.registrations.UpdateOne(ctx,
		bson.D{{Key: "memberId", Value: p.MemberID}, {Key: "eventId", Value: p.EventID}, {Key: "promotedAt", Value: p.At}},
		bson.D{{Key: "$unset", Value: bson.D{{Key: "unpublished", Value: ""}}}},
	)
	if err != nil {
		return fmt.Errorf("mise à jour de la boîte d'envoi : %w", err)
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
		reg := Registration{MemberID: d.MemberID, EventID: d.EventID, RegisteredAt: d.RegisteredAt.UTC(), Status: StatusConfirmed}
		if d.PromotedAt != nil {
			reg.PromotedAt = d.PromotedAt.UTC()
		}
		out = append(out, reg)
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

// SeatStats renvoie l'occupation de plusieurs événements, dans l'ordre demandé, en deux requêtes
// au total quel que soit le nombre d'événements.
func (r *MongoRepository) SeatStats(ctx context.Context, eventIDs []string) ([]SeatStats, error) {
	cur, err := r.seats.Find(ctx, bson.D{{Key: "_id", Value: bson.D{{Key: "$in", Value: eventIDs}}}})
	if err != nil {
		return nil, fmt.Errorf("lecture des compteurs de places : %w", err)
	}
	var seats []seatsDocument
	if err := cur.All(ctx, &seats); err != nil {
		return nil, fmt.Errorf("lecture des compteurs de places : %w", err)
	}

	cur, err = r.waitlist.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "eventId", Value: bson.D{{Key: "$in", Value: eventIDs}}}}}},
		{{Key: "$group", Value: bson.D{{Key: "_id", Value: "$eventId"}, {Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}}}}},
	})
	if err != nil {
		return nil, fmt.Errorf("comptage des listes d'attente : %w", err)
	}
	var waiting []struct {
		EventID string `bson:"_id"`
		Count   int    `bson:"count"`
	}
	if err := cur.All(ctx, &waiting); err != nil {
		return nil, fmt.Errorf("comptage des listes d'attente : %w", err)
	}

	byID := make(map[string]*SeatStats, len(eventIDs))
	out := make([]SeatStats, len(eventIDs))
	for i, id := range eventIDs {
		out[i] = SeatStats{EventID: id}
		byID[id] = &out[i]
	}
	for _, s := range seats {
		if st, ok := byID[s.EventID]; ok {
			st.Taken = s.Taken
		}
	}
	for _, w := range waiting {
		if st, ok := byID[w.EventID]; ok {
			st.Waitlist = w.Count
		}
	}
	return out, nil
}

// JoinWaitlist ajoute une demande ; l'index unique refuse une seconde demande du même membre.
func (r *MongoRepository) JoinWaitlist(ctx context.Context, e WaitlistEntry) error {
	_, err := r.waitlist.InsertOne(ctx, waitlistDocument(e))
	if mongo.IsDuplicateKeyError(err) {
		return ErrAlreadyWaitlisted
	}
	if err != nil {
		return fmt.Errorf("ajout en liste d'attente : %w", err)
	}
	return nil
}

// LeaveWaitlist retire la demande d'un membre.
func (r *MongoRepository) LeaveWaitlist(ctx context.Context, memberID, eventID string) error {
	res, err := r.waitlist.DeleteOne(ctx, bson.D{{Key: "memberId", Value: memberID}, {Key: "eventId", Value: eventID}})
	if err != nil {
		return fmt.Errorf("retrait de la liste d'attente : %w", err)
	}
	if res.DeletedCount == 0 {
		return ErrNotRegistered
	}
	return nil
}

// PopWaitlist retire et renvoie la demande la plus ancienne. findOneAndDelete est atomique :
// deux appels simultanés ne peuvent pas recevoir la même demande.
func (r *MongoRepository) PopWaitlist(ctx context.Context, eventID string) (WaitlistEntry, error) {
	var doc waitlistDocument
	err := r.waitlist.FindOneAndDelete(ctx,
		bson.D{{Key: "eventId", Value: eventID}},
		options.FindOneAndDelete().SetSort(bson.D{{Key: "joinedAt", Value: 1}}),
	).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return WaitlistEntry{}, ErrWaitlistEmpty
	}
	if err != nil {
		return WaitlistEntry{}, fmt.Errorf("lecture de la liste d'attente : %w", err)
	}
	return WaitlistEntry{MemberID: doc.MemberID, EventID: doc.EventID, JoinedAt: doc.JoinedAt.UTC()}, nil
}

// ListWaitlist renvoie les demandes d'un membre ; le rang compte les demandes plus anciennes.
func (r *MongoRepository) ListWaitlist(ctx context.Context, memberID string) ([]Registration, error) {
	cur, err := r.waitlist.Find(ctx, bson.D{{Key: "memberId", Value: memberID}},
		options.Find().SetSort(bson.D{{Key: "joinedAt", Value: -1}}))
	if err != nil {
		return nil, fmt.Errorf("liste d'attente du membre : %w", err)
	}
	var docs []waitlistDocument
	if err := cur.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("liste d'attente du membre : %w", err)
	}
	out := make([]Registration, 0, len(docs))
	for _, d := range docs {
		ahead, err := r.waitlist.CountDocuments(ctx, bson.D{
			{Key: "eventId", Value: d.EventID},
			{Key: "joinedAt", Value: bson.D{{Key: "$lt", Value: d.JoinedAt}}},
		})
		if err != nil {
			return nil, fmt.Errorf("rang en liste d'attente : %w", err)
		}
		out = append(out, Registration{
			MemberID: d.MemberID, EventID: d.EventID, RegisteredAt: d.JoinedAt.UTC(),
			Status: StatusWaitlisted, Position: int(ahead) + 1,
		})
	}
	return out, nil
}
