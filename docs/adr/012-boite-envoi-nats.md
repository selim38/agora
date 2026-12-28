# 012 · Boîte d'envoi MongoDB et NATS JetStream

**Statut** : acceptée · complète [ADR 009](009-liste-attente.md)

## Contexte
Un service de notifications (ticket 034) doit savoir qu'une place a été attribuée depuis la liste d'attente. Publier dans une file juste après l'écriture en base laisse un trou : si `members` tombe entre les deux, ou si la file est en panne, le membre est promu et personne ne l'annonce jamais. Le remède habituel, la boîte d'envoi (*transactional outbox*), écrit le message dans une seconde collection, dans la même transaction ; notre MongoDB est une instance seule, sans transaction ([ADR 004](004-une-base-par-service.md)).

## Décision
- **La boîte d'envoi est un champ de l'inscription** : une promotion est insérée avec `unpublished: true`. MongoDB écrit un document en entier ou pas du tout, donc l'inscription et son annonce sont atomiques sans transaction. Un index partiel ne contient que les annonces en attente.
- **Un relais dans `members`** lit ces inscriptions toutes les 2 s, les publie, puis retire le champ. La désinscription qui provoque la promotion n'attend pas la file.
- **NATS JetStream** reçoit `{memberId, eventId, assignedAt}` sur `agora.seat.assigned` et le garde 7 jours sur disque. Aucune donnée personnelle ne quitte `members`.
- **Au moins une fois** : on publie avant de marquer, donc un arrêt entre les deux republie. Chaque message porte un identifiant stable (membre, événement, date) ; JetStream écarte un doublon reçu dans les 2 minutes.

## Options écartées
- **Une collection `outbox`** : plus classique, mais il faut une transaction, donc un replica set, pour un seul type de message.
- **Change streams de MongoDB** : demandent aussi un replica set.
- **Kafka** : fait pour des volumes et des relectures sans rapport avec quelques promotions par jour. **SQS** : pas de service à exploiter, mais rien à lancer en local sans émulateur.
- **Appeler le service de notifications en HTTP** : sa panne deviendrait celle de `members`.

## Conséquences
- Un consommateur doit supporter les doublons : si `members` redémarre plus de 2 minutes après avoir publié sans marquer, JetStream laisse passer la seconde annonce.
- Une place rendue avant le passage du relais n'est pas annoncée : l'inscription disparaît avec son annonce, ce qui est le résultat voulu.
- Le trou entre le retrait de la liste d'attente et l'inscription (ADR 009) demeure : il est en amont de la boîte d'envoi.
- Les tests lancent un vrai serveur NATS dans leur processus (`nats-server` est écrit en Go) : une dépendance de test de plus, mais ils tournent sans Docker.
- Sans `NATS_URL`, `members` fonctionne et les annonces s'accumulent dans la base.
