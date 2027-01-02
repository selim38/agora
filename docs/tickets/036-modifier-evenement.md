# 036 · Modifier un événement depuis /admin

- **Jalon** : J6
- **Statut** : En cours

## Besoin
Une faute dans un titre ou un changement de salle se corrige encore avec `curl` et la clé `X-Admin-Key`.
L'ancien ticket 036 est découpé en trois : ce ticket modifie un événement ; agrandir une salle complète (042)
et supprimer un événement (043) demandent d'abord de décider ce que deviennent les membres concernés.

## Critères d'acceptation
- Chaque ligne de `/admin` mène à un formulaire prérempli, aux mêmes champs que la création. Enregistrer
  sans rien changer ne change rien : ni les heures, ni un thème absent de la liste proposée.
- La Server Action revérifie le rôle, comme pour la création.
- Le nombre de places ne descend pas sous les places déjà réservées.
- Tant que des membres attendent, il ne monte pas non plus : les places ajoutées iraient au premier venu,
  devant la liste d'attente (042 lèvera cette limite).
- Si l'occupation est inconnue, rien n'est modifié.

## À savoir défendre en entretien
- `events` valide tout le reste : pourquoi la règle sur les places réservées est-elle dans `web` ?
- Que se passe-t-il si un membre réserve entre la vérification et l'enregistrement ?
- Le formulaire envoie tous les champs (`PUT`) : que se passe-t-il si deux administrateurs modifient le
  même événement ?
