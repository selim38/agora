# Tickets Agora

Le projet avance ticket par ticket, comme en entreprise : un ticket = une branche = quelques petits
commits = une revue = une fusion dans `main`. À la publication sur GitHub, chaque fichier devient
une issue.

## Flux de travail

1. Choisis le prochain ticket `À faire` et passe-le `En cours` (ligne `Statut` du fichier).
2. Crée une branche : `git switch -c feat/003-events-squelette`.
3. Code par petits commits au format [Conventional Commits](https://www.conventionalcommits.org/fr/) :
   `feat(events): ajoute le endpoint /healthz`, `test(events): …`, `fix(web): …`, `docs: …`, `chore: …`.
4. Vérifie les critères d'acceptation toi-même, puis demande la revue (« relis le ticket 003 »).
5. Après la revue, tu corriges, puis tu fusionnes : `git switch main && git merge --no-ff feat/003-…`.
6. Passe le ticket `Terminé`.

Chaque ticket se termine par **« À savoir défendre en entretien »** : si tu ne sais pas répondre à
ces questions à voix haute, le ticket n'est pas fini.

## Jalons

| Jalon | Contenu | Durée |
|---|---|---|
| J0 | Mise en place (outils, monorepo, Next.js) | ½ jour |
| J1 | Service Go `events` (CRUD MongoDB, tests) + page Next.js `/evenements` | 3-4 jours |
| J2 | Service Go `members` (inscription, JWT, inscription à un événement) + pages Next.js | 4-5 jours |
| J3 | Docker Compose, CI GitHub Actions, README avec schéma et décisions | 3 jours |
| J4 | Bonus : recommandations par l'API Claude, déploiement AWS | 3-4 jours |

Le projet est terminé quand : `docker compose up` lance tout, la CI passe, les deux services sont
testés, et un recruteur comprend le projet en 2 minutes grâce au README.

## Index

| # | Ticket | Jalon | Statut |
|---|---|---|---|
| 001 | [Installer l'outillage](001-outillage.md) | J0 | À faire |
| 002 | [Structurer le monorepo](002-monorepo.md) | J0 | À faire |
| 003 | [Squelette du service events](003-events-squelette.md) | J1 | À faire |
| 004 | [Repository MongoDB des événements](004-events-repository.md) | J1 | À faire |
| 005 | [Logique métier et tests unitaires](005-events-service.md) | J1 | À faire |
| 006 | [API REST des événements](006-events-api.md) | J1 | À faire |
| 007 | [Tests d'intégration avec un vrai MongoDB](007-events-integration.md) | J1 | À faire |
| 008 | [Données de démonstration](008-events-demo.md) | J1 | À faire |
| 009 | [Page Next.js « Événements »](009-web-evenements.md) | J1 | À faire |

Les tickets J2 à J4 seront écrits à la fin de J1, en tenant compte de ce qu'on aura appris.
