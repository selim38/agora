# 034 · Prévenir par e-mail le membre promu

- **Jalon** : J6
- **Statut** : En cours

## Besoin
Quand une place se libère, le premier de la liste d'attente l'obtient, mais il ne l'apprend qu'en
ouvrant « Mon espace ». Il peut donc manquer un événement où une place l'attend. L'annonce est déjà
dans NATS (033) et l'adresse accessible à un service (039) : il manque celui qui écrit.

## Critères d'acceptation
- Un service Go `notifications` lit `agora.seat.assigned` et envoie un e-mail en français : événement,
  date à l'heure de Luxembourg, lieu, lien vers « Mon espace ».
- `members`, `events` ou le serveur d'e-mail en panne : l'annonce reste dans la file et l'e-mail part au
  retour. Arrêter `notifications` ne fait rien perdre.
- Une annonce reçue deux fois n'envoie qu'un e-mail.
- Membre ou événement supprimé, événement déjà commencé, adresse refusée : l'annonce est abandonnée, avec
  une ligne de journal sans l'adresse.
- En local, aucun e-mail ne sort de la machine : Mailpit les reçoit et les affiche.
- Le test de fumée promeut un membre et retrouve son e-mail dans Mailpit.

## À savoir défendre en entretien
- Pourquoi un service à part plutôt qu'un envoi depuis `members` ?
- « Exactement une fois » est-il possible pour un e-mail ? Que se passe-t-il si le service tombe juste
  après l'envoi ?
- Quelles erreurs faut-il réessayer, et lesquelles abandonner ?
