# 009 · Liste d'attente et promotion automatique

**Statut** : acceptée · complète [ADR 004](004-une-base-par-service.md)

## Contexte
Un événement complet renvoyait simplement « complet ». Or des places se libèrent souvent la veille. Il faut que la place libérée revienne automatiquement à quelqu'un qui l'attendait, sans double attribution quand plusieurs désinscriptions arrivent en même temps.

## Décision
- Collection `waitlist` dans la base de `members` : une demande par membre et par événement (**index unique**), triée par date d'arrivée (index `eventId, joinedAt`).
- Quand l'événement est complet, `POST /me/registrations` avec `"waitlist": true` place le membre en liste d'attente et renvoie son **rang**.
- À une désinscription confirmée, le service **ne libère pas la place** : il retire la plus ancienne demande avec `findOneAndDelete` trié par `joinedAt`, puis l'inscrit. Le compteur de places ne bouge pas. Si la liste est vide, la place est libérée.
- `findOneAndDelete` est **atomique** : deux désinscriptions simultanées reçoivent deux demandes différentes. Le test d'intégration `TestMongoPopWaitlistConcurrent` lance 20 retraits simultanés sur 10 demandes : chaque membre est promu une seule fois.
- `GET /seats?eventIds=…` renvoie places prises et longueur de la liste d'attente pour toute une page d'agenda en **une requête** (deux requêtes MongoDB au total), au lieu d'un appel par événement.

## Options écartées
- **Libérer la place puis notifier la liste** : la place peut être prise par un autre membre entre-temps, et la personne en attente ne l'aurait jamais.
- **Tâche planifiée qui promeut périodiquement** : délai inutile, et une infrastructure de plus.

## Conséquences
- Si le service tombe entre le retrait de la demande et l'inscription, la demande est perdue et la place reste comptée comme prise (jamais de surréservation). Comme pour l'ADR 004, une transaction (replica set) supprimerait ce cas.
- L'inscription obtenue par promotion garde sa date (`promotedAt`) : « Mon espace » l'affiche, et c'est le fait qu'un service de notifications publiera. Le membre promu n'est pas encore prévenu : la suite naturelle est un événement « place attribuée » publié dans une file (SQS, NATS) et consommé par un service de notifications.
