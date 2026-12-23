package member

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var fixedNow = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

type testEnv struct {
	svc    *Service
	repo   *fakeRepository
	events *fakeEvents
}

func newTestEnv() testEnv {
	repo := newFakeRepository()
	events := &fakeEvents{events: map[string]EventInfo{
		"atelier": {ID: "atelier", Title: "Atelier IA", StartsAt: fixedNow.Add(48 * time.Hour), Capacity: 2, Tags: []string{"ia"}},
		"passe":   {ID: "passe", Title: "Conférence passée", StartsAt: fixedNow.Add(-time.Hour), Capacity: 50},
	}}
	// bcrypt.MinCost : les tests restent rapides ; la production utilise bcrypt.DefaultCost.
	svc := NewService(repo, events, fakeTokens{}, func() time.Time { return fixedNow }, bcrypt.MinCost)
	return testEnv{svc: svc, repo: repo, events: events}
}

func validSignUp() SignUpInput {
	return SignUpInput{
		Email: "Camille.Martin@Exemple.test ", Password: "un-mot-de-passe-solide",
		FirstName: "Camille", LastName: "Martin", Company: "Atelier Nord",
		Interests: []string{"Finance", "finance", " IA "},
	}
}

func TestSignUpValidation(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*SignUpInput)
		wantField string
	}{
		{name: "entrée valide", mutate: func(*SignUpInput) {}},
		{name: "e-mail vide", mutate: func(in *SignUpInput) { in.Email = "" }, wantField: "email"},
		{name: "e-mail invalide", mutate: func(in *SignUpInput) { in.Email = "pas-un-email" }, wantField: "email"},
		{name: "e-mail avec nom affiché", mutate: func(in *SignUpInput) { in.Email = "Camille <c@exemple.test>" }, wantField: "email"},
		{name: "mot de passe trop court", mutate: func(in *SignUpInput) { in.Password = "court" }, wantField: "password"},
		{name: "mot de passe au-delà de 72 octets", mutate: func(in *SignUpInput) { in.Password = strings.Repeat("é", 40) }, wantField: "password"},
		{name: "prénom vide", mutate: func(in *SignUpInput) { in.FirstName = " " }, wantField: "firstName"},
		{name: "nom trop long", mutate: func(in *SignUpInput) { in.LastName = strings.Repeat("a", 81) }, wantField: "lastName"},
		{name: "entreprise trop longue", mutate: func(in *SignUpInput) { in.Company = strings.Repeat("a", 81) }, wantField: "company"},
		{name: "entreprise facultative", mutate: func(in *SignUpInput) { in.Company = "" }},
		{name: "trop d'intérêts", mutate: func(in *SignUpInput) {
			in.Interests = []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"}
		}, wantField: "interests"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv()
			in := validSignUp()
			tt.mutate(&in)
			_, err := env.svc.SignUp(context.Background(), in)
			if tt.wantField == "" {
				if err != nil {
					t.Fatalf("erreur inattendue : %v", err)
				}
				return
			}
			var verr *ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("erreur = %v, ValidationError attendue", err)
			}
			if _, ok := verr.Fields[tt.wantField]; !ok {
				t.Errorf("champ %q absent : %v", tt.wantField, verr.Fields)
			}
		})
	}
}

func TestSignUp(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()

	session, err := env.svc.SignUp(ctx, validSignUp())
	if err != nil {
		t.Fatal(err)
	}
	m := session.Member
	if m.Email != "camille.martin@exemple.test" {
		t.Errorf("e-mail non normalisé : %q", m.Email)
	}
	if !slices.Equal(m.Interests, []string{"finance", "ia"}) {
		t.Errorf("intérêts = %v", m.Interests)
	}
	if session.Token != "jeton-"+m.ID || !m.CreatedAt.Equal(fixedNow) {
		t.Errorf("session inattendue : %+v", session)
	}

	stored := env.repo.members[m.ID]
	if string(stored.PasswordHash) == validSignUp().Password {
		t.Fatal("le mot de passe ne doit jamais être stocké en clair")
	}
	if bcrypt.CompareHashAndPassword(stored.PasswordHash, []byte(validSignUp().Password)) != nil {
		t.Error("le hash stocké ne correspond pas au mot de passe")
	}

	if _, err := env.svc.SignUp(ctx, validSignUp()); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("second compte avec le même e-mail : erreur = %v, ErrEmailTaken attendue", err)
	}
}

