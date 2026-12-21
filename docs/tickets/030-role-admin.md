# 030 · Rôle administrateur et page /admin en lecture

- **Jalon** : J6
- **Statut** : Terminé

## Besoin
Créer ou modifier un événement oblige aujourd'hui à appeler l'API de `events` avec la clé
`X-Admin-Key`. Une interface d'administration demande d'abord de savoir qui est administrateur.
L'ancien ticket 030 est découpé en trois : ce ticket pose le rôle et une page `/admin` en lecture
(l'agenda complet et l'occupation de chaque salle) ; la création (035) puis la modification et la
suppression (036) viendront ensuite.

## Critères d'acceptation
- Un membre porte un booléen `isAdmin`, rangé dans MongoDB (`omitempty` : les comptes existants se
  relisent sans migration) et exposé par `GET /me`.
- Aucune route ne permet de devenir administrateur : la création de compte refuse le champ, et
  seule la commande `seed` crée le compte `admin@agora.test`.
- `web` sert `/admin` aux seuls administrateurs (page « introuvable » pour les autres, connexion
  sans session) : tous les événements, passés compris, avec places prises et liste d'attente.
- Le README documente le compte d'administration et le nouveau champ.

## À savoir défendre en entretien
- Pourquoi un champ en base plutôt qu'une liste d'adresses dans la configuration (aucune
  vérification d'adresse e-mail : on pourrait créer le compte d'une adresse listée) ?
- Pourquoi relire le rôle par `GET /me` plutôt que de le mettre dans le JWT ?
- Pourquoi la page « introuvable » plutôt qu'un « accès refusé » pour un membre ordinaire, et
  pourquoi ce n'est pas elle qui protège la page ?
