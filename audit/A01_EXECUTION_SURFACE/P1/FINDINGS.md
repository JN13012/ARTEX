# A01 P1 — Constats

Les criticités évaluent l’impact si le déclencheur et ses conditions sont réunis. Elles ne valent pas constat d’incident. Les conditions de présence à la racine, de configuration et d’accès figurent dans [le registre des surfaces](EXECUTION_SURFACES.csv).

## A01-F01 — Le profil du poste ajoute des capacités au-delà du checkout

**Criticité élevée · Confiance élevée sur les références locales, moyenne sur leur sélection effective.**

**Preuves** `.gitignore:17-23`, `.vscode/settings.json:1-3`, `.venv/bin/activate:78-105`, `.venv/bin/argos:1-10`, `.venv/lib/python3.13/site-packages/argos.pth:1`, `AGENTS.md:1-27`, `sdk/AGENTS.md:1-25`, `/home/cyber/.codex/config.toml:46-47`, `/home/cyber/.codex/config.toml:59-65`, manifestes des extensions Python, Go et Actions cités en S087.

Le checkout contient un environnement ignoré. Le lanceur Argos, plusieurs activateurs et le chemin injecté par le fichier `.pth` désignent l’ancien espace Argos. Si le profil VS Code, Python ou un shell le sélectionne, son interpréteur et ses imports peuvent atteindre des sources hors de la révision auditée. Le réglage Pylance visible règle le typage et ne désigne aucun interpréteur. Les répertoires projet `.codex/`, `.agents/` et `.aws/` sont exposés comme des montages tmpfs vides dans cette session. Le profil utilisateur Codex lisible déclare ATROX de confiance et deux MCP globaux, un serveur lancé par commande et un serveur HTTP. L’activation effective de ces entrées dépend du client et de ses règles. Les manifestes VS Code distants déclarent des événements liés à `.venv`, aux langages du dépôt et aux workflows imbriqués. Le dossier `ATROX/skills/` contient des instructions applicatives dont la lecture par Codex est un accès à des données importées.

**Correction** — Utiliser un profil d’inspection isolé, sans sélection de la venv héritée, outil de projet en arrière-plan, extension non approuvée ou couche de configuration importée. Pour Codex, limiter les outils à la lecture explicite, maintenir le sandbox et vérifier les couches de confiance et d’approbation du client utilisé.

## A01-F02 — Ouverture active d’une page de licence et capture navigateur

**Criticité modérée pour la page, élevée pour une capture mal dirigée · Confiance élevée.**

**Preuves** `ATROX/knowledge/licenses/CWE-TERMS.html:15-34`, `ATROX/knowledge/licenses/CWE-TERMS.html:270-282`, `ATROX/scripts/knowledge/build.py:230-232`, `ATROX/extension/manifest.json:2-9`, `ATROX/extension/background.js:140-166`, `ATROX/extension/background.js:169-187`.

Le corpus contient une page HTML avec JavaScript local à l’origine et scripts distants d’Osano et Google. Une ouverture active peut produire des requêtes tierces et exécuter leur contenu dans le contexte de la page. L’extension Chromium, chargée séparément, dispose de `debugger`, `storage`, `tabs` et de droits hôtes étendus. Une capture sélectionnée peut lire puis envoyer les en-têtes et corps vus dans l’onglet vers le serveur configuré. Le code exige URL et jeton pour l’envoi.

**Correction** — Préserver la pièce de licence et imposer sa consultation comme texte ou dans un rendu sans script/réseau. Qualifier l’extension séparément, limiter les destinations et établir une politique de capture et d’expurgation des sessions authentifiées.

## A01-F03 — L’installation web peut installer une chaîne de hooks Git si l’agencement change

**Criticité modérée · Confiance élevée.**

