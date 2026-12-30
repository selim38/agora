# Service notifications

Prévient par e-mail un membre dont la place vient d'être attribuée depuis la liste d'attente. Go 1.27, NATS JetStream, SMTP. Il n'a ni API ni base : il lit la file où `members` publie, demande l'événement à `events` et l'adresse à `members`, puis remet l'e-mail ([ADR 014](../../docs/adr/014-notifications-par-e-mail.md)).

## Lancer

Avec toute la plateforme (`docker compose up --build` à la racine), les e-mails arrivent dans Mailpit : **http://localhost:8025**. Aucun ne sort de la machine.

| Variable | Défaut | Rôle |
|---|---|---|
| `SERVICE_API_KEY` | obligatoire | Clé présentée à `members` pour lire une adresse |
| `NATS_URL` | `nats://localhost:4222` | File des annonces |
| `EVENTS_API_URL` | `http://localhost:8081` | Service events |
| `MEMBERS_API_URL` | `http://localhost:8082` | Service members |
| `SMTP_ADDR` | `localhost:1025` | Serveur d'e-mail, sans authentification ni chiffrement |
| `MAIL_FROM` | `Agora <bonjour@agora.test>` | Expéditeur |
| `WEB_URL` | `http://localhost:3000` | Adresse publique du site, pour le lien de l'e-mail |

## Organisation du code

| Paquet | Rôle |
|---|---|
| `internal/notification` | Domaine : faut-il écrire, quoi, et quelles erreurs réessayer |
| `internal/broker` | Lecture des annonces et journal des envois, dans NATS |
| `internal/apiclient` | Appels HTTP à `events` et `members` |
| `internal/mailer` | Envoi SMTP |

## Tests

```bash
go test -race ./...    # vrai serveur NATS et faux serveur SMTP dans le processus, sans Docker
```
