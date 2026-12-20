# Images du Compose principal

[Sommaire des vues](README.md)

```mermaid
flowchart TD
  N["Node 22"] --> A["artex"]
  PY["Python 3.12"] --> A
  G["Go 1.26.12"] --> A
  D["Debian bookworm-slim"] --> A
  G --> R["artex-runner"]
  D --> R
  G --> W["artex-worker"]
  D --> W
  G --> E["artex-egress-proxy"]
  D --> E
  R --> S["Socket du moteur Docker"]
  C["Compose principal"] --> P["PostgreSQL 16 alpine par digest"]
  L["Option locale Docker"] --> T["PostgreSQL 16 alpine par tag"]
```

Les flèches des images parentes incluent les étapes intermédiaires. Les instructions FROM des quatre recettes fixent des empreintes. Cela ne couvre pas les téléchargements effectués dans les couches.

[Panneau](../../ATROX/Dockerfile) · [Runner](../../ATROX/Dockerfile.runner) · [Worker](../../ATROX/Dockerfile.worker) · [Proxy](../../ATROX/Dockerfile.egress-proxy)

Le [Compose](../../ATROX/docker-compose.yml) réserve worker et proxy au profil build-only. Leur construction ne prouve pas leur démarrage. Le runner reçoit un [socket Docker](../../ATROX/docker-compose.yml#L181). Vérifier le moteur réellement exposé et les ressources existantes avant essai, R25 et A02-F030/F034. Le [mode local](../../ATROX/install.sh#L356) utilise un tag PostgreSQL mobile et un volume nommé potentiellement existant.

Le [détail des téléchargements](02-installation.md) couvre les couches du panneau et du worker. La [revue A03 P2](../A03_DEPENDENCIES/P2_EXTERNAL/REPORT.md) distingue le frontend BuildKit par tag des dix FROM par digest. Les couches distribuées restent à examiner en A04.

## Autorité du runner et isolation du premier essai

```mermaid
flowchart TD
  subgraph VM["VM Linux jetable recommandée · moteur dédié"]
    A["Panneau"] -->|API interne avec jeton| R["Runner"]
    A --> PG["PostgreSQL et volume neufs"]
    A --> F["Dossiers data, keys et skills de la VM"]
    R -->|socket en lecture et écriture| D["Moteur Docker de la VM"]
    D --> W["Workers et réseaux des tâches"]
    D --> P["Proxies gérés"]
    R -.->|récupération au démarrage| C["Retrait possible des proxies reconnus"]
  end
  H["Poste personnel · conserver hors de la VM les dossiers, secrets et le moteur partagé"]
```

Le cadre VM est une recommandation pour l’essai. Compose ne crée pas cette isolation. Le [runner](../../ATROX/docker-compose.yml#L160-L205) conserve CHOWN après retrait des capacités et utilise un réseau interne. Le socket lui confère séparément les droits acceptés par le moteur. Le panneau ne monte pas directement ce socket. Le [code de récupération](../../ATROX/sandbox/docker.go#L387-L453) filtre par étiquettes. Aucune suppression générale du moteur n’est déduite. Voir [R25](../findings.md), [preuves P4](../A03_DEPENDENCIES/P4_SOURCES/CHECKS.csv) et [sécurité Docker](https://docs.docker.com/engine/security/).

### Limite entre agent et moteur

[Worker standard](../../ATROX/sandbox/docker.go#L1602-L1636) : racine en lecture seule, capacités retirées, répertoire de tâche inscriptible et montages supplémentaires conditionnels. Aucun socket du moteur dans les montages par défaut du worker. Une instruction malveillante peut détourner les actions autorisées sans compromettre le runner. Une compromission du runner étendrait le risque aux ressources que peut administrer le moteur. Ces deux scénarios doivent être évalués séparément.

### Compose lancé dans un conteneur

```mermaid
flowchart LR
  C[Conteneur avec CLI Compose] -->|socket partagé| D[Moteur WSL ou Desktop]
  D --> P[Panel]
  D --> R[Runner]
  D --> W[Workers]
  R -->|socket| D
  D --> X[Autres conteneurs du moteur]
```

Le moteur partagé crée les services à côté du conteneur de lancement. Sans API Docker accessible, Compose ne peut pas les créer. Un moteur imbriqué indépendant change ce schéma. Le [mode DinD privilégié](https://docs.docker.com/engine/security/rootless/tips/) affaiblit l’isolation.

### REA facultatif

```mermaid
flowchart TD
  A["Skill rea"] -.-> B["Serveur MCP rea configuré et activé"]
  B -.-> C["Service externe selon configuration"]
  B -.-> D["Stdio isolé avec profil administrateur"]
  D --> E["Image MCP dédiée si sélectionnée"]
  E --> F["rea-agents 6.8.0 · morluto/rea"]
```

Le [skill](../../ATROX/skills/rea/SKILL.md) décrit un service sur l’hôte et demande des outils d’analyse de fichiers. Il ne prouve ni installation ni activation. Vérifier le [profil du runner](../../ATROX/sandbox/mcp.go) et les montages réels avant de conclure sur l’accès aux fichiers. La [recette dédiée](../../ATROX/Dockerfile.mcp-rea) utilise le [verrou REA](../../ATROX/sandbox/rea/package-lock.json). Le [Compose principal](../../ATROX/docker-compose.yml) ne la construit pas.
