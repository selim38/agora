package member

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// Repository est le stockage dont le service a besoin (implémenté par MongoRepository).
type Repository interface {
	CreateMember(ctx context.Context, c Credentials) (Member, error)
	GetCredentialsByEmail(ctx context.Context, email string) (Credentials, error)
	GetMember(ctx context.Context, id string) (Member, error)

	AddRegistration(ctx context.Context, r Registration) error
	RemoveRegistration(ctx context.Context, memberID, eventID string) error
	ListRegistrations(ctx context.Context, memberID string) ([]Registration, error)

	// ReserveSeat prend une place si l'événement n'est pas complet (opération atomique).
	ReserveSeat(ctx context.Context, eventID string, capacity int) error
	ReleaseSeat(ctx context.Context, eventID string) error
	SeatsTaken(ctx context.Context, eventID string) (int, error)
}

// EventsClient interroge le service events. C'est la seule dépendance entre les deux services.
type EventsClient interface {
	GetEvent(ctx context.Context, id string) (EventInfo, error)
	ListUpcoming(ctx context.Context) ([]EventInfo, error)
}

// TokenIssuer émet un jeton d'accès pour un membre.
type TokenIssuer interface {
	Issue(memberID string) (token string, expiresAt time.Time, err error)
}

// Session est renvoyée après une inscription ou une connexion réussie.
type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
	Member    Member    `json:"member"`
}

// Limites métier.
const (
	PasswordMinLen = 10
	// bcrypt ignore tout ce qui dépasse 72 octets : on refuse plutôt que de tronquer en silence.
	PasswordMaxBytes = 72
	NameMaxLen       = 80
	MaxInterests     = 10
)

// Service porte les règles métier des membres.
type Service struct {
	repo        Repository
	events      EventsClient
	tokens      TokenIssuer
	now         func() time.Time
	bcryptCost  int
	dummyHash   []byte
	recommender Recommender // facultatif (voir WithRecommender)
}

// NewService crée le service. bcryptCost vaut bcrypt.DefaultCost en production, bcrypt.MinCost dans les tests.
func NewService(repo Repository, events EventsClient, tokens TokenIssuer, now func() time.Time, bcryptCost int) *Service {
	// Hash factice comparé quand l'e-mail est inconnu : la réponse prend le même temps
	// que pour un e-mail connu, ce qui empêche de deviner quels comptes existent.
	dummy, err := bcrypt.GenerateFromPassword([]byte("mot-de-passe-factice"), bcryptCost)
	if err != nil {
		panic(fmt.Sprintf("bcrypt : %v", err))
	}
	return &Service{repo: repo, events: events, tokens: tokens, now: now, bcryptCost: bcryptCost, dummyHash: dummy}
}

// SignUp crée un compte puis ouvre directement une session.
func (s *Service) SignUp(ctx context.Context, in SignUpInput) (Session, error) {
	in = normalizeSignUp(in)
	if err := validateSignUp(in); err != nil {
		return Session{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.bcryptCost)
	if err != nil {
		return Session{}, fmt.Errorf("hash du mot de passe : %w", err)
	}
	m, err := s.repo.CreateMember(ctx, Credentials{
		Member: Member{
			Email: in.Email, FirstName: in.FirstName, LastName: in.LastName, Company: in.Company,
			Interests: in.Interests, CreatedAt: s.clock(),
		},
		PasswordHash: hash,
	})
	if err != nil {
		return Session{}, err
	}
	return s.openSession(m)
}

// Login vérifie les identifiants. Le message d'erreur est le même que l'e-mail soit inconnu
// ou le mot de passe faux, pour ne pas révéler quels comptes existent.
func (s *Service) Login(ctx context.Context, in LoginInput) (Session, error) {
	email := normalizeEmail(in.Email)
	c, err := s.repo.GetCredentialsByEmail(ctx, email)
	switch {
	case errors.Is(err, ErrNotFound):
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(in.Password))
		return Session{}, ErrInvalidCredentials
	case err != nil:
		return Session{}, err
	}
	if bcrypt.CompareHashAndPassword(c.PasswordHash, []byte(in.Password)) != nil {
		return Session{}, ErrInvalidCredentials
	}
	return s.openSession(c.Member)
}

