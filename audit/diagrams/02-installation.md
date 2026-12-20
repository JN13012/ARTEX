# Installateur et effets sur le poste

[Sommaire des vues](README.md)

```mermaid
flowchart TD
  S["install.sh"] --> D["Docker par défaut"]
  S --> L["Local"]
  D --> C["Contrôle Docker et Compose"]
  C -.-> P["Docker absent et accord sous Linux"]
  P --> Q["Script distant ou APT et groupe docker"]
  C --> E["Préparer .env, jeton et socket"]
  E --> B["Construire quatre images sans REA ni Ghidra"]
  B --> U["Démarrer les services Compose"]
  L --> DB["PostgreSQL existant par défaut"]
  L -.-> PG["PostgreSQL Docker en option"]
  PG -.-> P
  DB --> J["Remplacer config.json"]
  PG --> J
  J --> V["Vérifier Go"]
  V -.-> F["npm présent, dépendances et build statique"]
  F --> H["Remplacer les ressources UI et compiler avec UI"]
  V -.-> K["npm absent, compiler sans UI"]
  H --> R["Lancer ARTEX"]
  K --> R
  R --> Z["Serveur lancé"]
  U --> Z
```

Voir [provisionnement](../../ATROX/install.sh#L104), [Compose](../../ATROX/install.sh#L313) et [mode local](../../ATROX/install.sh#L343). Le mode local suppose Go disponible. Si npm est détecté, le script désactive les scripts automatiques de l’installation puis appelle explicitement [build:static](../../ATROX/web/package.json). Il remplace le répertoire de sortie de l’interface. Les deux modes enchaînent sur un démarrage si les étapes réussissent.

Le provisionnement peut modifier les paquets et les groupes de l’hôte. Voir A01-F05, A02-F029, R20 et R24. Une compilation Go seule ne traverse pas cet installateur.

## Téléchargements après le choix du mode

```mermaid
flowchart TD
  D["Docker · quatre constructions"] --> I["Registres · bases par digest et frontend BuildKit par tag"]
  D --> A["APT · paquets système"]
  D --> G["Go · modules et outils selon cache"]
  D --> F["Web · npm ci puis Next"]
  L["Local"] --> G
  L -.->|npm présent| F
  D --> B["Panneau · pip général et deux verrous BBOT"]
  B --> C["BBOT · installation secondaire"]
  C -.-> X["APT, shell, pip et Ansible selon modules"]
  X -.-> Y["GitHub Releases et nodejs.org entre autres"]
  D --> P["Panneau · npm global Playwright"]
  P --> Q["Chromium et dépendances système"]
  D --> H["Panneau · GitHub et Node avec contrôles"]
  D --> W["Worker · GitHub et Frida"]
  W -.->|amd64| U["Google · Android"]
```

[Constats F014 à F016](../A03_DEPENDENCIES/P2_EXTERNAL/REPORT.md) · [Images](03-docker.md) · [Démarrage](04-demarrage.md). Les flèches indiquent des demandes possibles selon les caches. Les deux verrous BBOT et le verrou web ont chacun un périmètre limité.

[Tri de provenance](../A03_DEPENDENCIES/P3_PROVENANCE.md) · BBOT et Meteorjson concordent avec PyPI. Les installations secondaires ont leur propre provenance.

## Origines contrôlées sur 81d8b125

```mermaid
flowchart LR
  D["Installation Docker"] --> B["Bases et PostgreSQL · 8 digests historiques avec variantes"]
  D --> N["Node Linux · 2 sommes éditeur"]
  D --> A["Android Linux · somme tierce"]
  D --> W["Web · 644 sommes tierces, 24 sans recoupement, 6 intégrées"]
  D --> S["Paquets système · catalogue uniquement"]
  D --> P["BBOT et Playwright"]
  P -.-> X["Téléchargements secondaires effectifs à relever"]
  J["Option JEPA"] --> T["PyTorch CPU · 19 sommes tierces"]
```

[Contrôles P4](../A03_DEPENDENCIES/P4_SOURCES/README.md). Le décompte des huit digests inclut les variantes. Les 71 occurrences npm sans seconde source se répartissent entre web (24), REA (46) et scripts API (1). Un recoupement entre verrous ne vérifie pas l’identité de l’éditeur.
