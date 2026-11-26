# 011 · Inscription à un événement

- **Jalon** : J2
- **Statut** : Terminé

## Objectif
Un membre connecté s'inscrit à un événement à venir, dans la limite des places, et peut se désinscrire.

## Critères d'acceptation
- `members` vérifie l'événement auprès de `events` en HTTP (délai 3 s, 503 si indisponible).
- Réservation atomique de la place, action compensatoire si complet (ADR 004).
- 409 si déjà inscrit, complet ou passé ; 404 si événement inconnu.
- Test d'intégration : 50 réservations simultanées pour 10 places.

## À savoir défendre en entretien
- Pourquoi ne pas compter les inscriptions avant d'insérer ?
- Qu'est-ce qu'une action compensatoire ?
- Que se passe-t-il si `events` est en panne ?
