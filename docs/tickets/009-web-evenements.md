# 009 · Page Next.js « Événements »

- **Jalon** : J1
- **Statut** : À faire
- **Dépend de** : 006, 008

## Contexte
Première page du frontend : l'agenda des événements à venir, rendu côté serveur.

## À faire
- Route `src/app/evenements/page.tsx` en **Server Component** : elle appelle l'API `events`
  directement depuis le serveur Next.js (pas de `useEffect`).
- URL de l'API dans une variable d'environnement serveur (`EVENTS_API_URL`), jamais en dur.
- Type `Event` en TypeScript, aligné sur le JSON de l'API, dans `src/lib/events.ts` avec la
  fonction `getUpcomingEvents()`.
- Carte par événement : titre, date et heure en français (`Intl.DateTimeFormat('fr-FR')`), lieu,
  tags. Regroupement par mois apprécié.
- États prévus : liste vide (« Aucun événement à venir ») et API indisponible (`error.tsx`).
- Page de détail `src/app/evenements/[id]/page.tsx` avec `notFound()` sur 404.
- Accessibilité : titres hiérarchisés, `<time dateTime="…">`, contrastes suffisants.

## Critères d'acceptation
- Avec le service events et le seed lancés, `/evenements` affiche les événements à venir triés.
- Service events arrêté → page d'erreur propre, pas d'écran blanc.
- `npm run lint` et `npx tsc --noEmit` passent.

## À savoir défendre en entretien
- Server Component ou Client Component : comment choisis-tu ?
- Comment Next.js met-il en cache un `fetch` côté serveur, et quel comportement as-tu choisi ici ?
- Pourquoi la variable n'est-elle pas préfixée `NEXT_PUBLIC_` ?
