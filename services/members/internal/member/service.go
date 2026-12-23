package member

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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

	SaveRefreshToken(ctx context.Context, t RefreshToken) error
	// ConsumeRefreshToken supprime le jeton s'il est valide à l'instant now et renvoie son membre, en une seule
	// opération atomique : un jeton ne sert qu'une fois, même présenté deux fois en même temps.
	ConsumeRefreshToken(ctx context.Context, hash string, now time.Time) (memberID string, err error)
	DeleteRefreshToken(ctx context.Context, hash string) error

	AddRegistration(ctx context.Context, r Registration) error
	RemoveRegistration(ctx context.Context, memberID, eventID string) error
	ListRegistrations(ctx context.Context, memberID string) ([]Registration, error)

	// ReserveSeat prend une place si l'événement n'est pas complet (opération atomique).
	ReserveSeat(ctx context.Context, eventID string, capacity int) error
	ReleaseSeat(ctx context.Context, eventID string) error
	SeatStats(ctx context.Context, eventIDs []string) ([]SeatStats, error)

	JoinWaitlist(ctx context.Context, e WaitlistEntry) error
	LeaveWaitlist(ctx context.Context, memberID, eventID string) error
	// PopWaitlist retire et renvoie la demande la plus ancienne, en une seule opération atomique.
	PopWaitlist(ctx context.Context, eventID string) (WaitlistEntry, error)
	// ListWaitlist renvoie les demandes d'un membre, avec leur rang.
	ListWaitlist(ctx context.Context, memberID string) ([]Registration, error)
}

// LoginLimiter freine les attaques par force brute sur un compte. L'état est partagé entre
// les instances du service, donc chaque appel peut échouer.
type LoginLimiter interface {
	// Allow indique si une tentative est permise pour cette clé, sinon le temps d'attente.
	Allow(ctx context.Context, key string) (retryAfter time.Duration, ok bool, err error)
	Fail(ctx context.Context, key string) error
	Reset(ctx context.Context, key string) error
}

// EventsClient interroge le service events. C'est la seule dépendance entre les deux services.
type EventsClient interface {
	GetEvent(ctx context.Context, id string) (EventInfo, error)
	ListUpcoming(ctx context.Context) ([]EventInfo, error)
}

// TokenIssuer émet les jetons d'une session (voir le paquet auth).
type TokenIssuer interface {
	// Issue émet un jeton d'accès, valable jusqu'à son expiration : il ne se révoque pas.
	Issue(memberID string) (token string, expiresAt time.Time, err error)
	// IssueRefresh émet un jeton de rafraîchissement : raw va au membre, hash en base.
	IssueRefresh() (raw, hash string, expiresAt time.Time)
	// HashRefresh retrouve l'empreinte d'un jeton de rafraîchissement présenté par un membre.
	HashRefresh(raw string) string
}

// Metrics compte les faits métier (voir le paquet metrics). Le service ne connaît pas Prometheus.
type Metrics interface {
	SeatReserved()
	SeatPromoted()
	WaitlistJoined()
}

// noMetrics est utilisé tant que WithMetrics n'est pas appelé.
type noMetrics struct{}

func (noMetrics) SeatReserved()   {}
func (noMetrics) SeatPromoted()   {}
func (noMetrics) WaitlistJoined() {}

// Session est renvoyée après une inscription, une connexion ou un rafraîchissement réussi.
type Session struct {
	Token            string    `json:"token"`
	ExpiresAt        time.Time `json:"expiresAt"`
	RefreshToken     string    `json:"refreshToken"`
	RefreshExpiresAt time.Time `json:"refreshExpiresAt"`
	Member           Member    `json:"member"`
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
	recommender Recommender  // facultatif (voir WithRecommender)
	limiter     LoginLimiter // facultatif (voir WithLoginLimiter)
	metrics     Metrics      // sans effet par défaut (voir WithMetrics)
}

// WithMetrics branche le comptage des faits métier.
func (s *Service) WithMetrics(m Metrics) *Service {
	s.metrics = m
	return s
}

// WithLoginLimiter branche une limite de tentatives de connexion.
func (s *Service) WithLoginLimiter(l LoginLimiter) *Service {
	s.limiter = l
	return s
}

// NewService crée le service. bcryptCost vaut bcrypt.DefaultCost en production, bcrypt.MinCost dans les tests.
func NewService(repo Repository, events EventsClient, tokens TokenIssuer, now func() time.Time, bcryptCost int) *Service {
	// Hash factice comparé quand l'e-mail est inconnu : la réponse prend le même temps
	// que pour un e-mail connu, ce qui empêche de deviner quels comptes existent.
	dummy, err := bcrypt.GenerateFromPassword([]byte("mot-de-passe-factice"), bcryptCost)
	if err != nil {
		panic(fmt.Sprintf("bcrypt : %v", err))
	}
	return &Service{repo: repo, events: events, tokens: tokens, now: now, bcryptCost: bcryptCost, dummyHash: dummy, metrics: noMetrics{}}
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
	return s.openSession(ctx, m)
}

