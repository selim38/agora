# 026 · Métriques HTTP Prometheus des deux services

- **Jalon** : J6
- **Statut** : Terminé

## Besoin
Les traces disent où passe le temps d'*une* requête, pas comment va le service dans la durée : combien
de requêtes par seconde, quelle part d'erreurs, quelle latence au 95ᵉ centile. Ce sont ces trois
mesures (débit, erreurs, durée) qu'on surveille et sur lesquelles on alerte. Ce ticket pose les
métriques ; les alertes et les métriques métier viennent au ticket 031.

## Critères d'acceptation
- `events` et `members` exposent `GET /metrics` au format Prometheus.
- Chaque requête est mesurée dans l'histogramme `http_request_duration_seconds`, avec deux
  étiquettes : `route` (le motif, `GET /events/{id}`, jamais l'URL réelle) et `code` (statut HTTP).
  Son `_count` donne le débit et les erreurs. Une panique compte comme une 500.
- Une URL sans route correspondante est regroupée sous `route="unmatched"` : un robot qui essaie mille
  URL ne crée pas mille séries. `/metrics`, `/healthz` et `/readyz` ne sont pas mesurés.
- Docker Compose lance Prometheus, qui interroge les deux services (interface sur le port 9090) ;
  le test de fumée de la CI vérifie qu'il voit les deux cibles.
- Le choix de la bibliothèque est écrit dans un ADR.

## À savoir défendre en entretien
- Pourquoi l'étiquette est-elle le motif de route et pas le chemin ? Qu'est-ce que la cardinalité ?
- Pourquoi un histogramme plutôt qu'une moyenne pour la latence ?
- Pourquoi Prometheus vient-il chercher les métriques (pull) au lieu que les services les poussent ?
