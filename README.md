# Agora

[![CI](https://github.com/selim38/agora/actions/workflows/ci.yml/badge.svg)](https://github.com/selim38/agora/actions/workflows/ci.yml)

**Plateforme d'événements business pour un réseau de membres** : agenda des conférences, ateliers et afterworks, réservation de places, liste d'attente avec promotion automatique, recommandations personnalisées par IA.

Projet personnel de démonstration, construit comme un produit réel : trois microservices **Go**, un frontend **Next.js 16** (App Router, TypeScript), **MongoDB**, **Docker Compose**, **CI GitHub Actions**, traçage distribué **OpenTelemetry**, métriques **Prometheus**, file de messages **NATS** et l'**API Claude** pour les recommandations. Toutes les données sont fictives.

![Accueil d'Agora : le plan de salle du prochain événement se remplit](docs/captures/accueil.png)

---

## En 2 minutes

| | |
|---|---|
| **Ce que fait l'application** | Un visiteur consulte l'agenda et le filtre par thème. Un administrateur crée et modifie les événements. Un membre crée son compte, réserve une place sur le plan de salle, rejoint la liste d'attente si c'est complet (et récupère automatiquement une place libérée, avec un e-mail pour le prévenir), exporte l'événement vers son agenda et reçoit 3 suggestions argumentées. |
| **Architecture** | 2 services Go indépendants (chacun sa base), un troisième qui envoie les e-mails à partir d'une file, et un frontend Next.js qui sert de *Backend for Frontend*. Le navigateur ne parle jamais directement aux services. |
| **Qualité** | Tests unitaires (fakes en mémoire), tests d'intégration sur un vrai MongoDB (testcontainers), tests HTTP de chaque route, test de bout en bout dans la CI, linters stricts. |
| **Points techniques à regarder** | Réservation de place et promotion depuis la liste d'attente atomiques sous concurrence ([tests](services/members/internal/member/mongo_repository_integration_test.go)), JWT durci et limite de tentatives ([auth](services/members/internal/auth/token.go), [limiteur](services/members/internal/member/mongo_login_limiter.go)), traçage de Next.js à MongoDB ([telemetry](services/members/internal/telemetry/telemetry.go)), LLM avec sortie JSON contrainte et repli automatique ([recommend](services/members/internal/recommend/claude.go)), Server Components + Suspense ([web](web/src/app/evenements/page.tsx)). |
| **Interface** | Une identité construite sur le sujet : chaque page s'ouvre sur un bandeau outremer comme une affiche d'événement, et le plan de salle s'y remplit sous vos yeux ([design](docs/design.md)). |
| **Décisions** | Chaque choix structurant est expliqué dans [docs/adr](docs/adr). |

## Lancer le projet

Prérequis : Docker.

```bash
docker compose up --build
```

Puis ouvrir **http://localhost:3000**. Compte de démonstration : `demo@agora.test` / `agora-demo-2026`. Compte d'administration (page **/admin**, lien depuis « Mon espace ») : `admin@agora.test` / `agora-admin-2026`.

Les données de démonstration (15 événements, 160 participants fictifs, des salles plus ou moins pleines dont une complète avec liste d'attente) sont créées automatiquement au premier lancement. Les traces des requêtes sont visibles dans Jaeger sur **http://localhost:16686**, les métriques (débit, erreurs, latence par route ; places attribuées, liste d'attente, replis des recommandations) dans Prometheus sur **http://localhost:9090**, les e-mails envoyés aux membres (aucun ne sort de la machine) dans Mailpit sur **http://localhost:8025**. Pour activer les recommandations par l'API Claude, copier `.env.example` en `.env` et renseigner `ANTHROPIC_API_KEY` ; sans clé, un algorithme local prend le relais.

Vérifier que tout répond de bout en bout : `./scripts/smoke-test.sh`. Un port déjà pris ? `EVENTS_PORT=18081 docker compose up --build` (voir `.env.example`). Les autres commandes : `make help`.

| Page d'un événement, place réservée | Espace membre |
|---|---|
| ![Page d'un événement : plan de salle avec la place du membre en jaune](docs/captures/evenement.png) | ![Espace membre : badge, places réservées, rang en liste d'attente, recommandations](docs/captures/mon-espace.png) |

## Architecture

```mermaid
flowchart LR
  B[Navigateur] -->|HTTPS<br/>cookie httpOnly| W["web<br/>Next.js 16<br/>Server Components<br/>Server Actions"]
  W -->|REST JSON| E["events<br/>Go"]
  W -->|REST JSON + JWT| M["members<br/>Go"]
  M -->|REST JSON<br/>délai 3 s| E
  M -.->|facultatif| C["API Claude"]
  M -->|places attribuées| N[["NATS JetStream"]]
  N --> O["notifications<br/>Go"]
  O -->|événement| E
  O -->|adresse du membre| M
  O -->|SMTP| X["Mailpit"]
  E --> DE[("MongoDB<br/>agora_events")]
  M --> DM[("MongoDB<br/>agora_members")]
  W & E & M -.->|traces OTLP| J["Jaeger"]
  P["Prometheus"] -.->|lit /metrics| E & M
```

| Composant | Rôle | Stack |
|---|---|---|
| [`services/events`](services/events) | Agenda : CRUD des événements, filtres « à venir » et par thème. Écriture protégée par clé d'administration. | Go 1.27, `net/http`, driver MongoDB v2 |
| [`services/members`](services/members) | Comptes, connexion (JWT, limite de tentatives), inscriptions, places et liste d'attente, recommandations. Appelle `events` en HTTP. | Go 1.27, bcrypt, golang-jwt, SDK Claude |
| [`web`](web) | Interface et BFF : appelle les services côté serveur, garde la session dans des cookies httpOnly et la rafraîchit. | Next.js 16, React 19, TypeScript, Tailwind CSS 4 |
| [`services/notifications`](services/notifications) | Prévient par e-mail un membre dont la place vient d'être attribuée depuis la liste d'attente. Lit la file, sans API ni base. | Go 1.27, nats.go, `net/smtp` |
| NATS | Garde les places attribuées depuis la liste d'attente, publiées par `members` et lues par `notifications`. | NATS 2 (JetStream) |
| Mailpit | Reçoit les e-mails en local et les affiche, sans en envoyer aucun. | Mailpit 1 |
| Jaeger | Reçoit et affiche les traces OpenTelemetry de `web`, `events` et `members`. | Jaeger 2 |
| Prometheus | Lit toutes les 15 s les métriques d'`events` et de `members` ([configuration](deploy/prometheus.yml)). | Prometheus 3 |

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
    M->>DB: ajoute la demande en liste d'attente
    M-->>W: 201, liste d'attente, rang n
  else place obtenue
    M-->>W: 201
  end
  W-->>U: page rafraîchie (refresh())
```

### Une requête suivie de bout en bout

Chaque page produit une trace qui traverse `web`, `members` et `events` jusqu'à MongoDB. Ci-dessous, « Mon espace » : `web` appelle `members`, qui rappelle `events` pour calculer les recommandations. C'est cette vue qui a révélé un appel en double sur l'accueil (le délai d'expiration des `fetch` désactivait leur déduplication), corrigé dans [`web/src/lib/events.ts`](web/src/lib/events.ts).

![Trace Jaeger de la page Mon espace : web, members, events et MongoDB](docs/captures/trace-jaeger.png)

## API

<details>
<summary><b>events</b> (port 8081)</summary>

| Méthode | Route | Description |
|---|---|---|
| GET | `/events?upcoming=true&tag=finance` | Liste triée par date |
| GET | `/events?ids=a,b,c` | Plusieurs événements en une requête (50 au plus ; un identifiant inconnu est ignoré, un identifiant mal formé renvoie 400) |
| GET | `/events/{id}` | Détail (404 si absent, 400 si identifiant invalide) |
| POST | `/events` | Création (en-tête `X-Admin-Key`) → 201 + `Location` |
| PUT | `/events/{id}` | Modification (`X-Admin-Key`) |
| DELETE | `/events/{id}` | Suppression (`X-Admin-Key`) → 204 |
| GET | `/healthz`, `/readyz` | Vivacité, disponibilité (ping MongoDB) |
| GET | `/metrics` | Métriques Prometheus |

</details>

<details>
<summary><b>members</b> (port 8082)</summary>

| Méthode | Route | Description |
|---|---|---|
| POST | `/members` | Création de compte → 201 + jetons |
| POST | `/auth/login` | Connexion → jeton d'accès et jeton de rafraîchissement (même erreur si e-mail inconnu ou mot de passe faux ; 429 après 5 échecs en 15 min) |
| POST | `/auth/refresh` | Échange un jeton de rafraîchissement contre une nouvelle session ; l'ancien ne sert plus (401 s'il est inconnu, expiré, révoqué ou déjà utilisé) |
| POST | `/auth/logout` | Révoque le jeton de rafraîchissement → 204 |
| GET | `/me` | Profil (Bearer), dont `isAdmin` : aucune route ne donne ce rôle, seule la commande `seed` crée un administrateur |
| GET / POST | `/me/registrations` | Mes places et demandes en attente (`promotedAt` si la place a été attribuée depuis la liste) / s'inscrire (`"waitlist": true` pour rejoindre la liste si complet) |
| DELETE | `/me/registrations/{eventId}` | Libérer sa place (promeut la plus ancienne demande) ou quitter la liste → 204 |
| GET | `/me/recommendations` | 3 événements suggérés, avec la raison et la source (`claude` ou `local`) |
| GET | `/events/{eventId}/seats` | Places prises et longueur de la liste d'attente |
| GET | `/seats?eventIds=a,b,c` | Occupation de plusieurs événements en une requête |
| GET | `/internal/members/{id}/contact` | Adresse e-mail et prénom d'un membre, pour un autre service (en-tête `X-Service-Key`) |
| GET | `/healthz`, `/readyz`, `/metrics` | Vivacité, disponibilité, métriques Prometheus |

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
| Unitaire | `testing`, fakes en mémoire, tests *table-driven* | Règles métier : validation, normalisation, inscription, compensation, sécurité du login, rotation et révocation des jetons de rafraîchissement |
| HTTP | `net/http/httptest` | Chaque route, chaque code de statut, aucune fuite du hash ni des erreurs internes |
| Intégration | testcontainers + `mongo:8` | Requêtes, tri, index uniques, réservation de places sous 50 requêtes concurrentes, promotion depuis la liste d'attente sous 20 retraits simultanés, un jeton de rafraîchissement présenté 20 fois en même temps ne sert qu'une fois |
| Traçage | `tracetest` d'OpenTelemetry | Nom des spans par route, reprise d'une trace entrante, spans MongoDB en succès et en erreur |
| Métriques | registre Prometheus neuf par test | Étiquette = motif de route, URL inconnues regroupées, panique comptée en 500, sondes non mesurées ; un compteur métier n'avance que si l'opération a réussi |
| File de messages | vrai serveur NATS dans le processus de test | Une annonce publiée deux fois n'est gardée qu'une fois ; publication reprise au retour de NATS ; une annonce qui échoue est représentée, la lecture reprend où elle s'était arrêtée |
| E-mails | faux serveur SMTP dans le processus de test | Accents et en-têtes corrects, un titre d'événement ne peut pas ajouter d'en-tête, refus définitif distingué d'une panne |
| Client externe | faux serveurs `httptest` | Client `events` (délais, pannes) et SDK Claude (refus, 429, JSON invalide → repli) |
| Frontend | Vitest | Plan de salle, dates et heures à la française, fichier .ics conforme, heure saisie à Luxembourg convertie en UTC (changements d'heure compris), création et modification d'un événement refusées à un membre ordinaire, salle jamais réduite sous les places réservées, protection contre les redirections ouvertes, lecture groupée des événements en un appel, session expirée rafraîchie une seule fois pour des requêtes simultanées |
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
| [008](docs/adr/008-tracage-distribue.md) | Traçage distribué avec OpenTelemetry |
| [009](docs/adr/009-liste-attente.md) | Liste d'attente et promotion automatique |
| [010](docs/adr/010-metriques-prometheus.md) | Métriques avec Prometheus |
| [011](docs/adr/011-limite-partagee-mongodb.md) | Limite de tentatives de connexion partagée dans MongoDB |
| [012](docs/adr/012-boite-envoi-nats.md) | Boîte d'envoi MongoDB et NATS JetStream pour annoncer une place attribuée |
| [013](docs/adr/013-cle-de-service.md) | Une clé partagée entre services pour lire l'adresse d'un membre |
| [014](docs/adr/014-notifications-par-e-mail.md) | Un service de notifications sans base, au moins un e-mail par place |
| [015](docs/adr/015-cle-admin-dans-web.md) | `web` vérifie le rôle et porte la clé d'administration |

## Méthode de travail

Le projet a avancé par jalons et par tickets ([docs/tickets](docs/tickets)), une branche par jalon et des commits au format *Conventional Commits*, pour reproduire un flux « du ticket à la mise en production ». Les conventions tiennent en une page : [CONTRIBUTING.md](CONTRIBUTING.md). Le déploiement sur AWS est décrit dans [docs/deploiement-aws.md](docs/deploiement-aws.md).

## Limites assumées

Ce qu'un vrai produit ajouterait, et pourquoi ce n'est pas là :

- **Révocation des jetons** : la déconnexion révoque le jeton de rafraîchissement, mais un jeton d'accès déjà émis reste valide jusqu'à 15 min. Un jeton de rafraîchissement volé et réutilisé n'est pas détecté, et le partage d'un échange entre requêtes simultanées suppose une seule instance de `web` ([ADR 005](docs/adr/005-jwt.md)).
- **Limite de tentatives** : les échecs sont dans MongoDB, donc communs à toutes les instances de `members` ([ADR 011](docs/adr/011-limite-partagee-mongodb.md)). Redis serait préférable à plusieurs milliers de connexions par seconde ; la vérification et l'enregistrement d'un échec ne sont pas atomiques (le dépassement est borné par les requêtes en vol).
- **Administration** : la page `/admin` montre l'agenda complet et l'occupation des salles aux administrateurs, et permet de créer ou de modifier un événement ; supprimer passe encore par l'API (`X-Admin-Key`, ticket 043). Une salle complète où des membres attendent ne s'agrandit pas : les places ajoutées iraient au premier venu (ticket 042). Les inscrits ne sont pas prévenus d'un changement de date ou de lieu. Une réservation faite à l'instant où l'on réduit la salle peut la dépasser, car aucun verrou ne couvre les deux services. La clé étant commune, `events` ne sait pas quel administrateur a agi ([ADR 015](docs/adr/015-cle-admin-dans-web.md)). Un administrateur se crée par la commande `seed`, pas depuis l'interface.
- **Notifications** : un membre promu depuis la liste d'attente reçoit un e-mail, en double si le service tombe juste après l'envoi. L'envoi SMTP n'a ni authentification ni chiffrement, à ajouter avant un vrai fournisseur (ticket 040), et `notifications` n'a pas encore de traces ni de métriques (ticket 041) ([ADR 014](docs/adr/014-notifications-par-e-mail.md)).
- **Alertes** : les métriques HTTP et métier sont dans Prometheus, mais aucune règle d'alerte ne les surveille encore ([ADR 010](docs/adr/010-metriques-prometheus.md), ticket 037).

## Structure

```
agora/
├── services/
│   ├── events/          cmd/ (serveur, seed) · internal/ (config, event, httpx, metrics, telemetry)
│   ├── members/         cmd/ (serveur, seed) · internal/ (auth, broker, config, eventsclient, httpx, member, metrics, recommend, telemetry)
│   └── notifications/   cmd/ (serveur) · internal/ (apiclient, broker, config, mailer, notification)
├── web/                 src/app (pages, Server Actions) · src/components · src/lib (accès API, session, formats)
├── docs/                adr/ · tickets/ · deploiement-aws.md
├── deploy/              prometheus.yml
├── scripts/             smoke-test.sh
├── docker-compose.yml
└── .github/workflows/   ci.yml
```
