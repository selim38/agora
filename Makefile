# Raccourcis pour les commandes courantes. « make » sans argument affiche l'aide.
SERVICES := events members notifications

.DEFAULT_GOAL := help

.PHONY: help up down smoke test test-integration lint web-check

help: ## Affiche cette aide
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  make %-18s %s\n", $$1, $$2}'

up: ## Construit et lance toute la plateforme (http://localhost:3000)
	docker compose up --build

down: ## Arrête la plateforme et supprime les données locales
	docker compose down --volumes

smoke: ## Vérifie qu'une plateforme lancée répond de bout en bout
	./scripts/smoke-test.sh

test: ## Tests unitaires Go et frontend
	@for s in $(SERVICES); do (cd services/$$s && go test -race ./...) || exit 1; done
	cd web && npm test

test-integration: ## Tests d'intégration Go sur un vrai MongoDB (Docker requis)
	@for s in $(SERVICES); do (cd services/$$s && go test -race -tags=integration ./...) || exit 1; done

lint: ## Linters Go et frontend
	@for s in $(SERVICES); do (cd services/$$s && golangci-lint run --build-tags=integration ./...) || exit 1; done
	cd web && npm run lint && npm run typecheck

web-check: ## Lint, types, tests et build du frontend (comme la CI)
	cd web && npm run lint && npm run typecheck && npm test && npm run build
