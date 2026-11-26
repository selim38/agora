# 013 · Docker Compose

- **Jalon** : J3
- **Statut** : Terminé

## Objectif
`docker compose up --build` lance MongoDB, les deux services, les données de démo et le frontend.

## Critères d'acceptation
- Dockerfiles multi-étapes ; images distroless non root pour Go, sortie standalone pour Next.js.
- Healthchecks et `depends_on` avec conditions (base prête, seed terminé).
- Valeurs par défaut sûres pour le local, surchargeables via `.env`.

## À savoir défendre en entretien
- Pourquoi un build multi-étapes ?
- Comment faire un healthcheck sans curl dans une image distroless ?
