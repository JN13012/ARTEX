# A01 P1 — Audit statique des surfaces d’exécution

**Révision auditée** — `JN13012/ATROX`, branche `feat/norma-faithful-baseline`, commit `6d520ee901801c892377b7a51e6d8f40c48ee48a`. Arbre racine `0167d252878e03cd516008f4419b49ffade560c6`. La branche distante, le commit et le contenu de `.github/` à cette révision ont été confirmés par intégration GitHub en lecture seule. [Commit ATROX](https://github.com/JN13012/ATROX/commit/6d520ee901801c892377b7a51e6d8f40c48ee48a).

**Bilan** — 105 surfaces ou références d’exécution recensées, 16 constats. Aucun workflow GitHub Actions à la racine du commit. Le workspace Go racine sélectionne le SDK. Le sous-répertoire `ATROX/` demeure exploitable par des lancements explicites ou une configuration d’hôte, avec des chaînes build, Compose, MCP et reprise propres à la copie. Le profil Codex utilisateur observé déclare ce workspace de confiance et deux MCP globaux. Les interfaces d’édition, d’installation, de compilation, de déploiement et de démarrage reçoivent chacune leur verdict.

## 1. Périmètre et références

La base de comparaison comprend **2 535 fichiers suivis**, dont 2 187 sous `ATROX/`, 240 sous `sdk/`, 84 sous `third_party/` et 24 à la racine ou dans les autres répertoires. Le sous-arbre `ATROX/` porte l’identifiant `7355eaaff01d1e31f79383cf7a91441fdcb0db61`, celui de la racine ARTEX épinglée à `95c5cea79bcfecdaf46328d8a84e78f73ba9bf49`. Le delta avec le parent `beac570` se limite aux quatre pièces A00 P2. [Révision ARTEX](https://github.com/BaaRai/ARTEX/tree/95c5cea79bcfecdaf46328d8a84e78f73ba9bf49).

Les rapports A00 P1 et P2 ont été lus et les deux manifestes validés. P1 constatait deux réserves de préfixe et de fichier omis. P2 démontrait la présence des 2 187 fichiers, y compris le modèle `.env.example`, et leur identité dans les quatre vues. Le pilote a clôturé A00. Cette preuve porte sur la provenance. A01 mesure la possibilité d’exécution dans l’agencement actuel et traite aussi les composants hors comparaison A00. [Rapport A00 P1](../../A00_PROVENANCE/P1/REPORT.md), [rapport A00 P2](../../A00_PROVENANCE/P2/REPORT.md).

La vue locale inclut les répertoires cachés, les fichiers ignorés, le réglage de workspace VS Code, les points de chargement pertinents de la venv et les réglages Git effectifs. L’inspection a aussi porté sur le statut de confiance Codex, la structure des déclarations MCP du profil Codex utilisateur et les déclencheurs déclarés des extensions WSL pertinentes. Les valeurs d’identifiants, arguments et adresses du profil utilisateur ne figurent pas dans les livrables.

## 2. Méthode et couverture

1. Vérification initiale de HEAD, de la branche, du statut Git, des entrées indexées et de l’arbre. Comparaison des octets de chaque fichier suivi sur disque avec l’objet Git attendu, avec contrôle du mode Git et aucun lien suivi dans l’arbre versionné. Les 2 535 chemins et modes correspondent. Le connecteur GitHub a recoupé les identifiants de blobs de `go.work`, `sdk/go.mod`, du manifeste npm web, du Dockerfile principal, de `cmd/artex/main.go` et du workflow CI ARTEX, également comparé à l’amont.
2. Énumération des fichiers du disque et des fichiers ignorés, recherche des métadonnées locales interprétables et des points d’entrée au-delà du bit exécutable. Pour chaque famille, repérage des déclarations, chemins de chargement et dépendances. Les 2 517 fichiers texte du commit font l’objet d’un tri statique assisté. La revue examine le contenu des configurations, les entrées de shells et de services, les imports et déclarations Go, l’AST syntaxique des scripts Python, les scripts Node, le SQL embarqué et les références composant les builds. Les candidats Go d’initialisation globale sont des repères heuristiques, qui peuvent inclure des expressions inertes ou du texte de test.
3. Lecture ciblée des mécanismes trouvés, puis suivi des appels jusqu’au changement d’identité, au lancement de processus, à la persistance, au contrôle d’activation ou au flux réseau. Les conditions explicites ont été rapprochées des valeurs par défaut et des branches d’échec. Exemples vérifiés dans le code des appelants et des destinations locales au registre S009, S027, S044, S061, S065, S068 et S072. Les suffixes et motifs servent à la découverte. Ils ne suffisent pas à établir une exécution.
4. Retour aux documents de référence pour la résolution de workspace Go et les frontières GitHub Actions, VS Code, Codex, Docker et npm. Git 2.53.0 et Python système 3.14.4 en mode isolé sans site Python ont servi à inventorier et vérifier les livrables. L’analyseur n’a ni importé ni lancé un module du projet. Aucun script, test ou binaire du projet n’a été exécuté. Aucune compilation, installation, construction d’image ou ouverture d’un MCP du projet.

### 2.1 Niveaux de preuve

| Vue | D0 | D1 | D2 | D3 | D4 | Total |
|---|---:|---:|---:|---:|---:|---:|
| Fichiers suivis | 0 | 18 | 2 313 | 115 | 89 | 2 535 |
| Fichiers ou liens locaux, dont Git administratif pertinent | 0 | 4 405 | 41 | 15 | 7 | 4 468 |
| Chemins absents, montages et profils hors dépôt | 4 | 0 | 0 | 19 | 2 | 25 |
| **Total des lignes** | **4** | **4 423** | **2 354** | **149** | **98** | **7 028** |

- **D0** — Zone non examinée. Les quatre entrées portent sur les couches de poste non accessibles ou non couvertes, dont les dessous des montages privés et le code des serveurs MCP du profil.
- **D1** — Inventaire, type, taille et mode. Les 18 actifs binaires suivis sont comparés aux objets Git. Les dépendances de la venv, leurs binaires et caches restent majoritairement à ce niveau.
- **D2** — Inspection statique assistée du contenu ou classification selon son interpréteur et son rattachement. Une ligne D2 ne démontre ni lecture manuelle intégrale ni absence de code exécutable.
- **D3** — Lecture approfondie des points d’entrée cités et conditions de déclenchement relevées. Des effets transitifs peuvent rester ouverts.
- **D4** — Chaîne jusqu’au point d’effet et frontières examinées statiquement sur la portion citée. D4 ne mesure aucun résultat d’exécution.

Les statuts des surfaces distinguent les mécanismes contextuels, conditionnels, manuels ou optionnels des chemins absents, incomplets ou non activés par l’emplacement actuel. Un statut de déploiement conditionnel décrit un déclencheur identifié, tandis que le verdict Docker figure au § 4.

La profondeur d’une ligne fichier correspond au contrôle le plus approfondi sur les emplacements cités. Les associations héritées d’un répertoire donnent un contexte sans relever la profondeur de chaque fichier. Les repères automatisés sont des candidats par famille, avec volume et premières lignes. Les références précises et les statuts sont dans les deux CSV. [Couverture](COVERAGE.csv), [surfaces](EXECUTION_SURFACES.csv).

## 3. Résultats par surface

| Rubrique | Entrées | Principales frontières |
|---|---:|---|
| A01.1 Environnement de développement | 9 | Confiance projet, profil utilisateur et lancement par extensions ou MCP global, venv héritée hors révision |
| A01.2 Git et CI/CD | 32 | Chemin de hooks, Husky, emplacement des workflows, jeton du runner, échanges modèle et publication |
| A01.3 Installation et compilation | 21 | Provision système, module Go, backends de build, cycles npm, maintenance et scripts auxiliaires |
| A01.4 Conteneurs | 18 | Builder, registres, daemon, capabilities, montages, réseau hôte et RBAC |
| A01.5 Démarrage applicatif | 25 | Ré-exécution locale, UID/GID, DB, reprise, workers, MCP, flux applicatifs et télémétrie |

### 3.1 Environnement de développement

Au commit et sur le disque visible, aucun Dev Container, `.code-workspace`, fichier d’auto-sourçage `.envrc`, fichier de tâches ou de débogage VS Code, recommandation d’extension ou déclaration `.mcp.json`/ `.vscode/mcp.json` n’a été identifié. Il n’existe pas de `AGENTS.override.md` visible. Le seul fichier local `.vscode/settings.json` ajuste le typage Python. Les deux `AGENTS.md` versionnés ont été lus comme consignes fournies par le pilote ou comme données de portée du SDK. La copie ARTEX contient des instructions applicatives de skills, avec lecture et exposition conditionnelle d’outils par le serveur au runtime. Aucun de ces textes importés n’a été suivi comme instruction de la mission. S001–S007.

Les montages tmpfs `.codex/`, `.agents/` et `.aws/` sont vides dans la vue de cette session. Cela ne permet aucune conclusion sur le contenu masqué sur l’hôte. Le fichier utilisateur Codex, distinct de ces montages, contient une entrée de confiance pour ATROX et deux déclarations MCP, l’une par commande stdio locale, l’autre HTTP. Aucun paramètre explicite de désactivation n’apparaît dans ces deux entrées. Le contenu de la commande et la destination ne sont pas restitués. Le client et ses politiques effectives n’ont pas été démarrés ou qualifiés pour cet audit. S086. [Couches de configuration Codex](https://learn.chatgpt.com/docs/config-file/config-basic).

Le profil VS Code distant comporte des extensions Python, Pylance, Go, GitHub Actions et conteneurs. Les critères manifestes incluent `.venv`, les fichiers Python/Go/Docker et les chemins imbriqués `.github/workflows`. Le réglage machine visible contient une clé de chemin compilateur C/C++. La sélection effective de l’interpréteur, l’activation réelle et les actions au lancement restent dépendantes du profil et de la confiance. Le `.pth` de la venv et le shebang Argos désignent un autre checkout. S002, S004, S087. [Confiance du workspace VS Code](https://code.visualstudio.com/docs/editing/workspaces/workspace-trust), [confiance des serveurs MCP dans VS Code](https://code.visualstudio.com/docs/agents/run/manage-mcp-servers).

### 3.2 Git et CI/CD

Au chemin de hooks effectif, seuls 14 modèles `.sample` sont présents. Les noms de clés de la configuration Git locale et globale ne signalent aucun `core.hooksPath`, exécutable fsmonitor, filtre externe ou commande SSH spécifique. Les valeurs privées n’ont pas été exportées. Husky est un cas d’installation conditionnelle. Dans la copie imbriquée, `prepare` remonte sous `ATROX/`, sans `.git` à cet emplacement. La garde de Husky 9.1.7 empêche alors l’installation de hooks. La même chaîne peut modifier la configuration Git dans un checkout autonome ARTEX. Le hook référencé est `pre-commit` et lance génération, ajout à l’index et lint-staged. S008–S009.

La racine `.github/` contient uniquement CODEOWNERS. Aucun `workflow_call`, appel de workflow réutilisable ou `pull_request_target` dans les YAML copiés. ARTEX apporte trois workflows imbriqués. CI déclenche sur PR, push main ou dispatch. Le bot déclenche sur issues, commentaires ou ouverture de PR avec ses conditions. Release déclenche sur tags `v*` ou dispatch. Les workflows des composants pty et vt10x préexistaient sous `third_party/`. Aucun fichier imbriqué ne déclare un workflow racine pour le commit ATROX. L’extension GitHub Actions d’un éditeur peut toutefois lire des workflows imbriqués. S010–S021, S087. [Syntaxe et emplacement GitHub Actions](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax).

Les 16 références d’actions ARTEX sont épinglées à 40 hexadécimaux. Le connecteur a fourni les 16 manifestes `action.yml` au pin, dont l’action de téléchargement Syft dans son sous-répertoire. Quatorze déclarent Node 24, plusieurs avec un post-job. Deux sont composites. La chaîne de govulncheck ancre checkout et setup-go, puis installe govulncheck sur une référence mobile. QEMU prend une image auxiliaire par tag mobile et le workflow ne définit pas la version Buildx. Ces étapes reproduisent une dépendance variable malgré les SHA des actions appelantes. Les implémentations compilées et leurs dépendances et la correspondance exhaustive avec les commentaires de version restent ouvertes. Les références pty `actions/checkout@v4` et `actions/setup-go@v4` sont mobiles. La liste d’actions sur l’API du dépôt a été refusée par le connecteur. La présence et le statut des workflows d’autres refs, les politiques et permissions par défaut de l’organisation, les secrets et la classe du runner effectif restent ND. S088–S105. [Références sûres GitHub Actions](https://docs.github.com/en/actions/reference/security/secure-use), [manifeste govulncheck épinglé](https://github.com/golang/govulncheck-action/blob/032d45514ae346b1db93c04b0c90b841c370344f/action.yml#L43-L57), [manifeste QEMU épinglé](https://github.com/docker/setup-qemu-action/blob/99012661954931238ded8c8b007157a8430204e1/action.yml#L9-L13).

### 3.3 Installation et compilation

À la racine, `go.work` sélectionne `sdk/` avec deux remplacements sous `third_party/`. Le module `ATROX/` requiert une résolution différente dès qu’il devient le module de travail effectif, par exemple dans un contexte Docker autonome. Une invocation depuis la copie imbriquée peut être refusée par le workspace parent. Cette incompatibilité d’agencement n’est pas un contrôle de sécurité. Le build Go standard, son outil externe éventuel, la génération CGO de pty, les tests et les binaires exemples sont des chemins distincts. Aucun Makefile, script d’installation PowerShell ou fichier de sous-module n’est présent dans l’arbre suivi. Les activateurs PowerShell et Batch appartiennent à la venv locale. S022–S025, S056–S060.

L’installateur ARTEX peut provisionner le système, laisser des droits Docker persistants, créer une configuration contenant des secrets, compiler et démarrer. Les chemins npm, Go et Python de la CI et du build prennent leurs propres dépendances. Les contrôles de sommes et les pins sont partiels sur la chaîne globale. Les outils de sauvegarde et de réinitialisation Docker interprètent `.env` comme du shell avant leurs opérations DB. Les outils de vérification et de benchmark peuvent exécuter des scripts ou tests et accéder au moteur selon le chemin sélectionné. S026–S037, S078–S083. [Toolchains Go](https://go.dev/doc/toolchain), [cycles d’installation npm](https://docs.npmjs.com/cli/v11/commands/npm-ci/).

### 3.4 Conteneurs

La construction principale exécute Next/PostCSS, Go et des installateurs ou vérifications de dépendances dans des étapes de build distinctes. Les Dockerfiles runner, worker, proxy, MCP, JEPA et egress-guard définissent chacun un code de build et un point d’entrée ou une commande d’image. Le Dockerfile pty relève d’une autre chaîne, historique. Les contrôles de digest et les acteurs réseau documentés par source restent bornés à ce qui est visible. S025, S038–S050.

La stack source prend normalement un PostgreSQL par digest, le panneau et le runner. Worker et proxy per-task sont construits séparément et le runner pilote leur cycle. La réduction des capabilities du runner ne retire pas l’autorité du socket moteur monté. Les overlays ajoutent, selon activation, modifications firewall/DNS hôte, images GHCR par tag, JEPA, Ghidra, variantes de volumes ou init. Le Compose benchmark dépend d’un Dockerfile absent. Le chart Helm confie des autorisations au runner et s’appuie sur l’admission et la mise en œuvre de NetworkPolicy. L’inventaire et le contenu interne des images, les identités héritées des bases et les protections du daemon, du noyau et du CNI relèvent de la qualification suivante pertinente, dont A04 pour les images. S041–S055. [Sécurité du daemon Docker](https://docs.docker.com/engine/security/#docker-daemon-attack-surface).

### 3.5 Démarrage applicatif

Le checkout ne démarre aucun service applicatif de lui-même par un fichier d’ouverture identifié. Les entrées SDK, exemples et application demandent un lanceur, un client MCP, un service installé ou un conteneur. Le SDK peut néanmoins résoudre puis installer ripgrep globalement à la première recherche quand il manque, en fonction de son hôte. ARTEX désactive ce fallback dans son manager. Le CLI SDK peut appeler un fournisseur et des outils sous ses propres permissions et expose un mode d’approbation automatique. S056–S060.

Le panneau traite son environnement et peut se ré-exécuter. Il prépare les identités et permissions, puis démarre une sonde avant les stores. Le code comporte un `init()` de production explicite dans `agent/triage.go`, deux `init()` dans une source de test et dix fichiers contenant `TestMain`. Les valeurs globales et imports de pilotes au démarrage ont été examinés aux points d’entrée identifiés. Le binaire ouvre PostgreSQL, applique schéma et migrations, initialise ses clés et peut ouvrir les sockets HTTP et proxy. Charger de l’état existant déclenche la restauration des tâches déjà admises, des tâches planifiées et des workers, ainsi que GC, rétention, archivage, notifications, bridges ou polling selon les contrôles cités. La reprise reste conditionnée à l’état durable et aux réglages de service. S061–S067 et S085.

L’absence de configuration MCP au niveau projet ne neutralise ni les MCP du profil Codex ni la découverte applicative à partir de PostgreSQL. Celle-ci traite les lignes activées à cache vide. Le browser MCP de dotation est initialement désactivé et le mode sandbox requis refuse la découverte stdio globale sur le panneau. Le navigateur partagé et les profils du runner ont leurs propres conditions. La vérification de mise à jour est un opt-in de requête GitHub depuis la route santé, distinct du script de mise à jour. S068–S077, S084 et S086.

## 4. Verdicts par opération

Les statuts représentent l’admissibilité statique actuelle. Ils ne lèvent aucune restriction d’A01 et ne constituent pas une autorisation du pilote.

| Opération | Verdict | Décision et conditions |
|---|---|---|
| Ouverture du workspace en mode de confiance | **DÉCONSEILLÉ** | Profil distant avec extensions dont les critères correspondent au dépôt et venv issue d’un autre checkout. L’ouverture pour inspection seule relève d’un profil isolé en mode restreint. |
| Utilisation de Codex dans le dépôt | **SOUS CONDITIONS** | Utilisation d’inspection dans une session bornée aux lectures explicites, sans approbation automatique ni MCP de ce profil. Le profil utilisateur observé accorde une confiance et déclare deux MCP globaux. Vérifier la configuration effective du client avant de l’utiliser pour une nouvelle session. |
| Activation des configurations MCP | **NON QUALIFIÉ** | Deux déclarations utilisateur et des transports, profils et lignes persistées côté ARTEX. Examiner chaque binaire, destination, en-tête, jeton, autorité d’outil et règle d’amorçage avant admission. |
| Installation des dépendances | **DÉCONSEILLÉ** | Les parcours ARTEX peuvent provisionner l’hôte, lancer des cycles, dépendre d’un toolchain téléchargé ou démarrer l’application dans la foulée. Une admission limitée au cache de dépendances du SDK à sources et toolchain vérifiés nécessite un périmètre propre. |
| Compilation | **SOUS CONDITIONS** | Seul un build simple du SDK, toolchain local épinglé, cache vérifié, environnement jetable sans secrets et sans tests ni génération, est candidat à qualification. La chaîne ARTEX incluant Node, dépendances et build autonome reste **NON QUALIFIÉE**. |
| Construction des images Docker | **NON QUALIFIÉ** | Les recettes exécutent du code téléchargé, avec des niveaux d’épinglage différents. Qualifier les sources et recettes avec un builder isolé. Analyse complète des images prévue en A04. |
| Démarrage de l’application | **DÉCONSEILLÉ** | Effets possibles dès le boot sur DB, fichiers, processus, réseau et tâches persistées. Les trajectoires état neuf et reprise doivent faire l’objet de qualifications distinctes avec données synthétiques et frontières effectives. |
| Activation des workflows CI/CD | **NON QUALIFIÉ** | Aucun workflow racine au pin. Une activation demanderait une transposition et des décisions sur les privilèges du runner, les événements PR, la confidentialité DeepSeek, les droits OIDC et les registres de publication. |

## 5. Limites et état de clôture

- La preuve est statique. Elle ne démontre ni l’efficacité des garde-fous sur une plateforme précise, ni le comportement cumulatif des extensions de poste, runtimes, shells, actions distantes, binaires de test ou dépendances transitives. L’analyse de sécurité du code des capacités de tâche et des images demeure à conduire dans les étapes pertinentes. Les entrées binaires proviennent du commit comparé et n’ont pas été ouvertes en tant que programmes.
- Les déclarations des extensions VS Code ont été lues, sans observation d’un lancement, du profil client Windows ou des activation states effectifs. Les sous-jacents des montages privés, la politique gérée effective du client Codex, les programmes MCP utilisateur réels, la base ARTEX, ses profils dynamiques et les secrets du poste ou de GitHub sont hors preuve. Les statuts de workflows d’autres refs et les paramètres Actions du dépôt n’ont pas été vérifiés.
- L’analyse d’activation connaît le commit et l’état visible du checkout. Toute modification du profil, du répertoire d’ouverture, du workspace Go, du contexte Docker ou des données persistées change la population effectivement exécutable.
- Priorités soumises au pilote après A01. Maîtriser le profil d’ouverture et les MCP utilisateur, retirer l’interprétation shell de `.env`, délimiter le provisionnement et les qualifications SDK/ARTEX, traiter le socket et les overlays privilégiés, puis examiner séparément la reprise applicative et les déploiements CI. Les recommandations détaillées sont dans [FINDINGS.md](FINDINGS.md).
- Vérifications de livraison. HEAD et branche conservés. Comparaison des fichiers suivis à l’index et à l’arbre épinglé. SHA-256 de l’index et de la configuration Git locale concordants avant/après. Registres vérifiés pour l’unicité des entrées, la couverture de l’index et les références de lignes. Aucun changement de code, de configuration, d’index ou de référence Git. Le manifeste couvre les quatre pièces de contenu avec des chemins relatifs. [SHA256SUMS.txt](SHA256SUMS.txt).

**A01 P1 soumis à validation du pilote. A02 demeure en attente.**
