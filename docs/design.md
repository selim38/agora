# Identité visuelle

L'interface part d'une idée : **un événement, c'est une salle et des places**. Le cœur technique du projet est la réservation atomique de places ; l'interface rend ce compteur visible.

## L'élément signature : le plan de salle
Chaque siège est une case, la scène est en haut, une allée coupe la salle en deux. Les places prises se remplissent d'abord devant et au centre, avec une part de hasard déterministe (la même salle est toujours dessinée pareil). Après une réservation, **votre place** s'allume en jaune.

- Une seule animation non déclenchée par l'utilisateur : la salle se remplit au chargement (1,2 s au plus), désactivée si le système demande de réduire les animations.
- Le plan est décoratif pour un lecteur d'écran (`aria-hidden`) ; un texte équivalent est fourni (« 49 places prises sur 60 »).
- Logique dans `web/src/lib/seating.ts`, testée avec Vitest ; rendu dans `web/src/components/seat-map.tsx`.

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

En mode sombre, la salle s'éteint et les sièges occupés restent lumineux. Contrastes vérifiés : tous les textes passent WCAG AA (de 5,4:1 à 15,5:1), le contour des sièges libres atteint 3,4:1 (seuil des éléments graphiques).

## Ce qu'on a volontairement évité
Les marqueurs habituels d'une interface générée : fond crème et serif avec accent terracotta, cartes arrondies identiques avec ombre douce, sur-titres en capitales au-dessus de chaque bloc, métadonnées enchaînées par des points médians, police monospace pour les petites étiquettes. Chaque structure visible porte une information (la date, le lieu, la jauge), aucune n'est décorative.
