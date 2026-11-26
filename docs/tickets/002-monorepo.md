# 002 · Structurer le monorepo

- **Jalon** : J0
- **Statut** : À faire

## Contexte
Un seul dépôt contient les deux services Go et le frontend. Chaque service reste **indépendant** :
son propre module Go, son propre Dockerfile, sa propre base. C'est ce qui en fait des
microservices et non un monolithe découpé en dossiers.

## Arborescence visée
```
agora/
├── services/
│   ├── events/        # module Go indépendant (go.mod)
│   └── members/       # (J2)
├── web/               # Next.js
├── docs/
│   ├── tickets/
│   └── adr/           # décisions techniques (J3)
├── .gitignore
└── .editorconfig
```

## À faire
- `services/events` : `go mod init github.com/<ton-pseudo>/agora/services/events`
- `web` : `npx create-next-app@latest web` avec TypeScript, ESLint, App Router, dossier `src/`.
  Tailwind : à toi de voir (si oui, tu sauras l'expliquer).
- `.gitignore` racine : binaires Go, `node_modules`, `.next`, `.env*` (sauf `.env.example`).
- `.editorconfig` : tabulations pour Go, 2 espaces ailleurs.
- Un commit par étape, par exemple `chore: initialise le module Go events`.

## Critères d'acceptation
- `cd web && npm run dev` affiche la page Next.js par défaut.
- `cd services/events && go build ./...` passe (même vide).
- Aucun secret ni `node_modules` dans `git status`.

## À savoir défendre en entretien
- Pourquoi un monorepo plutôt qu'un dépôt par service, pour un projet de cette taille ?
- Qu'est-ce qui rend deux services réellement indépendants ?
