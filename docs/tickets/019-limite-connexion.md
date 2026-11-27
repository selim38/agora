# 019 · Limite de tentatives de connexion

- **Jalon** : J5
- **Statut** : Terminé

## Objectif
Bloquer un compte après 5 échecs de connexion en 15 minutes.

## Critères d'acceptation
- Limite par adresse e-mail (les requêtes arrivent toutes du BFF).
- Réponse 429 avec `Retry-After`, message clair dans l'interface.
- Fenêtre glissante en mémoire, bornée.

## À savoir défendre en entretien
- Pourquoi par e-mail et pas par adresse IP ici ?
- Que faudrait-il changer avec plusieurs instances du service ?
