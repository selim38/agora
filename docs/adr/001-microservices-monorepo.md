# 001 · Deux microservices dans un monorepo

**Statut** : acceptée

## Contexte
La plateforme a deux domaines qui évoluent à des rythmes différents : l'agenda (géré par l'équipe éditoriale) et les membres (comptes, inscriptions). Le projet doit aussi montrer la conception d'une architecture en microservices, avec une équipe d'une personne.

## Décision
- Deux services Go : `events` et `members`. Chacun a son propre module Go, son Dockerfile, sa base et sa configuration. Ils communiquent uniquement par HTTP/JSON.
- Un seul dépôt Git (monorepo) qui contient aussi le frontend, la CI et la documentation.
- Le petit paquet `httpx` (réponses JSON, middlewares) est **dupliqué** dans chaque service plutôt que partagé.

## Options écartées
- **Monolithe** : plus simple, et probablement le bon choix pour un vrai produit de cette taille. Écarté ici parce que l'objectif est justement de pratiquer les frontières entre services.
- **Un dépôt par service** : versionnement indépendant, mais beaucoup de friction (CI ×3, changements coordonnés en plusieurs PR) pour une personne.
- **Module Go partagé** pour `httpx` : il couplerait les mises à jour des deux services. 150 lignes dupliquées coûtent moins cher qu'un couplage.

## Conséquences
- On peut déployer, faire évoluer et dimensionner `events` sans toucher à `members`.
- `members` dépend de la disponibilité de `events` pour inscrire un membre : appel avec un délai de 3 s, et erreur 503 claire si `events` ne répond pas.
- Une modification transverse (format d'erreur commun) doit être reportée dans les deux services.
