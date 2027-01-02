# 015 · `web` vérifie le rôle et porte la clé d'administration

**Statut** : acceptée · complète [ADR 003](003-nextjs-bff.md)

## Contexte
Le service `events` protège l'écriture par une clé (`X-Admin-Key`). Le rôle d'administrateur, lui, est rangé dans `members`. Pour créer un événement depuis `/admin`, il faut relier les deux.

## Décision
- **La Server Action relit le rôle par `GET /me`, puis appelle `events` avec la clé.** `events` ne change pas et ignore toujours qui sont les membres.
- **Le contrôle est dans l'action**, pas seulement dans la page : une Server Action s'appelle par un simple `POST`.
- **La clé est une variable serveur de `web`** (sans `NEXT_PUBLIC_`), jamais envoyée au navigateur.
- **La validation reste dans `events`** : `web` affiche ses erreurs sous les champs, sans recopier les règles.

## Options écartées
- **`events` vérifie le JWT du membre** : le jeton est signé en HS256, il faudrait donc confier à `events` le secret qui permet d'en fabriquer. Il ne contient pas non plus le rôle, exprès : un rôle retiré doit prendre effet tout de suite.
- **`events` interroge `members`** : `members` appelle déjà `events` ; les deux services dépendraient l'un de l'autre.

## Conséquences
- Une règle qui croise l'agenda et les inscriptions se vérifie dans `web`, qui lit déjà les deux : ne pas réduire une salle sous les places réservées (ticket 036). Elle ne protège pas d'un appel direct à `events` avec la clé.
- `web` devient un composant de confiance : qui lit ses variables d'environnement peut modifier l'agenda.
- `events` ne sait pas quel administrateur a agi. Un journal d'audit demanderait de lui transmettre l'identifiant du membre.
- Changer la clé oblige à redéployer `events` et `web` ensemble.
