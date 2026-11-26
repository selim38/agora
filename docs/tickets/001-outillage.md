# 001 · Installer l'outillage

- **Jalon** : J0
- **Statut** : Terminé

## Contexte
Go n'est pas installé sur la machine. Node 24 et Docker le sont déjà.

## À faire
- Installer Go (dernière version stable) : `brew install go`
- Installer le linter Go : `brew install golangci-lint`
- Installer la CLI GitHub (servira en J3 pour les issues et la CI) : `brew install gh`
- Faire le [Tour of Go](https://go.dev/tour/) jusqu'à « Methods and interfaces » inclus (2-3 h).
  C'est l'investissement le plus rentable du projet.

## Critères d'acceptation
- `go version`, `golangci-lint --version` et `docker compose version` répondent.

## À savoir défendre en entretien
- Qu'est-ce qu'une interface en Go et pourquoi dit-on qu'elle est « implicite » ?
- Comment Go gère-t-il les erreurs, et pourquoi pas d'exceptions ?