func TestSignUpTokenError(t *testing.T) {
	env := newTestEnv()
	env.svc.tokens = fakeTokens{err: errors.New("signature impossible")}
	if _, err := env.svc.SignUp(context.Background(), validSignUp()); err == nil {
		t.Error("une erreur d'émission de jeton doit remonter")
	}
}

func TestLogin(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	if _, err := env.svc.SignUp(ctx, validSignUp()); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{name: "identifiants corrects, e-mail en majuscules", email: " CAMILLE.MARTIN@exemple.test", password: "un-mot-de-passe-solide"},
		{name: "mauvais mot de passe", email: "camille.martin@exemple.test", password: "mauvais-mot-de-passe", wantErr: ErrInvalidCredentials},
		{name: "e-mail inconnu : même erreur", email: "inconnu@exemple.test", password: "un-mot-de-passe-solide", wantErr: ErrInvalidCredentials},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session, err := env.svc.Login(ctx, LoginInput{Email: tt.email, Password: tt.password})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && session.Member.FirstName != "Camille" {
				t.Errorf("session inattendue : %+v", session)
			}
		})
	}

	t.Run("panne de la base", func(t *testing.T) {
		env.repo.err = errDatabaseDown
		defer func() { env.repo.err = nil }()
		if _, err := env.svc.Login(ctx, LoginInput{Email: "camille.martin@exemple.test", Password: "x"}); !errors.Is(err, errDatabaseDown) {
			t.Errorf("erreur = %v", err)
		}
	})
}

