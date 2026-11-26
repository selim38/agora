# 010 · Comptes et connexion

- **Jalon** : J2
- **Statut** : Terminé

## Objectif
Créer un compte (e-mail, mot de passe, profil, centres d'intérêt) et se connecter. Jeton JWT en retour.

## Critères d'acceptation
- `POST /members` → 201 + jeton ; `POST /auth/login` → 200 + jeton.
- Mots de passe hashés avec bcrypt ; 10 caractères minimum, 72 octets maximum.
- E-mail unique garanti par un index unique (ADR 004).
- Même message d'erreur si l'e-mail est inconnu ou le mot de passe faux (ADR 005).

## À savoir défendre en entretien
- Pourquoi bcrypt et pas SHA-256 ?
- Que contient un JWT et qui peut le lire ?
- Comment empêcher de deviner quels e-mails ont un compte ?
