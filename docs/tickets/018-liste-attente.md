# 018 · Liste d'attente et promotion automatique

- **Jalon** : J5
- **Statut** : Terminé

## Objectif
Quand un événement est complet, le membre rejoint une liste d'attente ; une place libérée passe à la plus ancienne demande.

## Critères d'acceptation
- Rang affiché au membre, liste quittable.
- Promotion atomique (`findOneAndDelete`), testée sous 20 appels simultanés.
- `GET /seats?eventIds=…` : occupation de toute une page en une requête.

## À savoir défendre en entretien
- Pourquoi ne pas libérer la place puis prévenir la liste ?
- Que se passe-t-il si deux membres se désinscrivent au même moment ?
