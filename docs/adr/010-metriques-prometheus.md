# 010 · Métriques avec Prometheus

**Statut** : acceptée

## Contexte
Les traces ([ADR 008](008-tracage-distribue.md)) expliquent une requête lente, mais ne disent pas si le service va bien : débit, taux d'erreurs, latence au 95ᵉ centile. Ces trois mesures se lisent sur des séries temporelles, et c'est sur elles qu'on pose des alertes.

## Décision
- **Prometheus**, le standard de fait : chaque service expose `GET /metrics` et Prometheus vient les lire toutes les 15 s (modèle *pull*). Un service qui ne répond plus se voit tout de suite (`up == 0`), sans qu'il ait à savoir où envoyer quoi que ce soit.
- **Bibliothèque officielle `prometheus/client_golang`** avec un registre explicite par service (pas le registre global), plus les métriques du runtime Go et du processus.
- **Une seule métrique HTTP, l'histogramme `http_request_duration_seconds{route, code}`** : son `_count` donne le débit, filtré sur `code=~"5.."` les erreurs, et ses seaux les centiles. Un compteur séparé dirait la même chose deux fois.
- **L'étiquette `route` est le motif** (`GET /events/{id}`), jamais l'URL : chaque valeur d'étiquette crée une série en mémoire. Une URL sans route devient `unmatched`. Mêmes règles que les noms de spans.
- **Les faits métier sont des compteurs tenus par `members`** : places attribuées (réservation ou liste d'attente), entrées en liste d'attente, demandes à Claude et replis. Les routes HTTP ne les montrent pas : une promotion est l'effet du `DELETE` d'un autre membre, un repli répond 200. Le code métier appelle une petite interface et ignore Prometheus. Pas d'étiquette par événement ou par membre, pour la même raison de cardinalité.

## Options écartées
- **Métriques OpenTelemetry** : cohérent avec les traces, mais il faut soit un collecteur OTLP de plus dans Compose, soit l'exportateur Prometheus d'OpenTelemetry, qui s'appuie lui-même sur `client_golang`. Deux couches pour le même résultat.
- **Format texte écrit à la main** : possible pour un compteur, pas raisonnable pour des histogrammes concurrents. La bibliothèque standard Go n'a rien d'équivalent.

## Conséquences
- `docker compose up` lance Prometheus (http://localhost:9090), configuré par [`deploy/prometheus.yml`](../../deploy/prometheus.yml).
- Le paquet `metrics` est dupliqué dans les deux services, comme `httpx` et `telemetry` ([ADR 001](001-microservices-monorepo.md)).
- `/metrics` est servi sur le port de l'API : en production, le répartiteur de charge ne doit pas le publier.
- Un compteur mesure un rythme et repart de zéro avec l'instance : le nombre exact de places prises se lit dans MongoDB (`GET /seats`), pas dans Prometheus.
- Les règles d'alerte restent à écrire (ticket 037).
