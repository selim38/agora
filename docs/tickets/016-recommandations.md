# 016 · Recommandations par l'API Claude

- **Jalon** : J4
- **Statut** : Terminé

## Objectif
Trois événements suggérés au membre, avec une raison, par LLM si une clé est configurée, sinon par un algorithme local.

## Critères d'acceptation
- Sortie JSON contrainte par un schéma, réponse filtrée côté service.
- Repli automatique sur le moteur local (erreur, refus, JSON invalide).
- Ni nom ni e-mail envoyés au fournisseur (testé).
- Section chargée dans son propre Suspense.

## À savoir défendre en entretien
- Pourquoi ne pas faire confiance à la sortie du modèle ?
- Comment le projet reste-t-il utilisable sans clé API ?
