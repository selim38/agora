# 011 · Limite de tentatives partagée dans MongoDB

**Statut** : acceptée

## Contexte
La limite de tentatives de connexion (5 échecs en 15 minutes par e-mail) était une table en mémoire : chaque instance de `members` avait la sienne. Derrière un répartiteur de charge, `N` instances laissent passer `5 × N` essais, et l'attaquant n'a qu'à continuer jusqu'à tomber sur la bonne.

## Décision
- Les échecs sont des documents `{key, at}` dans la collection `login_failures` de la base de `members`. Toutes les instances la lisent : la limite est commune.
- `Allow` lit les échecs récents de la clé (`at` dans la fenêtre), `Fail` en insère un, `Reset` supprime ceux de la clé.
- Un index TTL sur `at` fait supprimer les échecs par MongoDB à la fin de la fenêtre. Son moniteur ne passe qu'une fois par minute : `Allow` filtre donc aussi sur la date, le TTL ne sert qu'à borner la taille de la collection.
- La limite illisible refuse la connexion (échec fermé) ; un échec impossible à écrire est journalisé et ne change pas la réponse.

## Options écartées
- **Redis** : le choix classique (compteurs atomiques `INCR` + `EXPIRE`). Mais c'est un service de plus à lancer, surveiller et sécuriser, et une dépendance Go, pour une écriture par échec de connexion. MongoDB est déjà là.
- **Limite au niveau de la passerelle** (comme le suggérait l'ADR 005) : elle verrait l'adresse IP du serveur Next.js, pas le compte visé ([voir `Login`](../../services/members/internal/member/service.go)).

## Conséquences
- Chaque tentative de connexion coûte une lecture indexée, et chaque échec une écriture. Sans problème à l'échelle d'une plateforme d'événements ; à plusieurs milliers de connexions par seconde, Redis redeviendrait le bon outil (le `LoginLimiter` du service est une interface : on n'y change qu'une implémentation).
- `Allow` puis `Fail` ne sont pas atomiques : des requêtes simultanées peuvent dépasser la limite du nombre de requêtes en vol. Un compteur atomique aurait le même défaut tant que la vérification et l'incrément sont deux appels.
- Les adresses e-mail visées sont conservées au plus 15 minutes dans `login_failures`, y compris celles qui n'ont pas de compte.
