# Comportements au démarrage

[Sommaire des vues](README.md)

```mermaid
flowchart TD
  A["Entrée normale du serveur"] --> T["Initialisation OpenTelemetry"]
  T -.-> O["Export si configuré et actif"]
  A --> M["Création du gestionnaire"]
  M --> R["Désactivation de l’installation ripgrep de Norma"]
  A --> S["Création du serveur"]
  S --> B["Initialisation du stockage des archives"]
  S --> D["Recherche des MCP activés sans cache et autorisés"]
  S --> I["Base neuve · navigateur et ScopeSentry désactivés · REA absent des entrées initiales"]
  D -.-> C["Découverte auprès des serveurs concernés"]
  S --> F["Restauration des tâches"]
  F -.-> P["Reprise selon état persistant"]
```

Cette vue regroupe des appels, sans imposer d’ordre entre les branches. La [commande](../../ATROX/cmd/artex/main.go#L296) initialise la [télémétrie](../../ATROX/telemetry/telemetry.go#L44) et le [gestionnaire](../../ATROX/server/manager.go#L463). La garde ripgrep concerne ce chemin. Le [serveur](../../ATROX/server/server.go#L384) vérifie ensuite l’état existant. Les MCP du poste Codex relèvent d’une configuration distincte.

L’état réel de la base, les destinations et l’activation effective restent à établir. Voir [S01](../A02_MALWARE/P2-B/READINESS.md), R04 et R25. Ces appels exigent l’exécution du programme.

## Destinations selon la configuration

```mermaid
flowchart TD
  A["Préparation et autotest"] -.-> PG["PostgreSQL configuré"]
  A -->|si isolation admise| B["Initialisation"]
  B -.-> T["Collecteur OTLP si actif"]
  B -.-> R["Sonde runner si requis"]
  R -.-> M["Moteur Docker · récupération et nettoyage"]
  B --> S["Serveur et état persistant"]
  S -.-> C["MCP activé sans cache · réseau ou processus"]
  S -.-> N["S3, SMTP ou Telegram selon configuration et travaux"]
  S -.-> L["Fournisseur LLM si appel"]
  H["Santé authentifiée et option active"] -.-> V["API GitHub · version"]
```

Le runner peut aussi nettoyer des proxies à son propre démarrage, indépendamment de la sonde du panneau. [Conditions et limites](../A03_DEPENDENCIES/P2_EXTERNAL/REPORT.md).

Vérifié dans [db.go](../../ATROX/db/db.go#L339-L365), [schema.sql](../../ATROX/db/schema.sql#L948-L953) et [mcpdiscover.go](../../ATROX/server/mcpdiscover.go#L113-L132). Une base existante peut conserver une configuration différente. Ces valeurs concernent les serveurs MCP et ne garantissent pas un démarrage sans réseau.
