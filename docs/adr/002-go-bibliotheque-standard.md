# 002 · Go et sa bibliothèque standard, sans framework web

**Statut** : acceptée

## Contexte
Les services exposent une dizaine de routes REST. Depuis Go 1.22, le routeur standard (`http.ServeMux`) gère les méthodes et les paramètres de chemin (`"GET /events/{id}"`, `r.PathValue("id")`).

## Décision
- `net/http` pour le serveur et le routage, `log/slog` pour des journaux JSON structurés, `encoding/json` pour le JSON.
- Middlewares écrits à la main (journal, récupération de panique, clé d'administration) : ce sont des fonctions `http.Handler → http.Handler`.
- Dépendances limitées au nécessaire : driver MongoDB officiel, bcrypt, golang-jwt, SDK Claude officiel, testcontainers (tests seulement).
- Architecture en couches par domaine : `handler` (HTTP) → `service` (règles métier) → `Repository` (interface) → `MongoRepository`.

## Options écartées
- **Gin, Echo, Fiber** : utiles pour des besoins avancés (binding, validation déclarative), mais ils masquent ce que fait le serveur et ajoutent une dépendance majeure. Le routeur standard suffit.
- **ORM ou ODM** : le driver officiel est déjà de haut niveau ; un ODM ajouterait de la magie sans gain.

## Conséquences
- Code explicite, facile à lire pour un développeur Go quel que soit son framework habituel.
- Serveurs durcis à la main : délais de lecture et d'écriture, corps limité à 1 Mo, champs JSON inconnus refusés, arrêt propre sur SIGTERM avec 10 s pour finir les requêtes en cours.
- Images Docker minuscules (binaire statique dans une image distroless sans shell).