// Login vérifie les identifiants. Le message d'erreur est le même que l'e-mail soit inconnu
// ou le mot de passe faux, pour ne pas révéler quels comptes existent.
//
// La limite est comptée par adresse e-mail et non par adresse IP : les requêtes arrivent toutes
// du serveur Next.js (BFF), et c'est le compte visé qu'il faut protéger.
func (s *Service) Login(ctx context.Context, in LoginInput) (Session, error) {
	email := normalizeEmail(in.Email)
	if s.limiter != nil {
		// Si la limite est illisible, on refuse la connexion : la laisser passer sans limite
		// rouvrirait la force brute au moment où la base est en difficulté.
		wait, ok, err := s.limiter.Allow(ctx, email)
		if err != nil {
			return Session{}, fmt.Errorf("limite de tentatives : %w", err)
		}
		if !ok {
			return Session{}, &TooManyAttemptsError{RetryAfter: wait}
		}
	}

	c, err := s.repo.GetCredentialsByEmail(ctx, email)
	switch {
	case errors.Is(err, ErrNotFound):
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(in.Password))
		s.loginFailed(ctx, email)
		return Session{}, ErrInvalidCredentials
	case err != nil:
		return Session{}, err
	}
	if bcrypt.CompareHashAndPassword(c.PasswordHash, []byte(in.Password)) != nil {
		s.loginFailed(ctx, email)
		return Session{}, ErrInvalidCredentials
	}
	if s.limiter != nil {
		// Les mots de passe sont justes : une remise à zéro ratée ne doit pas refuser la connexion.
		if err := s.limiter.Reset(ctx, email); err != nil {
			slog.WarnContext(ctx, "remise à zéro de la limite de tentatives", "err", err)
		}
	}
	return s.openSession(ctx, c.Member)
}

// loginFailed compte un échec. Si le compte échoue, la réponse reste « identifiants invalides » :
// c'est la vérité, et une erreur interne ici révélerait l'état de la base à celui qui devine.
func (s *Service) loginFailed(ctx context.Context, email string) {
	if s.limiter == nil {
		return
	}
	if err := s.limiter.Fail(ctx, email); err != nil {
		slog.WarnContext(ctx, "enregistrement d'un échec de connexion", "err", err)
	}
}

