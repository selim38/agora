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
| J5 | Approfondissement : liste d'attente, sécurité, traçage, identité visuelle | 3 jours |
| J6 | Lever les [limites assumées](../../README.md#limites-assumées) du README, une par ticket | en continu |

Le projet est terminé quand : `docker compose up` lance tout, la CI passe, les deux services sont
testés, et un recruteur comprend le projet en 2 minutes grâce au README.

## Index

| # | Ticket | Jalon | Statut |
|---|---|---|---|
| 001 | [Installer l'outillage](001-outillage.md) | J0 | Terminé |
| 002 | [Structurer le monorepo](002-monorepo.md) | J0 | Terminé |
| 003 | [Squelette du service events](003-events-squelette.md) | J1 | Terminé |
| 004 | [Repository MongoDB des événements](004-events-repository.md) | J1 | Terminé |
| 005 | [Logique métier et tests unitaires](005-events-service.md) | J1 | Terminé |
| 006 | [API REST des événements](006-events-api.md) | J1 | Terminé |
| 007 | [Tests d'intégration avec un vrai MongoDB](007-events-integration.md) | J1 | Terminé |
| 008 | [Données de démonstration](008-events-demo.md) | J1 | Terminé |
| 009 | [Page Next.js « Événements »](009-web-evenements.md) | J1 | Terminé |
| 010 | [Comptes et connexion](010-members-auth.md) | J2 | Terminé |
| 011 | [Inscription à un événement](011-members-inscriptions.md) | J2 | Terminé |
| 012 | [Pages Inscription, Connexion et Mon espace](012-web-compte.md) | J2 | Terminé |
| 013 | [Docker Compose](013-docker-compose.md) | J3 | Terminé |
| 014 | [CI GitHub Actions](014-ci.md) | J3 | Terminé |
| 015 | [README et décisions techniques](015-readme-adr.md) | J3 | Terminé |
| 016 | [Recommandations par l'API Claude](016-recommandations.md) | J4 | Terminé |
| 017 | [Déploiement AWS](017-aws.md) | J4 | À faire |
| 018 | [Liste d'attente et promotion automatique](018-liste-attente.md) | J5 | Terminé |
| 019 | [Limite de tentatives de connexion](019-limite-connexion.md) | J5 | Terminé |
| 020 | [Refonte visuelle : le plan de salle](020-refonte-visuelle.md) | J5 | Terminé |
| 021 | [Export vers l'agenda (.ics)](021-export-ics.md) | J5 | Terminé |
| 022 | [Traçage distribué OpenTelemetry](022-tracage.md) | J5 | Terminé |
| 023 | [Données de démonstration réalistes](023-demo.md) | J5 | Terminé |
| 024 | Conventions communes à mes trois projets ([CONTRIBUTING](../../CONTRIBUTING.md)) | J6 | Terminé |
| 025 | [Lecture groupée `GET /events?ids=…` pour « Mon espace »](025-events-groupes.md) | J6 | Terminé |
| 026 | [Métriques HTTP Prometheus des deux services](026-metriques.md) | J6 | Terminé |
| 027 | [Jeton de rafraîchissement révocable (service members)](027-jeton-rafraichissement.md) | J6 | Terminé |
| 028 | [Le membre promu voit qu'une place lui a été attribuée](028-place-attribuee.md) | J6 | Terminé |
| 029 | [Limite de tentatives partagée entre instances (MongoDB)](029-limite-partagee.md) | J6 | Terminé |
| 030 | [Rôle administrateur et page /admin en lecture](030-role-admin.md) | J6 | Terminé |
| 031 | [Métriques métier : places, liste d'attente, repli des recommandations](031-metriques-metier.md) | J6 | Terminé |
| 032 | [Jetons d'accès de 15 min, session rafraîchie par `web`](032-session-courte.md) | J6 | Terminé |
| 033 | [Publier « place attribuée » dans une file (boîte d'envoi MongoDB, NATS)](033-place-attribuee-file.md) | J6 | Terminé |
| 034 | [Service de notifications : prévenir par e-mail le membre promu](034-notifications.md) | J6 | Terminé |
| 035 | [Administration : créer un événement depuis `/admin`](035-creer-evenement.md) | J6 | Terminé |
| 036 | [Administration : modifier un événement](036-modifier-evenement.md) | J6 | En cours |
| 037 | Règles d'alerte Prometheus, testées par `promtool` (service muet, erreurs, latence, repli des recommandations) | J6 | À faire |
| 038 | `make check` : la commande annoncée par CONTRIBUTING n'existe pas dans le Makefile | J6 | À faire |
| 039 | [Route interne : l'adresse d'un membre, pour un service qui présente sa clé](039-contact-interne.md) | J6 | Terminé |
| 040 | E-mails : authentification et chiffrement SMTP, pour un vrai fournisseur | J6 | À faire |
| 041 | Traces et métriques de `notifications` : suivre une place, de la désinscription à l'e-mail | J6 | À faire |
| 042 | Agrandir une salle complète : attribuer les places ajoutées à la liste d'attente | J6 | À faire |
| 043 | Administration : supprimer un événement (que deviennent les inscrits ?) | J6 | À faire |

Le détail d'un ticket J6 est écrit dans `NNN-nom.md` au moment où il passe « En cours ».
