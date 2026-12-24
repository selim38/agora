# 032 · Jetons d'accès de 15 min, session rafraîchie par `web`

- **Jalon** : J6
- **Statut** : En cours

## Besoin
`members` sait échanger et révoquer un jeton de rafraîchissement ([027](027-jeton-rafraichissement.md)),
mais `web` ne s'en sert pas : le jeton d'accès vit donc encore 24 h, et « Se déconnecter » efface le
cookie sans rien révoquer. `web` doit rafraîchir la session pour qu'on puisse la raccourcir.

## Critères d'acceptation
- Un jeton d'accès dure 15 min par défaut (`TOKEN_TTL`) ; un membre actif reste connecté 30 jours.
- Quand le jeton d'accès a expiré, `web` rafraîchit la session avant le rendu : la page demandée, ou
  la réservation envoyée, aboutit sans repasser par la connexion.
- Plusieurs requêtes simultanées après l'expiration n'échangent le jeton qu'une fois : aucune ne
  déconnecte le membre.
- Jeton de rafraîchissement refusé (401) : la session est effacée. `members` injoignable : elle est
  gardée, le membre la retrouve quand le service revient.
- « Se déconnecter » révoque le jeton de rafraîchissement dans `members`.
- Le test de fumée passe par `web` avec le seul cookie de rafraîchissement.

## À savoir défendre en entretien
- Pourquoi rafraîchir dans `proxy.ts` et pas dans la page qui reçoit un 401 ?
- Que se passe-t-il quand deux onglets s'ouvrent juste après l'expiration ? Et avec deux instances de `web` ?
- Après la déconnexion, que vaut encore un jeton d'accès volé ?
