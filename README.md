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

Les études de M1.1 et la conception M2 sont clôturées. Le premier incrément du [socle agentique M5](docs/ROADMAP.md#m5) fournit la conversation locale C01.

## Conversation locale C01

Installer uv et Ollama, puis synchroniser le projet avec Python 3.13 et le verrou versionné. [Installer uv](https://docs.astral.sh/uv/getting-started/installation/) · [Installer Ollama](https://docs.ollama.com/)

```bash
uv sync --locked
```

Démarrer Ollama en mode local. Si un service Ollama est déjà actif, appliquer ce réglage à son environnement et le redémarrer. [Mode local Ollama](https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features)

```bash
OLLAMA_NO_CLOUD=1 ollama serve
```

Dans un autre terminal, télécharger un modèle compatible avec les appels d'outils, puis lancer Argos.

```bash
ollama pull qwen2.5:1.5b
uv run --locked argos chat
```

Demander « Convertis 137 minutes en secondes avec l’outil », puis « Rappelle le résultat précédent ». Le résultat attendu est **8 220 secondes**. Le texte s'affiche au fil de sa réception. L'historique des tours complets est conservé pendant la session. `/exit` et Ctrl+D quittent la session. Ctrl+C l'interrompt avec le code 130. Un texte déjà affiché avant une erreur est signalé comme incomplet et le tour est écarté de l'historique.

Les réglages passent par des variables d'environnement.

| Variable | Défaut | Rôle |
| --- | --- | --- |
| `ARGOS_OLLAMA_MODEL` | `qwen2.5:1.5b` | Modèle local installé et compatible avec les outils |
| `ARGOS_OLLAMA_URL` | `http://127.0.0.1:11434` | Adresse HTTP(S) de boucle locale |
| `ARGOS_TURN_TIMEOUT_SECONDS` | `120` | Délai total d'un tour |
| `ARGOS_GRAPH_STEP_LIMIT` | `12` | Plafond de pas LangGraph par tour |
| `ARGOS_MAX_OUTPUT_TOKENS` | `1024` | Plafond de génération par appel au modèle |
| `ARGOS_MAX_PROMPT_CHARS` | `4000` | Taille maximale d'une saisie |
| `ARGOS_MAX_SESSION_TURNS` | `20` | Nombre maximal de tours terminés par session |

Argos désactive les traces LangSmith et ignore les proxys et la clé Ollama hérités de l’environnement. Le serveur Ollama reste responsable de son mode local, de sa fenêtre de contexte et de l'arrêt de ses calculs après une déconnexion.

## Documentation

- [Vision produit](docs/VISION.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Roadmap](docs/ROADMAP.md)
- [Garanties de sécurité](docs/SECURITY.md)
- [Développement](docs/DEVELOPMENT.md) et [consignes de contribution](AGENTS.md)
- [Index des recherches](docs/research/README.md)

[V1 est consultable dans l’archive historique.](https://github.com/JN13012/argos/tree/archive/argos-v1)
