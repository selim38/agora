# 014 · Un service de notifications sans base, au moins un e-mail par place

**Statut** : acceptée · complète [ADR 001](001-microservices-monorepo.md), [ADR 012](012-boite-envoi-nats.md) et [ADR 013](013-cle-de-service.md)

## Contexte
Les places attribuées depuis la liste d'attente sont annoncées dans NATS, au moins une fois : un doublon est possible. Il faut écrire au membre, sans qu'une panne perde l'e-mail et sans lui écrire deux fois.

## Décision
- **Un troisième service Go, `notifications`** : un serveur d'e-mail lent ou en panne ne touche ni les inscriptions ni `members`.
- **Un consommateur durable** : NATS retient où en est la lecture. Une annonce n'est acquittée qu'une fois traitée ; sinon elle revient 10 s plus tard, jusqu'à la fin de la rétention (7 jours).
- **Deux sortes d'erreurs** : ce qui peut se réparer (service en panne, clé mal réglée, boîte pleine) est réessayé ; ce qui ne changera pas (membre ou événement supprimé, événement commencé, adresse refusée) est abandonné, avec une ligne de journal.
- **Le journal des envois est un *bucket* clé-valeur de NATS**, dont les clés expirent après 7 jours, comme les annonces. Pas de base pour un seul ensemble d'identifiants.
- **SMTP par la bibliothèque standard**, et Mailpit en local : il reçoit tout et n'envoie rien dehors.

## Options écartées
- **Envoyer depuis `members`** : un service de moins, mais les pannes d'e-mail deviendraient les siennes, et chaque nouveau canal l'alourdirait.
- **Noter l'envoi avant d'envoyer** : jamais de doublon, mais un arrêt entre les deux perdrait l'e-mail. Un e-mail en double gêne moins qu'une place perdue.
- **L'API d'un fournisseur d'e-mails** : un compte et une clé pour une démonstration. Tous acceptent aussi SMTP.

## Conséquences
- « Exactement une fois » n'existe pas ici : si le service tombe entre l'envoi et sa note, l'e-mail part deux fois. Son `Message-ID` est alors le même, ce que certaines messageries reconnaissent.
- Un membre qui libère sa place pendant une longue panne reçoit quand même l'e-mail : l'annonce ne dit pas si la place est toujours à lui.
- `SMTP_ADDR` ne gère ni authentification ni chiffrement : à ajouter avant de brancher un vrai fournisseur.
- Le service n'a pas encore de traces ni de métriques : on ne le suit que par son journal.
