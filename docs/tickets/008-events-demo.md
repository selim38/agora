# 008 · Données de démonstration

- **Jalon** : J1
- **Statut** : Terminé
- **Dépend de** : 006

## Contexte
Un recruteur qui lance le projet doit voir un agenda crédible tout de suite. Les données sont
**fictives** : aucune entreprise, personne ou marque réelle.

## À faire
- Commande `cmd/seed/main.go` qui insère une quinzaine d'événements si la collection est vide
  (idempotente : la relancer ne crée pas de doublons).
- Variété : petits-déjeuners, conférences, ateliers, afterworks ; villes fictives ou génériques ;
  dates relatives à aujourd'hui (certaines passées, la plupart à venir) ; tags variés.

## Critères d'acceptation
- `go run ./cmd/seed` deux fois de suite → toujours 15 événements.
- `curl localhost:8081/events?upcoming=true` renvoie des événements triés.

## À savoir défendre en entretien
- Pourquoi un seed idempotent ?
- Pourquoi des dates relatives plutôt que fixes ?
