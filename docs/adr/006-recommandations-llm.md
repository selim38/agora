# 006 · Recommandations par LLM avec repli local

**Statut** : acceptée

## Contexte
« Mon espace » propose 3 événements au membre. Les thèmes (tags) donnent une première approximation, mais un LLM peut lire les descriptions et expliquer son choix en une phrase. Un appel à un fournisseur externe peut échouer, être lent ou coûter de l'argent.

## Décision
- Une interface `Recommender` avec deux moteurs :
  - **Local** : score par nombre de thèmes communs avec les centres d'intérêt, puis date la plus proche. Déterministe, gratuit, toujours disponible.
  - **Claude** : appel à l'API Messages (SDK Go officiel, modèle `claude-opus-5-5` par défaut, réglable par `ANTHROPIC_MODEL`) avec une **sortie JSON contrainte par un schéma**, un effort faible (tâche courte), un délai de 12 s et une seule nouvelle tentative.
- Le moteur Claude se **replie sur le moteur local** en cas d'erreur, de refus du modèle ou de réponse illisible. La page ne casse jamais à cause de l'IA, et la réponse indique sa source (`claude` ou `local`), affichée au membre.
- Le service **filtre la réponse du LLM** : seuls des événements réellement candidats (à venir, pas déjà réservés), sans doublon, 3 au maximum. On ne fait pas confiance aveuglément à une sortie de modèle.
- **Minimisation des données** : le LLM reçoit l'entreprise et les centres d'intérêt, jamais le nom ni l'e-mail. Un test le vérifie.
- Sans `ANTHROPIC_API_KEY`, le moteur local est utilisé : le projet tourne sans compte ni frais.

## Options écartées
- **Embeddings et recherche vectorielle** : pertinent pour des milliers d'événements ; ici, quelques dizaines tiennent dans un seul prompt.
- **Appel au LLM depuis Next.js** : la clé API et la logique métier resteraient côté frontend, alors que les données du membre sont dans `members`.

## Conséquences
- La section « Recommandé pour vous » est chargée dans son propre `<Suspense>` pour ne pas retarder le reste de la page.
- Pistes d'amélioration : mettre en cache les recommandations par membre (elles changent peu), mesurer leur qualité sur un jeu d'évaluation, comparer un modèle moins coûteux (Haiku) sur ce jeu.
