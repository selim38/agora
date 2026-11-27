# Identité visuelle

L'interface part d'une idée : **un événement, c'est une salle et des places**. Le cœur technique du projet est la réservation atomique de places ; l'interface rend ce compteur visible.

## L'élément signature : le plan de salle
Chaque siège est une case, la scène est en haut, une allée coupe la salle en deux. Les places prises se remplissent d'abord devant et au centre, avec une part de hasard déterministe (la même salle est toujours dessinée pareil). Après une réservation, **votre place** s'allume en jaune.

- Une seule animation non déclenchée par l'utilisateur : la salle se remplit au chargement (1,2 s au plus), désactivée si le système demande de réduire les animations.
- Le plan est décoratif pour un lecteur d'écran (`aria-hidden`) ; un texte équivalent est fourni (« 49 places prises sur 60 »).
- Logique dans `web/src/lib/seating.ts`, testée avec Vitest ; rendu dans `web/src/components/seat-map.tsx`.

## Le bandeau, puis le programme
Un fond uni sur toute la page n'avait pas de caractère. Chaque page commence donc par un **bandeau outremer pleine largeur**, comme l'affiche d'un événement : navigation, titre de la page et, sur l'accueil, le plan de salle lui-même (sièges pris en blanc, votre place en jaune). La suite de la page, le « programme », reste sur le gris-bleu de la salle ; le pied de page ferme sur une bande bleu nuit.

- Les cartes importantes sont **posées à cheval** sur le bas du bandeau : panneau de réservation, formulaires de connexion et d'inscription, badge du membre. Le badge pend d'un **cordon jaune** (la couleur de « votre place ») qui monte dans le bandeau.
- Aucune variante de composant n'a été écrite pour le bandeau : les jetons de couleur y prennent d'autres valeurs (`.sur-bandeau`), et `.hors-bandeau` rétablit les valeurs de base pour une carte à cheval. Le plan de salle, les boutons et les filtres s'adaptent seuls.
- Code : `web/src/components/bandeau.tsx` et `web/src/app/globals.css`.

## Typographie
Une seule famille variable, **Archivo**, dont on fait varier la **largeur** (axe `wdth`) au lieu d'ajouter une seconde police : étendue (125) pour les titres, condensée (68) pour les dates de l'agenda, comme sur un programme imprimé. Heures écrites à la française : « 9 h 30 ».

## Couleurs
| Jeton | Clair | Sombre | Rôle |
|---|---|---|---|
| `salle` | `#e9edf3` | `#0b1230` | fond, gris-bleu de salle de conférence |
| `encre` | `#101935` | `#e8ecf7` | texte, sièges pris |
| `outremer` | `#2b30d9` | `#9095ff` | actions |
| `signal` | `#ffc21a` | `#ffc21a` | votre place |
| `complet` | `#b8322a` | `#ff8a7d` | salle pleine |
| `bandeau` | `#2b30d9` | `#2329b5` | haut de chaque page |
| `bandeau-brume` | `#cdd0ff` | `#cdd0ff` | texte secondaire sur le bandeau |
| `bandeau-siege` | `#a9adff` | `#9599f0` | siège libre sur le bandeau |
| `pied` | `#101935` | `#050816` | pied de page |

En mode sombre, la salle s'éteint et les sièges occupés restent lumineux. Contrastes vérifiés : tous les textes passent WCAG AA (de 5,4:1 à 15,5:1 sur la salle, de 5,6:1 à 9,6:1 sur le bandeau), le contour des sièges libres atteint 3,4:1 sur papier et 3,9:1 sur le bandeau (seuil des éléments graphiques : 3:1).

## Ce qu'on a volontairement évité
Les marqueurs habituels d'une interface générée : fond crème et serif avec accent terracotta, cartes arrondies identiques avec ombre douce, sur-titres en capitales au-dessus de chaque bloc, métadonnées enchaînées par des points médians, police monospace pour les petites étiquettes. Chaque structure visible porte une information (la date, le lieu, la jauge), aucune n'est décorative.