func TestRegister(t *testing.T) {
	ctx := context.Background()

	t.Run("inscription puis doublon", func(t *testing.T) {
		env := newTestEnv()
		reg, err := env.svc.Register(ctx, "m1", "atelier", false)
		if err != nil {
			t.Fatal(err)
		}
		if reg.EventID != "atelier" || !reg.RegisteredAt.Equal(fixedNow) {
			t.Errorf("inscription inattendue : %+v", reg)
		}
		if _, err := env.svc.Register(ctx, "m1", "atelier", false); !errors.Is(err, ErrAlreadyRegistered) {
			t.Errorf("erreur = %v, ErrAlreadyRegistered attendue", err)
		}
		if st, _ := env.svc.SeatStats(ctx, []string{"atelier"}); st[0].Taken != 1 {
			t.Errorf("le doublon ne doit pas prendre de place : %d places prises", st[0].Taken)
		}
	})

	t.Run("événement complet : l'inscription est annulée", func(t *testing.T) {
		env := newTestEnv() // capacité 2
		for _, m := range []string{"m1", "m2"} {
			if _, err := env.svc.Register(ctx, m, "atelier", false); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := env.svc.Register(ctx, "m3", "atelier", false); !errors.Is(err, ErrEventFull) {
			t.Fatalf("erreur = %v, ErrEventFull attendue", err)
		}
		regs, _ := env.svc.Registrations(ctx, "m3")
		if len(regs) != 0 {
			t.Errorf("l'inscription refusée doit être annulée, trouvée : %+v", regs)
		}
	})

	t.Run("événement introuvable ou passé", func(t *testing.T) {
		env := newTestEnv()
		if _, err := env.svc.Register(ctx, "m1", "inconnu", false); !errors.Is(err, ErrEventNotFound) {
			t.Errorf("erreur = %v, ErrEventNotFound attendue", err)
		}
		if _, err := env.svc.Register(ctx, "m1", "passe", false); !errors.Is(err, ErrEventPast) {
			t.Errorf("erreur = %v, ErrEventPast attendue", err)
		}
	})

	t.Run("service events indisponible", func(t *testing.T) {
		env := newTestEnv()
		env.events.err = ErrEventsUnavailable
		if _, err := env.svc.Register(ctx, "m1", "atelier", false); !errors.Is(err, ErrEventsUnavailable) {
			t.Errorf("erreur = %v", err)
		}
	})
}

func TestUnregister(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	if _, err := env.svc.Register(ctx, "m1", "atelier", false); err != nil {
		t.Fatal(err)
	}
	if err := env.svc.Unregister(ctx, "m1", "atelier"); err != nil {
		t.Fatal(err)
	}
	if st, _ := env.svc.SeatStats(ctx, []string{"atelier"}); st[0].Taken != 0 {
		t.Errorf("la place doit être libérée : %d", st[0].Taken)
	}
	if err := env.svc.Unregister(ctx, "m1", "atelier"); !errors.Is(err, ErrNotRegistered) {
		t.Errorf("erreur = %v, ErrNotRegistered attendue", err)
	}
}

func TestRecommendations(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()
	env.events.events = map[string]EventInfo{
		"a": {ID: "a", StartsAt: fixedNow.Add(24 * time.Hour), Capacity: 10},
		"b": {ID: "b", StartsAt: fixedNow.Add(48 * time.Hour), Capacity: 10},
		"c": {ID: "c", StartsAt: fixedNow.Add(72 * time.Hour), Capacity: 10},
	}
	session, err := env.svc.SignUp(ctx, validSignUp())
	if err != nil {
		t.Fatal(err)
	}
	id := session.Member.ID
	if _, err := env.svc.Register(ctx, id, "a", false); err != nil {
		t.Fatal(err)
	}

	t.Run("sans moteur : liste vide", func(t *testing.T) {
		res, err := env.svc.Recommendations(ctx, id)
		if err != nil || len(res.Recommendations) != 0 {
			t.Errorf("résultat = %+v, %v", res, err)
		}
	})

	t.Run("exclut les inscriptions et filtre les réponses invalides", func(t *testing.T) {
		rec := &fakeRecommender{source: "claude", recs: []Recommendation{
			{EventID: "c", Reason: "ok"},
			{EventID: "inventé", Reason: "n'existe pas"},
			{EventID: "a", Reason: "déjà inscrit"},
			{EventID: "c", Reason: "doublon"},
			{EventID: "b", Reason: "ok"},
		}}
		env.svc.WithRecommender(rec)
		res, err := env.svc.Recommendations(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, r := range res.Recommendations {
			got = append(got, r.EventID)
		}
		if !slices.Equal(got, []string{"c", "b"}) || res.Source != "claude" {
			t.Errorf("recommandations = %v (source %s)", got, res.Source)
		}
		for _, ev := range rec.got {
			if ev.ID == "a" {
				t.Error("un événement déjà réservé ne doit pas être proposé au moteur")
			}
		}
	})

	t.Run("erreurs propagées", func(t *testing.T) {
		env.svc.WithRecommender(&fakeRecommender{err: errors.New("moteur en panne")})
		if _, err := env.svc.Recommendations(ctx, id); err == nil {
			t.Error("l'erreur du moteur doit remonter")
		}
		if _, err := env.svc.Recommendations(ctx, "inconnu"); !errors.Is(err, ErrNotFound) {
			t.Errorf("membre inconnu : %v", err)
		}
		env.events.err = ErrEventsUnavailable
		defer func() { env.events.err = nil }()
		if _, err := env.svc.Recommendations(ctx, id); !errors.Is(err, ErrEventsUnavailable) {
			t.Errorf("events indisponible : %v", err)
		}
	})
}

func TestValidationErrorMessage(t *testing.T) {
	err := &ValidationError{Fields: map[string]string{"password": "10 caractères minimum", "email": "obligatoire"}}
	if got := err.Error(); got != "données invalides (email : obligatoire, password : 10 caractères minimum)" {
		t.Errorf("Error() = %q", got)
	}
}

func TestWaitlist(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv() // « atelier » : 2 places
	for _, m := range []string{"m1", "m2"} {
		if _, err := env.svc.Register(ctx, m, "atelier", false); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("complet sans liste d'attente : refus", func(t *testing.T) {
		if _, err := env.svc.Register(ctx, "m3", "atelier", false); !errors.Is(err, ErrEventFull) {
			t.Errorf("erreur = %v, ErrEventFull attendue", err)
		}
	})

	t.Run("complet avec liste d'attente : rang 1 puis 2", func(t *testing.T) {
		r3, err := env.svc.Register(ctx, "m3", "atelier", true)
		if err != nil {
			t.Fatal(err)
		}
		r4, err := env.svc.Register(ctx, "m4", "atelier", true)
		if err != nil {
			t.Fatal(err)
		}
		if r3.Status != StatusWaitlisted || r3.Position != 1 || r4.Position != 2 {
			t.Errorf("rangs inattendus : %+v / %+v", r3, r4)
		}
		if _, err := env.svc.Register(ctx, "m3", "atelier", true); !errors.Is(err, ErrAlreadyWaitlisted) {
			t.Errorf("seconde demande : %v, ErrAlreadyWaitlisted attendue", err)
		}
		st, _ := env.svc.SeatStats(ctx, []string{"atelier"})
		if st[0].Taken != 2 || st[0].Waitlist != 2 {
			t.Errorf("occupation = %+v", st[0])
		}
	})

	t.Run("une désinscription promeut la plus ancienne demande", func(t *testing.T) {
		if err := env.svc.Unregister(ctx, "m1", "atelier"); err != nil {
			t.Fatal(err)
		}
		regs, _ := env.svc.Registrations(ctx, "m3")
		if len(regs) != 1 || regs[0].Status != StatusConfirmed {
			t.Errorf("m3 doit être confirmé : %+v", regs)
		}
		if len(regs) == 1 && !regs[0].PromotedAt.Equal(env.svc.clock()) {
			t.Errorf("la promotion de m3 doit être datée : %+v", regs[0])
		}
		regs, _ = env.svc.Registrations(ctx, "m2")
		if len(regs) != 1 || !regs[0].PromotedAt.IsZero() {
			t.Errorf("une inscription directe n'a pas de date de promotion : %+v", regs)
		}
		regs, _ = env.svc.Registrations(ctx, "m4")
		if len(regs) != 1 || regs[0].Position != 1 {
			t.Errorf("m4 doit passer au rang 1 : %+v", regs)
		}
		st, _ := env.svc.SeatStats(ctx, []string{"atelier"})
		if st[0].Taken != 2 || st[0].Waitlist != 1 {
			t.Errorf("la place doit passer à m3 sans être libérée : %+v", st[0])
		}
	})

	t.Run("quitter la liste d'attente", func(t *testing.T) {
		if err := env.svc.Unregister(ctx, "m4", "atelier"); err != nil {
			t.Fatal(err)
		}
		if err := env.svc.Unregister(ctx, "m4", "atelier"); !errors.Is(err, ErrNotRegistered) {
			t.Errorf("erreur = %v, ErrNotRegistered attendue", err)
		}
	})

	t.Run("sans demande en attente, la place est libérée", func(t *testing.T) {
		if err := env.svc.Unregister(ctx, "m2", "atelier"); err != nil {
			t.Fatal(err)
		}
		st, _ := env.svc.SeatStats(ctx, []string{"atelier"})
		if st[0].Taken != 1 {
			t.Errorf("places prises = %d, attendu 1", st[0].Taken)
		}
	})
}

func TestPromotionSkipsMemberAlreadyRegistered(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()
	for _, m := range []string{"m1", "m2"} {
		if _, err := env.svc.Register(ctx, m, "atelier", false); err != nil {
			t.Fatal(err)
		}
	}
	// Demandes incohérentes injectées directement : m2 (déjà inscrit) puis m3.
	env.repo.waitlist = []WaitlistEntry{{MemberID: "m2", EventID: "atelier"}, {MemberID: "m3", EventID: "atelier"}}
	if err := env.svc.Unregister(ctx, "m1", "atelier"); err != nil {
		t.Fatal(err)
	}
	if regs, _ := env.svc.Registrations(ctx, "m3"); len(regs) != 1 || regs[0].Status != StatusConfirmed {
		t.Errorf("m3 doit être promu : %+v", regs)
	}
}

func TestMetricsCountOnlyWhatHappened(t *testing.T) {
	register := func(memberID string, waitlist bool) func(*Service) error {
		return func(s *Service) error {
			_, err := s.Register(context.Background(), memberID, "atelier", waitlist)
			return err
		}
	}
	unregister := func(memberID string) func(*Service) error {
		return func(s *Service) error { return s.Unregister(context.Background(), memberID, "atelier") }
	}
	full := []func(*Service) error{register("m1", false), register("m2", false)} // « atelier » : 2 places
	waiting := append(slices.Clone(full), register("m3", true))

	tests := []struct {
		name    string
		before  []func(*Service) error
		action  func(*Service) error
		wantErr error
		want    fakeMetrics // ce que l'action ajoute
	}{
		{"place réservée", nil, register("m1", false), nil, fakeMetrics{reserved: 1}},
		{"doublon", full[:1], register("m1", false), ErrAlreadyRegistered, fakeMetrics{}},
		{"complet, sans liste d'attente", full, register("m3", false), ErrEventFull, fakeMetrics{}},
		{"complet, avec liste d'attente", full, register("m3", true), nil, fakeMetrics{waitlisted: 1}},
		{"déjà en liste d'attente", waiting, register("m3", true), ErrAlreadyWaitlisted, fakeMetrics{}},
		{"place libérée puis attribuée", waiting, unregister("m1"), nil, fakeMetrics{promoted: 1}},
		{"place libérée, personne n'attend", full, unregister("m1"), nil, fakeMetrics{}},
		{"départ de la liste d'attente", waiting, unregister("m3"), nil, fakeMetrics{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv()
			for _, step := range tt.before {
				if err := step(env.svc); err != nil {
					t.Fatal(err)
				}
			}
			var got fakeMetrics
			env.svc.WithMetrics(&got)

			if err := tt.action(env.svc); !errors.Is(err, tt.wantErr) {
				t.Fatalf("erreur = %v, attendu %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("compteurs = %+v, attendu %+v", got, tt.want)
			}
		})
	}
}

func TestSeatStatsInput(t *testing.T) {
	env := newTestEnv()
	st, err := env.svc.SeatStats(context.Background(), []string{" a ", "a", "", "b"})
	if err != nil || len(st) != 2 || st[0].EventID != "a" || st[1].EventID != "b" {
		t.Errorf("identifiants mal nettoyés : %+v, %v", st, err)
	}
	empty, err := env.svc.SeatStats(context.Background(), []string{""})
	if err != nil || len(empty) != 0 {
		t.Errorf("liste vide attendue : %+v, %v", empty, err)
	}
	many := make([]string, MaxSeatStatsIDs+1)
	for i := range many {
		many[i] = fmt.Sprintf("e%d", i)
	}
	var verr *ValidationError
	if _, err := env.svc.SeatStats(context.Background(), many); !errors.As(err, &verr) {
		t.Errorf("101 identifiants : %v, ValidationError attendue", err)
	}
}

// fakeLimiter bloque après n échecs, sans notion de temps. Les champs *Err simulent une base en panne.
type fakeLimiter struct {
	n, fails                    int
	resets                      int
	allowErr, failErr, resetErr error
}

func (f *fakeLimiter) Allow(context.Context, string) (time.Duration, bool, error) {
	if f.allowErr != nil {
		return 0, false, f.allowErr
	}
	if f.fails >= f.n {
		return 10 * time.Minute, false, nil
	}
	return 0, true, nil
}

func (f *fakeLimiter) Fail(context.Context, string) error {
	f.fails++
	return f.failErr
}

func (f *fakeLimiter) Reset(context.Context, string) error {
	f.fails = 0
	f.resets++
	return f.resetErr
}

func TestLoginLimiter(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()
	lim := &fakeLimiter{n: 2}
	env.svc.WithLoginLimiter(lim)
	if _, err := env.svc.SignUp(ctx, validSignUp()); err != nil {
		t.Fatal(err)
	}
	good := LoginInput{Email: "camille.martin@exemple.test", Password: "un-mot-de-passe-solide"}
	bad := LoginInput{Email: good.Email, Password: "mauvais-mot-de-passe"}

	if _, err := env.svc.Login(ctx, good); err != nil || lim.resets != 1 {
		t.Fatalf("connexion réussie : %v (resets %d)", err, lim.resets)
	}
	for range 2 {
		if _, err := env.svc.Login(ctx, bad); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("erreur = %v", err)
		}
	}
	_, err := env.svc.Login(ctx, good)
	var limited *TooManyAttemptsError
	if !errors.As(err, &limited) || !errors.Is(err, ErrTooManyAttempts) || limited.RetryAfter != 10*time.Minute {
		t.Fatalf("même avec le bon mot de passe, le compte doit être bloqué : %v", err)
	}
	if limited.Error() != "trop de tentatives de connexion : réessayez dans 10 min" {
		t.Errorf("message = %q", limited.Error())
	}
	// Un e-mail inconnu compte aussi comme un échec.
	lim.fails = 0
	_, _ = env.svc.Login(ctx, LoginInput{Email: "inconnu@exemple.test", Password: "x"})
	if lim.fails != 1 {
		t.Errorf("échecs = %d, attendu 1", lim.fails)
	}
}

// Une limite illisible refuse la connexion ; une limite qu'on ne peut pas écrire ne change pas la réponse.
func TestLoginLimiterFailures(t *testing.T) {
	ctx := context.Background()
	storeDown := errors.New("mongo injoignable")
	tests := []struct {
		name    string
		limiter *fakeLimiter
		input   LoginInput
		wantErr error
	}{
		{"lecture impossible : connexion refusée même avec le bon mot de passe",
			&fakeLimiter{n: 5, allowErr: storeDown}, LoginInput{Email: "camille.martin@exemple.test", Password: "un-mot-de-passe-solide"}, storeDown},
		{"échec non enregistré : toujours « identifiants invalides »",
			&fakeLimiter{n: 5, failErr: storeDown}, LoginInput{Email: "camille.martin@exemple.test", Password: "mauvais"}, ErrInvalidCredentials},
		{"échec non enregistré, e-mail inconnu : toujours « identifiants invalides »",
			&fakeLimiter{n: 5, failErr: storeDown}, LoginInput{Email: "inconnu@exemple.test", Password: "x"}, ErrInvalidCredentials},
		{"remise à zéro impossible : la connexion réussit",
			&fakeLimiter{n: 5, resetErr: storeDown}, LoginInput{Email: "camille.martin@exemple.test", Password: "un-mot-de-passe-solide"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newTestEnv()
			if _, err := env.svc.SignUp(ctx, validSignUp()); err != nil {
				t.Fatal(err)
			}
			env.svc.WithLoginLimiter(tt.limiter)
			_, err := env.svc.Login(ctx, tt.input)
			if tt.wantErr == nil && err != nil || tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("erreur = %v, attendu %v", err, tt.wantErr)
			}
		})
	}
}

func TestRefresh(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()
	first, err := env.svc.SignUp(ctx, validSignUp())
	if err != nil {
		t.Fatal(err)
	}
	if first.RefreshToken == "" || !first.RefreshExpiresAt.After(first.ExpiresAt) {
		t.Fatalf("l'inscription doit ouvrir une session rafraîchissable : %+v", first)
	}

	second, err := env.svc.Refresh(ctx, first.RefreshToken)
	if err != nil {
		t.Fatalf("rafraîchissement : %v", err)
	}
	if second.Member.ID != first.Member.ID || second.Token == "" || second.RefreshToken == first.RefreshToken {
		t.Fatalf("nouvelle session inattendue : %+v", second)
	}

	// Un jeton périmé dans la base (MongoDB ne purge les jetons expirés qu'une fois par minute).
	if err := env.repo.SaveRefreshToken(ctx, RefreshToken{
		Hash: fakeTokens{}.HashRefresh("perime"), MemberID: first.Member.ID, ExpiresAt: fixedNow,
	}); err != nil {
		t.Fatal(err)
	}
	// Un jeton valide dont le membre n'existe plus.
	if err := env.repo.SaveRefreshToken(ctx, RefreshToken{
		Hash: fakeTokens{}.HashRefresh("orphelin"), MemberID: fmt.Sprintf("%024x", 999), ExpiresAt: fixedNow.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		token string
	}{
		{name: "jeton déjà utilisé (rotation)", token: first.RefreshToken},
		{name: "jeton inconnu", token: "invente"},
		{name: "jeton vide", token: ""},
		{name: "jeton expiré", token: "perime"},
		{name: "membre supprimé", token: "orphelin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := env.svc.Refresh(ctx, tt.token); !errors.Is(err, ErrInvalidRefreshToken) {
				t.Errorf("erreur = %v, attendu ErrInvalidRefreshToken", err)
			}
		})
	}

	t.Run("panne de la base", func(t *testing.T) {
		env.repo.err = errDatabaseDown
		defer func() { env.repo.err = nil }()
		if _, err := env.svc.Refresh(ctx, second.RefreshToken); !errors.Is(err, errDatabaseDown) {
			t.Errorf("erreur = %v, la panne doit remonter telle quelle (500, pas 401)", err)
		}
	})
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv()
	session, err := env.svc.SignUp(ctx, validSignUp())
	if err != nil {
		t.Fatal(err)
	}
	if err := env.svc.Logout(ctx, session.RefreshToken); err != nil {
		t.Fatalf("déconnexion : %v", err)
	}
	if _, err := env.svc.Refresh(ctx, session.RefreshToken); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Errorf("après déconnexion, rafraîchir doit échouer : %v", err)
	}
	if err := env.svc.Logout(ctx, session.RefreshToken); err != nil {
		t.Errorf("une seconde déconnexion doit réussir aussi : %v", err)
	}
}
