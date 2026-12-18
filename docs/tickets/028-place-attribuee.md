# 028 · Le membre promu voit qu'une place lui a été attribuée

- **Jalon** : J6
- **Statut** : En cours

## Besoin
Quand une place se libère, `members` la donne au premier de la liste d'attente. Mais rien ne garde
la trace de cette promotion : dans « Mon espace », la place apparaît comme n'importe quelle
réservation, et un futur service de notifications n'aurait aucun fait sur lequel s'appuyer.
L'ancien ticket 028 (événement publié dans une file et service de notifications) est découpé :
celui-ci enregistre et affiche le fait « place attribuée » ; le 033 le publiera dans une file, le
034 préviendra le membre par e-mail.

## Critères d'acceptation
- Une inscription obtenue depuis la liste d'attente garde sa date de promotion (`promotedAt`),
  renvoyée par `GET /me/registrations`. Une inscription directe n'a pas ce champ.
- « Mon espace » affiche « Place attribuée depuis la liste d'attente le … » sur cette ligne.
- Un test unitaire du service et un test d'intégration MongoDB prouvent l'enregistrement et la
  relecture du champ ; un test du frontend prouve le libellé.

## À savoir défendre en entretien
- Pourquoi enregistrer la promotion dans l'inscription plutôt que dans une collection à part ?
- Pourquoi `promotedAt` est facultatif, et comment les inscriptions déjà en base le lisent-elles ?
- Qu'apportera la file (033) que ce champ n'apporte pas ?
