# 029 · Limite de tentatives partagée entre instances

- **Jalon** : J6
- **Statut** : En cours

## Besoin
La limite de tentatives de connexion (5 échecs en 15 minutes par adresse e-mail) vit dans la
mémoire du processus. Avec deux instances de `members` derrière un répartiteur de charge, un
attaquant obtient 5 essais par instance : la limite se contourne en multipliant les instances.
Le ticket d'origine proposait Redis. Or `members` a déjà MongoDB, et une limite de connexion
écrit peu (un échec = une écriture) : on stocke les échecs dans MongoDB, sans service ni
dépendance de plus ([ADR 011](../adr/011-limite-partagee-mongodb.md)).

## Critères d'acceptation
- Les échecs sont des documents `{key, at}` dans MongoDB : deux limiteurs branchés sur la même
  base (deux instances) voient les échecs l'un de l'autre.
- Même comportement qu'avant : blocage au 5e échec, délai d'attente exact, remise à zéro après une
  connexion réussie, autres adresses non touchées.
- Un index TTL fait supprimer les échecs sortis de la fenêtre par MongoDB.
- Si MongoDB ne répond pas à `Allow`, la connexion échoue (elle ne passe pas sans limite) ; si
  l'enregistrement d'un échec échoue, c'est journalisé et la réponse reste « identifiants invalides ».
- Le limiteur en mémoire disparaît ; le README et l'ADR disent la vérité.

## À savoir défendre en entretien
- Pourquoi MongoDB plutôt que Redis ici, et à partir de quel débit ce choix ne tiendrait plus ?
- Pourquoi filtrer sur la date dans la requête alors qu'un index TTL supprime déjà les vieux échecs ?
- Allow puis Fail ne sont pas atomiques : de combien la limite peut-elle être dépassée, et pourquoi
  est-ce acceptable ?
