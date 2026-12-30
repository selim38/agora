package notification

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	now     = time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	seat    = SeatAssigned{MemberID: "m1", EventID: "e1", AssignedAt: now}
	alice   = Contact{Email: "alice@agora.test", FirstName: "Alice"}
	meetup  = Event{Title: "L'IA en production", StartsAt: time.Date(2026, 12, 3, 8, 30, 0, 0, time.UTC), Venue: "Salle Europe", City: "Luxembourg"}
	errDown = errors.New("service en panne")
)

// fakes joue members, events, le serveur d'e-mail et le journal ; chaque erreur se règle à part.
type fakes struct {
	event                                              Event
	contactErr, eventErr, sendErr, wasSentErr, markErr error
	sent                                               []Message
	journal                                            map[string]bool
}

func (f *fakes) Contact(context.Context, string) (Contact, error) { return alice, f.contactErr }
func (f *fakes) Event(context.Context, string) (Event, error)     { return f.event, f.eventErr }
func (f *fakes) Send(_ context.Context, m Message) error {
	if f.sendErr == nil {
		f.sent = append(f.sent, m)
	}
	return f.sendErr
}
func (f *fakes) WasSent(_ context.Context, id string) (bool, error) {
	return f.journal[id], f.wasSentErr
}
func (f *fakes) MarkSent(_ context.Context, id string) error {
	if f.markErr == nil {
		f.journal[id] = true
	}
	return f.markErr
}

func TestNotify(t *testing.T) {
	started := meetup
	started.StartsAt = now
	tests := []struct {
		name      string
		fakes     fakes
		wantErr   bool // l'annonce sera représentée
		wantMails int
	}{
		{name: "membre prévenu", wantMails: 1},
		{name: "annonce déjà traitée", fakes: fakes{journal: map[string]bool{seat.ID(): true}}},
		{name: "membre supprimé : abandon", fakes: fakes{contactErr: ErrNotFound}},
		{name: "événement supprimé : abandon", fakes: fakes{eventErr: ErrNotFound}},
		{name: "événement commencé : abandon", fakes: fakes{event: started}},
		{name: "adresse refusée : abandon", fakes: fakes{sendErr: ErrRejected}},
		{name: "members en panne : à réessayer", fakes: fakes{contactErr: errDown}, wantErr: true},
		{name: "events en panne : à réessayer", fakes: fakes{eventErr: errDown}, wantErr: true},
		{name: "serveur d'e-mail en panne : à réessayer", fakes: fakes{sendErr: errDown}, wantErr: true},
		{name: "journal illisible : à réessayer plutôt que risquer un doublon", fakes: fakes{wasSentErr: errDown}, wantErr: true},
		{name: "envoi non noté : surtout pas réessayé", fakes: fakes{markErr: errDown}, wantMails: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.fakes
			if f.event == (Event{}) {
				f.event = meetup
			}
			if f.journal == nil {
				f.journal = map[string]bool{}
			}

			err := NewNotifier(&f, &f, &f, "https://agora.test", func() time.Time { return now }).Notify(t.Context(), seat)

			if (err != nil) != tt.wantErr {
				t.Errorf("erreur = %v, attendue : %v", err, tt.wantErr)
			}
			if len(f.sent) != tt.wantMails {
				t.Errorf("%d e-mail(s), attendu %d", len(f.sent), tt.wantMails)
			}
		})
	}
}

func TestNotifyOncePerSeat(t *testing.T) {
	f := &fakes{event: meetup, journal: map[string]bool{}}
	notifier := NewNotifier(f, f, f, "https://agora.test", func() time.Time { return now })
	later := seat
	later.AssignedAt = now.Add(time.Hour)

	// La même annonce deux fois, puis une nouvelle promotion du même membre au même événement.
	for _, a := range []SeatAssigned{seat, seat, later} {
		if err := notifier.Notify(t.Context(), a); err != nil {
			t.Fatal(err)
		}
	}

	if len(f.sent) != 2 {
		t.Errorf("%d e-mails, attendu 2 : le doublon est écarté, la seconde promotion non", len(f.sent))
	}
}

func TestSeatAssignedMessage(t *testing.T) {
	got := seatAssignedMessage("id", alice, meetup, "https://agora.test")

	want := `Bonjour Alice,

Vous étiez en liste d'attente pour « L'IA en production ». Une place s'est libérée : elle est à vous.

Le jeudi 3 décembre 2026 à 9 h 30
Salle Europe, Luxembourg

Retrouvez-la dans votre espace : https://agora.test/mon-espace
Un empêchement ? Libérez-la depuis cette page, elle ira à la personne suivante.

Agora
`
	if got.Subject != "Une place s'est libérée : L'IA en production" || got.Body != want {
		t.Errorf("message = %q\n%s", got.Subject, got.Body)
	}
}
