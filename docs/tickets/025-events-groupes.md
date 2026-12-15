# 025 · Lecture groupée `GET /events?ids=…`

- **Jalon** : J6
- **Statut** : En cours

## Besoin
« Mon espace » affiche les événements réservés et les événements recommandés. Le service `members`
ne connaît que leurs identifiants : la page demande donc chaque événement à `events` séparément, soit
un appel HTTP et une requête MongoDB par ligne affichée (visible dans la trace Jaeger). Une lecture
groupée, sur le modèle de `GET /seats?eventIds=…`, ramène chaque section à un seul appel.

## Critères d'acceptation
- `GET /events?ids=a,b,c` renvoie les événements demandés, triés par date ; `ids` se combine avec
  `upcoming` et `tag` comme n'importe quel filtre.
- Un identifiant inconnu est simplement absent de la réponse ; un identifiant mal formé renvoie 400.
- Au-delà de 50 identifiants : 400, avec le champ `ids` en erreur.
- « Mon espace » fait un appel à `events` par section au lieu d'un par événement, et ne confond plus
  « `events` ne répond pas » avec « aucune place réservée ».
- La limite « Appels groupés » quitte le README.

## À savoir défendre en entretien
- Pourquoi un filtre de plus sur `GET /events` plutôt qu'une route `POST /events/batch` ?
- Pourquoi un identifiant inconnu est-il ignoré alors qu'un identifiant mal formé est refusé ?
- Pourquoi plafonner le nombre d'identifiants, et que fait le frontend s'il en a davantage ?
