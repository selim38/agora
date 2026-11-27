# 021 · Export vers l'agenda (.ics)

- **Jalon** : J5
- **Statut** : Terminé

## Objectif
Ajouter un événement à Google Agenda, Outlook ou Calendrier.

## Critères d'acceptation
- Route Handler `GET /evenements/{id}/agenda.ics`.
- Fichier RFC 5545 : CRLF, échappement, lignes repliées à 75 octets (testé).

## À savoir défendre en entretien
- Pourquoi un Route Handler et pas un endpoint du service Go ?
