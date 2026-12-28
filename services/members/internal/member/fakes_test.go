package member

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// fakeRepository : stockage en mémoire qui reproduit les règles du vrai repository
// (e-mail unique, inscription unique, compteur de places borné).
type fakeRepository struct {
	mu            sync.Mutex
	members       map[string]Credentials // clé : identifiant
	registrations []Registration
	seats         map[string]int
	waitlist      []WaitlistEntry
	refreshTokens map[string]RefreshToken // clé : empreinte
	nextID        int
	err           error // panne simulée
	published     []Promotion
	markErr       error // panne simulée au moment de marquer une promotion publiée
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{members: map[string]Credentials{}, seats: map[string]int{}, refreshTokens: map[string]RefreshToken{}}
}

func (f *fakeRepository) CreateMember(_ context.Context, c Credentials) (Member, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return Member{}, f.err
	}
	for _, existing := range f.members {
		if existing.Member.Email == c.Member.Email {
			return Member{}, ErrEmailTaken
		}
	}
	f.nextID++
	c.Member.ID = fmt.Sprintf("%024x", f.nextID)
	f.members[c.Member.ID] = c
	return c.Member, nil
}

func (f *fakeRepository) GetCredentialsByEmail(_ context.Context, email string) (Credentials, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return Credentials{}, f.err
	}
	for _, c := range f.members {
		if c.Member.Email == email {
			return c, nil
		}
	}
	return Credentials{}, ErrNotFound
}

func (f *fakeRepository) GetMember(_ context.Context, id string) (Member, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return Member{}, f.err
	}
	c, ok := f.members[id]
	if !ok {
		return Member{}, ErrNotFound
	}
	return c.Member, nil
}

func (f *fakeRepository) SaveRefreshToken(_ context.Context, t RefreshToken) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.refreshTokens[t.Hash] = t
	return nil
}

func (f *fakeRepository) ConsumeRefreshToken(_ context.Context, hash string, now time.Time) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return "", f.err
	}
	t, ok := f.refreshTokens[hash]
	if !ok || !t.ExpiresAt.After(now) {
		return "", ErrInvalidRefreshToken
	}
	delete(f.refreshTokens, hash)
	return t.MemberID, nil
}

func (f *fakeRepository) DeleteRefreshToken(_ context.Context, hash string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	delete(f.refreshTokens, hash)
	return nil
}

func (f *fakeRepository) AddRegistration(_ context.Context, r Registration) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	for _, existing := range f.registrations {
		if existing.MemberID == r.MemberID && existing.EventID == r.EventID {
			return ErrAlreadyRegistered
		}
	}
	f.registrations = append(f.registrations, r)
	return nil
}

func (f *fakeRepository) PendingPromotions(_ context.Context, limit int) ([]Promotion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	var out []Promotion
	for _, r := range f.registrations {
		p := Promotion{MemberID: r.MemberID, EventID: r.EventID, At: r.PromotedAt}
		if !r.PromotedAt.IsZero() && !slices.Contains(f.published, p) && len(out) < limit {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeRepository) MarkPromotionPublished(_ context.Context, p Promotion) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.markErr != nil {
		return f.markErr
	}
	f.published = append(f.published, p)
	return nil
}

func (f *fakeRepository) RemoveRegistration(_ context.Context, memberID, eventID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	i := slices.IndexFunc(f.registrations, func(r Registration) bool {
		return r.MemberID == memberID && r.EventID == eventID
	})
	if i < 0 {
		return ErrNotRegistered
	}
	f.registrations = slices.Delete(f.registrations, i, i+1)
	return nil
}

func (f *fakeRepository) ListRegistrations(_ context.Context, memberID string) ([]Registration, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := []Registration{}
	for _, r := range f.registrations {
		if r.MemberID == memberID {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RegisteredAt.After(out[j].RegisteredAt) })
	return out, nil
}

func (f *fakeRepository) ReserveSeat(_ context.Context, eventID string, capacity int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	if f.seats[eventID] >= capacity {
		return ErrEventFull
	}
	f.seats[eventID]++
	return nil
}

func (f *fakeRepository) ReleaseSeat(_ context.Context, eventID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seats[eventID] > 0 {
		f.seats[eventID]--
	}
	return nil
}

func (f *fakeRepository) SeatStats(_ context.Context, ids []string) ([]SeatStats, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := make([]SeatStats, 0, len(ids))
	for _, id := range ids {
		st := SeatStats{EventID: id, Taken: f.seats[id]}
		for _, w := range f.waitlist {
			if w.EventID == id {
				st.Waitlist++
			}
		}
		out = append(out, st)
	}
	return out, nil
}

func (f *fakeRepository) JoinWaitlist(_ context.Context, e WaitlistEntry) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	for _, w := range f.waitlist {
		if w.MemberID == e.MemberID && w.EventID == e.EventID {
			return ErrAlreadyWaitlisted
		}
	}
	f.waitlist = append(f.waitlist, e)
	return nil
}

