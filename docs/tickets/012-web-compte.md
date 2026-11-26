# 012 · Pages Inscription, Connexion et Mon espace

- **Jalon** : J2
- **Statut** : Terminé

## Objectif
Côté Next.js : formulaires avec Server Actions, session en cookie httpOnly, espace membre.

## Critères d'acceptation
- Erreurs de validation affichées champ par champ (`useActionState`).
- Redirection après connexion limitée aux chemins internes.
- Bloc d'inscription sur la page événement : places restantes, bouton adapté.
- « Mon espace » : inscriptions, désinscription, déconnexion.

## À savoir défendre en entretien
- Pourquoi un cookie httpOnly plutôt que localStorage ?
- Qu'est-ce qu'une Server Action et comment est-elle protégée du CSRF ?
- Qu'est-ce qu'une redirection ouverte ?
