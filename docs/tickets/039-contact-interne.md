# 039 · L'adresse d'un membre, pour un service

- **Jalon** : J6
- **Statut** : En cours

## Besoin
L'annonce d'une place attribuée ne porte que des identifiants (ADR 012). Le service de notifications
(ticket 034) devra donc demander à `members` à qui écrire, or aucune route ne le permet : `GET /me`
exige le jeton du membre lui-même. Le 034 est trop gros pour un seul ticket ; celui-ci en est la
première part.

## Critères d'acceptation
- `GET /internal/members/{id}/contact` renvoie `{"email", "firstName"}` et rien d'autre du profil.
- La route exige la clé partagée `SERVICE_API_KEY` dans l'en-tête `X-Service-Key` : 401 sans clé ou
  avec une mauvaise clé. Le jeton d'un membre, même administrateur, n'y donne pas accès.
- Sans `SERVICE_API_KEY`, `members` démarre et la route refuse tout le monde.
- Membre inconnu ou identifiant mal formé : 404.
- Le test de fumée lit le contact du compte de démonstration avec la clé, et essuie un refus sans elle.

## À savoir défendre en entretien
- Pourquoi ne pas mettre l'adresse dans le message publié ?
- Pourquoi une clé partagée plutôt qu'un JWT de service ou du mTLS, et quand changer ?
- Que se passe-t-il si `SERVICE_API_KEY` est oubliée en production ?
