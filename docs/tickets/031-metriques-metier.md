# 031 · Métriques métier : places, liste d'attente, repli des recommandations

- **Jalon** : J6
- **Statut** : En cours

## Besoin
Les métriques HTTP ([026](026-metriques.md)) disent si `members` répond, pas s'il rend service. Une
place attribuée depuis la liste d'attente ne se voit nulle part (la requête est un simple `DELETE`
d'un autre membre), et le repli des recommandations est invisible par construction : si l'API Claude
tombe, la route répond toujours 200, avec l'algorithme local.

L'ancien ticket 031 couvrait aussi les règles d'alerte. Il est découpé : ce ticket pose les mesures,
le 037 écrira les alertes qui s'appuient dessus.

## Critères d'acceptation
- `GET /metrics` de `members` expose trois compteurs :
  - `agora_seats_assigned_total{via="reservation"|"waitlist"}`, les places obtenues ;
  - `agora_waitlist_joins_total`, les entrées en liste d'attente ;
  - `agora_claude_recommendations_total{result="ok"|"fallback"}`, les appels au moteur Claude.
- Un compteur n'avance que si l'opération a réussi : ni doublon, ni refus, ni erreur de base.
- Chaque série existe à 0 dès le démarrage ; aucune étiquette ne porte un membre ou un événement.
- La logique métier ne dépend pas de Prometheus.
- Le README et l'ADR 010 sont à jour ; le test de fumée vérifie qu'une inscription se voit.

## À savoir défendre en entretien
- Pourquoi compter dans le service métier plutôt que de déduire ces chiffres des routes HTTP ?
- Pourquoi un compteur, et pas une jauge lue dans MongoDB, alors que la base connaît les places prises ?
- Pourquoi ne pas étiqueter par événement ?
