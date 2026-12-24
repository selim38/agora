# 003 · Next.js comme *Backend for Frontend*, jeton en cookie httpOnly

**Statut** : acceptée

## Contexte
Le frontend doit afficher des données de deux services et gérer une session. Next.js 16 (App Router) exécute des composants et des actions côté serveur.

## Décision
- Le navigateur ne parle **qu'à Next.js**. Les Server Components appellent `events` et `members` côté serveur ; les formulaires passent par des **Server Actions**. Les URL des services sont des variables serveur (sans `NEXT_PUBLIC_`).
- Les jetons émis par `members` (accès et rafraîchissement) sont rangés dans des **cookies httpOnly**, `SameSite=Lax`, `Secure` en production. Le JavaScript du navigateur ne peut pas les lire. `proxy.ts` renouvelle la session expirée avant le rendu ([ADR 005](005-jwt.md)).
- **Cache Components** est activé : le haut des pages est prérendu (statique) et les données lues à la requête (agenda, session, recommandations) arrivent en streaming derrière des `<Suspense>`. Une section lente (LLM) ne retarde pas le reste de la page.
- Après une connexion, la redirection n'accepte que des chemins internes (pas de redirection ouverte).

## Options écartées
- **Appels directs du navigateur vers les services Go** : il faudrait exposer les services publiquement, gérer CORS, et stocker le jeton côté client (`localStorage`, exposé aux failles XSS).
- **Bibliothèque d'authentification (Auth.js…)** : utile avec des fournisseurs OAuth, superflue pour une connexion e-mail + mot de passe gérée par notre propre service.

## Conséquences
- Les services Go n'ont pas besoin de CORS et pourraient rester sur un réseau privé.
- La vérification dans l'en-tête (« Mon espace » ou « Connexion ») est optimiste : elle regarde seulement la présence du cookie. La vérification réelle a lieu dans `members` à chaque appel protégé.
- Les Server Actions sont protégées contre le CSRF par Next.js (vérification de l'origine) et par `SameSite=Lax`.
