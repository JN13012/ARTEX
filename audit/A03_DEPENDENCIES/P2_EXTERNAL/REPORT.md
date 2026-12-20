# A03 P2 · Appels externes de l’installation au démarrage

20 décembre 2026 · [ATROX 81d8b125](https://github.com/JN13012/ATROX/tree/81d8b125f87424c2a9a7299e8b65700db88cfeda) · [Registre](../../findings.md) · [Installation](../../diagrams/02-installation.md)

**Avis pour le WSL principal : différer l’installation et le lancement.** Le risque concret vient des programmes tiers exécutés pendant la construction, des droits du moteur et de la reprise d’état. Aucune preuve de porte dérobée ou de vol délibéré dans les chemins examinés. L’absence de trafic clandestin n’est pas démontrée.

## Portée et méthode

Lecture des deux branches de [install.sh](../../../ATROX/install.sh#L312-L420), du [Compose principal](../../../ATROX/docker-compose.yml), des quatre recettes, des manifestes et des chemins de démarrage cités. Rapprochement avec A01-F05/F06, [S01](../../A02_MALWARE/P2-B/REPORT.md) et [P1 Go](../P1_GO/REPORT.md). Les lignes de code indiquent un appel possible. Cache, architecture, configuration et état déterminent son effet. Les destinations par défaut peuvent être remplacées par un miroir ou un proxy. Aucun téléchargement de dépendances, build, lancement, test ni capture réseau. Les sources GitHub consultées ne prouvent pas le contenu d’une archive distribuée.

## A03-F014 · Les verrous BBOT couvrent une partie de la construction

[Dockerfile 259–285](../../../ATROX/Dockerfile#L259-L285). Après jointure des lignes continuées et exclusion des commentaires et lignes vides, [60 exigences](../../../ATROX/requirements-bbot.lock) et [2 exigences](../../../ATROX/requirements-bbot-meteorjson.lock) comportent chacune une version exacte et au moins un champ SHA-256. Les deux appels pip exigent des empreintes. L’étape suivante délègue d’autres installations à BBOT 3.1.0.

Le tag amont v3.1.0 pointe sur `beca7d2fadeae998acb23b6c5c375f42acceb316`. La [CLI](https://github.com/blacklanternsecurity/bbot/blob/beca7d2fadeae998acb23b6c5c375f42acceb316/bbot/cli.py#L293-L315) sélectionne les modules préchargés de type scan et output. Le [gestionnaire](https://github.com/blacklanternsecurity/bbot/blob/beca7d2fadeae998acb23b6c5c375f42acceb316/bbot/core/helpers/depsinstaller/installer.py#L355-L400) peut utiliser APT, shell, pip et tâches Ansible partagées ou propres au module. Deux exemples vérifiés :

- [retirejs](https://github.com/blacklanternsecurity/bbot/blob/beca7d2fadeae998acb23b6c5c375f42acceb316/bbot/modules/retirejs.py#L46-L75) déclare une archive Node sur nodejs.org. ATROX adapte l’architecture sur arm64.
- [gowitness](https://github.com/blacklanternsecurity/bbot/blob/beca7d2fadeae998acb23b6c5c375f42acceb316/bbot/modules/gowitness.py#L32-L52) déclare Chromium, aiosqlite et un exécutable sur GitHub Releases. Les deux verrous initiaux ne garantissent pas l’intégrité de cet exécutable.

Les simulations mentionnent example.com et tolèrent des erreurs. Aucun contact avec ce domaine n’a été observé ou exclu. Inventaire amont partiel. R24 exige de rapprocher les actions réellement sélectionnées et chaque artefact secondaire de son origine et de son empreinte.

## A03-F015 · Deux dépendances Python concernées par des avis publiés

Le [pip général](../../../ATROX/Dockerfile#L177-L185) fixe huit versions directes, sans verrou complet des transitives ni vérification locale par empreinte à cette étape. Il est distinct du venv BBOT.

| Exigence | Condition à vérifier avant exposition | Limite |
|---|---|---|
| [Requests 2.32.3](https://github.com/psf/requests/security/advisories/GHSA-9hjg-9r4m-mvj7) | Version antérieure au correctif 2.32.4. Une URL malveillante peut entraîner la divulgation d’identifiants si un fichier .netrc exploitable est accessible au client. | Aucun accès au .netrc du poste ni transfert démontré. |
| [Jinja2 3.1.4](https://github.com/pallets/jinja/security/advisories/GHSA-cpwx-vrp4-4pq7) | Version dans la plage affectée ≤ 3.1.5. Le risque suppose le rendu de modèles dont le contenu est contrôlé par un tiers. | Aucun tel rendu démontré dans le démarrage. |

Revue ciblée de deux avis, sans conclusion sur les autres versions. R24 et A05 doivent confirmer les versions finales et les usages concernés. Examiner les mises à jour en A08 avant exposition.

## A03-F016 · Le verrou web ne couvre pas Playwright global

[Web](../../../ATROX/web/package-lock.json) : comptage des clés de packages hors racine. 674 entrées, dont 668 avec URL sur registry.npmjs.org et intégrité SHA-512, six intégrées (inBundle) sans URL ni intégrité individuelle. Aucun marqueur hasInstallScript. Le [build web](../../../ATROX/Dockerfile#L16-L24) ignore les scripts pendant npm ci puis exécute explicitement Next. La télémétrie Next est désactivée dans cet étage. La [voie locale](../../../ATROX/install.sh#L395-L408) ne fixe pas ce paramètre.

[Playwright](../../../ATROX/Dockerfile#L301-L315) installe globalement MCP 0.0.86, CLI 0.1.25 et Playwright 1.65.1 sans désactivation explicite des scripts. Deux appels d’installation Chromium, dont un avec dépendances système. Cache et versions peuvent éviter un second transfert. R24 doit vérifier les sous-dépendances, les scripts, les archives navigateur et leurs origines. Le navigateur MCP désactivé au démarrage n’empêche pas ces installations.

## Autres entrées examinées

| Phase | Ce qui est établi | Ce qui reste ouvert |
|---|---|---|
| Ubuntu | [Docker absent et choix accepté](../../../ATROX/install.sh#L104-L155) : get.docker.com vers le shell. Docker présent évite ce chemin. | Script distant variable. Le mode local avec PostgreSQL existant évite le provisionnement Docker. |
| Go | [86 exigences](../../../ATROX/go.mod), deux entrées h1 par exigence dans [go.sum](../../../ATROX/go.sum) après remplacement Norma. | Graphe effectif, archives, toolchain et routes proxy/VCS. R34. |
| Images | Les dix FROM des [quatre recettes](../../diagrams/03-docker.md) ont un digest. PostgreSQL est épinglé dans Compose, par tag en mode local. Le frontend BuildKit docker/dockerfile:1 et les index APT restent mobiles. | Digests réellement obtenus, couches, paquets et scripts système. A04. |
| Panneau | [GitHub, Node et contrôles](../../../ATROX/Dockerfile#L97-L242) : six archives avec vérifications, deux dépôts avec contrôle de révision, Node téléchargé avec empreinte. Des binaires sont exécutés pendant le build. | Provenance indépendante et communications de ces exécutables. |
| Worker | [Recette](../../../ATROX/Dockerfile.worker) : archive GitHub, pip avec empreintes et imports Frida, outils Android de dl.google.com sur amd64. | Artefacts, code de construction et dépendances système. |

## Démarrage et données

- [Entrée serveur](../../../ATROX/cmd/artex/main.go#L245-L345) : préparation de droits et [sonde PostgreSQL](../../../ATROX/server/isolation_unix.go) possibles avant refus d’isolation. Puis connexion au stockage, migrations et sonde runner en mode requis. La destination PostgreSQL dépend de la configuration.
- [Télémétrie](../../../ATROX/telemetry/telemetry.go#L40-L90) : export conditionné par les variables OTLP et la désactivation du SDK. Compose relaie des variables du poste. Examiner le contenu des traces et les en-têtes sans publier leurs valeurs. [Mise à jour](../../../ATROX/server/update_check.go#L15-L70) : lecture optionnelle de la version sur api.github.com, sans installation par cette fonction.
- [Gestionnaire](../../../ATROX/server/manager.go#L463-L466) : [désactivation de l’installation de ripgrep](../../../ATROX/server/datadir_private.go) par NORMA_RIPGREP_NO_INSTALL=1. Retirer cette alerte du démarrage normal. Maintenir R26 pour le SDK autonome.
- [Serveur](../../../ATROX/server/server.go#L350-L404) : configuration LLM enregistrée ou héritée, archivage, notifications et reprise selon l’état. Le chargement du fournisseur ne prouve aucun envoi de prompt. [Découverte MCP](../../../ATROX/server/mcpdiscover.go#L113-L132) si activé, sans outils en cache et autorisé. Connexion distante ou processus local selon transport. [Navigateur désactivé sur base neuve](../../../ATROX/db/db.go#L339-L362). Les destinations S3, Telegram, SMTP et MCP effectives restent inconnues.
- [Récupération Docker](../../../ATROX/sandbox/docker.go#L387-L453) : les proxies reconnus par étiquettes peuvent être supprimés avant toute mission. R25 et A02-F030 restent bloquants sur moteur partagé.

## Décision de sortie

Le périmètre statique ci-dessus est documenté. La qualification globale reste ouverte. Voir les [contrôles restants](../../roadmap.md#suite-externe). Aucune autorisation d’acquisition, de compilation ou de lancement. Aucun changement de code ni de version.
