# Déploiement sur AWS

Statut : **plan prêt, pas encore déployé** (nécessite un compte AWS). Ce document décrit l'architecture cible et les étapes.

## Architecture cible

```mermaid
flowchart LR
  U[Internet] --> ALB["Application Load Balancer<br/>HTTPS (certificat ACM)"]
  subgraph VPC
    subgraph "Sous-réseaux publics"
      ALB
    end
    subgraph "Sous-réseaux privés · ECS Fargate"
      W[web]
      E[events]
      M[members]
      N[notifications]
    end
  end
  ALB --> W
  W --> E
  W --> M
  M --> E
  N --> E & M
  E --> DB[("MongoDB Atlas<br/>ou Amazon DocumentDB")]
  M --> DB
  M -.-> C[API Claude]
  SM[Secrets Manager] -.-> W & E & M & N
```

| Besoin | Service AWS | Pourquoi |
|---|---|---|
| Exécuter les conteneurs | **ECS Fargate** | Les images Docker existent déjà ; pas de serveur à gérer ; plus simple que Kubernetes pour 4 services. |
| Registre d'images | **ECR** | Un dépôt par service, scan de vulnérabilités à la poussée. |
| Point d'entrée HTTPS | **Application Load Balancer** + **ACM** | Seul `web` est exposé ; `events` et `members` restent dans des sous-réseaux privés (ADR 003). |
| Communication interne | **ECS Service Connect** | Noms DNS internes (`events`, `members`), comme dans Docker Compose. |
| Base de données | **MongoDB Atlas** (sur AWS) ou **DocumentDB** | Atlas : compatible à 100 %, offre gratuite ; DocumentDB : natif AWS mais compatibilité MongoDB partielle. |
| File de messages | **NATS** en tâche ECS, avec un volume EFS | Même JetStream qu'en local. SQS éviterait de l'exploiter, au prix d'une autre implémentation du paquet `broker` ([ADR 012](adr/012-boite-envoi-nats.md)). |
| E-mails | **Amazon SES** (SMTP) | Demande d'ajouter l'authentification et le chiffrement SMTP à `notifications` ([ADR 014](adr/014-notifications-par-e-mail.md)). |
| Secrets | **Secrets Manager** | `JWT_SECRET`, `ADMIN_API_KEY`, `SERVICE_API_KEY`, `ANTHROPIC_API_KEY` injectés dans les tâches, jamais dans les images. |
| Journaux | **CloudWatch Logs** | Les services écrivent déjà du JSON structuré. |
| Déploiement continu | **GitHub Actions + OIDC** | Pas de clé AWS stockée dans GitHub : rôle IAM assumé par fédération. |

## Étapes

1. **Infrastructure as code** (Terraform ou AWS CDK) : VPC, ECR, cluster ECS, ALB, rôles IAM, secrets.
2. **Base** : cluster MongoDB Atlas (réplica set, donc transactions possibles, voir ADR 004), accès limité au VPC.
3. **Pipeline** : un job `deploy` après la CI sur `main` : build des images, poussée vers ECR (tag = SHA du commit), mise à jour des services ECS. Déploiement progressif avec retour arrière automatique si les healthchecks échouent.
4. **Configuration production** : `COOKIE_SECURE` par défaut (HTTPS), secrets générés, `ADMIN_API_KEY` donnée à `events` et à `web` seulement.
5. **Seed** : exécuté une fois comme tâche ECS ponctuelle (environnement de démonstration uniquement). Il crée un administrateur dont le mot de passe est public, et qui peut créer des événements : le changer avant d'exposer l'adresse.

## Coût estimé (démonstration, région eu-west-3)

Ordre de grandeur, à vérifier avec le calculateur AWS :

| Poste | Estimation mensuelle |
|---|---|
| 4 tâches Fargate (0,25 vCPU, 0,5 Go) | ~ 33 € |
| Application Load Balancer | ~ 20 € |
| NAT Gateway (sortie vers Atlas et l'API Claude) | ~ 35 € |
| MongoDB Atlas (offre gratuite M0) | 0 € |
| **Total** | **~ 88 € / mois** |

Pour une simple démonstration, une alternative moins chère est une seule petite instance EC2 (ou Lightsail) qui exécute `docker compose`, derrière Caddy pour le HTTPS : environ 10 € / mois, au prix de la haute disponibilité.
