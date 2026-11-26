# 003 · Squelette du service events

- **Jalon** : J1
- **Statut** : À faire
- **Dépend de** : 002

## Contexte
Avant la moindre fonctionnalité, le service doit démarrer, lire sa configuration, répondre à un
contrôle de santé et s'arrêter proprement. C'est ce qu'on attend de tout service en production.

## Structure proposée
```
services/events/
├── cmd/events/main.go       # point d'entrée : config, connexion, serveur, arrêt
└── internal/
    ├── config/              # lecture des variables d'environnement
    └── event/               # le domaine : modèle, service, repository, handlers
```
`internal/` empêche tout autre module d'importer ces paquets : c'est une règle du compilateur Go.

## À faire
- Configuration par variables d'environnement : `PORT` (défaut 8081), `MONGO_URI`, `MONGO_DB`.
- Serveur `net/http` de la bibliothèque standard, avec le routage par méthode de Go 1.22+
  (`mux.HandleFunc("GET /healthz", …)`). Pas de framework : c'est un choix à savoir justifier.
- `GET /healthz` répond `200 {"status":"ok"}`.
- Arrêt propre : sur `SIGINT`/`SIGTERM`, `server.Shutdown(ctx)` avec un délai (indice :
  `signal.NotifyContext`).
- Logs structurés avec `log/slog` (format JSON).

## Critères d'acceptation
- `go run ./cmd/events` puis `curl localhost:8081/healthz` → `{"status":"ok"}`.
- Ctrl+C affiche un log d'arrêt et le processus sort sans erreur.

## À savoir défendre en entretien
- Pourquoi la bibliothèque standard plutôt que Gin ou Echo ?
- Que se passe-t-il pour les requêtes en cours lors d'un `Shutdown` ?
- À quoi sert `context.Context` ?
