package notification

import (
	"fmt"
	"time"
	_ "time/tzdata" // le fuseau de Luxembourg, même sur une image sans base de fuseaux
)

// Message est un e-mail en texte brut.
type Message struct {
	ID      string // repris dans l'en-tête Message-ID
	To      Contact
	Subject string
	Body    string
}

func seatAssignedMessage(id string, to Contact, event Event, webURL string) Message {
	return Message{
		ID:      id,
		To:      to,
		Subject: "Une place s'est libérée : " + event.Title,
		Body: fmt.Sprintf(`Bonjour %s,

Vous étiez en liste d'attente pour « %s ». Une place s'est libérée : elle est à vous.

%s
%s, %s

Retrouvez-la dans votre espace : %s/mon-espace
Un empêchement ? Libérez-la depuis cette page, elle ira à la personne suivante.

Agora
`, to.FirstName, event.Title, frenchDate(event.StartsAt), event.Venue, event.City, webURL),
	}
}

var (
	luxembourg = mustLoad("Europe/Luxembourg")
	weekdays   = [...]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"}
	months     = [...]string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
)

// frenchDate écrit une date comme le site : à l'heure de Luxembourg, en français, ce que le paquet time ne
// sait pas faire.
func frenchDate(t time.Time) string {
	t = t.In(luxembourg)
	return fmt.Sprintf("Le %s %d %s %d à %d h %02d",
		weekdays[t.Weekday()], t.Day(), months[t.Month()-1], t.Year(), t.Hour(), t.Minute())
}

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err) // impossible : la base de fuseaux est compilée dans le binaire
	}
	return loc
}