func (f *fakeRepository) LeaveWaitlist(_ context.Context, memberID, eventID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	i := slices.IndexFunc(f.waitlist, func(w WaitlistEntry) bool { return w.MemberID == memberID && w.EventID == eventID })
	if i < 0 {
		return ErrNotRegistered
	}
	f.waitlist = slices.Delete(f.waitlist, i, i+1)
	return nil
}

func (f *fakeRepository) PopWaitlist(_ context.Context, eventID string) (WaitlistEntry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return WaitlistEntry{}, f.err
	}
	// Ordre d'arrivée = ordre d'insertion (les tests utilisent une horloge figée).
	i := slices.IndexFunc(f.waitlist, func(w WaitlistEntry) bool { return w.EventID == eventID })
	if i < 0 {
		return WaitlistEntry{}, ErrWaitlistEmpty
	}
	e := f.waitlist[i]
	f.waitlist = slices.Delete(f.waitlist, i, i+1)
	return e, nil
}

func (f *fakeRepository) ListWaitlist(_ context.Context, memberID string) ([]Registration, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	out := []Registration{}
	for _, w := range f.waitlist {
		if w.MemberID != memberID {
			continue
		}
		pos := 1
		for _, other := range f.waitlist {
			if other.EventID == w.EventID {
				if other.MemberID == memberID {
					break
				}
				pos++
			}
		}
		out = append(out, Registration{MemberID: memberID, EventID: w.EventID, RegisteredAt: w.JoinedAt, Status: StatusWaitlisted, Position: pos})
	}
	return out, nil
}

// fakeEvents simule le service events.
type fakeEvents struct {
	events map[string]EventInfo
	err    error
}

func (f *fakeEvents) GetEvent(_ context.Context, id string) (EventInfo, error) {
	if f.err != nil {
		return EventInfo{}, f.err
	}
	ev, ok := f.events[id]
	if !ok {
		return EventInfo{}, ErrEventNotFound
	}
	return ev, nil
}

func (f *fakeEvents) ListUpcoming(context.Context) ([]EventInfo, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]EventInfo, 0, len(f.events))
	for _, ev := range f.events {
		out = append(out, ev)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}

// fakeTokens émet des jetons lisibles, sans cryptographie : le vrai émetteur est testé dans le paquet auth.
type fakeTokens struct{ err error }

func (f fakeTokens) Issue(memberID string) (string, time.Time, error) {
	if f.err != nil {
		return "", time.Time{}, f.err
	}
	return "jeton-" + memberID, fixedNow.Add(24 * time.Hour), nil
}

// IssueRefresh numérote les jetons : chaque appel en produit un nouveau, comme le vrai émetteur.
func (fakeTokens) IssueRefresh() (string, string, time.Time) {
	raw := fmt.Sprintf("rafraichir-%d", refreshCounter.Add(1))
	return raw, fakeTokens{}.HashRefresh(raw), fixedNow.Add(30 * 24 * time.Hour)
}

func (fakeTokens) HashRefresh(raw string) string { return "empreinte-" + raw }

var refreshCounter atomic.Int64

// fakeRecommender renvoie une réponse préparée.
type fakeRecommender struct {
	recs   []Recommendation
	source string
	err    error
	got    []EventInfo // candidats reçus, pour vérification
}

func (f *fakeRecommender) Recommend(_ context.Context, _ Member, _ []string, upcoming []EventInfo) ([]Recommendation, string, error) {
	f.got = upcoming
	return f.recs, f.source, f.err
}

// fakeMetrics compte les faits métier.
type fakeMetrics struct{ reserved, promoted, waitlisted int }

func (f *fakeMetrics) SeatReserved()   { f.reserved++ }
func (f *fakeMetrics) SeatPromoted()   { f.promoted++ }
func (f *fakeMetrics) WaitlistJoined() { f.waitlisted++ }

var errDatabaseDown = errors.New("base de données en panne")
