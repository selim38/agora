# 022 · Traçage distribué OpenTelemetry

- **Jalon** : J5
- **Statut** : Terminé

## Objectif
Suivre une requête du rendu Next.js jusqu'à MongoDB dans Jaeger.

## Critères d'acceptation
- `@vercel/otel` côté Next.js, `otelhttp` côté Go, spans MongoDB maison.
- Jaeger dans Docker Compose ; désactivé sans collecteur.

## À savoir défendre en entretien
- Comment le contexte de trace passe-t-il d'un service à l'autre ?
- Pourquoi nommer les spans d'après le motif de route ?
