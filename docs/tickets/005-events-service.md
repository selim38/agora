# 005 · Logique métier et tests unitaires

- **Jalon** : J1
- **Statut** : Terminé
- **Dépend de** : 004

## Contexte
La couche service porte les règles métier. Elle ne dépend que de l'interface `Repository`, qu'on
remplace dans les tests par une fausse implémentation en mémoire : tests rapides, sans Docker.

## Règles métier
- Titre obligatoire, 3 à 120 caractères.
- `EndsAt` strictement après `StartsAt`.
- `Capacity` strictement positive.
- Tags : en minuscules, sans doublons (le service normalise).
- `CreatedAt` / `UpdatedAt` posés par le service, jamais par le client.

## À faire
- `Service` avec `Create`, `Get`, `List`, `Update`, `Delete`.
- Erreur `ValidationError` qui liste les champs invalides (le handler en fera un 400 lisible).
- Horloge injectable (`now func() time.Time`) pour tester les dates sans dépendre de l'heure réelle.
- Tests **table-driven** (`[]struct{ name string; … }` + `t.Run`) couvrant chaque règle.
- Faux repository en mémoire dans un fichier `_test.go`.

## Critères d'acceptation
- `go test ./internal/event/... -race -cover` passe, couverture du service ≥ 80 %.

## À savoir défendre en entretien
- Qu'est-ce qu'un test table-driven et pourquoi est-ce l'idiome Go ?
- Différence entre un fake, un stub et un mock ? Lequel as-tu écrit ?
- Pourquoi injecter l'horloge ?
