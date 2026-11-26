# 004 · Repository MongoDB des événements

- **Jalon** : J1
- **Statut** : Terminé
- **Dépend de** : 003

## Contexte
Le repository est la seule couche qui connaît MongoDB. Le reste du code parle à une **interface**,
ce qui permet de tester la logique métier sans base (ticket 005).

## Modèle `Event`
| Champ | Type Go | Remarque |
|---|---|---|
| ID | `bson.ObjectID` | `_id` en base, `id` en JSON |
| Title | `string` | obligatoire |
| Description | `string` | |
| StartsAt, EndsAt | `time.Time` | `EndsAt` après `StartsAt` |
| Venue, City | `string` | lieu |
| Capacity | `int` | > 0 |
| Tags | `[]string` | ex. `finance`, `tech`, `networking` (utiles pour les recommandations en J4) |
| CreatedAt, UpdatedAt | `time.Time` | posés par le serveur |

## À faire
- Interface `Repository` avec `Create`, `GetByID`, `List`, `Update`, `Delete` ; chaque méthode
  prend un `context.Context`.
- Implémentation `MongoRepository` avec le driver officiel v2 (`go.mongodb.org/mongo-driver/v2`).
- `List` trie par `startsAt` croissant et accepte un filtre « à venir seulement ».
- Index sur `startsAt`, créé au démarrage.
- Erreur métier `ErrNotFound` exportée : le handler la traduira en 404 sans connaître Mongo.

## Critères d'acceptation
- Le paquet compile et `golangci-lint run` ne signale rien.
- Aucun type du driver Mongo n'apparaît dans la signature de l'interface `Repository`
  (hors `bson.ObjectID` si tu le choisis : à justifier).

## À savoir défendre en entretien
- Pourquoi une interface ici, et pourquoi la définir côté consommateur en Go ?
- Pourquoi un index sur `startsAt` ?
- Comment transformes-tu `mongo.ErrNoDocuments` en `ErrNotFound`, et pourquoi (indice : `errors.Is`) ?