func (s *Service) openSession(m Member) (Session, error) {
	token, exp, err := s.tokens.Issue(m.ID)
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, ExpiresAt: exp, Member: m}, nil
}

// Get renvoie un membre.
func (s *Service) Get(ctx context.Context, id string) (Member, error) {
	return s.repo.GetMember(ctx, id)
}

// Register inscrit un membre à un événement.
//
// Il n'y a pas de transaction entre les deux étapes (une instance MongoDB seule n'en propose pas) :
// on enregistre d'abord l'inscription, puis on prend une place de façon atomique.
// Si l'événement est complet, on annule l'inscription (action compensatoire).
func (s *Service) Register(ctx context.Context, memberID, eventID string) (Registration, error) {
	ev, err := s.events.GetEvent(ctx, eventID)
	if err != nil {
		return Registration{}, err
	}
	if !ev.StartsAt.After(s.clock()) {
		return Registration{}, ErrEventPast
	}

	reg := Registration{MemberID: memberID, EventID: ev.ID, RegisteredAt: s.clock()}
	if err := s.repo.AddRegistration(ctx, reg); err != nil {
		return Registration{}, err
	}
	if err := s.repo.ReserveSeat(ctx, ev.ID, ev.Capacity); err != nil {
		if rbErr := s.repo.RemoveRegistration(ctx, memberID, ev.ID); rbErr != nil {
			return Registration{}, errors.Join(err, fmt.Errorf("annulation de l'inscription : %w", rbErr))
		}
		return Registration{}, err
	}
	return reg, nil
}

// Unregister annule l'inscription d'un membre et libère sa place.
func (s *Service) Unregister(ctx context.Context, memberID, eventID string) error {
	if err := s.repo.RemoveRegistration(ctx, memberID, eventID); err != nil {
		return err
	}
	return s.repo.ReleaseSeat(ctx, eventID)
}

// Registrations renvoie les inscriptions d'un membre, les plus récentes d'abord.
func (s *Service) Registrations(ctx context.Context, memberID string) ([]Registration, error) {
	return s.repo.ListRegistrations(ctx, memberID)
}

// SeatsTaken renvoie le nombre de places prises pour un événement.
func (s *Service) SeatsTaken(ctx context.Context, eventID string) (int, error) {
	return s.repo.SeatsTaken(ctx, eventID)
}

func (s *Service) clock() time.Time {
	return s.now().UTC().Truncate(time.Millisecond)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeSignUp(in SignUpInput) SignUpInput {
	in.Email = normalizeEmail(in.Email)
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Company = strings.TrimSpace(in.Company)
	in.Interests = NormalizeTags(in.Interests)
	return in
}

// NormalizeTags met en minuscules, retire les vides et les doublons, en gardant l'ordre.
func NormalizeTags(tags []string) []string {
	out := make([]string, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

func validateSignUp(in SignUpInput) error {
	fields := map[string]string{}

	if in.Email == "" {
		fields["email"] = "obligatoire"
	} else if addr, err := mail.ParseAddress(in.Email); err != nil || addr.Address != in.Email {
		fields["email"] = "adresse invalide"
	}
	switch {
	case utf8.RuneCountInString(in.Password) < PasswordMinLen:
		fields["password"] = "10 caractères minimum"
	case len(in.Password) > PasswordMaxBytes:
		fields["password"] = "72 octets maximum"
	}
	for field, v := range map[string]string{"firstName": in.FirstName, "lastName": in.LastName} {
		switch n := utf8.RuneCountInString(v); {
		case n == 0:
			fields[field] = "obligatoire"
		case n > NameMaxLen:
			fields[field] = "80 caractères maximum"
		}
	}
	if utf8.RuneCountInString(in.Company) > NameMaxLen {
		fields["company"] = "80 caractères maximum"
	}
	if len(in.Interests) > MaxInterests {
		fields["interests"] = "10 centres d'intérêt au maximum"
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}
