# 035 · Créer un événement depuis /admin

- **Jalon** : J6
- **Statut** : En cours

## Besoin
Un administrateur voit l'agenda dans `/admin`, mais pour y ajouter un événement il doit appeler l'API de
`events` avec `curl` et la clé `X-Admin-Key`. L'équipe qui tient l'agenda n'a ni l'un ni l'autre.

## Critères d'acceptation
- `/admin` mène à un formulaire : titre, description, début, fin, lieu, ville, places, thèmes.
- La Server Action revérifie le rôle avant d'appeler `events` : un membre ordinaire qui l'appelle
  directement ne crée rien.
- La clé reste sur le serveur `web`. Absente ou refusée, l'administrateur lit que la configuration est en
  cause, pas sa saisie.
- Les dates saisies sont à l'heure de Luxembourg, été comme hiver, quel que soit le fuseau du serveur.
- Les règles de validation restent dans `events` : ses erreurs s'affichent sous les champs, sans perdre la
  saisie.
- Une fois l'événement créé, on arrive sur sa page.

## À savoir défendre en entretien
- La page est déjà réservée aux administrateurs : pourquoi revérifier le rôle dans l'action ?
- Pourquoi `web` porte-t-il la clé, plutôt que de laisser `events` lire le rôle dans le jeton du membre ?
- « 18 h 30 » saisi en juillet et en janvier : que stocke-t-on, et que se passe-t-il la nuit du changement
  d'heure ?
