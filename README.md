# Argos

Argos est un projet de plateforme agentique pour les professionnels et les
étudiants en cybersécurité. Il vise à réduire le travail répétitif lors
d’analyses supervisées et à rendre les observations, les preuves et les
limites consultables et vérifiables.

Ce projet personnel de recherche et développement est mené dans le cadre
d’un MSc en informatique avec une spécialisation en cybersécurité à Epitech.

## État du projet

Le dépôt contient le cadrage de M0 et le corpus de recherche existant. Le
premier périmètre applicatif prévu porte sur des usages défensifs supervisés.
L’application Go, son SDK, ses interfaces et son stockage restent à développer.

La cible privilégie les traitements et le stockage locaux. Elle repose sur
un monorepo, un monolithe modulaire Go, un SDK agentique généraliste interne
et PostgreSQL comme persistance principale. Les choix détaillés et leurs
conditions d’adoption sont traités aux jalons prévus.

## Documentation et contributions

- [Vision produit](docs/VISION.md) · finalité, publics et périmètre.
- [Roadmap](docs/ROADMAP.md) · ordre des jalons, livrables et critères de clôture.
- [Architecture](docs/ARCHITECTURE.md) · décisions de cadrage et choix ouverts.
- [Sécurité](docs/SECURITY.md) · garanties à préserver et à vérifier.
- [Dépendances](docs/DEPENDENCIES.md) · stratégies, qualification et maintenance.
- [Recherche](docs/research/README.md) · études et preuves historiques.

Pour contribuer, partir du jalon concerné et suivre les
[consignes du dépôt](AGENTS.md) et le [guide de développement](docs/DEVELOPMENT.md).
