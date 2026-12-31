# Décisions techniques (ADR)

Un ADR (*Architecture Decision Record*) consigne une décision structurante : le contexte, le choix fait, les options écartées et les conséquences. On ne réécrit pas un ADR : si la décision change, on en écrit un nouveau qui remplace l'ancien.

| # | Décision | Statut |
|---|---|---|
| [001](001-microservices-monorepo.md) | Deux microservices dans un monorepo | Acceptée |
| [002](002-go-bibliotheque-standard.md) | Go et sa bibliothèque standard, sans framework web | Acceptée |
| [003](003-nextjs-bff.md) | Next.js comme *Backend for Frontend*, jeton en cookie httpOnly | Acceptée |
| [004](004-une-base-par-service.md) | Une base par service, réservation atomique et compensation | Acceptée |
| [005](005-jwt.md) | Authentification par JWT signé HS256 | Acceptée |
| [006](006-recommandations-llm.md) | Recommandations par LLM avec repli local | Acceptée |
| [007](007-strategie-de-tests.md) | Stratégie de tests | Acceptée |
| [008](008-tracage-distribue.md) | Traçage distribué avec OpenTelemetry | Acceptée |
| [009](009-liste-attente.md) | Liste d'attente et promotion automatique | Acceptée |
| [010](010-metriques-prometheus.md) | Métriques avec Prometheus | Acceptée |
| [011](011-limite-partagee-mongodb.md) | Limite de tentatives partagée dans MongoDB | Acceptée |
| [012](012-boite-envoi-nats.md) | Boîte d'envoi MongoDB et NATS JetStream | Acceptée |
| [013](013-cle-de-service.md) | Clé partagée entre services pour lire l'adresse d'un membre | Acceptée |
| [014](014-notifications-par-e-mail.md) | Service de notifications sans base, au moins un e-mail par place | Acceptée |
| [015](015-cle-admin-dans-web.md) | `web` vérifie le rôle et porte la clé d'administration | Acceptée |
