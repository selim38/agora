package event

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"sync"
)

// fakeRepository est un faux en mémoire : il se comporte comme le vrai repository,
// sans base de données. Les tests unitaires restent rapides et sans Docker.
type fakeRepository struct {
	mu     sync.Mutex
	events map[string]Event
	nextID int
	err    error // si non nil, toutes les méthodes renvoient cette erreur (simulation de panne)
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{events: map[string]Event{}}
}

var hexID = regexp.MustCompile(`^[0-9a-f]{24}$`)

func (f *fakeRepository) check(id string) error {
	if f.err != nil {
		return f.err
	}
	if !hexID.MatchString(id) {
		return ErrInvalidID
	}
	return nil
}

func (f *fakeRepository) Create(_ context.Context, e Event) (Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return Event{}, f.err
	}
	f.nextID++
	e.ID = fmt.Sprintf("%024x", f.nextID)
	f.events[e.ID] = e
	return e, nil
}

func (f *fakeRepository) GetByID(_ context.Context, id string) (Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(id); err != nil {
		return Event{}, err
	}
	e, ok := f.events[id]
	if !ok {
		return Event{}, ErrNotFound
	}
	return e, nil
}

func (f *fakeRepository) List(_ context.Context, filter ListFilter) ([]Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	for _, id := range filter.IDs {
		if !hexID.MatchString(id) {
			return nil, ErrInvalidID
		}
	}
	out := []Event{}
	for _, e := range f.events {
		if filter.IDs != nil && !slices.Contains(filter.IDs, e.ID) {
			continue
		}
		if !filter.From.IsZero() && e.StartsAt.Before(filter.From) {
			continue
		}
		if filter.Tag != "" && !slices.Contains(e.Tags, filter.Tag) {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartsAt.Before(out[j].StartsAt) })
	return out, nil
}

func (f *fakeRepository) Update(_ context.Context, e Event) (Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(e.ID); err != nil {
		return Event{}, err
	}
	if _, ok := f.events[e.ID]; !ok {
		return Event{}, ErrNotFound
	}
	f.events[e.ID] = e
	return e, nil
}

func (f *fakeRepository) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.check(id); err != nil {
		return err
	}
	if _, ok := f.events[id]; !ok {
		return ErrNotFound
	}
	delete(f.events, id)
	return nil
}

var errDatabaseDown = errors.New("base de données en panne")
