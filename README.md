# Argos V2

Argos V2 est un projet de plateforme IA multi-agents local-first pour les professionnels et les étudiants en cybersécurité. Il vise à réduire les tâches répétitives, contextualiser les analyses et rendre les observations, les preuves et les limites consultables et vérifiables. La priorité est l’assistance aux audits web et API autorisés, d’abord depuis le CLI.

Ce projet personnel de recherche et développement est mené dans le cadre d’un MSc en informatique avec une spécialisation en cybersécurité à Epitech.

| Domaine | Périmètre envisagé |
| --- | --- |
| INTEL | Renseignement sur les menaces et analyse des sources ouvertes. |
| ATTACK | Assistance aux audits et aux tests d’intrusion autorisés. |
| DEFEND | Assistance aux opérations de défense et aux investigations. |
| GOVERN | Risques, conformité, recommandations et restitution. |

## Architecture cible

La stack retenue repose sur un monolithe modulaire Python avec LangChain et LangGraph, Ollama pour l’inférence locale, PostgreSQL et un stockage privé des fichiers. Les interfaces prévues utilisent Typer et Rich pour le CLI, FastAPI avec REST et SSE pour l’API, puis React, TypeScript et Vite pour le frontend. Les fournisseurs de modèles cloud restent facultatifs.

## État du projet

Les études de M1.1 sont clôturées. Le chantier de construction commence par la [qualification technologique M3](docs/ROADMAP.md#m3), selon ses prérequis. L’architecture M2 reste soumise à validation indépendante. M4 transforme les résultats de qualification en plan de réalisation et M5 implémente le premier socle agentique et le CLI.

## Documentation

- [Vision produit](docs/VISION.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Roadmap](docs/ROADMAP.md)
- [Garanties de sécurité](docs/SECURITY.md)
- [Développement](docs/DEVELOPMENT.md) et [consignes de contribution](AGENTS.md)
- [Index des recherches](docs/research/README.md)

[V1 est consultable dans l’archive historique.](https://github.com/JN13012/argos/tree/archive/argos-v1)
