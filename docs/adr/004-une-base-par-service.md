# 004 · Une base par service, réservation atomique et compensation

**Statut** : acceptée

## Contexte
Une inscription concerne deux services : l'événement (et sa capacité) appartient à `events`, l'inscription à `members`. Deux membres peuvent vouloir la dernière place au même moment. Une instance MongoDB seule ne propose pas de transactions multi-documents (il faut un replica set).

## Décision
- Chaque service a **sa propre base** (`agora_events`, `agora_members`) et ne lit jamais celle de l'autre. `members` ne stocke que l'identifiant de l'événement et interroge `events` en HTTP.
- `members` tient un **compteur de places** par événement (collection `seats`). La réservation est une seule opération atomique : « incrémente `taken` seulement si `taken < capacité` ». MongoDB applique les mises à jour d'un même document l'une après l'autre : deux réservations simultanées ne peuvent pas dépasser la capacité.
- Ordre des opérations : 1) insérer l'inscription (un **index unique** membre + événement refuse les doublons), 2) réserver la place, 3) si l'événement est complet, **supprimer l'inscription** (action compensatoire).
- Les règles d'unicité (e-mail, inscription) sont portées par des index uniques, pas par une lecture préalable, qui serait sujette aux accès concurrents.

## Options écartées
- **Compter les inscriptions puis insérer** : deux requêtes simultanées lisent le même nombre et passent toutes les deux.
- **Transactions MongoDB** : demandent un replica set, même en local et en CI. C'est la bonne évolution en production (voir conséquences).
- **Stocker les inscriptions dans `events`** : `events` deviendrait responsable des membres, ce qui brouille les frontières.

## Conséquences
- Le test d'intégration `TestMongoSeatsConcurrent` lance 50 réservations simultanées pour 10 places et vérifie qu'exactement 10 réussissent.
- Si le service tombe entre l'étape 1 et l'étape 2, une inscription peut exister sans place réservée. Le risque est faible et détectable ; en production, on passerait à une transaction (replica set ou MongoDB Atlas) ou à un job de réconciliation.
- Si la capacité d'un événement baisse sous le nombre d'inscrits, les inscriptions existantes sont conservées ; seules les nouvelles sont refusées.
