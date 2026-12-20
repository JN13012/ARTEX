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
