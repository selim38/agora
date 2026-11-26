# 007 · Tests d'intégration avec un vrai MongoDB

- **Jalon** : J1
- **Statut** : À faire
- **Dépend de** : 004

## Contexte
Les tests unitaires ne prouvent pas que les requêtes Mongo sont correctes (tri, filtre, index,
conversion des `ObjectID`). Les tests d'intégration lancent un vrai MongoDB dans Docker.

## À faire
- Bibliothèque `testcontainers-go` avec son module MongoDB.
- Fichier `mongo_repository_integration_test.go` avec un build tag `//go:build integration` :
  `go test ./...` reste rapide, `go test -tags=integration ./...` lance les tests lourds.
- Un conteneur partagé pour tout le paquet (`TestMain`), une base vidée entre chaque test.
- Cas couverts : création puis lecture, `ErrNotFound`, tri par date, filtre « à venir »,
  mise à jour, suppression.

## Critères d'acceptation
- `go test -tags=integration -race ./...` passe avec Docker lancé.
- Le conteneur est arrêté à la fin, même si un test échoue.

## À savoir défendre en entretien
- Différence entre test unitaire et test d'intégration, et ce que chacun prouve.
- Pourquoi un build tag plutôt qu'une variable d'environnement ?
- Pourquoi pas une base Mongo « en mémoire » simulée ?
