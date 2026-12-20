# Provenance des dépendances ARTEX

20 décembre 2026 · [Sources figées 81d8b125](https://github.com/JN13012/ATROX/tree/81d8b125f87424c2a9a7299e8b65700db88cfeda/ATROX) · [Registre](../../findings.md) · [Avis WSL](../../AUDIT_STATUS.md#decision-wsl)

**Bilan.** Aucune divergence d’empreinte démontrée dans les comparaisons abouties. Les 12 archives des six outils du panneau correspondent aux empreintes publiées par les dépôts GitHub indiqués. Des entrées restent vérifiées uniquement au niveau du nom, de la version ou du registre. Cette revue ne donne aucun feu vert d’installation.

## Complément de vérification · 20 décembre 2026

[Contrôles des distributions](CHECKS.csv) · [Contrôles npm](NPM_CHECKS.csv). Chaque ligne renvoie à un catalogue, une publication ou un verrou tiers. Une correspondance entre verrous établit que deux projets attendent les mêmes octets. Elle ne prouve ni l’identité du compte de publication, ni l’intégrité du cache local.

| Entrée | Vérification réalisée | Portée |
|---|---|---|
| Node.js 22.23.4 | Deux SHA-256 Linux x64 et ARM64 identiques aux [sommes officielles](https://nodejs.org/download/release/v22.23.4/SHASUMS256.txt) | Métadonnées de l’éditeur |
| Android Platform Tools Linux 37.0.3 | [Version Google](https://developer.android.com/tools/releases/platform-tools) et SHA-256 identique au [guide GrapheneOS](https://grapheneos.org/install/cli) | Corroboration tierce, archive non téléchargée |
| Docker | Huit digests distincts retrouvés sur la première commande docker pull des fiches historiques docker-library/repo-info. Sept bases couvrent les quinze FROM externes, plus PostgreSQL Compose. | Références historiques. Le tag PostgreSQL local, le frontend BuildKit et les variantes tierces ne sont pas couverts par ce résultat. |
| Système | Les 69 mentions APT et APK représentent 49 couples gestionnaire/nom. 44 fiches Debian bookworm, quatre fiches Alpine 3.20 et la recette community de tini. | Présence dans le catalogue. Versions installées, scripts et miroirs effectifs inconnus. |
| Huit paquets pip généraux | Douze SHA-256 de référence relevés sur PyPI pour des wheels universels ou CPython 3.12 Linux. | Aucune somme imposée pour ce groupe par le Dockerfile, sélection réelle inconnue. |
| JEPA | Les 19 noms de fichiers CPU sont dans [l’index PyTorch](https://download.pytorch.org/whl/cpu/torch/). Les 19 couples fichier/SHA-256 figurent aussi dans le verrou indépendant albucore. | SHA_TIERS_19, aucune empreinte directement lisible dans la vue de l’index. La colonne sha256_retrouves du registre Python compte uniquement les publications directes. |

### Vérification npm

Sur 874 occurrences assorties d’une empreinte, 803 ont le même nom, la même version et la même intégrité SHA-512 dans un autre dépôt public (644 web, 135 REA, 24 scripts API). Comparaison des couples de packages dans package-lock.json et des entrées resolution.integrity dans pnpm-lock.yaml aux révisions indiquées. 766 couples distincts sur 837. Les six paquets sans tag précédemment signalés sont tous corroborés : @types/node, @types/react, @types/react-dom, babel-plugin-react-compiler, cmdk et radix-ui. Ils restent sans tag confirmé. Les six entrées INTEGRE sont des composants inclus dans une archive parente, distincts des six paquets précédents.

### Playwright

Les manifestes Microsoft [MCP 0.0.86](https://github.com/microsoft/playwright-mcp/blob/v0.0.86/package.json) et [CLI 0.1.25](https://github.com/microsoft/playwright-cli/blob/v0.1.25/package.json) demandent tous deux playwright et playwright-core 1.66.0-alpha-2026-11-18. Leurs verrous [MCP](https://github.com/microsoft/playwright-mcp/blob/v0.0.86/package-lock.json) et [CLI](https://github.com/microsoft/playwright-cli/blob/v0.1.25/package-lock.json) donnent la même intégrité pour ce core. Cette préversion est déclarée en amont. Pour Playwright 1.65.1 installé séparément, [browsers.json](https://github.com/microsoft/playwright/blob/v1.65.1/packages/playwright-core/browsers.json) annonce Chromium 159.0.8154.6, révision 1255. Les [origines de téléchargement](https://github.com/microsoft/playwright/blob/v1.65.1/packages/playwright-core/src/server/registry/index.ts#L48-L51) incluent cdn.playwright.dev et playwright.download.prss.microsoft.com, avec surcharge possible. Les versions déclarées ne prouvent pas les transferts effectifs.

## Où chercher

Les chemins des CSV partent de `ATROX/`. Une ligne représente une occurrence par contexte. Les mêmes versions peuvent être présentes plusieurs fois. Ne pas additionner ces tableaux pour compter les logiciels installés.

| Inventaire | Périmètre et preuves |
|---|---|
| [GO.csv](GO.csv) | 86 exigences de l’application et 82 du banc Helm. 161 références GitHub retrouvées. Quatre sources modernc documentées via Go Packages. Trois résultats repris de P1. |
| [NPM_DIRECT.csv](NPM_DIRECT.csv) | 38 dépendances directes web, deux optionnelles (REA et scripts API), trois installations globales Playwright. Référence GitHub retrouvée pour 37 des 43 entrées. |
| [NPM.csv](NPM.csv) | Les 880 emplacements des trois verrous, dont 674 web, 181 REA et 25 scripts API. Inclut les 40 dépendances directes des verrous. |
| [PYTHON.csv](PYTHON.csv) | 92 exigences pip et 21 entrées externes supplémentaires de lecture du verrou uv, recouvrements compris. |
| [BUILD.csv](BUILD.csv) | 166 lignes de recettes, images, outils, paquets système, données et CI. La colonne preuve distingue références déclarées et contrôles externes. |

## Installation standard

**Go.** Recherche du tag ou du préfixe de commit des pseudo-versions auprès du dépôt associé. REF_GITHUB identifie l’objet renvoyé (un tag annoté peut différer du commit). Les chemins hors github.com ont été rapprochés des dépôts candidats. Une référence concordante ne valide pas à elle seule une redirection de domaine ni le contenu du module distribué. Les 79 références GitHub du backend, les quatre modernc et les trois acquis couvrent ses 86 exigences. Les 82 références restantes concernent Helm. Les fiches de [sqlite](https://pkg.go.dev/modernc.org/sqlite@v1.64.0), [libc](https://pkg.go.dev/modernc.org/libc@v1.80.1), [mathutil](https://pkg.go.dev/modernc.org/mathutil@v1.7.1) et [memory](https://pkg.go.dev/modernc.org/memory) indiquent GitLab cznic. Pour memory, fiche projet consultée, tag GitLab non contrôlé. Reprise de [P1](../P1_GO/REPORT.md) et [P3](../P3_PROVENANCE.md) pour le remplacement Norma, PTY et VT10X. Aucun nouveau contrôle interne du SDK. Les sommes seules et le graphe candidat restent dans [l’inventaire Go P1](../P1_GO/GO_DEPENDENCIES.csv).

**Python.** Comparaison des chaînes SHA-256 intégrales des verrous et du worker avec les publications PyPI ou GitHub indiquées, sans télécharger les paquets. SHA_COMPLETS signifie que chaque valeur attendue a été retrouvée dans les métadonnées publiques, sans exiger que le registre ne propose aucune autre archive. 2 538 occurrences retrouvées sur 2 557, pour 83 des 84 lignes avec empreintes. Cela inclut les 99 valeurs de blastdns sur la publication Black Lantern Security et les acquis BBOT et Meteorjson. Les 19 restantes concernent exclusivement torch CPU, option JEPA. Les huit versions du [pip général](../../../ATROX/Dockerfile#L177-L185) sont sans empreinte imposée (FICHE). Les [deux avis précédents](../P2_EXTERNAL/REPORT.md) restent à prendre en compte.

**npm.** Lecture des clés packages hors racine. 874 URL HTTPS sur registry.npmjs.org avec chemin correspondant au nom installé et intégrité SHA-512 déclarée. Les six autres sont intégrées dans le paquet web oxide-wasm32-wasi. Les empreintes complètes restent dans les verrous [web](../../../ATROX/web/package-lock.json), [REA](../../../ATROX/sandbox/rea/package-lock.json) et [API](../../../ATROX/skills/api-recon/scripts/package-lock.json). Les métadonnées directes du registre npm étaient inaccessibles. Le tableau direct rapproche les tags des projets candidats des versions demandées. Il ne prouve ni le compte publiant sur npm ni l’identité des tarballs. Un seul marqueur hasInstallScript, Frida dans REA. La recette REA ignore les scripts du cycle npm ci. Les installations globales Playwright restent séparées.

**Images et outils.** Les 15 FROM externes des sept recettes ont un digest déclaré, dont dix sur les quatre recettes principales. Le frontend Dockerfile par tag, les 69 mentions APT/APK et les images optionnelles restent distincts. Aucune couche téléchargée. Comparaison des champs digest des actifs GitHub aux SHA des recettes pour les six distributions du panneau, les deux archives Frida et le JAR JADX optionnels. Les tags sqlmap et nuclei-templates ont été résolus jusqu’au commit attendu. Les 16 références d’actions CI ont été retrouvées par SHA dans les dépôts indiqués. Les workflows importés sont imbriqués dans ATROX. Les quatre révisions Git des listes optionnelles ont été retrouvées. Les sources de données incluses sont déclarées par le projet.

## Point d’arrêt par projet amont · 71 entrées npm

[Table des 71 chemins](NPM_ORIGINS.csv). Politique retenue : arrêter la revue interne au premier projet reconnu. Une dépendance tierce ne reçoit pas pour autant une attestation de son parent. Les contrôles d’intégrité précédents restent valables.

Parcours en largeur depuis la racine des trois verrous, en remontant les répertoires node_modules pour résoudre chaque nom. Inclut les dépendances de développement de la racine, les dépendances optionnelles et les pairs. Un chemin déclaratif court par entrée, sans conclure à l’inclusion dans un binaire ni à l’exécution. 24 occurrences web, 46 pour REA et une pour les scripts API. Les 71 remontent à dix projets directs.

- **Web** : noms et versions lus dans les manifestes des tags AntV G6, TanStack Query, XYFlow, react-resizable-panels, Next et shadcn. Pour Lucide, la [publication](https://github.com/lucide-icons/lucide/blob/1.22.0/.github/workflows/release.yml#L31-L83) applique la version du tag au paquet lucide-react avant publication. Le fichier source porte 0.0.1. Pour [Recharts](https://github.com/recharts/recharts/releases/tag/v3.8.0), le tag 3.8.0 existe et [un verrou tiers](https://github.com/shadcn-ui/ui/blob/b37b8de86abf8da35698ac8a0249118959330ed6/pnpm-lock.yaml#L8105) corrobore la somme du paquet. Le manifeste du tag porte 3.7.0. Écart expliqué ci-dessous, sans preuve de substitution.
- **Scripts API** : manifeste Puppeteer Core 26.0.0 confirmé. L’entrée yargs est transitive.
- **REA facultatif** : manifeste morluto/rea 6.8.0 confirmé, éditeur tiers non admis par défaut. Les six versions imposées dans [package.json](../../../ATROX/sandbox/rea/package.json) correspondent au verrou local. Vérifications séparées sur [asar](https://github.com/electron/asar/blob/v4.3.4/package.json), [cross-spawn](https://github.com/moxystudio/node-cross-spawn/blob/v7.1.2/package.json), [isomorphic-git](https://github.com/isomorphic-git/isomorphic-git/blob/v1.38.10/package.json), [minimatch](https://github.com/isaacs/minimatch/blob/v11.0.12/package.json), [ws](https://github.com/websockets/ws/blob/8.23.1/package.json) et [zod](https://github.com/colinhacks/zod/blob/v4.6.7/packages/zod/package.json). Les tags existent. asar et isomorphic-git portent 0.0.0-development dans le manifeste. Ne pas étendre le verdict du panneau à cette variante.

## Décision de provenance du 20 décembre 2026

[71 contrôles complémentaires](NPM_REVIEW.csv). Le registre initial reste l’historique. Sur les 181 entrées de REA, 152 ont la même URL et la même intégrité dans le [verrou amont](https://github.com/morluto/rea/blob/rea-agents-6.8.0/package-lock.json). Cela ajoute 36 correspondances aux 803 précédentes, soit 839 sur 874. Pour les 35 autres (24 web, 10 REA, une API), les références identifient le projet ou la publication sans seconde empreinte. Les deux fiches npm concernent @antv/expr et @types/d3-selection. Les manifestes des tags Immer et node-abi portent des versions de développement, les versions recherchées figurent dans leurs releases. Aucun paquet installé. La confiance accordée au projet suffit pour arrêter la remontée. Les téléchargements normaux de Playwright et BBOT sont acceptés par le pilote. Réexaminer en cas de substitution de source ou d’écart confirmé.

**Recharts, réserve de provenance levée.** La release GitHub du 6 mars à 21 h 47 UTC pointe sur a1044db2. Son [successeur direct](https://github.com/recharts/recharts/commit/c04a79039ebc4d5057de163298d2e9917a5e5a66) à 21 h 53 change uniquement 3.7.0 en 3.8.0 dans les deux manifestes. Le verrou shadcn corrobore la somme. Ceci ne reconstitue pas la publication npm.

**Option REA.** Les dépendances directes de rea-agents dans le verrou local concordent avec le manifeste 6.8.0. Aucun script preinstall/install/postinstall dans ce manifeste. Le [workflow](https://github.com/morluto/rea/blob/rea-agents-6.8.0/.github/workflows/release.yml) publie sur npm. Le [Dockerfile](../../../ATROX/Dockerfile.mcp-rea) désactive les scripts npm mais charge explicitement Frida à la construction. Le [lanceur](https://github.com/morluto/rea/blob/rea-agents-6.8.0/scripts/rea.mjs) appelle [MCP](https://github.com/morluto/rea/blob/rea-agents-6.8.0/src/main.ts) en stdio par défaut. Aucun appel de mise à jour identifié dans ces deux points d’entrée. Recherche statique ciblée sur les 22 fichiers Kotlin principaux de [jadx-headless-mcp](https://github.com/1013503897/jadx-headless-mcp/tree/v0.7.1/src/main) pour URL, clients HTTP, sockets, environnement et lancement de processus. Serveur HTTP facultatif, stdio par défaut, aucun téléchargement identifié par ces motifs. Le JAR et le code compilé npm ne sont pas comparés aux sources.

**Option Ghidra.** Le [distributeur](https://hub.docker.com/r/biniamfd/ghidra-headless-rest) publie le même digest 1.2.1 que [l’extension](../../../ATROX/docker-compose.ghidra.yml). Le [dépôt annoncé](https://github.com/biniamf/ai-reverse-engineering/tree/741520f4756f0e0758eba0faa0cd12a58220deca) montre un Dockerfile webui, sans recette identifiée permettant d’attribuer la construction du serveur. Image tierce non qualifiée. Ni cette extension ni la recette REA ne figurent dans install.sh ou le Compose principal.

### Identité et activation de REA

Le [module Go ARTEX](../../../ATROX/go.mod) emploie le chemin Autumn-27/artex. La [dépendance npm](../../../ATROX/sandbox/rea/package.json) identifie rea-agents 6.8.0, dont le [manifeste](https://github.com/morluto/rea/blob/rea-agents-6.8.0/package.json) désigne morluto/rea. Le skill est fourni avec les sources. L’analyse de binaires et de paquets applicatifs requiert un serveur MCP correspondant. Aucun besoin pour ouvrir le panneau. Voir [architecture](../../diagrams/03-docker.md) et [état initial](../../diagrams/04-demarrage.md).

## Limites et entretien

Périmètre : dépendances déclarées des deux modules applicatifs et de test Go, trois verrous npm, verrous Python, recettes et principales entrées Compose, CI, Helm et scripts associés. Les fichiers acquis dynamiquement, dépôts système effectifs, caches, miroirs, plugins et sources introduites par la configuration utilisateur ne peuvent pas être énumérés intégralement ici. [Appels au démarrage](../../diagrams/04-demarrage.md) suivis séparément. Aucune compilation ou exécution.

Sur changement, comparer les lignes par manifeste, nom et version. Actualiser les seules références modifiées et les exceptions. Dans les verrous, distinguer la somme attendue du résultat sur les octets reçus. Un écart confirmé doit être enregistré avec le contexte dans R24 ou R34.