// Refresh échange un jeton de rafraîchissement contre une nouvelle session. Le jeton présenté est consommé
// (rotation) : rejoué, il est refusé. Un membre supprimé entre-temps ne peut pas rafraîchir sa session.
func (s *Service) Refresh(ctx context.Context, rawRefresh string) (Session, error) {
	memberID, err := s.repo.ConsumeRefreshToken(ctx, s.tokens.HashRefresh(rawRefresh), s.clock())
	if err != nil {
		return Session{}, err
	}
	m, err := s.repo.GetMember(ctx, memberID)
	if errors.Is(err, ErrNotFound) {
		return Session{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return Session{}, err
	}
	return s.openSession(ctx, m)
}

// Logout révoque un jeton de rafraîchissement. Révoquer un jeton inconnu ou déjà révoqué n'est pas
// une erreur : le résultat voulu (ce jeton ne sert plus) est atteint.
func (s *Service) Logout(ctx context.Context, rawRefresh string) error {
	return s.repo.DeleteRefreshToken(ctx, s.tokens.HashRefresh(rawRefresh))
}

func (s *Service) openSession(ctx context.Context, m Member) (Session, error) {
	token, exp, err := s.tokens.Issue(m.ID)
	if err != nil {
		return Session{}, err
	}
	refresh, hash, refreshExp := s.tokens.IssueRefresh()
	if err := s.repo.SaveRefreshToken(ctx, RefreshToken{Hash: hash, MemberID: m.ID, ExpiresAt: refreshExp}); err != nil {
		return Session{}, err
	}
	return Session{Token: token, ExpiresAt: exp, RefreshToken: refresh, RefreshExpiresAt: refreshExp, Member: m}, nil
}

// Get renvoie un membre.
func (s *Service) Get(ctx context.Context, id string) (Member, error) {
	return s.repo.GetMember(ctx, id)
}

// Register inscrit un membre à un événement. Si l'événement est complet et que joinWaitlist est vrai,
// le membre rejoint la liste d'attente au lieu de recevoir une erreur.
//
// Il n'y a pas de transaction entre les étapes (une instance MongoDB seule n'en propose pas) :
// on enregistre d'abord l'inscription, puis on prend une place de façon atomique.
// Si l'événement est complet, on annule l'inscription (action compensatoire).
func (s *Service) Register(ctx context.Context, memberID, eventID string, joinWaitlist bool) (Registration, error) {
	ev, err := s.events.GetEvent(ctx, eventID)
	if err != nil {
		return Registration{}, err
	}
	if !ev.StartsAt.After(s.clock()) {
		return Registration{}, ErrEventPast
	}

	reg := Registration{MemberID: memberID, EventID: ev.ID, RegisteredAt: s.clock(), Status: StatusConfirmed}
	if err := s.repo.AddRegistration(ctx, reg); err != nil {
		return Registration{}, err
	}
	err = s.repo.ReserveSeat(ctx, ev.ID, ev.Capacity)
	if err == nil {
		s.metrics.SeatReserved()
		return reg, nil
	}
	if rbErr := s.repo.RemoveRegistration(ctx, memberID, ev.ID); rbErr != nil {
		return Registration{}, errors.Join(err, fmt.Errorf("annulation de l'inscription : %w", rbErr))
	}
	if !errors.Is(err, ErrEventFull) || !joinWaitlist {
		return Registration{}, err
	}
	return s.joinWaitlist(ctx, memberID, ev.ID)
}

func (s *Service) joinWaitlist(ctx context.Context, memberID, eventID string) (Registration, error) {
	entry := WaitlistEntry{MemberID: memberID, EventID: eventID, JoinedAt: s.clock()}
	if err := s.repo.JoinWaitlist(ctx, entry); err != nil {
		return Registration{}, err
	}
	s.metrics.WaitlistJoined()
	waiting, err := s.repo.ListWaitlist(ctx, memberID)
	if err != nil {
		return Registration{}, err
	}
	for _, w := range waiting {
		if w.EventID == eventID {
			return w, nil
		}
	}
	return Registration{MemberID: memberID, EventID: eventID, RegisteredAt: entry.JoinedAt, Status: StatusWaitlisted}, nil
}

// Unregister annule l'inscription d'un membre (ou sa place en liste d'attente).
//
// Quand une place confirmée se libère, elle passe directement à la plus ancienne demande en attente :
// le compteur de places ne bouge pas. PopWaitlist retire la demande de façon atomique, donc deux
// désinscriptions simultanées ne peuvent pas promouvoir la même personne.
func (s *Service) Unregister(ctx context.Context, memberID, eventID string) error {
	err := s.repo.RemoveRegistration(ctx, memberID, eventID)
	if errors.Is(err, ErrNotRegistered) {
		return s.repo.LeaveWaitlist(ctx, memberID, eventID)
	}
	if err != nil {
		return err
	}

	for {
		next, err := s.repo.PopWaitlist(ctx, eventID)
		if errors.Is(err, ErrWaitlistEmpty) {
			return s.repo.ReleaseSeat(ctx, eventID)
		}
		if err != nil {
			// La place reste comptée comme prise : mieux vaut une place vide qu'une salle en surréservation.
			return fmt.Errorf("promotion depuis la liste d'attente : %w", err)
		}
		now := s.clock()
		promoted := Registration{MemberID: next.MemberID, EventID: eventID, RegisteredAt: now, Status: StatusConfirmed, PromotedAt: now}
		err = s.repo.AddRegistration(ctx, promoted)
		if errors.Is(err, ErrAlreadyRegistered) {
			continue // déjà inscrit par ailleurs : on passe à la demande suivante
		}
		if err != nil {
			return fmt.Errorf("promotion depuis la liste d'attente : %w", err)
		}
		s.metrics.SeatPromoted()
		return nil
	}
}

// Registrations renvoie les inscriptions confirmées puis les demandes en liste d'attente.
func (s *Service) Registrations(ctx context.Context, memberID string) ([]Registration, error) {
	confirmed, err := s.repo.ListRegistrations(ctx, memberID)
	if err != nil {
		return nil, err
	}
	waiting, err := s.repo.ListWaitlist(ctx, memberID)
	if err != nil {
		return nil, err
	}
	for i := range confirmed {
		confirmed[i].Status = StatusConfirmed
	}
	return append(confirmed, waiting...), nil
}

// MaxSeatStatsIDs borne le nombre d'événements demandés en une seule requête.
const MaxSeatStatsIDs = 100

// SeatStats renvoie l'occupation de plusieurs événements en une requête (évite un appel par événement).
func (s *Service) SeatStats(ctx context.Context, eventIDs []string) ([]SeatStats, error) {
	ids := make([]string, 0, len(eventIDs))
	seen := make(map[string]bool, len(eventIDs))
	for _, id := range eventIDs {
		id = strings.TrimSpace(id)
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return []SeatStats{}, nil
	}
	if len(ids) > MaxSeatStatsIDs {
		return nil, &ValidationError{Fields: map[string]string{"eventIds": "100 identifiants au maximum"}}
	}
	return s.repo.SeatStats(ctx, ids)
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
