# 033 · Publier « place attribuée » dans une file

- **Jalon** : J6
- **Statut** : En cours

## Besoin
Un membre promu depuis la liste d'attente ne l'apprend qu'en ouvrant « Mon espace ». Le service de
notifications (ticket 034) doit pouvoir réagir à ce fait sans que `members` le connaisse ni l'attende.
Publier dans une file après avoir écrit en base ne suffit pas : si le service tombe entre les deux, ou
si la file est en panne, l'annonce est perdue sans trace.

## Critères d'acceptation
- Chaque promotion est publiée dans NATS JetStream, sujet `agora.seat.assigned` :
  `{"memberId", "eventId", "assignedAt"}`, sans donnée personnelle.
- L'annonce à publier est écrite avec l'inscription, dans la même opération MongoDB : l'une n'existe
  jamais sans l'autre.
- NATS en panne ne gêne ni le démarrage de `members` ni une désinscription ; l'annonce part à son retour.
- Une inscription directe, ou une promotion annulée avant la publication, n'est pas annoncée.
- Une annonce publiée deux fois porte le même identifiant, et JetStream écarte la seconde.
- Le test de fumée promeut un membre et retrouve l'annonce dans NATS.

## À savoir défendre en entretien
- Pourquoi ne pas publier directement depuis `Unregister` ?
- Comment avoir une boîte d'envoi atomique sans transaction MongoDB ?
- « Au moins une fois » : d'où viennent les doublons, et qui doit les gérer ?
