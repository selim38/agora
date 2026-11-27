# 007 · Stratégie de tests

**Statut** : acceptée

## Contexte
Les tests doivent être rapides au quotidien, prouver le comportement réel avec MongoDB, et tourner dans la CI sans configuration manuelle.

## Décision
- **Tests unitaires** sans base : le service dépend d'interfaces (`Repository`, `EventsClient`, `TokenIssuer`, `Recommender`), remplacées par des **fakes en mémoire** qui reproduisent les vraies règles (unicité, capacité). Style **table-driven**, idiomatique en Go. L'heure est injectée (`now func() time.Time`) pour des tests reproductibles.
- **Tests HTTP** avec `httptest` sur le vrai routeur : chaque route et chaque code de statut.
- **Tests d'intégration** avec **testcontainers** (`mongo:8`) derrière le build tag `integration` : `go test ./...` reste instantané, `go test -tags=integration ./...` lance les tests lourds. Un conteneur par paquet, base vidée entre chaque test. La variable `MONGO_TEST_URI` permet de viser un MongoDB déjà lancé à la place du conteneur.
- **Dépendances externes** (service `events`, API Claude) testées contre des faux serveurs `httptest` : on teste le vrai client HTTP et le vrai SDK, sans réseau ni coût.
- **Frontend** : Vitest sur les fonctions pures (dates, regroupement, sécurité des redirections) ; types et lint en CI.
- **Bout en bout** : la CI construit les images, lance `docker compose` et exécute `scripts/smoke-test.sh` (connexion, inscription, recommandations, pages).

## Options écartées
- **Mocks générés (gomock, mockery)** : les fakes écrits à la main restent lisibles et testent un comportement plutôt qu'une suite d'appels.
- **MongoDB en mémoire simulé** : ne prouve rien sur les vraies requêtes, les index ou la concurrence.
- **Tests E2E navigateur (Playwright)** : utiles, mais coûteux à maintenir pour ce périmètre ; le smoke test couvre le parcours critique.

## Conséquences
- Couverture élevée sur la logique métier et les handlers (100 % pour `events`), complétée par les tests d'intégration pour les repositories.
- Les tests d'intégration demandent Docker en local ; les runners GitHub l'ont par défaut.
