# 013 · Clé partagée entre services pour lire l'adresse d'un membre

**Statut** : acceptée · complète [ADR 012](012-boite-envoi-nats.md)

## Contexte
L'annonce d'une place attribuée ne porte que des identifiants. Le futur service de notifications (ticket 034) doit obtenir l'adresse du membre, sans jeton de ce membre : il agit en son absence.

## Décision
- **`GET /internal/members/{id}/contact`** renvoie l'e-mail et le prénom, rien d'autre : un appelant ne reçoit que ce dont il a besoin pour écrire.
- **Une clé partagée** (`SERVICE_API_KEY`, en-tête `X-Service-Key`), comparée en temps constant, comme `X-Admin-Key` dans `events`. Une clé distincte : lire une adresse et modifier l'agenda sont deux droits différents.
- **Fermé par défaut** : sans clé configurée, la route refuse tout le monde et `members` l'écrit dans son journal au démarrage.

## Options écartées
- **Mettre l'adresse dans le message** : elle resterait 7 jours sur le disque de NATS, lisible par tout consommateur, et pourrait être périmée à la lecture.
- **Un JWT de service** : signé avec le secret des membres (HS256), il obligerait à confier ce secret à un autre service, qui pourrait alors se faire passer pour n'importe quel membre.
- **mTLS** : identifie chaque service sans secret partagé, mais demande une autorité de certification à exploiter. À reconsidérer avec un déploiement réel.
- **Compter sur le réseau privé seul** : une erreur de configuration suffirait à publier les adresses.

## Conséquences
- Une seule clé pour tous les appelants : `members` ne sait pas lequel appelle, et en changer oblige à redéployer les deux côtés ensemble.
- Une annonce lue après la suppression du membre donne un 404 : le consommateur doit l'abandonner, pas réessayer.
- Un appel de plus par notification ; si `members` est en panne, le message attend dans la file.
