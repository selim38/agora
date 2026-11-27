# 008 · Traçage distribué avec OpenTelemetry

**Statut** : acceptée

## Contexte
Une page « événement » déclenche une chaîne d'appels : Next.js appelle `events` et `members`, `members` rappelle `events`, et chacun interroge MongoDB. Quand une page est lente, les journaux de chaque service ne disent pas où le temps est passé. Il faut voir la requête de bout en bout.

## Décision
- **OpenTelemetry**, le standard ouvert, avec export **OTLP** vers **Jaeger** dans Docker Compose (interface sur http://localhost:16686). Changer de backend (Grafana Tempo, Datadog, AWS X-Ray) ne demande que de changer l'adresse d'export.
- **Next.js** : `@vercel/otel` dans `src/instrumentation.ts`. Next.js crée déjà un span par rendu et par `fetch` ; on autorise la propagation de l'en-tête W3C `traceparent` vers les URL des services Go uniquement (pas vers des tiers).
- **Services Go** : `otelhttp` pour les requêtes entrantes et sortantes (client `events`, SDK Claude), et un **moniteur de commandes MongoDB écrit à la main** (`event.CommandMonitor` du pilote) qui crée un span par commande.
- Les spans HTTP portent le **motif de route** (`GET /events/{id}`) et non l'URL réelle : les requêtes d'une même route sont regroupées et les identifiants ne polluent pas les noms. Les contrôles de santé ne sont pas tracés.
- **Désactivé par défaut** : sans `OTEL_EXPORTER_OTLP_ENDPOINT`, aucun export, aucun coût.

## Options écartées
- **Instrumentation MongoDB officielle (`otelmongo`)** : pour le pilote v2, elle n'existe qu'en version non publiée (commit sans tag) qui tire aussi des préversions d'OpenTelemetry. Pour un projet qu'on veut stable, quarante lignes maison testées valent mieux qu'une dépendance non publiée.
- **Journaux corrélés seulement** (identifiant de requête dans les logs) : utile, mais ne donne ni la chronologie ni les durées.

## Conséquences
- Une trace montre en un coup d'œil : rendu Next.js → `GET /me/registrations` (members) → `GET /events/{id}` (events) → `find events` (MongoDB), avec la durée de chaque étape.
- Le paquet `telemetry` est dupliqué dans les deux services, comme `httpx` ([ADR 001](001-microservices-monorepo.md)).
- Jaeger garde les traces en mémoire : suffisant en local ; en production, un backend persistant et un échantillonnage (`OTEL_TRACES_SAMPLER`) seraient nécessaires.