**Preuves** `.git/config:1-19`, `.git/hooks/`, `ATROX/web/package.json:14`, `ATROX/web/.husky/pre-commit:1-5`, `ATROX/web/src/scripts/generate-theme-presets.ts:102-112`, [Husky v9.1.7, garde et installation du hook](https://github.com/typicode/husky/blob/v9.1.7/index.js#L8-L25).

Le chemin `prepare` remonte de `ATROX/web` à `ATROX/`. Husky vérifie l’existence de `.git` dans le répertoire courant avant de configurer `core.hooksPath`. Le `.git` de ce checkout est un niveau plus haut et seuls les samples sont présents au chemin Git observé. Dans un checkout autonome ARTEX, Husky peut écrire la configuration Git et préparer des wrappers. Le hook qui s’exécute alors au commit régénère une source de thème, en modifie l’indexation et exécute lint-staged. Le réglage global Git inclut aussi un éditeur externe pour les opérations interactives.

**Correction** — Conserver l’installation sans cycles pendant l’évaluation. Vérifier le chemin effectif des hooks et le contenu du hook après tout changement de racine ou opération de préparation. Isoler la génération et l’indexation en opérations explicitement autorisées.

## A01-F04 — Le workspace SDK et la copie ARTEX ont des chaînes Go différentes

**Criticité modérée · Confiance élevée sur les manifestes, moyenne sur la résolution d’un poste donné.**

**Preuves** `go.work:1-8`, `sdk/go.mod:1-11`, `ATROX/go.mod:1-11`, `ATROX/go.mod:100`, `ATROX/build.sh:235-248`, `third_party/pty/mktypes.bash:1-19`, `third_party/pty/types.go:1-6`, `third_party/pty/ioctl_solaris.go:1-22`.

Le workspace requiert Go 1.27.5, sélectionne uniquement `sdk` et résout PTY et VT10x localement. Un environnement autorisant la sélection automatique peut obtenir puis exécuter un autre toolchain. Les opérations du module ARTEX, dont le build Docker dans son propre contexte, passent par son manifeste et la substitution Norma distante. Le build normal du SDK exclut les sources de génération CGO de pty, marquées `ignore`. Le script de génération appelle explicitement cgo. Les entrées `main`, `init` et `TestMain` ont des moments d’exécution différents, et les tests peuvent exécuter le code de test et ses imports. Aucune directive `go:generate` repérée dans les blobs suivis.

**Correction** — Pour une future qualification, figer le toolchain et séparer les environnements SDK et ARTEX, leurs révisions et caches. Vérifier les dépendances externes et confiner génération et tests indépendamment d’un build simple. [Sélection des toolchains Go](https://go.dev/doc/toolchain), [Exécution de go generate](https://pkg.go.dev/cmd/go#hdr-Generate_Go_files_by_processing_source).

## A01-F05 — L’installateur peut modifier durablement l’hôte

**Criticité élevée · Confiance élevée.**

**Preuves** `ATROX/install.sh:104-187`, `ATROX/install.sh:263-278`, `ATROX/install.sh:312-337`, `ATROX/install.sh:343-408`.

Si Docker manque et que l’opérateur accepte l’installation Linux, une branche remet la réponse de `get.docker.com` directement au shell sans empreinte liée à la révision. La branche APT peut supprimer une définition de dépôt, installer des paquets et activer le service. La logique demande l’ajout de l’utilisateur au groupe Docker. La suite entraîne build et démarrage, avec données ou secrets écrits dans `.env` ou `config.json`. Le script durcit `config.json` après création et la branche qui génère `.env` laisse les permissions initiales dépendre du modèle et du contexte de création.

**Correction** — Sortir le provisionnement du moteur de l’installation applicative. Réserver les opérations administrateur à des étapes séparées et épinglées. Créer les fichiers sensibles avec un mode restrictif dès leur ouverture et qualifier séparément les phases build et démarrage.

## A01-F06 — Plusieurs étapes de build exécutent du code de dépendances

**Criticité élevée · Confiance élevée sur les points d’exécution, moyenne sur les effets transitifs.**

**Preuves** `ATROX/Dockerfile:16-51`, `ATROX/Dockerfile:97-165`, `ATROX/Dockerfile:166-184`, `ATROX/Dockerfile:230-285`, `ATROX/Dockerfile:299-315`, `ATROX/Dockerfile.mcp-rea:60-89`, `ATROX/jepa_service/pyproject.toml:23-35`, `ATROX/.github/workflows/ci.yml:390-399`, `ATROX/.github/workflows/release.yml:17-26`.

Le build alterne des contrôles forts (digests des bases, empreintes d’actifs, commits de données, installation à hashes pour BBOT ou JEPA) et des références à résolution variable (frontend Dockerfile, APT/APK, graphe pip général, extras BBOT, installation npm globale). Certains outils importés sont exécutés pendant le build, sous l’UID de l’étape, avant l’assemblage de l’image finale. BBOT lance une installation d’extras hors du lock de base et le build vérifie un hook de chargement Python apporté par une dépendance. `npm ci --ignore-scripts` coupe les cycles d’installation dans les branches concernées. L’appel explicite de Next/PostCSS exécute encore du code, et la CI et la release utilisent un `npm ci` ordinaire. Le chemin PEP 517 de JEPA en installation manuelle diffère de la consommation de roues hashées dans Docker.

**Correction** — Qualifier les résolutions et scripts exécutés, ancrer toutes les sources des étapes privilégiées, utiliser un builder jetable sans secrets ni socket hôte et limiter ses sorties réseau. Reporter l’analyse complète des fichiers présents dans les images à A04. [Comportement de npm ci](https://docs.npmjs.com/cli/v11/commands/npm-ci/).

## A01-F07 — Deux scripts traitent le fichier `.env` comme du code shell

**Criticité élevée · Confiance élevée.**

**Preuves** `ATROX/scripts/backup.sh:38-44`, `ATROX/scripts/backup.sh:71-109`, `ATROX/reset-password.sh:267-293`, `ATROX/hardening/apply-intercept-rules.sh:5-8`, `ATROX/hardening/apply-intercept-rules.sh:29-37`.

La sauvegarde et le reset Docker sourcent `.env` dans le shell appelant. La confirmation du reset arrive après ce sourçage. L’impact correspond aux droits effectifs de l’opérateur, notamment accès au stockage, aux secrets et au moteur Docker. Le chemin de sauvegarde crée aussi des dumps et archives contenant des données privées dans un répertoire choisi. Le script de durcissement montre une autre chaîne interne au projet, où `psql` utilise l’environnement déjà fourni au conteneur.

**Correction** — Supprimer le sourçage shell. Déléguer la lecture à un parseur de données strict ou à l’environnement du service, limiter les clés admissibles et créer les sauvegardes avec des permissions restrictives. Qualifier la maintenance et la rotation seulement sur une copie de données dédiée.

## A01-F08 — Le runner et certains overlays touchent directement des ressources de l’hôte

**Criticité élevée · Confiance élevée sur la configuration, moyenne sur les protections effectives.**

**Preuves** `ATROX/docker-compose.yml:144-202`, `ATROX/docker-compose.yml:230-263`, `ATROX/docker-compose.egress.yml:16-34`, `ATROX/egress-guard/entrypoint.sh:61-143`, `ATROX/egress-guard/entrypoint.sh:197-219`, `ATROX/docker-compose.ghcr.yml:140-179`, `ATROX/docker-compose.bench.yml:11-24`.

Le runner dispose directement du socket moteur, malgré sa réduction de capacités Linux. L’autorité dépend du daemon derrière le socket et de son identité effective. Le panneau peut lire les montages données, clés et skills. L’overlay egress agit sur le pare-feu et le DNS du namespace hôte avec des capacités réseau. Un redémarrage ou un arrêt non géré doit être examiné pour les règles restantes. Le déploiement GHCR référence des images amont par tag. Le benchmark hôte référence un Dockerfile absent du commit, ainsi qu’un fichier d’environnement local requis. Helm possède des frontières distinctes, notamment le RBAC runner, les policies d’admission et la mise en œuvre du CNI.

**Correction** — Isoler le moteur de qualification et vérifier son accès effectif, séparer les overlays privilégiés, ancrer les images par digest et contrôler montages, réseaux, CNI et autorisations. Donner à A04 la liste des familles d’images et des étapes d’exécution relevées. [Surface du daemon Docker](https://docs.docker.com/engine/security/#docker-daemon-attack-surface).

## A01-F09 — CI importée inactive, avec exécution du checkout si elle est transposée

**Criticité élevée si transposée · Confiance élevée.**

**Preuves** `.github/CODEOWNERS:1`, `ATROX/.github/workflows/ci.yml:3-7`, `ATROX/.github/workflows/ci.yml:80-145`, `ATROX/.github/workflows/ci.yml:251-279`, `ATROX/.github/workflows/ci.yml:382-438`, `third_party/pty/.github/workflows/test.yml:19-49`.

L’arbre racine du commit contient CODEOWNERS et aucun workflow racine. Si la CI ARTEX était portée à la racine, le code d’un checkout de PR pourrait être compilé puis exécuté sur le runner, y compris un sous-ensemble de tests Go explicitement lancé avec `sudo`. Le retrait du DSN pour ce test borne une donnée, tandis que le processus reçoit des droits root sur le runner. Plusieurs jobs n’explicitent pas leurs permissions et dépendent des réglages du dépôt. Les workflows de pty sont imbriqués et utilisent des références `@v4` mutables. L’action composite de contrôle Go installe govulncheck sur une référence mobile après ses sous-étapes checkout et setup-go épinglées. [Manifeste govulncheck épinglé](https://github.com/golang/govulncheck-action/blob/032d45514ae346b1db93c04b0c90b841c370344f/action.yml#L43-L57).

**Correction** — Concevoir une CI ATROX à privilèges minimaux, avec identifiants absents des jobs de PR, sans exécution privilégiée de code externe, et séparer la qualification root sur des runners jetables, dédiés et alimentés par des révisions revues. Vérifier les actions et services d’image avant admission. [Sécurité de GitHub Actions](https://docs.github.com/en/actions/reference/security/secure-use).

## A01-F10 — Le bot CI exporte du contenu GitHub puis peut publier la réponse

**Criticité élevée pour un dépôt à données privées ou sensibles · Confiance élevée.**

**Preuves** `ATROX/.github/workflows/bot.yml:3-34`, `ATROX/.github/scripts/bot.sh:20-44`, `ATROX/.github/scripts/bot.sh:52-110`, `ATROX/.github/scripts/bot.sh:223-295`.

Si le workflow devient actif et reçoit sa clé, des événements GitHub sélectionnés provoquent un transfert à DeepSeek. Un titre, un corps, une question, le résumé des chemins ou un extrait de diff peuvent entrer dans ce flux. La réponse peut entraîner commentaire, réaction ou labels selon la branche et les droits du jeton. Des réponses apparaissent aussi dans les journaux du workflow. Les critères de mention, limites de taille, absence de clé et filtre de labels encadrent l’activation ou certaines sorties.

**Correction** — Conserver le bot dormant. Traiter séparément l’autorisation des transferts externes, la revue du contenu envoyé, le contrôle des sorties et des logs, les permissions événementielles et l’adaptation des rôles au dépôt ATROX.

## A01-F11 — Le pipeline release demande des droits de publication et d’attestation

**Criticité élevée si transposé · Confiance élevée.**

**Preuves** `ATROX/.github/workflows/release.yml:2-10`, `ATROX/.github/workflows/release.yml:84-153`, `ATROX/.github/workflows/release.yml:160-203`, `ATROX/.github/workflows/release.yml:219-287`.

Un push de tag `v*` donnerait accès aux branches de publication Release et images si le workflow était actif. Le dispatch évite les logins et les pushes conditionnés à l’événement push, mais produit des artefacts et demande encore les droits OIDC et attestations pour le job release. Le job qui publie les images sandbox référence un namespace ARTEX fixe. Les 16 références d’actions ARTEX sont des SHA complets et leurs manifestes existent à ces révisions. L’action QEMU emploie par défaut une image auxiliaire au tag mobile. La version Buildx reste non renseignée dans le workflow. [Manifeste QEMU épinglé](https://github.com/docker/setup-qemu-action/blob/99012661954931238ded8c8b007157a8430204e1/action.yml#L9-L13), [manifeste Buildx épinglé](https://github.com/docker/setup-buildx-action/blob/f87e5991a6d7451dcb8d9637bfbc97413f497069/action.yml#L9-L20). Le même SHA checkout porte deux commentaires de version différents dans release, à contrôler lors de toute réutilisation.

**Correction** — Définir les destinations ATROX, limiter les droits des jobs et le périmètre OIDC, protéger les tags, dissocier les essais des publications et vérifier la chaîne d’artefacts et les dépendances des actions.

## A01-F12 — Mise à jour manuelle sur une référence mobile et contrôle de version distinct

**Criticité modérée · Confiance élevée.**

**Preuves** `ATROX/update.sh:81-96`, `ATROX/update.sh:226-284`, `ATROX/server/update_check.go:15-85`, `ATROX/server/server.go:1290-1308`.

Le script propose par défaut un pull fast-forward suivi de rebuild, et recrée les services en variante Docker. Un fast-forward respecte l’historique Git, mais sort du commit examiné lorsque la branche a avancé. Le contrôle de version applicatif, lui, lit un opt-in à l’initialisation et ne contacte GitHub qu’à partir de la route de santé. Ce code se limite à retourner la disponibilité d’un tag, avec un cache de 24 heures.

**Correction** — Traiter la révision de mise à jour comme une nouvelle admission, vérifier sa provenance avant compilation et distinguer l’autorisation du contrôle de version vers GitHub de celle de l’installation d’un nouvel artefact.

## A01-F13 — Les MCP persistés peuvent être découverts automatiquement au démarrage

**Criticité élevée · Confiance élevée pour la chaîne locale, moyenne pour les serveurs et profils réels.**

**Preuves** `ATROX/server/server.go:384-397`, `ATROX/server/mcpdiscover.go:26-133`, `ATROX/db/db.go:338-362`, `ATROX/mcphttp/client.go:147-225`, `ATROX/mcphttp/ssrf.go:82-118`, `sdk/mcp/stdio.go:32-49`, `ATROX/cmd/artex-mcp-server/main.go:264-405`.

Aucune configuration MCP d’IDE ou de Codex n’est présente dans la vue projet. Le panneau, lui, réutilise les lignes activées de sa base et découvre celles à cache vide. Stdio sur le panneau est refusé pour la découverte globale en mode sandbox requis. En mode admissible, stdio lance un processus via l’identité configurée. HTTP/SSE effectuent l’initialisation distante, sous contrôles d’adresse et de redirection, avec en-têtes éventuellement sensibles et choix TLS propre au connecteur. Le navigateur stock est initialement désactivé. Les profils runner et le navigateur partagé préparé sont des voies distinctes. Le serveur stdio externe ARTEX peut, selon les droits de son jeton, atteindre des opérations d’écriture de l’API.

**Correction** — Vérifier configuration, DB et révisions des serveurs avant activation. Exiger une décision par serveur et destination, restreindre environnement et jetons, et différer la découverte automatique jusqu’à une admission explicite.

## A01-F14 — Une recherche du SDK peut installer un exécutable global

**Criticité élevée · Confiance élevée.**

**Preuves** `sdk/tool/search.go:195-240`, `sdk/tool/ripgrep.go:34-89`, `sdk/cmd/agentcore/main.go:29-92`, `ATROX/server/datadir_private.go:10-19`, `ATROX/server/manager.go:463-466`.

Si `rg` manque, le SDK peut lancer une installation npm globale non épinglée. Le premier Grep, ou l’appel explicite de préchauffage par un intégrateur, suffit quand les gardes sont inactives. Le panneau ARTEX configure la garde qui désactive l’installation via Norma. Le CLI SDK n’installe pas ce garde-fou dans son point d’entrée et expose en plus un mode d’approbation automatique. Selon le préfixe et les droits npm, la résolution pourrait écrire hors du workspace et charger des scripts de dépendances sous l’identité de l’utilisateur.

**Correction** — Supprimer le fallback installateur ou appliquer un opt-in explicite et un artefact épinglé, utiliser le fallback Go par défaut et vérifier les permissions du CLI et de chaque intégrateur.

## A01-F15 — Démarrer avec des données existantes peut rétablir des effets métier

**Criticité élevée · Confiance élevée sur la reprise, moyenne sur l’état effectif.**

**Preuves** `ATROX/cmd/artex/main.go:253-357`, `ATROX/server/isolation.go:74-96`, `ATROX/db/db.go:186-245`, `ATROX/server/server.go:351-448`, `ATROX/server/task_archives.go:39-115`, `ATROX/server/traffic_retention.go:68-85`, `ATROX/server/dnslog_oob.go:48-160`, `ATROX/dev.sh:13-21`.

Avant ou pendant l’ouverture de l’API, le binaire peut se ré-exécuter, lancer une sonde d’isolation, ouvrir PostgreSQL, écrire des clés ou un schéma, reconstruire l’état puis réadmettre le travail déjà autorisé selon les données persistées. Des boucles de fond peuvent traiter des captures, des jobs d’archive, des notifications ou des sessions actives. Les flags de télémétrie et les destinations externes ajoutent leurs propres flux. Le garde d’isolation ferme par défaut toute plateforme en échec, sauf dérogation explicite. Le commentaire de `dev.sh` décrivant un démarrage dégradé automatique contredit ce contrôle.

**Correction** — Qualifier séparément le démarrage neuf et la reprise avec des données synthétiques, isoler stockage et réseau, garder les dérogations d’isolation désactivées et imposer une décision explicite avant restauration de tâches à effets. Aligner la documentation dev sur le garde réellement appliqué.

## A01-F16 — Le README racine décrit un état applicatif antérieur

**Criticité faible · Confiance élevée.**

**Preuves** `README.md:14-31`, `go.work:1-8`, `ATROX/go.mod:1-11`, `ATROX/cmd/artex/main.go:93-142`, `sdk/cmd/agentcore/main.go:29-92`.

Le README indique que seule la reprise Norma existe et réduit le SDK au paquet `llm/`. L’arbre épinglé contient aussi la copie ARTEX et d’autres paquets et exécutables SDK. L’écart pourrait conduire à appliquer la procédure d’évaluation du SDK à la copie applicative.

**Correction** — Lors d’un changement autorisé, documenter le module SDK sélectionné à la racine, la copie ARTEX, les outils préexistants et leur statut de qualification.
