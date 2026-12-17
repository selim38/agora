# 027 · Jeton de rafraîchissement révocable (service members)

- **Jalon** : J6
- **Statut** : En cours

## Besoin
Un JWT volé reste valide 24 h et la déconnexion ne l'invalide pas : un JWT ne se révoque pas. La
réponse classique : un jeton d'accès court (15 min) et un jeton de rafraîchissement, stocké en base,
qu'on peut révoquer. Le ticket est découpé : celui-ci livre le côté `members` ; le 032 fera
rafraîchir la session par `web` et passera le jeton d'accès à 15 min.

## Critères d'acceptation
- L'inscription et la connexion renvoient aussi `refreshToken` (opaque, 256 bits aléatoires) et
  `refreshExpiresAt` (30 jours par défaut, `REFRESH_TOKEN_TTL`).
- La base ne garde que l'empreinte SHA-256 du jeton : une fuite de la base ne livre aucune session.
- `POST /auth/refresh` échange un jeton valide contre une nouvelle session. Le jeton présenté est
  consommé de façon atomique : rejoué, ou présenté deux fois en même temps, il ne sert qu'une fois.
  Jeton inconnu, expiré ou déjà utilisé : 401, même message.
- `POST /auth/logout` révoque le jeton de rafraîchissement : 204, même s'il est déjà révoqué.
- Les jetons expirés disparaissent de la base d'eux-mêmes (index TTL).

## À savoir défendre en entretien
- Pourquoi deux jetons, et pourquoi seul celui de rafraîchissement va en base ?
- Pourquoi SHA-256 suffit ici alors qu'on utilise bcrypt pour les mots de passe ?
- Que se passe-t-il si un attaquant utilise un jeton volé avant le membre ? Que faudrait-il de plus ?
