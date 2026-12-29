# Service members

Comptes, connexion (JWT), inscriptions aux événements, recommandations. Go 1.27, MongoDB, SDK Claude.

## Lancer seul

```bash
docker compose up -d mongo events        # depuis la racine du dépôt
export JWT_SECRET=$(openssl rand -hex 32)
go run ./cmd/members
go run ./cmd/seed                        # compte demo@agora.test / agora-demo-2026
```

| Variable | Défaut | Rôle |
|---|---|---|
| `PORT` | `8082` | Port HTTP |
| `MONGO_URI` | `mongodb://localhost:27017` | Connexion MongoDB |
| `MONGO_DB` | `agora_members` | Base |
| `JWT_SECRET` | obligatoire | Secret de signature, 32 caractères minimum |
| `TOKEN_TTL` | `15m` | Durée de validité d'un jeton d'accès |
| `REFRESH_TOKEN_TTL` | `720h` | Durée de validité d'un jeton de rafraîchissement |
| `EVENTS_API_URL` | `http://localhost:8081` | Service events |
| `SERVICE_API_KEY` | vide | Clé exigée des autres services sur `/internal` ; vide, ces routes refusent tout appel |
| `ANTHROPIC_API_KEY` | vide | Active les recommandations par l'API Claude |
| `ANTHROPIC_MODEL` | `claude-opus-5-5` | Modèle utilisé pour les recommandations |

## Exemples

```bash
# Connexion : récupérer un jeton
TOKEN=$(curl -s -X POST localhost:8082/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"demo@agora.test","password":"agora-demo-2026"}' | jq -r .token)

curl localhost:8082/me -H "Authorization: Bearer $TOKEN"

# S'inscrire à un événement (201 ; 409 si complet, déjà inscrit ou passé)
curl -X POST localhost:8082/me/registrations -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"eventId":"<id>"}'

curl localhost:8082/me/registrations -H "Authorization: Bearer $TOKEN"
curl -X DELETE localhost:8082/me/registrations/<id> -H "Authorization: Bearer $TOKEN"

# Recommandations (source « claude » ou « local »)
curl localhost:8082/me/recommendations -H "Authorization: Bearer $TOKEN"

# Places prises pour un événement (public)
curl localhost:8082/events/<id>/seats
```

## Organisation du code

| Paquet | Rôle |
|---|---|
| `internal/member` | Domaine : modèle, règles métier (`service.go`), MongoDB, handlers HTTP |
| `internal/auth` | Émission et vérification des JWT, middleware `RequireMember` |
| `internal/eventsclient` | Client HTTP vers le service events |
| `internal/recommend` | Moteurs de recommandation : local et Claude (avec repli) |
| `internal/metrics` | Métriques Prometheus servies sur `/metrics` (même paquet que dans events) |

## Tests

```bash
go test -race ./...
go test -race -tags=integration ./...    # Docker requis
```
