# 006 · API REST des événements

- **Jalon** : J1
- **Statut** : À faire
- **Dépend de** : 005

## Contrat d'API
| Méthode | Route | Succès | Erreurs |
|---|---|---|---|
| GET | `/events?upcoming=true` | 200 + liste | |
| GET | `/events/{id}` | 200 | 400 id invalide, 404 |
| POST | `/events` | 201 + événement créé | 400 validation |
| PUT | `/events/{id}` | 200 | 400, 404 |
| DELETE | `/events/{id}` | 204 | 404 |

Format d'erreur unique : `{"error": "message", "fields": {"title": "obligatoire"}}`.

## À faire
- Handlers dans `internal/event/handler.go` ; `r.PathValue("id")` pour lire l'identifiant.
- Fonctions utilitaires `writeJSON` / `writeError` pour ne pas répéter le code.
- Limiter la taille du corps (`http.MaxBytesReader`) et refuser les champs inconnus
  (`decoder.DisallowUnknownFields()`).
- Middleware de log (méthode, route, statut, durée) et de récupération de panique.
- CORS limité à l'origine du frontend (`http://localhost:3000` en local, via variable d'env).
- Tests des handlers avec `net/http/httptest` et le faux repository.

## Critères d'acceptation
- Chaque ligne du contrat a au moins un test.
- Un exemple `curl` par route dans `services/events/README.md`.

## À savoir défendre en entretien
- Pourquoi 201 et non 200 à la création ? Pourquoi 204 à la suppression ?
- Qu'est-ce qu'un middleware en Go (indice : une fonction `http.Handler → http.Handler`) ?
- Pourquoi limiter la taille du corps de requête ?
