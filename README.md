# Agora

[![CI](https://github.com/selim38/agora/actions/workflows/ci.yml/badge.svg)](https://github.com/selim38/agora/actions/workflows/ci.yml)

**Plateforme d'événements business pour un réseau de membres** : agenda des conférences, ateliers et afterworks, inscription des membres, réservation de places, recommandations personnalisées par IA.

Projet personnel de démonstration, construit comme un produit réel : deux microservices **Go**, un frontend **Next.js 16** (App Router, TypeScript), **MongoDB**, **Docker Compose**, **CI GitHub Actions**, et l'**API Claude** pour les recommandations. Toutes les données sont fictives.

---

## En 2 minutes

| | |
|---|---|
| **Ce que fait l'application** | Un visiteur consulte l'agenda et le filtre par thème. Un membre crée son compte, s'inscrit à un événement dans la limite des places, retrouve ses inscriptions et reçoit 3 suggestions argumentées. |
| **Architecture** | 2 services Go indépendants (chacun sa base) + un frontend Next.js qui sert de *Backend for Frontend*. Le navigateur ne parle jamais directement aux services. |
| **Qualité** | Tests unitaires (fakes en mémoire), tests d'intégration sur un vrai MongoDB (testcontainers), tests HTTP de chaque route, test de bout en bout dans la CI, linters stricts. |
| **Points techniques à regarder** | Réservation de place atomique sous concurrence ([test](services/members/internal/member/mongo_repository_integration_test.go)), JWT durci ([auth](services/members/internal/auth/token.go)), LLM avec sortie JSON contrainte et repli automatique ([recommend](services/members/internal/recommend/claude.go)), Server Components + Suspense ([web](web/src/app/evenements/page.tsx)). |
| **Décisions** | Chaque choix structurant est expliqué dans [docs/adr](docs/adr). |

## Lancer le projet

Prérequis : Docker.

```bash
docker compose up --build
```

Puis ouvrir **http://localhost:3000**. Compte de démonstration : `demo@agora.test` / `agora-demo-2026`.

Les données de démonstration (15 événements, 1 membre) sont créées automatiquement au premier lancement. Pour activer les recommandations par l'API Claude, copier `.env.example` en `.env` et renseigner `ANTHROPIC_API_KEY` ; sans clé, un algorithme local prend le relais.

Vérifier que tout répond de bout en bout : `./scripts/smoke-test.sh`. Un port déjà pris ? `EVENTS_PORT=18081 docker compose up --build` (voir `.env.example`). Les autres commandes : `make help`.

## Architecture

```mermaid
flowchart LR
  B[Navigateur] -->|HTTPS<br/>cookie httpOnly| W["web<br/>Next.js 16<br/>Server Components<br/>Server Actions"]
  W -->|REST JSON| E["events<br/>Go"]
  W -->|REST JSON + JWT| M["members<br/>Go"]
  M -->|REST JSON<br/>délai 3 s| E
  M -.->|facultatif| C["API Claude"]
  E --> DE[("MongoDB<br/>agora_events")]
  M --> DM[("MongoDB<br/>agora_members")]
```

| Composant | Rôle | Stack |
|---|---|---|
| [`services/events`](services/events) | Agenda : CRUD des événements, filtres « à venir » et par thème. Écriture protégée par clé d'administration. | Go 1.27, `net/http`, driver MongoDB v2 |
| [`services/members`](services/members) | Comptes, connexion (JWT), inscriptions et places, recommandations. Appelle `events` en HTTP. | Go 1.27, bcrypt, golang-jwt, SDK Claude |
| [`web`](web) | Interface et BFF : appelle les services côté serveur, garde le jeton dans un cookie httpOnly. | Next.js 16, React 19, TypeScript, Tailwind CSS 4 |

### Parcours d'une inscription à un événement

```mermaid
sequenceDiagram
  actor U as Membre
  participant W as web (Server Action)
  participant M as members
  participant E as events
  participant DB as MongoDB (members)
  U->>W: clic « S'inscrire »
  W->>M: POST /me/registrations (Bearer JWT)
  M->>E: GET /events/{id}
  E-->>M: événement (date, capacité)
  M->>DB: insère l'inscription (index unique membre+événement)
  M->>DB: taken + 1 si taken < capacité (opération atomique)
  alt événement complet
    M->>DB: supprime l'inscription (compensation)
    M-->>W: 409 « cet événement est complet »
  else place obtenue
    M-->>W: 201
  end
  W-->>U: page rafraîchie (refresh())
```

## API

<details>
<summary><b>events</b> (port 8081)</summary>

| Méthode | Route | Description |
|---|---|---|
| GET | `/events?upcoming=true&tag=finance` | Liste triée par date |
| GET | `/events/{id}` | Détail (404 si absent, 400 si identifiant invalide) |
| POST | `/events` | Création (en-tête `X-Admin-Key`) → 201 + `Location` |
| PUT | `/events/{id}` | Modification (`X-Admin-Key`) |
| DELETE | `/events/{id}` | Suppression (`X-Admin-Key`) → 204 |
| GET | `/healthz`, `/readyz` | Vivacité, disponibilité (ping MongoDB) |

</details>

<details>
<summary><b>members</b> (port 8082)</summary>

| Méthode | Route | Description |
|---|---|---|
| POST | `/members` | Création de compte → 201 + jeton |
| POST | `/auth/login` | Connexion → jeton (même erreur si e-mail inconnu ou mot de passe faux) |
| GET | `/me` | Profil (Bearer) |
| GET / POST | `/me/registrations` | Mes inscriptions / s'inscrire (409 si complet, déjà inscrit ou passé) |
| DELETE | `/me/registrations/{eventId}` | Se désinscrire → 204 |
| GET | `/me/recommendations` | 3 événements suggérés, avec la raison et la source (`claude` ou `local`) |
| GET | `/events/{eventId}/seats` | Places prises |

</details>

Toutes les erreurs ont le même format : `{"error": "message", "fields": {"champ": "raison"}}`.

## Tests

```bash
make test               # unitaires Go + frontend (aucune dépendance)
make test-integration   # Go sur un vrai MongoDB lancé par testcontainers (Docker requis)
make lint               # golangci-lint, ESLint, TypeScript
```

| Niveau | Outil | Ce qui est prouvé |
|---|---|---|
| Unitaire | `testing`, fakes en mémoire, tests *table-driven* | Règles métier : validation, normalisation, inscription, compensation, sécurité du login |
| HTTP | `net/http/httptest` | Chaque route, chaque code de statut, aucune fuite du hash ni des erreurs internes |
| Intégration | testcontainers + `mongo:8` | Requêtes, tri, index uniques, réservation de places sous 50 requêtes concurrentes |
| Client externe | faux serveurs `httptest` | Client `events` (délais, pannes) et SDK Claude (refus, 429, JSON invalide → repli) |
| Frontend | Vitest | Dates en fuseau de Luxembourg, regroupement par mois, protection contre les redirections ouvertes |
| Bout en bout | Docker Compose + [smoke-test](scripts/smoke-test.sh) | La plateforme complète démarre et le parcours membre fonctionne |

## Décisions techniques

| # | Décision |
|---|---|
| [001](docs/adr/001-microservices-monorepo.md) | Deux microservices dans un monorepo |
| [002](docs/adr/002-go-bibliotheque-standard.md) | Go et sa bibliothèque standard, sans framework web |
| [003](docs/adr/003-nextjs-bff.md) | Next.js comme *Backend for Frontend*, jeton en cookie httpOnly |
| [004](docs/adr/004-une-base-par-service.md) | Une base par service, réservation atomique et compensation |
| [005](docs/adr/005-jwt.md) | Authentification par JWT signé HS256 |
| [006](docs/adr/006-recommandations-llm.md) | Recommandations par LLM avec repli local |
| [007](docs/adr/007-strategie-de-tests.md) | Stratégie de tests |

## Méthode de travail

Le projet a avancé par jalons et par tickets ([docs/tickets](docs/tickets)), une branche par jalon et des commits au format *Conventional Commits*, pour reproduire un flux « du ticket à la mise en production ». Le déploiement sur AWS est décrit dans [docs/deploiement-aws.md](docs/deploiement-aws.md).

## Limites assumées

Ce qu'un vrai produit ajouterait, et pourquoi ce n'est pas là :

- **Révocation des jetons** : un JWT reste valide jusqu'à son expiration (24 h). Il faudrait des jetons courts et un jeton de rafraîchissement révocable ([ADR 005](docs/adr/005-jwt.md)).
- **Limitation du débit** sur `/auth/login` contre les attaques par force brute : à placer dans la passerelle ou le load balancer.
- **Administration** : la création d'événements passe par l'API (`X-Admin-Key`), sans interface dédiée.
- **Observabilité** : journaux JSON structurés seulement ; pas encore de traces distribuées (OpenTelemetry).
- **Messages asynchrones** : la suppression d'un événement ne prévient pas `members`. Une file de messages (SQS, NATS) découplerait les services.

## Structure

```
agora/
├── services/
│   ├── events/          cmd/ (serveur, seed) · internal/ (config, event, httpx)
│   └── members/         cmd/ (serveur, seed) · internal/ (auth, config, eventsclient, httpx, member, recommend)
├── web/                 src/app (pages, Server Actions) · src/components · src/lib (accès API, session, formats)
├── docs/                adr/ · tickets/ · deploiement-aws.md
├── scripts/             smoke-test.sh
├── docker-compose.yml
└── .github/workflows/   ci.yml
```
