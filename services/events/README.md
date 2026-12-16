# Service events

API REST de l'agenda. Go 1.27, `net/http`, MongoDB.

## Lancer seul

```bash
docker compose up -d mongo              # depuis la racine du dépôt
ADMIN_API_KEY=cle-locale go run ./cmd/events
go run ./cmd/seed                       # 15 événements de démonstration (idempotent)
```

| Variable | Défaut | Rôle |
|---|---|---|
| `PORT` | `8081` | Port HTTP |
| `MONGO_URI` | `mongodb://localhost:27017` | Connexion MongoDB |
| `MONGO_DB` | `agora_events` | Base |
| `ADMIN_API_KEY` | vide | Clé exigée pour écrire ; vide = écriture désactivée |

## Exemples

```bash
# Événements à venir, filtrés par thème
curl 'localhost:8081/events?upcoming=true&tag=finance'

# Détail
curl localhost:8081/events/<id>

# Plusieurs événements en un appel (50 au plus, un identifiant inconnu est ignoré)
curl 'localhost:8081/events?ids=<id1>,<id2>'

# Création (201 + en-tête Location)
curl -X POST localhost:8081/events -H 'X-Admin-Key: cle-locale' -H 'Content-Type: application/json' -d '{
  "title": "Atelier : négocier avec ses fournisseurs",
  "description": "Méthodes et cas pratiques.",
  "startsAt": "2027-02-10T08:00:00Z", "endsAt": "2027-02-10T10:00:00Z",
  "venue": "Espace Cardinal", "city": "Metz", "capacity": 30, "tags": ["pme", "stratégie"]
}'

# Modification (remplace tous les champs modifiables)
curl -X PUT localhost:8081/events/<id> -H 'X-Admin-Key: cle-locale' -H 'Content-Type: application/json' -d '{ ... }'

# Suppression (204)
curl -X DELETE localhost:8081/events/<id> -H 'X-Admin-Key: cle-locale'

# Santé
curl localhost:8081/healthz   # le processus répond
curl localhost:8081/readyz    # et MongoDB est joignable
curl localhost:8081/metrics   # métriques Prometheus (débit, erreurs, latence par route)
```

## Tests

```bash
go test -race ./...                      # unitaires, sans dépendance
go test -race -tags=integration ./...    # avec un vrai MongoDB (Docker requis)
golangci-lint run --build-tags=integration ./...
```
