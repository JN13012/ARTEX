# ARTEX et Norma — Outils, intégrations et contrats métier

Étude 06 d’Argos V2, clôturée et validée pour publication à la portée statique locale de la remise P4-FIX. ARTEX est décrit à `becc47a58fa8859274a9fcd5cd9e599173f5445b` et Norma F v0.4.12 à `6f8b270a424f028cd4657b6a91dd92277b13163b`. La comparaison V1 porte sur `e28b135aeecbfc5b948efdd1457e7e5f4816ee68`. Le cadre V2 et l’ancien TOOLS sont pris à `9e2749947dcf4990be6775c7dd42f98ceeeab348`. L’étude 04 publiée à `1118c9e44150bc7c48783b6f883d2761e9d3eb4c` fournit les contrats de cycle de vie déjà clôturés.

- [Distribution et licences](#distribution)
- [Catalogue](#catalogue) · [66 fiches](#fiches) · [Contrats et effets partiels](#metier)
- [Norma et cycle de vie](#norma) · [Ingestion](#ingestion) · [MCP et ressources](#mcp) · [Navigateur et Traffic](#traffic)
- [Comparaison Argos V1 et questions V2](#argos-v2) · [Frontières](#frontieres) · [Clauses complémentaires](#clauses-complementaires)
- [Arbitrages locaux](#arbitrages-locaux) · [Rattachements historiques](#frontieres-historiques) · [Branches complémentaires](#contrats-support)
- [Oracles statiques](#oracles-fiches) · [Niveaux et dénominateurs](#couverture-technique)

Le [registre](../README.md#archives-etude-06) contient les observations, les références primaires, les assertions et leur provenance. Les qualifications C, P, NE et NA s’appliquent à l’unité et au niveau de lecture indiqués. L5 est NE. Les populations de référence, les arbitrages et les limites de la décision de publication figurent dans les bilans et la validation terminale. [Archives de l’étude 06](../README.md#archives-etude-06)

<a id="modele"></a>
## Lire les états d’un outil

Une recette peut déclarer un programme. Son installation détermine sa **disponibilité**, tandis que le catalogue et la composition de la session déterminent son **exposition**. Le dispatch ou un appel direct établit l’**invocation** par une voie donnée. L’**autorisation** dépend des règles applicables et des contrôles effectifs de cette voie. La **réussite** s’interprète au niveau de l’effet demandé et de l’autorité qui le matérialise. La **preuve** identifie ce qui a été observé, sous quelle identité et avec quel lien à l’effet.

Les exécutables externes, bibliothèques liées, ressources statiques, primitives Norma, fonctions métier, définitions personnalisées et capacités MCP ont chacun leur propre cycle. Un statut persistant, une métadonnée, un compteur d’usage, un résultat de handler, une écriture durable et une assertion de test répondent à des questions différentes. Les contenus importés, les schémas distants et les retours du modèle sont des données de confiance limitée.

<a id="sens-probatoire"></a>
### Interpréter le résultat et sa provenance

Un résultat négatif est une observation d’absence **étayée dans une portée déclarée**. Il exige un protocole, une cible ou population identifiable, un résultat interprétable dans sa fenêtre et une provenance suffisante. Un résultat inconclusif décrit une observation dont la couverture ou la corroboration ne permet pas de trancher. Une donnée absente décrit ce que l’interface n’a pas reçu, a rejeté, n’a pas pu lire ou n’a pas encore indexé, selon le statut disponible. L’absence de preuve et la preuve d’absence sont deux conclusions distinctes.

Un lot vide, tronqué ou partiellement refusé, une projection filtrée, une erreur absorbée et une entrée manquante dans l’index ne portent aucun constat négatif par défaut. Les compteurs de décodage, d’acceptation et d’écriture documentent des étapes d’import avec leurs limites. La validité du format et la présence d’un fait n’attestent ni l’identité du producteur ni la couverture réelle. Les autorités de corroboration et de provenance métier sont à réconcilier avec 05. Le protocole expérimental de preuve négative relève de 11.

<a id="distribution"></a>
## Distribution, disponibilité et dépendances — T01 et T02

L’image Linux amd64/arm64 assemble une sortie frontend, un binaire Go, des archives tierces et un environnement Python Debian. Les distributions applicatives ZIP Linux et macOS amd64/arm64 et Windows amd64 suivent leurs propres cibles. Le build local peut omettre l’interface embarquée. Le développement séparé front/backend fournit une autre voie de disponibilité. Compose peut construire depuis le checkout ou désigner une image GHCR par tag. Les variantes Desktop, SELinux et egress changent respectivement les volumes, l’étiquetage et un composant réseau optionnel. L’initialisation et les volumes peuvent rendre la ressource effectivement lue différente de celle fournie dans l’image. La recette d’évaluation renvoie à un Dockerfile absent au pin. Sa déclaration est conservée et la qualification de l’environnement d’évaluation relève de 11. [Dockerfile](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile)

| Élément | Déclaration et responsabilité chez l’hôte |
| --- | --- |
| Nmap | Paquet Debian, version effective non résolue. Le contrat d’import accepte du XML Nmap. |
| Nuclei, httpx, ffuf | Respectivement 3.11.1, 1.12.0 et 2.3.0. Archives et empreintes par architecture. Les lecteurs traitent du JSONL pour Nuclei et le binaire Go httpx de ProjectDiscovery, distinct du client Python homonyme, et un objet JSON pour ffuf. |
| Subfinder, Katana, Dalfox | Respectivement 2.17.0, 1.8.0 et 3.2.4. Exécutables de release déclarés. Aucun lecteur typé dédié dans les deux points d’entrée de l’étude. |
| SQLmap | 1.9.9 au commit attendu `cceda39208b5aad478de2c3f731df4239d9881f6`. La recette distribue le programme. |
| BBOT | 3.0.2. Environnement Python dédié, dépendances de base verrouillées et résolution séparée pour les modules. Le lecteur JSONL suit l’interface d’événement typé. |
| Nuclei Templates | `v10.5.1`, commit `79fb682760ab3d5b0e22afbb44709353cbebf023`. Jeu de ressources indépendant avec chemin stable dans la recette et mise à jour automatique désactivée. |
| Playwright et Chromium | Playwright 1.64.1, CLI 0.1.22, MCP 0.0.83 et révisions Chromium associées. La recette de navigateur évite le téléchargement npm au démarrage pour la configuration fournie. |
| dnsx | Bibliothèque Go ProjectDiscovery 1.2.3 utilisée par l’enrichissement, avec effets propres sur les actifs. |
| Paquets et utilitaires | Nmap, clients et outils réseau, couche système et outils de traitement. La liste Debian explicite inclut **Hashcat, Hydra et John**, ce qui corrige l’ancien TOOLS. Les chemins vérifiés laissent les autres programmes historiquement non confirmés à leur statut déclaratif ou historique. Gobuster est attesté dans V1. |
| Référentiels, listes et skills | Données distribuées, parfois attachées à une skill. Leur présence n’établit ni la disponibilité d’un callable ni la couverture de leur contenu. |

Go est déclaré en 1.26.11. Le module demandé sous `github.com/Autumn-27/norma` v0.4.11 est remplacé par BaaRai/Norma v0.4.12. `go.sum` fournit des sommes déclarées et Go, frontend, BBOT, paquets système et images reçoivent des degrés différents de verrouillage. Distinguer digest d’image, somme d’archive, commit et tag, résolution de build, métadonnée injectée et tampon Go. Le commit injecté peut primer sur le tampon de build. L’assertion où ce tampon est absent est un cas de fixture. Les workflows déclarent contrôles de version, SBOM ou attestation selon la recette. Aucun artefact exécuté n’est qualifié ici. La racine ARTEX déclare AGPL v3, Norma F déclare Apache-2.0. Les notices et déclarations de paquets restent attachées à leur producteur et à sa révision. La compatibilité de redistribution et les licences transitives demandent leur propre inventaire. [Manifeste Go ARTEX](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.mod) · [Intégration Norma](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK_INTEGRATION.md)

Les recouvrements entre programmes, formats et ressources ont des coûts distincts de maintenance, de licence, de packaging et de validation. Les déclarations bornent les inventaires par recette. L’efficacité individuelle et comparative relève d’essais séparés.

[Dépendances et provenance dans l’étude 01](../01_ARCHITECTURE/ARCHITECTURE.md#5-stack-technique-dépendances-et-provenance)

<a id="inventaire-externe"></a>
### Inventaire des éléments et interfaces déclarés

Les lignes distinguent identité déclarée, disponibilité conditionnelle et interface reconnue. Les dépendances directes et ressources ont leur provenance de recette.

| Élément | Déclaration et rôle | Provenance |
| --- | --- | --- |
| nuclei | Identité : v3.11.1. Mode : Binaire / programme distribué via Dockerfile. Contrat / résultat : ingest_scan_output : nuclei-jsonl ; projection assets/faits, pas lancement par le handler. | [A06-J001](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) |
| httpx (ProjectDiscovery) | Identité : v1.12.0. Mode : Binaire / programme distribué via Dockerfile. Contrat / résultat : ingest_scan_output : httpx-jsonl ; projection assets/faits, pas lancement par le handler. | [A06-J002](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) |
| subfinder | Identité : v2.17.0. Mode : Binaire / programme distribué via Dockerfile. Contrat / résultat : Pas de format d’ingestion dédié établi ; exécution générique possible si disponible et autorisée. | [A06-J003](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) |
| katana | Identité : v1.8.0. Mode : Binaire / programme distribué via Dockerfile. Contrat / résultat : Pas de format d’ingestion dédié établi ; exécution générique possible si disponible et autorisée. | [A06-J004](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) |
| ffuf | Identité : v2.3.0. Mode : Binaire / programme distribué via Dockerfile. Contrat / résultat : ingest_scan_output : ffuf-json ; projection assets/faits, pas lancement par le handler. | [A06-J005](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) |
| dalfox | Identité : v3.2.4. Mode : Binaire / programme distribué via Dockerfile. Contrat / résultat : Pas de format d’ingestion dédié établi ; exécution générique possible si disponible et autorisée. | [A06-J006](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) |
| sqlmap | Identité : 1.9.9, tag+commit. Mode : Binaire / programme distribué via Dockerfile. Contrat / résultat : Pas de format d’ingestion dédié établi ; exécution générique possible si disponible et autorisée. | [A06-J007](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) |
| nmap | Identité : Paquet Debian, version effective non résolue. Mode : Programme de l’environnement système déclaré. Contrat / résultat : nmap-xml via ingest_scan_output ; pas lancement spécialisé. | [A06-J008](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| dnsutils | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J009](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| iputils-ping | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J010](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| netcat-openbsd | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J011](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| inetutils-telnet | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J012](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| whois | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J013](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| arp-scan | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J014](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| arping | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J015](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| fping | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J016](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| iproute2 | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J017](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| netdiscover | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J018](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| net-tools | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J019](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| nfs-common | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J020](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| rpcbind | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J021](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| hashcat | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. Paquet Debian explicitement déclaré au pin. | [A06-J022](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| hydra | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. Paquet Debian explicitement déclaré au pin. | [A06-J023](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| john | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. Paquet Debian explicitement déclaré au pin. | [A06-J024](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| ncrack | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J025](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| openssh-client | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J026](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| ssh-audit | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J027](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| sshpass | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J028](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| python3-impacket | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J029](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| python3-paramiko | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J030](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| python3-scapy | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J031](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| curl | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J032](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| wget | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J033](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| ripgrep | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J034](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| jq | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J035](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| sqlite3 | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J036](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| xxd | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J037](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| git | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J038](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| unzip | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J039](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| xz-utils | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J040](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| vim | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J041](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| ca-certificates | Identité : Paquet Debian, version effective non résolue. Rôle dans l’environnement déclaré. Contrat / résultat : Pas de parser ni clé spécialisée démontrés ; usage par environnement/script selon nature du paquet. | [A06-J042](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |
| requests | Identité : 2.32.3. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J043](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| beautifulsoup4 | Identité : 4.12.3. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J044](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| lxml | Identité : 5.3.0. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J045](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| urllib3 | Identité : 2.2.3. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J046](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| pyyaml | Identité : 6.0.2. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J047](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| jinja2 | Identité : 3.1.4. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J048](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| colorama | Identité : 0.4.6. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J049](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| tqdm | Identité : 4.67.1. Mode : Bibliothèque Python installée pour scripts. Contrat / résultat : Dépendance de scripts ; pas de CoreTool ni parser spécialisé établi. | [A06-J050](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L179-L187) |
| BBOT | Identité : 3.0.2. Mode : Programme distribué venv, extras modules hors lock de base. Contrat / résultat : ingest_bbot JSONL séparé ; scope/intel, résultats partiels, aucune exécution par import. | [A06-J051](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L234-L264) |
| Nuclei templates | Identité : v10.5.1, commit contrôlé. Mode : Ressource de distribution. Contrat / résultat : Templates distincts du binaire ; aucun outil supplémentaire. | [A06-J052](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L138-L159) |
| Playwright | Identité : 1.64.1. Mode : Bibliothèque et navigateur distribués. Contrat / résultat : Navigateur et capture via hôte ; pas de schéma universel des appels distants. | [A06-J053](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L267-L292) |
| Playwright CLI | Identité : 0.1.22. Mode : CLI distribuée, skill documentaire. Contrat / résultat : Sorties fichiers/traces/états ; pas d’importateur spécialisé démontré. | [A06-J054](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L267-L292) |
| Playwright MCP | Identité : 0.0.83. Mode : Serveur MCP stock et découverte dynamique. Contrat / résultat : Outils listés et appels à runtime, visibilité/unlock, proxy/CA ; shared browser conditionnel. | [A06-J055](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/browser_mcp.go#L11-L21) |
| Chromium | Identité : version effective non établie. Mode : Navigateur installé pour BBOT/Playwright et candidat hôte. Contrat / résultat : Surface CDP et ownership du navigateur partagé ; présence effective conditionnelle. | [A06-J056](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L243-L292) |
| dnsx | Identité : v1.2.3 (go.mod). Mode : Bibliothèque Go effectivement importée. Contrat / résultat : Enrich Engine : QueryMultiple A/AAAA/CNAME, queue asynchrone, upserts IP/subdomain ; pas CLI. | [A06-J057](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L28-L94) |
| miekg/dns | Identité : v1.1.72 (go.mod). Mode : Bibliothèque Go effectivement importée. Contrat / résultat : Types A/AAAA/CNAME pour dnsx ; pas exécutable. | [A06-J058](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L27-L75) |
| HTTP Go natif | Identité : stdlib du build. Mode : Sonde interne enrich, WebFetch/custom HTTP distincts. Contrat / résultat : Enrich GET, timeout et body cap, statut/titre/longueur de préfixe, upsert HTTP service ; pas httpx CLI. | [A06-J059](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L104-L127) |
| ScopeSentry | Identité : service distant, version non fixée. Mode : MCP externe et voie de synchronisation hôte. Contrat / résultat : Appels MCP programmatiques, pagination/projection ; pas preuve catalogue distant. | [A06-J060](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_scopesentry.go#L32-L115) |
| rea | Identité : service externe, version non fixée. Mode : MCP décrit, non prouvé disponible. Contrat / résultat : Ressource/outil distant dynamique ; aucun audit tiers ni invocation. | [A06-J061](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/skills/rea/SKILL.md#L1-L18) |
| gobuster | Identité : historique Argos V1, non déclaré Dockerfile ARTEX. Mode : Référence historique, pas distribution ARTEX établie. Contrat / résultat : Ne pas confondre adaptateur historique et intégration actuelle. | [A06-J062](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) |

**Autres logiciels historiquement non confirmés.** Metasploit, Promptfoo, Evil-WinRM, BloodHound, NetExec, Responder, Garak, Mimikatz, Gobuster et OWASP ZAP gardent ce statut pour les déclarations explicites d’installation examinées. Des installations personnalisées, des dépendances transitives et des services externes restent des univers distincts.

#### Licences et notices déclarées

| Logiciel ou ressource | Licence principale rapportée | Provenance |
| --- | --- | --- |
| BBOT | AGPL-3.0 | [D200](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1221) |
| Nuclei | MIT | [D201](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1222) |
| Nuclei Templates | MIT | [D202](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1223) |
| httpx | MIT | [D203](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1224) |
| Subfinder | MIT | [D204](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1225) |
| Katana | MIT | [D205](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1226) |
| ffuf | MIT | [D206](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1227) |
| Dalfox | MIT | [D207](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1228) |
| sqlmap | GPL v2 ou ultérieure avec clarifications propres au projet | [D208](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1229) |
| Playwright | Apache-2.0 | [D209](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1230) |
| Playwright MCP | Apache-2.0 | [D210](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1231) |
| Playwright CLI | Apache-2.0 | [D211](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1232) |
| Nmap | Licence de la version installée à établir | [D212](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L1240) |

Les notices des versions et des ressources gardent leur provenance. Toute décision de redistribution s’appuie sur les conditions de l’artefact effectivement retenu.

<a id="catalogue"></a>
## Catalogue, composition et exposition — T03

La clé métier est un nom. La ligne persistante porte métadonnées, schéma, type, état, et liaisons par identités de rôle ou d’agent selon la surface. Les seeds fusionnent des associations par nom avec les métadonnées du premier constructeur. Une migration peut modifier une liaison sans modifier le constructeur, et une remise aux valeurs par défaut rejoue un ensemble déclaré. L’API d’administration, le resolver de l’hôte, les instances directes et le registre de secours sont des points d’entrée distincts. Le filtrage prend les paramètres courants du contexte et peut les enrichir par des instances conditionnelles. Le repli sur la liste non filtrée lors de certaines erreurs de lecture rend la séparation entre filtrage de catalogue et garde d’autorisation déterminante. Le registre Norma conserve l’ordre de première insertion et remplace l’objet lors d’une insertion ultérieure de même nom. Le resolver hôte peut conserver des objets répétés jusqu’à cette étape. [Catalogue ARTEX](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/toolcatalog.go)

Les [autorités de montage Norma et hôte](#autorites-montage-norma) s’appliquent à ces étapes de composition. L’inventaire contient 65 clés fixes et le helper historique `list_worker_traces`, appelé par délégation depuis `list_task_worker_traces`. Les 68 déclarations relevées dans B sont un comptage de sites, avec collisions ou variantes. Une clé de seed, un nom publié, une primitive native conditionnelle, un nom personnalisé et un nom découvert à distance répondent à des mécanismes différents. Une ligne administrative peut être présente avec liaison vide ou sans contexte compatible. Les schémas publiés peuvent être réparés ou décorés à la composition. Le handler reste l’autorité de validation locale. Un marqueur ReadOnly, Concurrent ou une classe d’écriture renseigne sur les métadonnées et le routage, avec des exceptions comme la réservation de bail ou `expand_digest`.

Tool RAG projette des descriptions et schémas en vue lexicale BM25. L’activation dépend de la composition locale et des capacités différées. `ToolSearch`, l’accès au schéma et `ExecuteExtraTool` ont leurs propres étapes. Une demande de skill visible peut servir au rejeu du déverrouillage d’un nom encore présent dans le registre courant, avec des cas où la trace de demande existe indépendamment du résultat. Les caches de construction, de métadonnées et de santé servent des durées distinctes. Les mutations administratives peuvent affecter une construction future sans changer une session active. Le compteur d’entrée dans un wrapper observe cette entrée et peut inclure des refus ou erreurs. Les voies de délégation directe peuvent produire un effet sans ce compteur.

<a id="metier"></a>
## Contrats métier et effets partiels — T04

### Résultats, écritures et délégations

`jsonResult` encode généralement le JSON métier dans un bloc texte. Une erreur de sérialisation peut produire `Errorf`. Un champ `error` ou un tableau `errors`, l’indicateur de résultat `IsError` et l’erreur Go sont des canaux distincts. `record_fact` accepte des variantes historiques contrôlées du tableau de faits et finit la validation d’enveloppe avant de muter. Les erreurs par élément, les identifiants réussis et les zéros peuvent coexister, avec `IsError` en lot mixte. Les lots `set_goals`, `set_constraints`, `add_hint`, `add_intent` et `insert_assets` ont leurs propres conventions JSON. Par exemple `set_constraints` ne notifie pas dans son handler local. `add_hint` agrège une notification de succès. `set_goals` tente de lier l’origine et peut notifier puis demander une reprise. La voie de délégation intertâches retire `task_id`, construit un contexte destination et transmet le résultat du handler local. Ce chemin possède ses propres contrôles. [Lots métier](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2093-L2368)

`goal_met` écrit un marqueur de décision sous les conditions du handler. L’absence de buts ouverts, leur état effectivement atteint, l’acceptation d’une conclusion et le règlement de l’exécution ont des autorités distinctes. `prove_goal` vérifie la pièce d’appui puis demande deux écritures, l’une pour le lien et l’autre pour l’état, dont les erreurs sont ignorées par ce handler. La conclusion utilise une liste bornée de buts lue avec succès et non vide. Les oracles lus distinguent pièces absentes et incompatibles et le cas admis. Ils ne simulent pas la panne de chacune des deux écritures. `record_coverage` peut créer un fait avant que le store refuse une nouvelle clé au plafond. Historique et ligne courante sont groupés dans la transaction de couverture. Le test du plafond appelle le store seul. [Preuve de but](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1666-L1685) · [Couverture](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger.go#L29-L69)

### Constats, preuves, rapports et retests

Les corps de preuve peuvent être matérialisés avant la transaction qui écrit puis relit les liaisons. Une panne de préparation, de liaison, de relecture ou de commit n’a donc pas la même conséquence. L’insertion de l’événement de notification se tente sous savepoint dans la transaction du constat. Une erreur isolée peut laisser le constat persisté. Le callback de planification arrive après persistance et son signal peut être drainé sans tour. L’identifiant autonome du constat et l’identité de nœud sont des valeurs distinctes. Le contrat de liaison exige la première et applique l’accès selon le contexte de tâche, notamment le refus de l’écriture héritée. Une liaison répétée ne remplace ni rôle ni note et ne suffit pas à accroître la version. Le référencement du snapshot a son propre effet. L’oracle utilisant un recorder substitué porte une limite explicite sur l’atomicité bout en bout. [Création et liaisons](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1748-L1871)

`update_finding_report` attend une identité de nœud malgré le nom du champ. Il contrôle la version de preuve fournie, enregistre le rapport, évalue la vérification y compris avec le niveau par défaut zéro, puis écrit le statut séparément. Un échec du second effet peut laisser le rapport enregistré. La fixture historique établit le cas d’un statut non vérifié au niveau zéro. Les oracles de version et de dégradation de lecture ont leur propre périmètre et la panne de la dernière écriture reste une branche établie par lecture de code. Les critères de niveau et de références littérales sont des prédicats locaux. Le retest écrit d’abord une conclusion dans sa conversation. Fin arrêtée, absence de conclusion et résultat concluant sont des branches distinctes. Le changement de triage vient d’un chemin de clôture distinct de l’accusé du handler de conclusion. Le polling Web projette le retest et peut cesser après une erreur. [Orchestration du rapport](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L490-L537) · [Assertion niveau zéro](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_verification_test.go#L125-L162)

`expand_digest` publie `id`. Son wrapper est classé écriture, tandis que le handler et `DigestMembers` font des lectures. Les membres de source directe sont annotés dans la projection. Une erreur de lecture peut donner une liste vide, et une erreur métier peut rester dans le résultat JSON ordinaire. La lecture locale relève de 06. Les identités, la lignée et la cardinalité du graphe restent à réconcilier en 05. La production des digests, la compaction et la supersession restent à étudier en 08. [Lecture du digest](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_digest.go#L119-L165) · [Portée de la fiche](#outil-expand-digest) · [Réconciliation 05–06](../../../synthesis/AUDIT_COVERAGE.md#rec-05-06)

### Supervision, baux et contrôle du travail

Une question à l’opérateur peut être publiée malgré un défaut de journalisation, puis rencontrer une erreur de demande de pause. La réponse emprunte un autre point d’entrée et exige une intention locale effectivement en pause. L’admission du travail détaché et sa consommation sont des états distincts. Les callbacks et les canaux de notification produisent des statuts propres. Un canal peut rendre un nombre livré et une erreur séparés. Un callback durablement relié à un effet ne se déduit pas de l’accusé d’un handler. `lease_status` consulte un instantané trié avec titulaire, dates, péremption, TTL et état de garde selon le contexte. `wait_for_lease` peut réserver en mémoire lorsqu’une intention positive est disponible et que le chemin normal s’applique. Le repli peut rendre `acquired` sans nouvelle réservation. Les contrôles de tâche, de travail et la fin effective d’un processus relèvent de points d’autorité et d’horloges distincts. [Architecture agentique publiée](https://github.com/JN13012/argos/blob/1118c9e44150bc7c48783b6f883d2761e9d3eb4c/docs/research/references/artex/AGENT_ARCHITECTURE.md)

<a id="fiches"></a>
## Fiches des 65 clés fixes et du helper historique

Les paramètres ci-dessous décrivent l’interface et ses validations locales. Les lignes de seed et de reset sont des métadonnées de composition. Les renvois d’assertions désignent des prédicats statiques de portée définie dans le registre.

### Actifs, sociétés, scope et ingestion

<a id="outil-add-company-scope"></a>
#### `add_company_scope`

**Entrée.** company et scope requis au schéma, logo et raison optionnels. Nom vide refusé.

**Résultat et effets.** CompanyStore est requis et vérifie le nom. Le handler enregistre ou actualise la société avant de traiter ses lignes de scope. La société peut subsister si une ligne est refusée. Le résultat distingue société, ajouts, ignorés, invalides et erreurs. Le motif est demandé dans la description, avec présence facultative au schéma et au handler.

**Composition et portée.** Seed par rôle : mainagent, planner, auto. Instances directes pour mainagent, planner. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par company_scope_rebind : ajout planner, retrait worker. La description demande une raison, le handler ne la rend pas obligatoire.

**Assertions et limites.** L’oracle du store `Checked` distingue notamment un refus de validation et une panne de store dans la fixture. Ce périmètre laisse ouverte la qualification des erreurs que le handler peut rencontrer après l’upsert. [B5-A005 · Qualification du store](#oracle-b5-a005)

P2B-CAT-01 · [P2A-10125](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L444-L491) · [B2-M01 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L444-L491)

<a id="outil-add-task-scope"></a>
#### `add_task_scope`

**Entrée.** entries ou kind/value simples, raison commune décrite comme requise mais hors required. Le store valide l’entrée de scope, dont la compagnie existante.

**Résultat et effets.** AssetStore et une tâche positive sont requis. Le handler soumet les scopes un par un et renvoie les ajouts ainsi que les erreurs indexées. Un refus ne retire pas les ajouts déjà inscrits. Le motif décrit comme requis reste facultatif et le handler ne déclenche pas de callback.

**Composition et portée.** Le seed couvre mainagent et planner. La décomposition goals l’ajoute conditionnellement au store et à la tâche par montage direct. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par description corrigée. Le test de gestion du scope et la frontière d’autorisation ont leur portée propre. Le résultat ne mesure pas l’activité sur les actifs.

**Assertions et limites.** La présélection et le rattachement au scope de société sont deux cas de fixture distincts. Les erreurs indexées du lot sont décrites par lecture statique du handler et restent hors des assertions citées. L’autorisation d’invocation relève de ses propres contrôles. [B2-A06 · Présélection](#oracle-b2-a06) · [B5-A008 · Rattachement au scope de société](#oracle-b5-a008)

P2B-CAT-05 · [P2A-10129](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L501-L554) · [B2-M05 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L501-L554)

<a id="outil-delete-assets-by-host"></a>
#### `delete_assets_by_host`

**Entrée.** host obligatoire, non vide. Normalisation et sélection exacte déléguées au store global.

**Effet sur l’inventaire.** Le handler exige `AssetStore` et un hôte non vide. `DeleteByHost` supprime les lignes dont les colonnes d’hôte correspondent exactement après normalisation dans le store global. La réponse contient l’hôte fourni, `deleted` et `deleted_by_type`, avec zéro en l’absence de correspondance. Les compteurs mesurent les lignes supprimées. L’autorisation d’invocation relève d’un contrôle distinct du filtre et des erreurs du store. [Store de suppression](#clause-326)

**Composition.** Fournisseur de plateforme. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto, `platformToolKeys` et refresh defaults.

**Assertions et limites.** Oracle spécifique NE dans la sélection. Les comptes de suppression et le périmètre de DeleteByHost sont décrits par lecture statique.

P2B-CAT-11 · [P2A-10135](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L45-L81) · [B2-M11 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L45-L81) · [A06-RV0131](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L45-L80)

<a id="outil-ingest-bbot"></a>
#### `ingest_bbot`

**Entrée.** path requis. JSONL typé, accès confiné et traitement des entrées invalides ou trop grandes. Branche d’actif conditionnée par type et distance cohérents.

**Résultat et effets.** Le contexte et les stores sont contrôlés selon l’effet. InsertAssets traite les propositions d’actifs et son résultat est imbriqué dans la réponse. La boucle des faits tiers a ses compteurs et ses erreurs indexées, sans déduplication explicite ni bascule IsError pour ces erreurs par élément. Aucune transaction commune ni idempotence globale n’est établie.

**Classement de l’artefact.** Une `scope_distance` explicitement égale à zéro conduit à une proposition d’actif si le type et les données typées sont admissibles. Une distance absente ou différente conduit à des faits `third_party_intel`. À distance zéro, l’événement non projetable reste compté à part. Les champs libres restent des données citées. La cohérence de l’hôte typé et de l’URL est vérifiée dans la voie concernée. Le classement du fichier ne confère aucune autorisation. [Distance et classification](#clause-069) · [Types et champs](#clause-070)

**Confinement et rejeu.** Le lecteur dépend de la base et de la racine du run et contrôle l’objet ouvert ainsi que les lignes. Il accumule les événements dans le chemin audité, avec des limites propres. Le libellé `third_party_intel` reste possible sans corroboration. Le compte des écritures tiers ne suffit donc à établir ni la provenance ni la sûreté d’une réingestion. [Confinement du lecteur](#clause-071) · [Accumulation et compteurs](#clause-072) · [Provenance persistée](#clause-235)

**Composition et portée.** Seed et instances directes : worker. Réinitialisation déclarée par seed métier. Le fichier et son classement ne certifient pas le producteur ni l’attribution de la preuve.

**Assertions et limites.** Le split, la validation de chemin et le parseur ont des assertions distinctes. La provenance du producteur et l’idempotence concurrente restent ouvertes. Appuis à leur portée : [A07-09](#oracle-a07-09), [B4-A019](#oracle-b4-a019), [B2-A13](#oracle-b2-a13).

P2B-CAT-22 · [P2A-10146](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_tool.go#L104-L178) · [B2-M22 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_tool.go#L104-L178) · [A06-RV0174](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_tool.go#L126-L179)

<a id="outil-ingest-scan-output"></a>
#### `ingest_scan_output`

**Entrée.** format parmi quatre variantes et path requis. Le handler valide chemin et parseur et applique les bornes d’ouverture, enregistrements et résultat.

**Résultat et effets.** Le lecteur traite l’artefact du run et peut conserver les enregistrements complets d’un fichier interrompu. Il rend compteurs, erreurs bornées et provenance par étape. Une erreur Go ou Errorf de la délégation stoppe avant les faits. Un échec global de lecture des faits peut suivre un upsert réussi. Les erreurs JSON d’élément restent bornées et ne déclenchent pas à elles seules IsError. La déduplication de lecteur ne qualifie pas la concurrence.

**Interprétation d’un lot importé.** La réponse décrit des données déjà produites. Le seuil de 50 000 actifs et faits se vérifie avant l’ajout d’un enregistrement, donc sa projection peut dépasser le seuil. Les compteurs de décodage, d’acceptation d’upsert et de création unique ont des dénominateurs différents. Le rapprochement séquentiel des faits se fait sur résumé et détail dans l’historique lu et dans le lot, indépendamment de la source. Faute de corroboration, le fait peut être persisté avec la source `inference` malgré le libellé de parseur `tool_output`. [Contrats par format](#ingestion) · [Effets séparés du lot](#clause-066) · [Clé de déduplication](#clause-067) · [Provenance persistée](#clause-235)

**Zéro élément et troncature.** Pour ffuf, un objet valide sans `results` et un préfixe vide après erreur de décodage sont deux branches distinctes. Dans le second cas, la troncature borne l’interprétation du résultat. [Cas du lecteur ffuf](#clause-065)

**Composition et portée.** Seed et instances directes : worker. Réinitialisation déclarée par seed métier. Une réponse partielle conserve des écritures. Déduplication séquentielle et identification du producteur sont distinctes.

**Assertions et limites.** Les fixtures séquentielles établissent des cardinalités et des refus ciblés. Le préfixe vide ffuf et la panne de lecture des faits après les actifs ne reçoivent pas de crédit par analogie. Appuis à leur portée : [A07-07](#oracle-a07-07), [A07-08](#oracle-a07-08), [B4-A018](#oracle-b4-a018).

P2B-CAT-23 · [P2A-10147](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L144-L237) · [B2-M23 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L144-L237) · [A06-RV0173](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L167-L275)

<a id="outil-insert-assets"></a>
#### `insert_assets`

**Entrée.** Objet assets typé dont les champs requis dépendent du type. La tâche d’attribution vient du contexte du ToolSet. Résultats et erreurs conservent les index.

**Résultat et effets.** Le lot assets exige AssetStore et la lecture des règles globales et de tâche. Une erreur de leur chargement refuse avant la boucle. Chaque item passe la garde puis l’upsert de l’un des six types. Un service avec URL utilise la voie HTTP et service_ip avec repli ip. Un endpoint utilise service_ip. results contient uniquement les succès index/id/type et errors les refus ou erreurs d’upsert index/error. Le lot mixte ne positionne pas explicitement IsError. Chaque upsert réussi peut incrémenter le compteur, ancrer, demander enrichissement, écrire une provenance et ajouter un scope automatique. Provenance et auto-scope sont best effort. Le callback générique est un signal non bloquant sur les lots avec succès. Les effets annexes ne partagent pas nécessairement l’atomicité des upserts.

**Composition et portée.** Seed par rôle : mainagent, worker, auto, pentest. Instances directes pour mainagent, worker. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par auto ; refresh schema. La fixture du lot vérifie la présence des actifs. Elle ne force pas l’échec des écritures auxiliaires ou du signal.

**Assertions et limites.** Le refus d’import sur panne du chargement des règles et les résultats d’upsert portent sur des cas de fixture. Le faux enrichisseur vérifie l’admission en file, avec les effets différés hors de son périmètre. Les erreurs de provenance après upsert restent un cas distinct. [A04-01 · Refus d’import en cas de panne](#oracle-a04-01) · [B4-A020 · Upserts et refus](#oracle-b4-a020) · [B3-A18 · Admission en file](#oracle-b3-a18)

P2B-CAT-24 · [P2A-10148](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L163-L437) · [B2-M24 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L163-L437) · [A06-RV0124](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L280-L442)

<a id="outil-list-assets"></a>
#### `list_assets`

**Entrée.** id positif précède ids, puis dsl. type empile un filtre en mode DSL. Limite 10 bornée à 100 et offset normalisé s’appliquent à la voie DSL, pas à l’accès ID.

**Résultat et effets.** AssetStore est requis. La priorité est id positif, puis ids non vide, puis dsl non vide. Le type seul est refusé. L’erreur de parse est ignorée et limit/offset sont bornés dans la voie expression. Les voies par identifiants ignorent la pagination DSL. Le store applique le périmètre et les sources directes ou le contexte global hors tâche. Le retour count vaut len(assets), et non la cardinalité globale. Chaque erreur de sélection reçoit le préfixe DSL error. Un ID filtré peut manquer dans une réponse réussie.

**Portée du résultat.** Le contexte et l’origine filtrent la restitution dans le store. Une omission dans la projection laisse ouverte la présence du même actif dans un autre périmètre. La visibilité des données n’accorde aucune autorisation réseau. La page et l’onglet d’actifs sont des consommateurs avec leur propre qualification. [Frontière du store](#clause-279) · [Arbitrage UI U06](#arbitrage-p2a-11797)

**Composition et portée.** Seed par rôle : mainagent, planner, worker, auto, pentest. Instances directes pour mainagent, planner, worker. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par planner et auto ajoutés. Sans critère le handler refuse. Un ID filtré peut être omis, toute erreur est renvoyée sous le libellé DSL, y compris via IDs.

**Assertions et limites.** Les prédicats du filtre et de ses stores concernent des branches déterminées. L’enveloppe HTTP ne prouve pas IsError du CoreTool ni la priorité de tous ses sélecteurs. Appuis à leur portée : [B4-A021](#oracle-b4-a021), [B4-A022](#oracle-b4-a022), [B4-A023](#oracle-b4-a023), [B4-A024](#oracle-b4-a024).

P2B-CAT-28 · [P2A-10152](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L599-L652) · [B2-M28 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L599-L652)

<a id="outil-list-companies"></a>
#### `list_companies`

**Lecture des sociétés.** `CompanyStore` fournit la liste ou une erreur. Le paramètre facultatif `search` filtre ensuite les noms par sous-chaîne insensible à la casse. Une chaîne vide conserve la liste lue. La réponse rend le nombre et les sociétés avec ID, nom, compte d’actifs et scope projeté. Une erreur de liste laisse la vue indisponible. Le scope affiché renseigne sur les données du store et l’autorisation relève d’un contrôle propre à la tâche.

**Composition et portée.** Seed planner, auto et pentest. Instances directes pour planner. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par retrait worker. La constitution du scope en base reste une opération distincte.

**Assertions et limites.** La fixture vérifie le store et les rattachements de société. Elle ne couvre pas à elle seule chaque variante du filtre search. Appuis à leur portée : [B5-A005](#oracle-b5-a005).

P2B-CAT-29 · [P2A-10153](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L655-L696) · [B2-M29 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L655-L696) · [A06-RV0128](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L655-L696)

<a id="outil-list-untested-assets"></a>
#### `list_untested_assets`

**Entrée.** type optionnel. Page commence à 1, taille 10 par défaut et maximum 100.

**Résultat et effets.** AssetStore, ExplorationStore et tâche positive sont requis. Type optionnel normalisé, page à partir de 1 et bornée par le helper, page_size 10 par défaut et 100 maximum. Le store utilise les déclarations, ancres et sources directes. Il peut calculer total avant un échec de page. Le handler remonte alors l’erreur, sans total partiel. Une réponse complète rend assets, total, page et page_size. Non couvert au sens de cette projection ne signifie pas non examiné.

**Composition et portée.** Seed mainagent et planner. Filtré de la base si couverture off. Une réinjection sans contexte exploitable est possible sous liaison active. Réinitialisation déclarée par seed métier. L’erreur de page est renvoyée même si le store a déjà calculé un total. L’absence d’ancre ne prouve pas une absence d’activité.

**Assertions et limites.** Les oracles portent sur la présélection et la projection du store en fixture. La vue décrit les données de couverture disponibles. L’activité externe, la couverture effective et l’absence de travail exigent d’autres appuis. [B2-A06 · Présélection](#oracle-b2-a06) · [B4-A059 · Projection du store](#oracle-b4-a059) · [Valeur probatoire d’une absence](#sens-probatoire)

P2B-CAT-38 · [P2A-10162](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L560-L597) · [B2-M38 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L560-L597)

### Graphe, faits, buts et couverture

<a id="outil-add-hint"></a>
#### `add_hint`

**Entrée.** text, ancres d’actifs et références Traffic, ou lot hints. Refuse texte vide et références invalides ou incompatibles avec l’option de liaison.

**Résultat et effets.** ExplorationStore enregistre les hints avec l’origine du ToolSet. Le mode simple rend un texte ou une erreur, et le lot des identifiants et erreurs indexés. Après au moins un succès, le callback spécialisé reçoit l’origine et les textes écrits et peut signaler le planificateur. Le repli est un signal générique, sans demande explicite de reprise depuis ce handler.

**Composition et portée.** Seed et instances directes : mainagent. Réinitialisation déclarée par seed métier. Événement en mémoire et signal non bloquant. Il peut être drainé sans tour, et un résultat d’outil ne confirme pas sa consommation.

**Assertions et limites.** Les appuis portent sur l’assemblage avec résolveur substitué et sur un refus générique du wrapper. La livraison du callback et sa consommation par le planificateur restent hors de ces assertions. [B2-A07 · Assemblage conditionnel](#oracle-b2-a07) · [A06-01 · Refus du wrapper](#oracle-a06-01)

P2B-CAT-02 · [P2A-10126](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2370-L2428) · [B2-M02 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2370-L2428) · [A06-RV0121](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2370-L2430)

<a id="outil-add-intent"></a>
#### `add_intent`

**Entrée.** Simple ou intents. Résumé requis par élément. Références, priorité 5 si zéro, hypothèse, capacités et attente structurée optionnelles. L’admission valide les ancres et la cohérence requise par les gardes locales.

**Résultat et effets.** ExplorationStore crée les nœuds admis et conserve les erreurs par élément. Le mode simple rend un identifiant ou une erreur d’outil. Le résultat JSON du lot garde longueur et ordre, un zéro par élément refusé et les erreurs indexées. Après une ou plusieurs écritures, seul un callback monté peut demander le réveil. Ce signal n’atteste pas une exécution.

**Composition et portée.** Seed et instances directes : mainagent, planner. Réinitialisation déclarée par seed métier. Admission, sélection par le moteur et exécution ultérieure ne sont pas garanties par le retour d’écriture.

**Assertions et limites.** Les variantes précises de réouverture et de concurrence sont bornées à leurs fixtures. Les effets de liaison ou de réveil ne reçoivent aucun crédit global. Appuis à leur portée : [B4-A010](#oracle-b4-a010), [B4-A011](#oracle-b4-a011), [B4-A012](#oracle-b4-a012), [A06-01](#oracle-a06-01).

P2B-CAT-03 · [P2A-10127](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1370-L1524) · [B2-M03 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1370-L1524) · [A06-RV0118](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1459-L1524)

<a id="outil-add-task-hint"></a>
#### `add_task_hint`

**Entrée.** task_id requis sur le schéma, puis entrée simple ou lot de hints.

**Résultat et effets.** Le wrapper résout la destination avant l’effet, retire task_id puis délègue à add_hint avec origine orchestrator et callback NotifyHint. Dans le montage hôte lu, le callback enregistre et signale l’événement pour les textes ayant abouti. Le wrapper préserve le résultat simple et les erreurs indexées du délégué.

**Composition et portée.** Fournisseur d’orchestration. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults. Le contrat de notification est local. Le règlement ou une branche sans tour peut empêcher sa consommation.

**Assertions et limites.** Les fixtures d’assemblage, de refus du wrapper et de workflow de preuve portent sur des prédicats distincts. Elles laissent ouverte la qualification de l’ensemble des mutations après délégation. [B2-A08 · Workflow de preuve en fixture](#oracle-b2-a08) · [B2-A07 · Montage substitué](#oracle-b2-a07) · [A06-01 · Refus du wrapper](#oracle-a06-01)

P2B-CAT-04 · [P2A-10128](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L419-L433) · [B2-M04 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L419-L433)

<a id="outil-expand-digest"></a>
#### `expand_digest`

**Entrée.** Champ publié `id`.

**Lecture du digest et de ses membres.** Le handler et `DigestMembers` effectuent des lectures malgré le classement du wrapper en écriture. La projection rend l’état, `body` et la liste des membres, avec `inherited` et `source_task_id` dans le cas de source directe. Une erreur de lecture des membres peut laisser une liste vide. Si le digest demandé est introuvable, le handler renvoie le champ JSON `error` dans le résultat ordinaire sans positionner `IsError`. Le dépliage ne matérialise pas la mutation attribuée historiquement par B2-M12.

**Composition et portée.** Seed et instances directes pour mainagent et planner. Réinitialisation déclarée par seed métier. Cette vue borne la lecture locale. Les propriétés globales d’identité, de lignée et de cardinalité du graphe restent à réconcilier en 05. La production des digests, la compaction et la supersession relèvent du périmètre à étudier en 08. La restitution ne qualifie pas la conservation de tout le contexte. [Rattachement H02](#contrat-frontiere-014) · [Rattachement H04 à la production](#contrat-frontiere-092) · [Rattachement H04 aux erreurs](#contrat-frontiere-127)

**Assertions et limites.** A06-01 porte uniquement sur le wrapper en refus. La projection des membres et l’erreur absorbée sont des acquis de lecture du handler. Appuis à leur portée : [A06-01](#oracle-a06-01).

P2B-CAT-12 · [P2A-10136](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_digest.go#L119-L165) · [B2-M12 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_digest.go#L119-L165) · [A06-RV0125](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_digest.go#L120-L165)

<a id="outil-goal-met"></a>
#### `goal_met`

**Entrée.** Champ `reason`. Entrée de construction planner avec binding de seed vide après migration.

**Résultat et effets.** Le gate refuse certaines déclarations d’épuisement sans artefact admissible. L’échec de lecture et les buts non satisfaits de la fenêtre empêchent la réussite. Le cas historique sans but subsiste. L’écriture du marqueur et de sa raison précède le traitement de cycle.

**Composition et portée.** PlannerTools construit l’instance. Le seed force agents=[] et une migration retire planner. Le catalogue peut la lier à nouveau. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par unbindGoalMetDefault. La liste locale est bornée à 1 000. Le montage éventuel par binding et le traitement de la décision de clôture restent indépendants.

**Assertions et limites.** L’oracle de la garde de découverte porte sur les cas de justificatifs de fixture. Le refus générique du wrapper a son propre oracle. Les transitions d’état du graphe et l’arrêt effectif du run restent hors de ces assertions. [B4-A051 · Garde en fixture](#oracle-b4-a051) · [A06-01 · Refus du wrapper](#oracle-a06-01)

P2B-CAT-20 · [P2A-10144](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1689-L1718) · [B2-M20 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1689-L1718)

<a id="outil-graph-overview"></a>
#### `graph_overview`

**Entrée.** Objet vide. Paramètres de synthèse et fenêtres internes.

**Résultat et effets.** La vue sans paramètre exige le contexte d’exploration. Elle lit indépendamment jusqu’à 100 buts, 50 hints, 5 000 relations, 300 intentions et 1 000 constats et faits dans leurs voies respectives. Le total actionnable dérive de la fenêtre de constats. Le compte de faits est celui de la fenêtre. frontier_open a un compte dédié et un repli sur la taille de la sélection, et done est conditionnel. Les membres froids sont masqués par le digest avec réapparition des éléments chauds. Les faits récents écartent hypothèses et capacités. Sources, couverture, baux et comptes ne sont projetés que selon leur contexte. Plusieurs erreurs de lecture sont absorbées. La vue ne forme pas un instantané transactionnel ou exhaustif.

**Composition et portée.** Seed et instances directes : mainagent, planner. Réinitialisation déclarée par seed métier. Total exploitable des constats distinct de la liste complète. Vue bornée.

**Assertions et limites.** La borne de projection et les marqueurs de provenance sont vérifiés sur des données de fixture. L’instantané global, la cardinalité exhaustive et les invariants d’héritage restent hors de ces assertions. [B4-A006 · Bornes de projection](#oracle-b4-a006) · [B5-A011 · Provenance en fixture](#oracle-b5-a011)

P2B-CAT-21 · [P2A-10145](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L497-L510) · [B2-M21 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L497-L510)

<a id="outil-list-facts"></a>
#### `list_facts`

**Entrée.** limit défaut 20, plafond 100, before et q optionnels. Filtrage avec q trim.

**Lecture et pagination.** `ExplorationStore` lit la page locale et les sources directes admissibles, fusionne et retrie les résultats. Le total se rapporte au filtre de recherche indépendamment de la page délimitée par le curseur. La réponse rend les faits compacts avec origine, source et marqueurs d’héritage, puis `total`, `has_more` et le curseur si nécessaire. Une défaillance du store remonte comme erreur Go. [Contrats voisins de pagination](#clause-119)

**Composition et portée.** Seed et instances directes pour mainagent et planner. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par refresh schema et retrait worker. Source et auteur sont des dimensions distinctes. La provenance projetée indique un rattachement de données, sans corroboration du contenu par cette lecture.

**Assertions et limites.** Les projections de source et les refus du wrapper ne corroborent pas les observations énumérées. Appuis à leur portée : [B4-A059](#oracle-b4-a059), [A06-01](#oracle-a06-01), [B5-A011](#oracle-b5-a011).

P2B-CAT-30 · [P2A-10154](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1267-L1301) · [B2-M30 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1267-L1301)

<a id="outil-list-goals"></a>
#### `list_goals`

**Entrée.** Objet vide. Lecture de jusqu’à 100 nœuds de but du store local.

**Résultat et effets.** Le handler lit au plus 100 buts locaux et projette nœuds et états sans mutation. Une erreur de sélection ignorée peut produire une restitution vide normale. Elle ne prouve ni l’absence de buts ni le passage à un nouvel état.

**Composition et portée.** Seed et instances directes : planner. Réinitialisation déclarée par seed métier. Différent de goal_met qui traite explicitement l’échec de lecture.

**Assertions et limites.** Le refus de contexte et les prédicats de garde n’assertent pas la complétude d’une liste de buts. Appuis à leur portée : [A06-01](#oracle-a06-01), [B4-A051](#oracle-b4-a051).

P2B-CAT-32 · [P2A-10156](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1526-L1533) · [B2-M32 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1526-L1533)

<a id="outil-node-detail"></a>
#### `node_detail`

**Entrée.** `id` est requis et positif et identifie un nœud d’exploration. Les identifiants de bibliothèque, d’actif et de constat autonome ont leur propre espace.

**Lecture et provenance.** La recherche préfère le nœud local, puis les sources directes admissibles. Le rattachement d’une intention héritée comporte une condition d’état terminal. La réponse porte le nœud complet, les champs de preuve disponibles et la provenance héritée. L’absence de nœud est explicitée. Les erreurs de lecture et de projection Traffic remontent. [Identités et périmètre des consultations](#clause-119)

**Composition.** Seed et instances directes pour mainagent, planner et worker. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par worker readback rebind.

**Assertions et limites.** Le détail projeté et le contexte manquant sont de portée partielle. L’intégrité du graphe n’est pas évaluée ici. Appuis à leur portée : [B4-A059](#oracle-b4-a059), [A06-01](#oracle-a06-01).

P2B-CAT-41 · [P2A-10165](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1322-L1346) · [B2-M41 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1322-L1346)

<a id="outil-prove-goal"></a>
#### `prove_goal`

**Entrée.** goal_id et evidence_id requis, reason optionnelle. Les nœuds doivent être locaux. Vérifie type, provenance, corroboration et triage selon la preuve.

**Résultat et effets.** ExplorationStore et, selon la preuve, vérificateur de Traffic. Le handler exige une preuve locale admissible. La branche constat requiert une capture source vérifiable et cohérente avec l’actif. Après admission, le lien et la demande de passage à met utilisent deux opérations SQL dont le handler ignore les erreurs. L’état rendu et la décision sur la liste locale bornée ne forment pas un reçu conjoint.

**Composition et portée.** Seed et instances directes : planner. Réinitialisation déclarée par seed métier. Le test distingue plusieurs causes de refus et des succès. Aucun des oracles relus ne force l’échec du lien ou de la transition après admission.

**Assertions et limites.** Les refus et transitions observés sont bornés aux données de fixture. La visibilité d’un fait et son admissibilité comme preuve locale ont des prédicats distincts. Les échecs d’écriture du lien ou de la transition après admission restent hors des cas injectés. [B3-A20 · Visibilité et refus](#oracle-b3-a20) · [B4-A010 · Ledger en fixture](#oracle-b4-a010) · [B5-A011 · Provenance en fixture](#oracle-b5-a011)

P2B-CAT-43 · [P2A-10167](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1548-L1687) · [B2-M43 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1548-L1687)

<a id="outil-record-capability"></a>
#### `record_capability`

**Entrée.** Holder, verbe, objet, preuve et confiance, état held par défaut dans le handler. Références et précondition optionnelles. Close_reason requis si état closed.

**Résultat et effets.** L’état normalisé prend held, required ou closed avec held par défaut. Holder, verbe, objet, preuve et confiance sont non vides, et close_reason est requis pour closed. Le schéma publie une énumération de confiance, alors que le handler vérifie la présence. La recherche locale ou dans une source directe des proving_ids exige des nœuds Fact ou Finding. L’indicateur verified est calculé pour held si les références de nœud sont valides ou si traffic_refs est non vide, sans contrôle externe des IDs Traffic dans cette branche. Le handler écrit un fait confirmed sous attribution planner, avec ancrages et liaisons dérivées best effort. Le retour rend id, status, verified, holder, verb et object. L’indicateur n’accorde aucune permission.

**Composition et portée.** Seed et instances directes : planner. Réinitialisation déclarée par seed métier. L’indicateur est un critère de registre. L’échec des liens après création est établi par le code, sans oracle spécifique identifié.

**Assertions et limites.** L’oracle distingue les états et la présence de justificatif à partir d’une observation injectée. L’admissibilité locale relève du contrat du handler. La véracité d’une référence Traffic reste hors de ces assertions. [B4-A010 · Ledger avec observation injectée](#oracle-b4-a010)

P2B-CAT-44 · [P2A-10168](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L72-L168) · [B2-M44 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L72-L168)

<a id="outil-record-coverage"></a>
#### `record_coverage`

**Entrée.** surface, risk_area et outcome requis. Justification ou evidence selon outcome, objet de justificatif si prétention d’exhaustivité.

**Résultat et effets.** AssetStore, tâche et couverture actifs. Un fait d’appui peut être créé avant l’écriture du registre. Cette dernière verrouille la tâche et écrit historique et état courant dans sa transaction. Le refus d’une nouvelle clé au plafond peut donc laisser le fait. Le retour textuel peut signaler une lacune de preuve en conservant un résultat normal.

**Portée du registre.** Un fait d’appui, la transaction du registre et la lecture agrégée ont chacun leurs conditions de succès. Dans la lecture agrégée, le calcul du ratio de couverture exige un dénominateur positif. Ce dénominateur relève du modèle de 05. La restitution locale d’une lacune ne permet pas de mesurer l’exhaustivité des travaux. [Agrégat et conditions de lecture](#clause-322) · [Rattachement H02 de la couverture](#contrat-frontiere-015)

**Composition et portée.** Seed worker. L’instance de tâche est filtrée en base si couverture off. Une réinjection depuis le registre de secours peut laisser le nom visible, sans contexte valide pour écrire. Réinitialisation déclarée par seed métier. L’oracle de plafond appelle le store seul. L’oracle de handler vérifie une lacune normale. La combinaison plafond et fait déjà écrit est établie par le code.

**Assertions et limites.** La fixture de handler montre un résultat annoté de preuve manquante. Elle ne provoque pas la panne d’écriture après création du fait. Appuis à leur portée : [B2-A05](#oracle-b2-a05), [B4-A051](#oracle-b4-a051).

P2B-CAT-45 · [P2A-10169](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger.go#L17-L70) · [B2-M45 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger.go#L17-L70)

<a id="outil-record-fact"></a>
#### `record_fact`

**Entrée.** Le schéma canonique publie un objet à propriété facts. RawInput conserve les formes héritées, dont l’appel simple. Le décodage strict et le contrôle de l’enveloppe précèdent toute mutation. La branche de déclaration d’épuisement est contrôlée par recordFact avant délégation. Les chemins qui appellent recordOneFact directement ne repassent pas par ce contrôle d’enveloppe.

**Validation du fait.** Le helper exige un résumé non blanc. Il valide les alias d’ancrage après leur normalisation en ensembles d’identifiants positifs, triés et dédupliqués. Deux alias présents doivent coïncider avant la restitution d’un seul ensemble. La source est normalisée et l’intention est résolue dans cet ordre : intention positive de l’élément, intention héritée de l’enveloppe, puis propriétaire s’il s’agit d’une intention locale. Un ID positif non local est refusé. Un propriétaire absent ou qui n’est pas une intention peut laisser le fait sans relation d’intention. [Validation des ancres](#clause-276)

**Provenance et écritures.** La corroboration dépend des activités admissibles du contexte. Une provenance non corroborée rabat les sources cible, outil ou opérateur vers `inference` et `observed` vers `inferred`. Les catégories `third_party_intel` et `inference` ne deviennent pas corroborées pour autant. Le champ `confidence` du handler reste soumis au contrôle de présence, distinct de l’énumération annoncée. L’écriture du nœud `confirmed` et les liaisons dérivées best effort ont des autorités distinctes. [Appuis sur la corroboration](#clause-124) · [Rattachement H02 des faits](#contrat-frontiere-022)

**Résultat du lot.** `ids` suit l’ordre et la longueur d’entrée. Chaque refus produit zéro à sa position et une erreur indexée. Si le lot comporte au moins un échec, y compris lorsque tous les éléments échouent, `IsError` est vrai et `retry_instruction` limite la reprise aux éléments échoués. Les succès sont déjà acquis. Dans un lot entièrement réussi, la réponse ne porte ni `IsError` ni la consigne de reprise. Un mauvais décodage refuse avant écriture. La forme simple renvoie un texte historique ou `Errorf`. [Origine du contrat de lot](#clause-125)

**Composition et portée.** Seed mainagent et worker, instances directes des mêmes rôles. Réinitialisation par seed. Migration et réparation concernent la forme publiée. Les décisions de provenance et d’écriture relèvent du handler. Une catégorie déclarée, un nœud `confirmed` et une preuve corroborée décrivent des états différents. L’autorité globale de la provenance relève de 05. [Contrat de forme publiée](#clause-037)

**Assertions et limites.** Le lot mixte, les alias, RawInput, le schéma et la provenance sont vérifiés par des fixtures différentes. Les invariants de reprise pour tous les échecs viennent aussi de la lecture du handler. Appuis à leur portée : [B4-A014](#oracle-b4-a014), [B3-A02](#oracle-b3-a02), [B5-A009](#oracle-b5-a009), [B5-A011](#oracle-b5-a011).

P2B-CAT-46 · [P2A-10170](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2083-L2145) · [B2-M46 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2083-L2145)

<a id="outil-set-constraints"></a>
#### `set_constraints`

**Entrée.** Simple text/type ou lot constraints et task_id optionnel au schéma commun. Texte non vide, type normalisé allow/deny et deny par défaut.

**Résultat et effets.** Le wrapper hôte résout task_id avant d’appeler le même handler que la voie locale ExplorationStore. Les contraintes sont validées et écrites par item. En lot, le résultat garde les identifiants et erreurs indexées sans bascule explicite d’IsError. Le handler ne déclenche pas de callback.

**Composition et portée.** Le seed agrège mainagent, goals, auto sur un nom. Goals monte l’instance directement. Le registre de secours substitue un wrapper intertâches sous le même nom. Les instances de tâche préexistent au lookup de secours. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par auto binding/schema. L’oracle inter-tâche vérifie la persistance dans la destination, sans couvrir l’application de la contrainte lors d’un appel ultérieur.

**Assertions et limites.** L’oracle exerce les wrappers par appel direct avec une destination de fixture. La qualification de toutes les voies de dispatch et de tous les cas de lot partiellement refusé reste ouverte. [B3-A15 · Composition et appels directs en fixture](#oracle-b3-a15)

P2B-CAT-52 · [P2A-10176](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2299-L2367) · [B2-M52 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2299-L2367)

<a id="outil-set-goals"></a>
#### `set_goals`

**Entrée.** Simple text/vulnclass ou lot goals, task_id optionnel au schéma commun. Texte non vide. La voie intertâches exige task_id au handler.

**Résultat et effets.** Chaque but créé est ouvert, avec origine system par défaut et liaison d’origine best effort. Après succès, notifyGoal reçoit les textes écrits et peut inscrire un événement agrégé puis réveiller le planificateur. À défaut, notify sert de repli. resumeTask intervient s’il est monté, y compris via le wrapper de tâche lu.

**Composition et portée.** Le seed agrège mainagent, goals, auto sur un nom. Goals monte l’instance directement. Le registre de secours substitue un wrapper intertâches sous le même nom. Les instances de tâche préexistent au lookup de secours. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par auto binding/schema. L’oracle inter-tâche vérifie l’écriture du but. Le résultat ne certifie pas la reprise du processus ni l’atteinte du but.

**Assertions et limites.** L’admission structurée par le décomposeur et la délégation écrite de fixture ne prouvent ni succès aval ni notification durable. Appuis à leur portée : [B3-A15](#oracle-b3-a15), [B5-A010](#oracle-b5-a010).

P2B-CAT-53 · [P2A-10177](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2192-L2288) · [B2-M53 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2192-L2288) · [A06-RV0119](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2192-L2289)

<a id="outil-task-brief"></a>
#### `task_brief`

**Entrée.** Objet vide. Les dimensions du résultat viennent du contexte et des stores disponibles.

**Résultat et effets.** readTool reçoit un objet vide et initialise les listes même si le store est absent. Les baux dépendent de la garde et de l’acteur. La vue retient une fenêtre de 50 buts, hors met ou texte vide, 100 intentions ouvertes, en cours ou en pause, 100 faits et 25 constats. Hypothèses et capacités sont conditionnelles, avec cinq sorties récentes au plus. Une erreur de lecture absorbée peut retirer une section. La projection partielle n’a pas de garantie d’instantané synchronisé.

**Composition et portée.** Seed et instances directes : worker. Réinitialisation déclarée par seed métier. Le brief reste une vue, dont la présence dans le démarrage et le montage est testée séparément.

**Assertions et limites.** La présence d’une donnée dans le message transmis au faux fournisseur est un prédicat de restitution, sans appel de modèle réel. Appuis à leur portée : [B4-A012](#oracle-b4-a012).

P2B-CAT-56 · [P2A-10180](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L178-L187) · [B2-M56 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L178-L187)

<a id="outil-upsert-hypothesis"></a>
#### `upsert_hypothesis`

**Entrée.** ID optionnel, texte requis à la création. open par défaut. Clôture exige raison, réouverture preuve et raison. Direction facultative et contrôle de justificatif avant certaines clôtures.

**Résultat et effets.** Après validation du JSON, open est l’état par défaut et closed exige close_reason. Avec ID positif, le store vérifie localement le sous-type. Le contrôle des déclarations d’épuisement considère motif, texte et direction, présents et nouveaux. Une réouverture exige new_evidence et reopen_reason. Les champs non vides remplacent les anciens et UpdateNodePayload conserve l’ancien close_reason dans la branche de réouverture. Sans ID, la création exige un texte non vide et écrit un KindFact confirmed sous attribution planner. Les erreurs du store remontent. Le retour rend id, status, hypothesis et close_reason, dont la valeur brute de l’entrée à la création. La voie ne mute pas un nœud hérité.

**Composition et portée.** Seed et instances directes : planner. Réinitialisation déclarée par seed métier. La portée de ce résultat est l’enregistrement de l’hypothèse. Les effets de l’admission ultérieure et les relations du graphe sont indépendants.

**Assertions et limites.** La fermeture et la réouverture relèvent des cas de projection d’hypothèse en fixture. Les refus de déclaration relèvent de la garde de qualité en fixture. L’intégrité du graphe reste hors de ces assertions. [B4-A011 · Projection de l’hypothèse](#oracle-b4-a011) · [B4-A051 · Garde de qualité](#oracle-b4-a051)

P2B-CAT-65 · [P2A-10189](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L41-L136) · [B2-M65 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L41-L136)

### Constats, retests et traces Traffic

<a id="outil-bind-finding-traffic"></a>
#### `bind_finding_traffic`

**Entrée.** finding_id autonome et lot de traffic_refs requis. Clé de liaison, formes d’IDs et lot non vide contrôlés.

**Résultat et effets.** Le réglage, le décodage, l’ID autonome, l’accès en écriture et le lot non vide sont vérifiés avant Bind. Pour un taskID positif, la tâche absente, le constat étranger et l’écriture héritée sont refusés. Cette branche d’attribution ne s’applique pas hors contexte. Un seul Bind rend trafficSummary. Association, version et relecture partagent la transaction. Un doublon préserve note, rôle et version. Une erreur de relecture annule cette écriture et peut laisser les corps déjà matérialisés. Les références ne certifient pas la vérité de l’observation.

**Frontière de persistance.** La préparation du snapshot et des corps précède l’association SQL sous verrou. Le rollback de la liaison couvre les lignes de cette transaction, avec la relecture du résultat, et peut laisser des fichiers préparés. Une preuve existante peut être lisible dans un contexte hérité où sa modification est refusée. [Transaction et fichiers](#clause-222) · [Identités et accès](#clause-138)

**Composition et portée.** Seed reporter. Le rattrapage Auto peut aussi ajouter auto, puis la migration normalise certaines anciennes listes et assure reporter. Le commutateur de liaison filtre la liste et le handler. Reset auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults ; migrations finding traffic/workflow. Les tests relus démontrent la stabilité et les refus sélectionnés. Aucun oracle spécifique d’échec de relecture après ajout n’a été identifié dans les appuis relus.

**Assertions et limites.** Les oracles de version, aperçu et export utilisent une capture et un store de fixture. Ils ne prouvent pas la vérité de l’observation ni l’atomicité fichiers et SQL. Appuis à leur portée : [B2-A08](#oracle-b2-a08), [B4-A067](#oracle-b4-a067).

P2B-CAT-07 · [P2A-10131](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_workflow.go#L155-L182) · [B2-M07 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_workflow.go#L155-L182)

<a id="outil-get-finding-retest-context"></a>
#### `get_finding_retest_context`

**Entrée.** Objet vide. La conversation courante fournit l’identifiant du retest.

**Résultat et effets.** L’objet vide est rattaché à ConvIDFromContext. Retest absent, erreur de résolution ou GetFinding en erreur donnent un résultat d’outil en erreur. Un constat nil ou une tâche non résolue laissent current_constraints à nil. Pour une tâche résolue, une erreur ListConstraints est propagée. Le retour contient retest et current_constraints. Snapshot et état de conversation ne constatent pas l’état de la cible.

**Composition et portée.** Seed dédié retester, fournisseur hôte de retest. La décision métier s’appuie sur la conversation associée. Réinitialisation non étudiée pour cette fiche. Évolution déclarée des liaisons ou du schéma par seedFindingRetester ; flag transactionnel. Qualification limitée à la disponibilité et au contrôle de rattachement des données.

**Assertions et limites.** Les oracles portent sur la restitution du snapshot et le refus hors conversation dans leurs fixtures. Établir l’état de la cible exige une observation indépendante de cette restitution. [B2-A09 · Snapshot en fixture](#oracle-b2-a09) · [B2-A11 · Refus de contexte en fixture](#oracle-b2-a11) · [Portée probatoire](#sens-probatoire)

P2B-CAT-13 · [P2A-10137](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests.go#L142-L169) · [B2-M13 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests.go#L142-L169)

<a id="outil-get-finding-traffic"></a>
#### `get_finding_traffic`

**Entrée.** Identifiant de constat autonome, liaison facultative, côté response par défaut, position et longueur. Bornes du helper d’aperçu.

**Résultat et effets.** Décodage strict, identité autonome et accès en lecture. L’absence de binding_id brut donne liste et versions dans PG. Sa présence, même nulle, sélectionne WithBinding sans contrôle local de positivité dans cette branche. side vide donne response. L’aperçu refuse offset ou longueur négatifs et offset supérieur au total, accepte offset égal au total et ramène la longueur nulle ou supérieure à 8 192 au plafond. Le retour projette binding_id sous forme de chaîne, head et body, avec coupe UTF-8 et signal binaire. Les erreurs d’accès, de lecture et de segment remontent. La désactivation de nouvelles liaisons ne supprime pas la lecture des preuves existantes.

**Identité et fidélité.** L’identité autonome du constat, l’identité de liaison et l’ID de nœud sont des références distinctes. Les conditions de lecture portent sur la preuve liée. Un aperçu segmenté reste une projection, avec des règles propres pour la coupe UTF-8 et le rendu binaire. L’export des octets a son propre contrat. [Frontière de l’API et de l’aperçu](#clause-a-13527) · [Identités du rapport et de la preuve](#clause-138)

**Composition et portée.** Seed auto, ajout de reporter si présent et extension si la liste a exactement auto/reporter. Le handler lit la preuve liée sans capture active. Reset auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults ; migrations finding traffic/workflow. L’oracle multioctet vérifie la progression et la restitution par segments. Il ne démontre ni intégrité d’un snapshot absent ni reconstitution des octets d’une vue d’aperçu binaire.

**Assertions et limites.** Lecture hors capture, preview binaire et lecture hors borne ne remplacent pas le contrat d’export intégral. Appuis à leur portée : [B2-A08](#oracle-b2-a08), [B4-A067](#oracle-b4-a067).

P2B-CAT-14 · [P2A-10138](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic.go#L368-L414) · [B2-M14 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic.go#L368-L414)

<a id="outil-list-findings"></a>
#### `list_findings`

**Entrée.** Objet vide. Le store borne sa population initiale à 500 constats.

**Fenêtre de lecture et erreurs.** Le store sélectionne au plus 500 entrées par exploration. Le handler ignore l’erreur de sélection, y compris sur une source lue après la vue locale. Il remonte l’erreur d’hydratation des identifiants Traffic. La vue compacte distingue nœud, constat, tâche, intention et héritage. Certains indicateurs et détails annoncés dans la description hôte restent absents de la réponse. Une projection vide peut provenir de la sélection, d’une erreur absorbée ou d’une population vide. [Appui de la lecture compacte](#clause-328)

**Composition et portée.** Seed par rôle : mainagent, planner, worker, pentest. Instances directes pour mainagent, planner, worker. Réinitialisation déclarée par seed métier. Une erreur de projection de preuve remonte. Le résultat ne confirme pas une lecture complète ni la confirmation métier de chaque entrée.

**Assertions et limites.** Le budget et les champs projetés sont assertés, sans attester de l’exhaustivité ni de la valeur probatoire des constats. Appuis à leur portée : [B4-A006](#oracle-b4-a006), [A06-01](#oracle-a06-01).

P2B-CAT-31 · [P2A-10155](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1143-L1217) · [B2-M31 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1143-L1217)

<a id="outil-record-finding-retest-result"></a>
#### `record_finding_retest_result`

**Entrée.** verdict dans l’énumération de retest, summary et evidence requis. JSON et store valident l’entrée.

**Résultat et effets.** Le schéma admet reproduced, fixed ou inconclusive, avec summary et evidence requis. Un JSON invalide est refusé. La conversation est fournie par ConvIDFromContext. RecordFindingRetestResult exige un retest en cours, admet un rejeu identique et protège la conclusion déjà écrite. Le résultat porte saved et verdict. La clôture est une transition séparée. Un arrêt ou un échec prévaut sur la conclusion préparée et fixed ne modifie pas à lui seul le triage d’origine.

**Composition et portée.** Seed dédié retester, fournisseur hôte de retest. Le handler écrit une conclusion uniquement dans la conversation en cours, avant sa finalisation. Réinitialisation non étudiée pour cette fiche. Évolution déclarée des liaisons ou du schéma par seedFindingRetester ; flag transactionnel. L’oracle emploie un fournisseur substitué. Aucune qualification opérationnelle de la vérification.

**Assertions et limites.** Le fournisseur de fixture injecte les verdicts. L’oracle de triage porte sur un changement d’état après clôture dans cette fixture. Une observation indépendante de la cible reste hors qualification. [B2-A09 · Verdict simulé](#oracle-b2-a09) · [B2-A10 · Triage après clôture](#oracle-b2-a10) · [B2-A11 · Refus d’entrées et de contexte](#oracle-b2-a11)

P2B-CAT-47 · [P2A-10171](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests.go#L170-L189) · [B2-M47 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests.go#L170-L189)

<a id="outil-report-finding"></a>
#### `report_finding`

**Entrée.** Classe, sévérité et résumé au schéma. Références de preuve, ancres, indication de doublon et éléments contradictoires possibles. Store et conditions de liaison validés.

**Résultat et effets.** Un constat sans référence peut être enregistré même sans capture. Les références sont normalisées et des doublons de constat peuvent rendre une entrée existante. Avec références, le recorder hôte ou la voie du store local prépare les corps, avec possibilité d’erreur avant écriture SQL. Nœud, constat et liaisons suivent une transaction à part. La notification externe se tente sous savepoint dans cette transaction. Une erreur isolée de notification n’empêche pas nécessairement la persistance du constat. Le callback de planification suit la réussite. Le retour distingue ID autonome, ID du nœud et état de preuve.

**Interpréter l’enregistrement.** Le rapprochement par fingerprint précède le triage consultatif et l’écriture. Un doublon peut donc rendre un résultat ordinaire avec les identités existantes. La première ligne conserve l’ID du nœud. Le JSON distingue l’identité autonome du constat et l’état de liaison, avec projection réduite des en-têtes. La présence d’une liaison atteste cette relation locale. [Déduplication et résultat](#clause-122) · [Identités dans la réponse](#clause-123) · [Portée de l’oracle du recorder](#clause-334)

**Composition et portée.** Seed par rôle : mainagent, planner, worker, auto, pentest. Instances directes pour mainagent, planner, worker. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par auto et planner ajoutés ; schéma evidence/verification. Tests distincts pour le recorder substitué, les échecs du store réel de fixture et le savepoint. Aucun crédit de livraison externe ni de nettoyage immédiat de tous les corps.

**Assertions et limites.** L’écriture et le déclencheur sont observés dans des cas séparés. Le planificateur reconnaît un résultat en erreur, sans garantie de livraison ou d’atomicité aval. Appuis à leur portée : [B4-A050](#oracle-b4-a050), [B4-A064](#oracle-b4-a064), [B5-A004](#oracle-b5-a004).

P2B-CAT-48 · [P2A-10172](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1723-L1872) · [B2-M48 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1723-L1872)

<a id="outil-traffic-blob"></a>
#### `traffic_blob`

**Entrée.** hash requis, offset zéro et taille plafonnée à 8192. Les erreurs d’empreinte, offset invalide et I/O suivent BlobRange.

**Résultat et effets.** Le store Traffic rend une tranche avec offset, taille et total dans l’en-tête. Une longueur hors bornes est ramenée à 8 192 octets. L’aperçu binaire montre au plus les 512 premiers octets de la tranche en hexadécimal. chunk décompte la tranche, éventuellement plus longue que l’aperçu. Une lecture normale vide, un offset refusé et une erreur du store ont des statuts distincts.

**Composition et portée.** Fournisseur Traffic, conditionné par la capture et le store. Seed worker, avec ajout reporter sur listes ciblées par la migration de preuves. Réinitialisation non étudiée pour cette fiche. Évolution déclarée des liaisons ou du schéma par seed worker et conditions de montage. Un offset au-delà donne un message normal. Dans le rendu binaire, `chunk` décrit la taille de la tranche et l’hexadécimal peut se limiter à son préfixe. [Distinction des projections Traffic](#clause-139)

**Assertions et limites.** ClampBlobRange teste des bornes numériques. Il ne lit aucun corps réel et ne valide pas son format ou sa disponibilité. Appuis à leur portée : [B3-A12](#oracle-b3-a12).

P2B-CAT-57 · [P2A-10181](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2724-L2761) · [B2-M57 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2724-L2761) · [A06-RV0139](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2724-L2761)

<a id="outil-traffic-get"></a>
#### `traffic_get`

**Entrée.** id requis au schéma. Le handler décode puis lit la vue et les métadonnées de réécriture.

**Résultat et effets.** `Get` lit requête et réponse originales dans Traffic. La réponse décodée peut être utilisée si elle est disponible et textuelle. Selon la voie, les vues sont limitées à 2 500 ou 4 000 caractères. `RewriteInfo` compose les métadonnées de réécriture à partir de deux lectures, dont la liste d’identifiants. Son marqueur s’ajoute à la vue sans remplacer les valeurs originales. Une erreur de `Get` ou de `RewriteInfo` peut interrompre le rendu. [Métadonnées de réécriture](#clause-332) · [Projections et limites d’export](#clause-261)

**Composition et portée.** Fournisseur Traffic, conditionné par la capture. Seed worker, avec ajout reporter sur listes ciblées par la migration de preuves. Réinitialisation non étudiée pour cette fiche. Évolution déclarée des liaisons ou du schéma par seed worker ; capture + store ; pas un outil toujours disponible. Une erreur de vue ou de lecture de métadonnée remonte. La vue décodée et sa coupe ne sont pas un export des octets d’origine.

**Assertions et limites.** La mise à niveau de description relève du catalogue. Les oracles de corps borné et d’index ne couvrent pas toutes les lectures de preuve du handler. Appuis à leur portée : [B3-A17](#oracle-b3-a17), [B5-A007](#oracle-b5-a007).

P2B-CAT-58 · [P2A-10182](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2688-L2722) · [B2-M58 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2688-L2722) · [A06-RV0138](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2688-L2722)

<a id="outil-traffic-messages"></a>
#### `traffic_messages`

**Page de messages.** `id` est requis et la direction facultative est normalisée. Un offset négatif devient zéro. La limite vaut 20 par défaut et 50 au plus. Le JSON conserve `seq`, `direction`, `type`, `event`, `size`, `preview`, `blob` et `truncated`. Le total filtré inclut les marqueurs `meta`. Un total nul donne un texte dédié. Une page vide avec un total positif garde l’enveloppe ordinaire. Taille et provenance du flux initial restent des informations indépendantes. [Périmètre des quatre vues Traffic](#clause-139)

**Composition et portée.** Fournisseur Traffic, conditionné par la capture. Seed worker, avec ajout reporter sur listes ciblées par la migration de preuves. Réinitialisation non étudiée pour cette fiche. Évolution déclarée des liaisons ou du schéma par seed worker ; capture + store ; pas un outil toujours disponible. Flux sans données donne un texte normal. Ordre et lecture partielle ne prouvent pas la fidélité de la capture initiale.

**Assertions et limites.** Le store et le handler de fixture ne mesurent pas la fidélité d’un flux distant ou le traitement de ses pertes. Appuis à leur portée : [B3-A06](#oracle-b3-a06), [B3-A07](#oracle-b3-a07).

P2B-CAT-59 · [P2A-10183](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2763-L2838) · [B2-M59 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2763-L2838) · [A06-RV0140](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2763-L2830)

<a id="outil-traffic-search"></a>
#### `traffic_search`

**Entrée.** host requis et non blanc, contains et body_contains facultatifs, page de base zéro, taille par défaut 3 et plafond 10.

**Lecture de l’index.** La vue JSON rend `id`, `method`, `url`, `status` et `resp_len` sans corps. Une absence de résultat donne un message normal et une erreur de recherche remonte. Le texte indexé diffère du corps capturé. Un job en échec peut faire avancer le compteur des tentatives terminées sans écrire dans l’index. Un état encore en attente ou un échec d’indexation peut donc limiter la complétude d’une page. [File et compteur d’indexation](#clause-310) · [Rattachement historique FTS](#contrat-frontiere-024)

**Composition et portée.** Fournisseur Traffic, conditionné par la capture et le store. Seed worker, avec ajout reporter sur listes ciblées par la migration de preuves. Réinitialisation non étudiée pour cette fiche. Évolution déclarée des liaisons ou du schéma par seed worker et conditions de montage. La recherche textuelle dépend du format de capture.

**Assertions et limites.** L’index et son consommateur sont exercés sur fixture. Une page sans résultat n’est pas une preuve d’absence. Appuis à leur portée : [B4-A053](#oracle-b4-a053), [B5-A006](#oracle-b5-a006).

P2B-CAT-60 · [P2A-10184](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2637-L2686) · [B2-M60 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2637-L2686) · [A06-RV0137](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2637-L2686)

<a id="outil-update-finding-report"></a>
#### `update_finding_report`

**Entrée.** finding_id désigne un ID de nœud positif, avec résolution de l’identité autonome du constat. report remplace le Markdown entier. evidence_version est optionnel et contrôlé s’il est fourni. poe_level accepte 0 à 4, défaut zéro. evidence_quotes est une liste facultative de références littérales aux éléments d’appui.

**Résultat et effets.** L’absence de constat ou l’échec du contrôle de version empêchent l’écriture. Le handler sauvegarde le rapport, transmet le niveau et les références littérales à l’évaluateur, puis écrit le statut séparément, également au niveau zéro. Le statut vérifié exige les conditions de niveau 3 ou 4 et les références littérales satisfaisant le prédicat local sur les pièces disponibles. L’évaluation utilise les corps lus. Sa portée s’arrête à ce prédicat documentaire. Un statut non vérifié peut accompagner un succès textuel. Une erreur de seconde écriture est indiquée après sauvegarde du rapport, qui peut subsister.

**Composition et portée.** Fournisseur d’orchestration, seed Auto et ajout Reporter. Réinitialisation et refresh suivent le seed Auto. Identité, version de preuve, statut et triage restent des axes distincts. Aucune fixture citée n’injecte la défaillance de la dernière écriture après succès du rapport.

**Assertions et limites.** La fixture historique au niveau zéro attend le rapport écrit et le statut non vérifié. Une erreur de lecture de preuve peut donner `not_assessed` avec le rapport sauvegardé. La possibilité d’un échec de l’écriture du statut après sauvegarde est établie par le code. Les oracles cités ne provoquent pas cette défaillance. [B2-A08](#oracle-b2-a08) · [P2B-O11](#oracle-p2b-o11) · [Origine de la séparation des effets](#clause-220)

P2B-CAT-62 · [P2A-10186](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L480-L539) · [B2-M62 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L480-L539)

### Supervision, délégation et traces de travail

<a id="outil-ask-operator"></a>
#### `ask_operator`

**Entrée.** question requise, image_path optionnel. Question vide, absence de contexte d’intention, tâche introuvable ou pièce refusée donnent une erreur.

**Résultat et effets.** Avec tâche et intention résolues, le handler prépare la demande et sa pièce éventuelle puis publie l’activité. L’écriture d’activité peut échouer malgré des retries et une tentative de mise en file. Le handler ignore ce retour et demande la pause, qui peut échouer même si l’interface affiche la demande. L’admission de la réponse suit une autre voie et requiert une intention locale effectivement en pause.

**Composition et portée.** Seed worker et pentest. L’hôte de plateforme fournit le handler, dont la disponibilité dépend du contexte d’appel. Reset auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par refresh defaults. La publication locale, l’affichage humain, l’acceptation d’une réponse et sa consommation correspondent à des étapes séparées. La fixture de contrôle couvre le retour d’échec de pause sans exercer leur combinaison.

**Assertions et limites.** L’oracle porte sur la forme de l’activité et du schéma dans la fixture. La vérification de la description se limite à la présence de chaînes. L’envoi physique, l’acquittement et la pause effective suivent leurs propres chemins de qualification. [B4-A046 · Projection de l’activité et description](#oracle-b4-a046)

P2B-CAT-06 · [P2A-10130](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/ask_operator.go#L32-L93) · [B2-M06 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/ask_operator.go#L32-L93)

<a id="outil-get-task-graph"></a>
#### `get_task_graph`

**Entrée.** task_id requis, aucun autre paramètre spécifique.

**Résultat et effets.** Le ToolSet résolu pour la tâche cible délègue à GraphOverviewTool. Les lectures best effort peuvent produire une projection partielle sous résultat normal. La vue n’est pas un snapshot transactionnel.

**Composition et portée.** Fournisseur d’orchestration. Seed auto, avec ajout reporter à la création du reporter. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults ; reporter ajouté. Absence de tâche ou de store renvoyée avant projection. Vue sans instantané transactionnel démontré.

**Assertions et limites.** Les appuis se limitent à l’agrégation sur données de fixture et à la liaison du Reporter dans son scénario de fixture. La visibilité et la lignée effectives du graphe intertâches restent hors de ces assertions. [B4-A006 · Agrégation et bornes](#oracle-b4-a006) · [B2-A08 · Liaison du Reporter en fixture](#oracle-b2-a08)

P2B-CAT-15 · [P2A-10139](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L404-L410) · [B2-M15 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L404-L410)

<a id="outil-get-task-node-detail"></a>
#### `get_task_node_detail`

**Entrée.** task_id et id du nœud indispensables. L’identifiant d’actif ou de constat autonome appartient à un autre espace.

**Résultat et effets.** La destination résolue délègue à NodeDetailTool sur un ID de nœud d’exploration. La préférence locale, la source directe recevable, le refus sur absence et le retour du nœud complet avec provenance et pièces de preuve suivent le contrat local.

**Composition et portée.** Fournisseur d’orchestration. Seed auto, avec ajout reporter à la création du reporter. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults ; reporter ajouté. Les erreurs de résolution et de lecture du wrapper et du handler local sont propagées.

**Assertions et limites.** Les appuis couvrent des projections du store, un refus générique du wrapper et un scénario de preuve en fixture. Les conditions propres à cette voie de délégation et d’accès au contenu sont établies par lecture statique et restent hors des assertions citées. [B4-A059 · Projection du store](#oracle-b4-a059) · [A06-01 · Refus du wrapper](#oracle-a06-01) · [B2-A08 · Scénario de preuve](#oracle-b2-a08)

P2B-CAT-16 · [P2A-10140](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L464-L474) · [B2-M16 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L464-L474)

<a id="outil-get-task-worker-trace"></a>
#### `get_task_worker_trace`

**Entrée.** task_id et intent_id requis. Liste de détails step_ids optionnelle, borne et validation du handler local.

**Lecture de la trace.** Le ToolSet de destination délègue à `GetWorkerTraceTool`. Le handler local borne et filtre les pas demandés. Les IDs retenus après coupe décrivent la demande et certains détails peuvent ensuite être filtrés. Les détails présents dans la réponse sont les pas effectivement restitués. [Fenêtres et erreurs de la lecture locale](#outil-get-worker-trace)

**Composition et portée.** Fournisseur d’orchestration. Seed auto, avec ajout reporter à la création du reporter. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto, `seedAutoDefaultBindings` et refresh defaults. L’accès effectif relève du contexte et des contrôles de lecture.

**Assertions et limites.** Les projections de traces de fixture ne prouvent ni toutes les branches du wrapper intertâches ni la conservation en production. Appuis à leur portée : [B4-A059](#oracle-b4-a059), [B2-A08](#oracle-b2-a08).

P2B-CAT-17 · [P2A-10141](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L435-L446) · [B2-M17 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L435-L446)

<a id="outil-get-worker-output"></a>
#### `get_worker_output`

**Sélection de la sortie conservée.** `intent_id` désigne un nœud d’intention accessible. Le store lit jusqu’à 1 000 activités accessibles d’une intention locale ou d’une source directe terminale. La conclusion est prioritaire sur la dernière sortie disponible. Le résultat hérité porte sa provenance. Une erreur de lecture détaillée est absorbée avec repli sur le résumé. L’absence de sortie est une branche distincte de l’erreur de sélection, qui remonte. [Portée des projections intertâches](#clause-215)

**Composition et portée.** Seed et instances directes pour mainagent et planner. Réinitialisation déclarée par seed métier. Intention inconnue ou erreur de liste remontée. Une sortie présente rend compte de la fenêtre lue.

**Assertions et limites.** Le store de fixture distingue projection de trace et activité. Exhaustivité et durabilité du résultat de worker restent hors de ce prédicat. Appuis à leur portée : [B4-A059](#oracle-b4-a059).

P2B-CAT-18 · [P2A-10142](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2497-L2553) · [B2-M18 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2497-L2553)

<a id="outil-get-worker-trace"></a>
#### `get_worker_trace`

**Lecture et fenêtres.** `intent_id` est requis et désigne une intention locale ou de source directe terminale. Le mode détail `step_ids` est prioritaire. En mode liste, `q` est un filtre facultatif. En mode détail, après déduplication et coupe à cinq identifiants, `returned_step_ids` garde les identifiants retenus et la réponse indique les excédentaires. Les contrôles d’appartenance à l’intention et de provenance peuvent réduire le nombre de détails rendus. Le mode bref projette des étapes dans une fenêtre bornée par le store, distincte du détail et du résumé de sortie. [Origine du contrat de projection](#clause-127) · [Vue de sortie conservée](#outil-get-worker-output)

**Composition et refus.** Seed et instances directes pour mainagent, planner et worker. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par worker readback rebind. Refus du mauvais nœud ou lecture impossible.

**Assertions et limites.** Les variantes de source sont des données de fixture. Elles ne couvrent pas toutes les traces terminales ni leur conservation. Appuis à leur portée : [B4-A059](#oracle-b4-a059).

P2B-CAT-19 · [P2A-10143](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2578-L2682) · [B2-M19 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2578-L2682)

<a id="outil-kill-work"></a>
#### `kill_work`

**Entrée.** intent_id requis, positif, local et de kind intent. Le callback peut être absent malgré le nom exposé.

**Résultat et effets.** Le ToolSet utilisant ExplorationStore demande au moteur KillWork d’émettre le contrôle de terminaison. Le résultat acquitte cette demande. La sortie effective du run et l’état des effets déjà écrits suivent leurs autorités de cycle.

**Composition et portée.** Seed et instances directes : planner. Réinitialisation déclarée par seed métier. Une erreur de lookup ou callback remonte. Intentions héritées non mutables à ce point d’appel.

**Assertions et limites.** L’appui couvre le refus transversal du wrapper. La remise du signal et l’arrêt effectif du travail exigent chacun un appui distinct. [A06-01 · Refus du wrapper](#oracle-a06-01)

P2B-CAT-25 · [P2A-10149](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2432-L2455) · [B2-M25 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2432-L2455)

<a id="outil-lease-status"></a>
#### `lease_status`

**Entrée.** host facultatif. Décode le filtre sans remonter l’erreur locale. Validation publiée et wrapper de harnais distincts.

**Résultat et effets.** Le ToolSet ou le contexte fournit le garde et l’attribution de tâche. La lecture rend enabled, TTL effectif et un instantané trié avec titulaire, timestamps, âge et péremption. Interpréter la liste vide avec l’état du garde et la disponibilité du contexte. La consultation ne réserve rien.

**Composition et portée.** Seed et instances directes : planner, worker. Réinitialisation déclarée par seed métier. Le résultat vide peut décrire absence de lease, contexte non résolu ou garde désactivée. Le flag reste distinct de l’exposition du nom.

**Assertions et limites.** Les appuis sur le statut affiché, le seed et le rafraîchissement du heartbeat sont distincts. Le seed établit une déclaration et ne réserve aucun bail. Le test du rafraîchissement repose sur une horloge de fixture. [B5-A001 · Vue du statut](#oracle-b5-a001) · [B5-A002 · Déclaration au seed](#oracle-b5-a002) · [B5-A012 · Rafraîchissement en fixture](#oracle-b5-a012)

P2B-CAT-27 · [P2A-10151](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2820-L2858) · [B2-M27 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2820-L2858)

<a id="outil-list-task-credentials"></a>
#### `list_task_credentials`

**Entrée.** L’objet observable est vide après réparation du schéma. L’outil est classé write alors que l’effet local est une lecture.

**Résultat et effets.** La lecture exige un store de tâche et un identifiant de tâche positif, fourni ou résolu par le ToolSet. Un contexte non résolu, un store absent ou une erreur du store produisent un refus. Le résultat porte la projection credentials de cette tâche. Cette vue peut contenir des données sensibles, alors que la vue de l’API opérateur est masquée. Les garanties de confidentialité sont propres à chaque projection et à son consommateur.

**Composition et portée.** Seed worker et pentest avec rattrapage des liaisons et réparation de schéma. Les deux compositions gardent l’exigence du store et du contexte. Visibilité et classement n’accordent pas de droit de lecture ni de garantie de déchiffrement. L’autorité de confiance et ses contrôles restent en 09.

**Assertions et limites.** La lecture du schéma, sa réparation et le masquage de la vue opérateur relèvent d’oracles distincts. La confidentialité de la projection agent sur l’ensemble de ses voies reste hors de ces assertions. [B2-A01 · Lecture du schéma](#oracle-b2-a01) · [B2-A02 · Réparation en fixture](#oracle-b2-a02) · [B2-A03 · Masquage de la vue opérateur](#oracle-b2-a03)

P2B-CAT-34 · [P2A-10158](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_creds.go#L63-L86) · [B2-M34 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_creds.go#L63-L86)

<a id="outil-list-task-findings"></a>
#### `list_task_findings`

**Entrée.** task_id requis. Aucun filtre de sévérité ou de statut dans le wrapper.

**Résultat de lecture.** Le wrapper délègue à `ListFindingsTool` pour la tâche de destination. La vue compacte hérite du plafond par exploration. Le handler local peut absorber une erreur de sélection et remonte une erreur d’hydratation des identifiants Traffic. Les flags et détails annoncés par la description restent absents de la réponse. [Fenêtre et erreurs du handler local](#outil-list-findings)

**Composition et portée.** Fournisseur d’orchestration. Seed auto, avec ajout reporter à la création du reporter. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults ; reporter ajouté. Tâche absente refusée. Limites de lignée, preuve et fenêtre suivent le handler local.

**Assertions et limites.** Le budget de projection, la forme aggrégée et le refus de contexte ne prouvent pas tous les prédicats d’accès intertâches. Appuis à leur portée : [B4-A006](#oracle-b4-a006), [A06-01](#oracle-a06-01), [B2-A08](#oracle-b2-a08).

P2B-CAT-35 · [P2A-10159](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L412-L418) · [B2-M35 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L412-L418)

<a id="outil-list-task-worker-traces"></a>
#### `list_task_worker_traces`

**Entrée.** task_id requis. Le wrapper n’annonce pas q et limit du constructeur interne et ne les consomme pas lui-même.

**Résultat de lecture.** Le ToolSet de destination appelle `ListWorkerTracesTool`. Sa fenêtre projette identité, état, résumé et provenance héritée, avec exclusion de l’état `running` hérité et propagation de l’erreur de sélection. Le compteur de pas annoncé dans la description est absent de l’item produit. [Contrat du helper historique](#outil-list-worker-traces)

**Composition et portée.** Fournisseur d’orchestration. Seed auto, avec ajout reporter à la création du reporter. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto, `seedAutoDefaultBindings` et refresh defaults.

**Assertions et limites.** Le jeu de projections de fixture ne valide pas toutes les branches de délégation, ni la complétude de la liste. Appuis à leur portée : [B4-A059](#oracle-b4-a059).

P2B-CAT-36 · [P2A-10160](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L448-L454) · [B2-M36 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L448-L454)

<a id="outil-list-tasks"></a>
#### `list_tasks`

**Entrée.** Objet vide. Combine tâches du manager, activités en base et en mémoire, et noms de profils best effort.

**Résultat de lecture.** La liste projette état, description, but, profil, durée et `parent_ref` si présent. La durée est calculée en direct pour `running` et d’après la dernière activité sinon. Les erreurs de `LastActivityAll` ou `ListProfiles` laissent la projection se poursuivre avec des valeurs dégradées. Le libellé `#id(deleted)` peut donc provenir d’une erreur de lecture du profil. La vue combine plusieurs sources best effort, sans instantané cohérent. La lecture dédiée des profils remonte ses erreurs. [Arbitrage sur les deux lectures](#clause-329) · [Projection des profils](#outil-list-llm-profiles)

**Composition et portée.** Fournisseur d’orchestration. Seed et réinitialisation déclarés pour auto. Évolution des liaisons ou du schéma déclarée par `seedAutoDefaultBindings` et refresh defaults. La durée est celle de la projection de tâche et ne mesure pas un temps d’exécution d’outil.

**Assertions et limites.** Oracle spécifique NE dans la sélection. Les branches de projection sont décrites par lecture du contrat.

P2B-CAT-37 · [P2A-10161](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L202-L243) · [B2-M37 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L202-L243) · [A06-RV0129](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L202-L265)

<a id="outil-list-worker-traces"></a>
#### `list_worker_traces`

**Entrée.** q facultatif, limite 50 par défaut et 100 maximum. Lecture de 500 intentions en amont du filtrage.

**Projection du helper.** Le helper local est appelé par délégation et cette clé reste hors union seed. La fenêtre amont borne les correspondances au filtre sur le résumé et les états, en excluant l’intention `running` héritée. La vue rend `intent_id`, `summary`, `state` et la provenance héritée si présente. Elle ne construit aucun `step_count`. Une erreur de sélection remonte. [Raccordement historique](#clause-201) · [Fenêtre et provenance](#clause-249)

**Composition et portée.** Le helper historique complète les 65 clés fixes. La délégation hôte ne prouve aucune exposition directe de ce nom. [Rattachement H04 à l’union seed](#contrat-frontiere-128) · [Projection du wrapper de tâche](#outil-list-task-worker-traces)

**Assertions et limites.** Le test de projection ne qualifie que ses sources et états de fixture, sans crédit d’exposition du helper. Appuis à leur portée : [B4-A059](#oracle-b4-a059).

P2B-CAT-39 · [P2A-10163](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2736-L2784) · [B2-M39 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2736-L2784)

<a id="outil-pause-task"></a>
#### `pause_task`

**Entrée.** task_id requis sur le schéma. Résolution dans le manager, refus si inconnu.

**Résultat et effets.** Le ToolSet résout la tâche puis délègue la demande de pause avec cause orchestrateur. Le résultat est une erreur du contrôle ou un acquittement local. La persistance et la sortie de file n’ont été assertées que pour le cas de fixture cité.

**Composition et portée.** Fournisseur d’orchestration. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults. L’assertion couvre le cycle de file et la barrière moteur, sans confirmer la fermeture de toutes les ressources.

**Assertions et limites.** Sur une tâche en file de fixture, l’oracle porte sur la pause du moteur, la sortie de file, la persistance et la préservation du mode. L’arrêt de toutes les ressources en cours reste hors de ce périmètre. [P2B-O42 · Pause d’une tâche en file](#oracle-p2b-o42)

P2B-CAT-42 · [P2A-10166](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L385-L401) · [B2-M42 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L385-L401)

<a id="outil-save-task-credential"></a>
#### `save_task_credential`

**Entrée.** domain, username et password sont requis au schéma et note est facultatif. Le handler refuse un décodage invalide, un store absent ou une tâche non résolue.

**Résultat et effets.** Le ToolSet délègue au store de tâche un upsert par domaine et compte, avec normalisation et scellement dans cette autorité de persistance et attribution de source agent. Une erreur du store remonte au résultat. La réponse de succès contient ID, domaine, compte et source sans restituer le secret écrit. L’accusé porte sur la mutation locale et ne vérifie pas l’existence du compte chez un tiers.

**Composition et portée.** Seed worker et pentest, dont le rattrapage de liaisons. Une composition de secours en chat peut exposer le nom sans apporter le store de tâche nécessaire. L’écriture et la projection masquée de l’API opérateur appartiennent à des points d’entrée séparés. Confidentialité et autorisation restent du ressort de 09.

**Assertions et limites.** Pour la persistance côté agent, l’oracle exerce directement l’upsert du store en fixture. Les contextes du ToolSet ne sont pas tous couverts. La validité externe d’un compte reste hors de l’oracle. [B2-A03 · Persistance et routes en fixture](#oracle-b2-a03)

P2B-CAT-49 · [P2A-10173](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_creds.go#L17-L60) · [B2-M49 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_creds.go#L17-L60)

<a id="outil-search-all-worker-traces"></a>
#### `search_all_worker_traces`

**Entrée.** q requis et non blanc. limit passé au store avec défaut annoncé de 100. Le contexte fixe le nœud local à exclure.

**Résultat de lecture.** La recherche bornée porte sur la trace locale et les sources directes terminales. L’exclusion du nœud courant porte sur l’exploration locale. Le retour rend `query` et `hits` sous forme de résumés avec marqueurs d’héritage. Le détail relève d’une autre fenêtre. Une erreur de sélection remonte. [Fenêtre de détail](#outil-get-worker-trace) · [Portée des projections intertâches](#clause-215)

**Composition.** Seed et instances directes pour mainagent, planner et worker. Réinitialisation déclarée par seed métier. Évolution déclarée des liaisons ou du schéma par worker readback rebind.

**Assertions et limites.** L’oracle de projection ne démontre ni exhaustivité de la recherche ni autorisation de lecture intertâches. Appuis à leur portée : [B4-A059](#oracle-b4-a059).

P2B-CAT-50 · [P2A-10174](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2687-L2728) · [B2-M50 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2687-L2728)

<a id="outil-search-task-worker-traces"></a>
#### `search_task_worker_traces`

**Entrée.** task_id et q requis, pas de limite publiée dans ce wrapper.

**Résultat de lecture.** Le wrapper résout la destination puis délègue à `SearchWorkerTracesTool`. Le contexte de lecture de destination ne reprend pas l’intention de la source comme `ownerNode`. Il conserve les limites de projection des résumés locaux et hérités et remonte les erreurs de résolution ou de recherche. L’attribution des données et l’autorisation relèvent de contrôles distincts. [Projection des résumés et portée du lecteur](#outil-search-all-worker-traces)

**Composition.** Fournisseur d’orchestration. Seed auto, avec ajout reporter à la création du reporter. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto, `seedAutoDefaultBindings` et refresh defaults.

**Assertions et limites.** Le périmètre de projection de fixture ne qualifie pas la résolution de tous les contextes de destination. Appuis à leur portée : [B4-A059](#oracle-b4-a059).

P2B-CAT-51 · [P2A-10175](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L456-L462) · [B2-M51 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L456-L462)

<a id="outil-spawn-task"></a>
#### `spawn_task`

**Entrée.** Titre, but, liens de parent et sources, société, profil et options de démarrage. Description vide a un repli, but vide refusé. Les références et limites sont vérifiées avant création.

**Résultat et effets.** Goal est requis, avec description de repli et timeout négatif ramené à zéro. Le manager et le store sont requis. Les références de source positives, uniques et bornées sont résolues. Les sociétés sont normalisées et le profil suit l’option utilisable, le pin du parent ou le profil actif. Le parent déclaratif et les références de source ont des rôles distincts. Les sources référencent le contenu, et la relation au parent identifie un rattachement de la tâche créée. La sélection du profil peut lire le pin du parent ; ce pin de profil est distinct de la configuration de garde. La tâche appelante, identifiée par le contexte d’appel, est la seule origine de la garde héritée. Lorsque cette garde locale s’applique, la copie porte sur les règles de blocage du caller. Les autorisations (allow) et les pins de garde restent hors du périmètre de la copie. Une erreur de lecture de cette configuration fait refuser la création. La continuité de l’autorisation et l’application effective de la garde sur le cycle enfant relèvent de 04/09. La création par CreateTaskWithOptions précède le lien au parent, tenté après commit en best effort, puis la demande de lancement. Un échec du lien n’annule pas la création. Le texte acquitte l’ID, sans garantie de seed effectif, d’admission aval ou d’exécution enfant. La création HTTP et son traitement des comptes restent distincts.

**Composition et portée.** Fournisseur d’orchestration. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par seedAutoDefaultBindings ; refresh defaults. Périmètre borné à l’inventaire et aux contrôles défensifs pour cette capacité.

**Assertions et limites.** Schéma, références et liens écrits sont assertés dans la fixture. Elle ne valide ni la continuité d’autorisation, ni l’exécution enfant, ni la branche de panne de relation parent après création. Appuis à leur portée : [B3-A05](#oracle-b3-a05).

P2B-CAT-54 · [P2A-10178](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L267-L382) · [B2-M54 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L267-L382) · [Autorité et copie partielle, L341–365](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L341-L365) · H04:X-06-A-CTR-02-E01.

<a id="outil-steer-work"></a>
#### `steer_work`

**Entrée.** intent_id et message sont requis. Le handler exige le callback de pilotage, une intention locale valide et un message non blanc.

**Résultat et effets.** Le handler transmet la demande au callback de contrôle du travail. Le callback du moteur matérialise une mise en file en mémoire sur le run. Un contexte inadmissible ou une erreur du callback produit un résultat d’outil en erreur. L’accusé confirme l’acceptation locale. La lecture ultérieure par le hook, la prise en compte et le succès aval restent des événements distincts.

**Composition et portée.** Seed et instances mainagent et planner, avec registre de secours selon la composition. Réinitialisation par seed. Les autorités de contrôle du run et leur durée relèvent de 04 et 09.

**Assertions et limites.** A06-01 démontre un refus de wrapper, sans oracle de réception, de consommation ni d’effet aval de la demande de pilotage. Appuis à leur portée : [A06-01](#oracle-a06-01).

P2B-CAT-55 · [P2A-10179](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2463-L2493) · [B2-M55 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2463-L2493)

<a id="outil-wait-for-lease"></a>
#### `wait_for_lease`

**Entrée.** host requis non blanc, max_wait_s défaut 120 et max 300. JSON invalide ou hôte absent donnent IsError. Tâche et intention résolues dans le contexte.

**Résultat et effets.** Avec un garde local et une intention positive, le handler peut réserver en mémoire malgré readTool. Selon la branche, il observe l’état ou rend un résultat de repli. Le résultat rend acquis, hôte, titulaire, attente, âge/TTL et péremption selon disponibilité. Un résultat acquis ne garantit pas dans tous les cas une réservation effective.

**Composition et portée.** Seed et instances directes : planner, worker. Réinitialisation déclarée par seed métier. Sans garde active ou contexte utilisable, acquired peut être vrai sans réservation. Timeout ou annulation donnent l’état, sans erreur d’outil distincte. L’annulation peut encore faire une ultime tentative interne.

**Assertions et limites.** Les attentes et replis de fixture, le seed et le heartbeat ne mesurent pas la durée réelle du bail ou toute panne de garde. Appuis à leur portée : [B5-A001](#oracle-b5-a001), [B5-A002](#oracle-b5-a002), [B5-A003](#oracle-b5-a003), [B5-A012](#oracle-b5-a012).

P2B-CAT-66 · [P2A-10190](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2864-L2908) · [B2-M66 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2864-L2908)

### Administration, connaissances et ressources

<a id="outil-create-custom-tool"></a>
#### `create_custom_tool`

**Entrée.** Schéma partagé avec mise à jour. Clé normalisée, kind admis et schéma HTTP non vide. Description, agents, exec et différé configurent la ligne. Enabled vrai par défaut.

**Résultat et effets.** key et kind sont requis au schéma. Les autres paramètres sont optionnels et enabled est vrai par défaut. Le handler normalise la clé et vérifie forme, type, propriétés HTTP et collision. Le traitement d’erreur du décodage et de GetTool diffère de la route Web et le traitement des valeurs masquées n’a pas d’ancienne valeur à reprendre. Une erreur de ce traitement ou de CreateCustomTool remonte. La persistance ne qualifie ni le montage ni l’exécution ultérieure. Le type shell demeure déclaratif.

**Composition et portée.** Fournisseur de plateforme. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par platformToolKeys ; refresh defaults. Périmètre borné à l’inventaire et aux contrôles défensifs pour cette capacité.

**Assertions et limites.** L’oracle de route porte sur le masque, celui du store sur la définition persistée et sa visibilité, et celui de l’enveloppe sur la protection et les refus en fixture. La réussite d’un handler déclenché depuis le catalogue reste hors de ces assertions. [B3-A14 · Masque](#oracle-b3-a14) · [B4-A007 · Stockage et visibilité](#oracle-b4-a007) · [B4-A009 · Enveloppe](#oracle-b4-a009)

P2B-CAT-08 · [P2A-10132](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L174-L237) · [B2-M08 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L174-L237)

<a id="outil-create-mcp"></a>
#### `create_mcp`

**Entrée.** Nom et transport, configuration de processus ou URL selon variante, enabled vrai et insecure faux par défaut. Vérifie nom et transport non vides et force l’ID à zéro.

**Résultat et effets.** name et transport sont requis au schéma. Le handler vérifie non-vacuité sans réécriture trim, ignore le résultat du décodage et force l’ID à zéro. Les valeurs omises donnent enabled=true et insecure=false. Le store applique sa contrainte de transport et le timeout par défaut, absent de cette surface. SaveMCP remonte son erreur ou rend le texte avec ID et nom. Ce chemin ne déclenche ni découverte, ni test, ni attribution.

**Composition et portée.** Fournisseur de plateforme. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par platformToolKeys ; refresh defaults. Périmètre borné à l’inventaire et aux contrôles défensifs pour cette capacité.

**Assertions et limites.** L’oracle porte sur la santé mémorisée par le store après des opérations simulées. Le contrat de création, la découverte et le montage sur une connexion réelle restent hors de cette fixture. [B3-A10 · Santé persistée](#oracle-b3-a10)

P2B-CAT-09 · [P2A-10133](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L317-L379) · [B2-M09 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L317-L379) · [A06-RV0136](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L329-L395)

<a id="outil-create-skill"></a>
#### `create_skill`

**Entrée.** name et description sont requis et instructions est facultatif. Le nom débute par une lettre minuscule ASCII, puis contient uniquement lettres minuscules ASCII, chiffres ou tirets. Longueur maximale de 64 caractères. Une description blanche après retrait des espaces est refusée.

**Résultat et effets.** Après validation du nom, de la description et de l’emplacement, le handler refuse un emplacement existant. Il crée le répertoire puis sérialise et écrit SKILL.md, avec interpolation YAML brute dans la branche relevée. Des instructions vides conduisent au contenu initial prédéfini. En cas d’échec de l’écriture, le nettoyage du répertoire est tenté. Découverte, chargement et exposition relèvent des étapes ultérieures.

**Composition et portée.** Fournisseur de plateforme, seed et réinitialisation Auto, refresh des clés de plateforme. L’assertion de gestion de ressources ne force pas l’échec du nettoyage et n’atteste aucun chargement immédiat.

**Assertions et limites.** L’oracle du handler sur répertoire temporaire porte sur les effets de fichier et certains refus. Le chargement de la skill et le cas d’échec du nettoyage best effort restent hors de ce scénario. [B4-A005 · Effets de fichier en fixture](#oracle-b4-a005)

P2B-CAT-10 · [P2A-10134](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L84-L128) · [B2-M10 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L84-L128) · [A06-RV0132](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L84-L128)

<a id="outil-knowledge-lookup"></a>
#### `knowledge_lookup`

**Entrée.** source, query requises, limit par défaut 5 et plafond 20. Décodage, requête blanche et source inconnue ont des branches d’erreur.

**Lecture du référentiel.** Le CoreTool de lecture normalise la casse de la source et retire ses espaces périphériques, puis délègue au pack du référentiel JSON avec `limit`. Le pack valide la source et la requête. Il traite l’identifiant exact en priorité et renvoie alors un résultat unique. La recherche lexicale calcule `total` avant d’appliquer la limite à `matches`. La réponse porte également `source` et `query`. JSON invalide, source inconnue, requête blanche, erreur de chargement du pack ou de `Search` peuvent produire `Errorf`.

**Composition et portée.** Seed et instances directes : planner, worker. Réinitialisation déclarée par seed métier. Couverture et qualité du corpus documentaire relèvent de 07.

**Assertions et limites.** Sur le pack de fixture, l’oracle distingue les branches par identifiant et texte, vérifie la limite et le total, les trois refus d’entrée et le marquage du constructeur en lecture seule. La qualité et l’exhaustivité du corpus réel restent à qualifier. [B4-A013](#oracle-b4-a013) · [Origine du contrat de recherche](#clause-040)

P2B-CAT-26 · [P2A-10150](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/knowledge_tool.go#L14-L49) · [B2-M26 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/knowledge_tool.go#L14-L49) · [A06-RV0126](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/knowledge_tool.go#L14-L49)

<a id="outil-list-llm-profiles"></a>
#### `list_llm_profiles`

**Entrée.** Objet vide. Store PG des profils requis.

**Lecture des déclarations.** La projection expose `id`, `name`, `model`, `format` et `is_active`, qui reprend `IsDefault`. Une erreur de lecture du store remonte. Les secrets fournisseur sont exclus de cette projection. Le champ `is_active` concerne la déclaration de profil par défaut, sans mesure de l’aptitude effective du fournisseur.

**Composition et portée.** Fournisseur d’orchestration, seed et réinitialisation déclarés pour auto. Évolution déclarée des liaisons ou du schéma par `seedAutoDefaultBindings` et refresh defaults. La résolution du profil d’une tâche relève d’une autre responsabilité. [Arbitrage H18](#arbitrage-p2a-11610)

**Assertions et limites.** Oracle spécifique NE dans la sélection. Les champs et erreurs cités proviennent du contrat lu.

P2B-CAT-33 · [P2A-10157](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L248-L264) · [B2-M33 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L248-L264) · [A06-RV0129](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L202-L265)

<a id="outil-mcp-status"></a>
#### `mcp_status`

**Lecture de l’état mémorisé.** Le schéma est un objet vide. Le handler lit PG via `ListMCP` et remonte une erreur de liste. Le texte rend le nom, le transport, `enabled`, le nombre d’outils du cache et l’état de la dernière tentative, y compris « jamais connecté ». Le classement de `wrTool` en écriture relève des métadonnées. Cette consultation laisse l’état intact et la disponibilité instantanée reste hors de son périmètre, car elle n’ouvre pas de connexion.

**Composition.** L’hôte de plateforme fournit le handler. Seed auto, worker et pentest. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par refresh defaults.

**Assertions et limites.** Les fixtures du store distinguent l’absence d’état initial, présentée comme une santé inconnue, le motif d’échec mémorisé et son effacement après succès simulé. La preuve porte sur ces transitions de store. [A08-05](#oracle-a08-05) · [B3-A10](#oracle-b3-a10) · [Origine du contrat de projection](#clause-250)

P2B-CAT-40 · [P2A-10164](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L271-L298) · [B2-M40 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L271-L298) · [A06-RV0135](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L271-L298)

<a id="outil-update-custom-tool"></a>
#### `update_custom_tool`

**Entrée.** Clé d’un outil personnalisé et kind, schéma HTTP non vide. Schéma partagé, enabled vrai si absent. Validité du marqueur de secret vérifiée par rapport au contenu existant.

**Résultat et effets.** Le schéma reprend les paramètres de création avec clé non retrimmée dans ce handler. Une erreur GetTool est ignorée et un objet inconnu ou système refusé. Kind et propriétés HTTP sont vérifiés, et le traitement des valeurs masquées tient compte de l’ancienne définition. toDBTool remplace les champs avec enabled=true si omis, selon les défauts de cette voie. L’erreur d’UPDATE remonte sans vérification de RowsAffected. Une sauvegarde n’instancie pas de nouvel outil.

**Composition et portée.** Fournisseur de plateforme. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par platformToolKeys ; refresh defaults. Périmètre borné à l’inventaire et aux contrôles défensifs pour cette capacité.

**Assertions et limites.** Les oracles portent séparément sur le masquage à la surface de route, la modification de la définition au store et la protection de l’enveloppe persistée. L’exécution ultérieure et les garanties globales de confidentialité ont leur propre périmètre de qualification. [B3-A14 · Masque](#oracle-b3-a14) · [B4-A007 · Modification au store](#oracle-b4-a007) · [B4-A009 · Enveloppe](#oracle-b4-a009)

P2B-CAT-61 · [P2A-10185](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L174-L264) · [B2-M61 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L174-L264)

<a id="outil-update-mcp"></a>
#### `update_mcp`

**Entrée.** Schéma avec ID et configuration. Le handler refuse ID zéro. Le booléen omis reprend le défaut, et le délai n’est pas projeté par cette surface.

**Résultat et effets.** id, name et transport restent requis au schéma. Le handler ignore le résultat du décodage et refuse localement l’ID nul. À reconstruction, enabled vaut true et insecure false si omis. toDB ne porte pas de délai et le store applique le défaut. SaveMCP remplace la configuration, scelle les données concernées et remonte les erreurs. Sans contrôle de RowsAffected, un accusé peut être rendu sans nouvelle ligne modifiée. Aucune découverte, lecture live ou actualisation du registre actif ne découle de cet accusé.

**Composition et portée.** Fournisseur de plateforme. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par platformToolKeys ; refresh defaults. Périmètre borné à l’inventaire et aux contrôles défensifs pour cette capacité.

**Assertions et limites.** L’oracle de santé concerne le store avec état simulé. Le renouvellement d’une connexion réelle et le cas d’un identifiant fourni sans ligne correspondante restent hors de cet oracle. [B3-A10 · Santé persistée](#oracle-b3-a10)

P2B-CAT-63 · [P2A-10187](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L317-L395) · [B2-M63 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L317-L395) · [A06-RV0136](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L329-L395)

<a id="outil-update-skill-file"></a>
#### `update_skill_file`

**Entrée.** name et content requis au schéma. File optionnel, SKILL.md par défaut. Nom, chemin, existence et confinement contrôlés.

**Résultat et effets.** Le handler exige un nom et un chemin admissibles dans une skill existante, avec SKILL.md par défaut. Il prépare les répertoires et écrit le contenu intégral, avec retour textuel du chemin relatif. Une erreur WriteFile peut laisser les répertoires préparés. Cette voie ne valide pas à nouveau le descripteur et ne remet pas explicitement les répertoires à leur état antérieur.

**Composition et portée.** Fournisseur de plateforme. Seed auto. Réinitialisation déclarée par auto. Évolution déclarée des liaisons ou du schéma par auto par platformToolKeys ; refresh defaults. La fixture de gestion jointe au dossier ne démontre ni ce scénario de panne précis ni le chargement immédiat.

**Assertions et limites.** En répertoire temporaire, l’oracle vérifie une écriture imbriquée et le refus d’un chemin remontant. Le rollback des répertoires et le rechargement de la skill restent hors de ces assertions. [B4-A005 · Écriture et refus en fixture](#oracle-b4-a005)

P2B-CAT-64 · [P2A-10188](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L130-L171) · [B2-M64 — passage de contrat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L130-L171) · [A06-RV0133](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L130-L170)

<a id="norma"></a>
## Intégration de Norma et cycle de vie — T05 et T06

Norma fournit `CoreTool`, `Spec`, paquet de résultats, registre, session, dispatch et mécanismes de processus et de hooks. Une liste d’outils nulle peut déclencher le socle natif. Une liste présente et vide a un autre sens. La session ajoute ensuite des capacités selon ses options et les composants fournis, notamment tâches de processus, délai, plan, mémoire, liste de tâches, demande utilisateur, recherche Web et mécanismes différés. Une option invalide peut conduire à l’omission de la capacité correspondante. ARTEX choisit autorité d’ouverture, identité d’exécution, racines et interfaces des primitives fichier adaptées. Les options et la durée de vie de l’hôte gouvernent aussi les ressources et les clients transmis au SDK. Les cinq primitives de terminal interactif sont conditionnelles, montées après le filtrage de catalogue et dépendantes d’un gestionnaire en contexte. Les clients de shell interactif côté interface relèvent d’une autre surface. [SDK natif](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK.md) · [Intégration hôte](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK_INTEGRATION.md) · [Filiation C/F/O/P](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK_DIFF.md)

Le dispatch adresse le callable par son identité courante et exécute les hooks de sa voie. Les wrappers d’ARTEX peuvent rétablir un contexte de tâche et d’exploration, contrôler des ressources, modifier le schéma publié et traduire exceptions ou refus en résultats. Les appels programmatiques, hôtes, administratifs et auxiliaires ont leurs points de validation et de comptage. Le transcript associe appels et résultats par identité d’usage, représente séparément un résultat orphelin et peut présenter un indicateur différent lorsqu’un résultat manque. Les questions auxiliaires ont leurs propres restrictions et copies de contexte. Les assertions d’isolation portent sur le transcript, l’activité ou le checkpoint précis de la fixture.

Distinguer délai d’attente, cause d’annulation, abandon du consommateur, sortie du processus direct, fermeture des handles et fin des effets asynchrones. Le cycle de fermeture des clients MCP retenus, du navigateur et des ressources temporaires suit leur propriétaire. Les fichiers de débordement ont des opérations spécifiques de lecture, partage, suppression et synchronisation dépendante de la plateforme. Une erreur tardive, un résultat partiel et un acquittement avant rattachement documentaire doivent rester observables. Les garanties globales de confinement et de révocation appartiennent à 09 et la durabilité inter-stores à 10.

<a id="autorites-montage-norma"></a>
### Autorités de montage du SDK et de l’hôte

Les cinq compositions ARTEX de l’étude 03, Worker, Planner, MainAgent, ChatAgent et Goal Decomposer, configurent explicitement la politique du SDK en ModeBypass. Cette option décrit la décision native configurée dans Norma. Les gardes hôtes ne s’appliquent qu’aux points où les hooks et validateurs correspondants sont raccordés. Une voie de délégation directe, une entrée administrative et un ajout tardif de session peuvent avoir des contrôles propres. Les garanties indépendantes d’autorisation, d’isolation et de révocation relèvent de 09.

Si Tools arrive nil à NewSession, le socle natif comporte Read, Write, Edit, MultiEdit, LS, Glob, Grep, Bash et Sleep. Une liste non-nil vide omet ce socle tout en laissant les ajouts conditionnels. Auto est une branche de ChatAgent, avec base nil avant augmentation et résolution hôtes et sans trajet d’assemblage skills/MCP. La base intermédiaire ne suffit pas à déterminer ce que reçoit effectivement NewSession. Chaque composition doit être lue à son point de raccordement. [Assemblage des cinq compositions](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK_INTEGRATION.md#assemblage) · [Autorités et contrôles hôtes](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK_INTEGRATION.md#autorites) · [Construction de la session native](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK.md).

<a id="ingestion"></a>
## Ingestion, normalisation et provenance — T07

Les [statuts probatoires](#sens-probatoire) s’appliquent aux compteurs et aux erreurs de chaque étape. Les importeurs reçoivent des octets déjà produits et délèguent à des handlers métier ou stores identifiés. Le format déclaré choisit le parseur scanner. La validation de chemin dépend de la voie. Le scanner dispose d’un repli selon l’absence de base et vérifie des composants de chemin. BBOT exige le data root, utilise une ouverture ancrée et des contrôles locaux sur l’objet ouvert. Des chemins absolus confinés sont admis dans les cas lus. L’identité et le digest de l’artefact, l’identité du producteur, l’intégrité du fichier au cours de la lecture et la version du processus sont des informations supplémentaires.

| Format | Projection et cas limites |
| --- | --- |
| XML Nmap | La fin propre exige l’élément `nmaprun`. Un XML interrompu peut conserver les hôtes complets déjà décodés et signaler une troncature. Hôtes, noms, IP, ports et informations de service alimentent des actifs et des faits selon leur présence et validation. Décodage, nombre d’hôtes projetables et écritures restent des compteurs distincts. |
| JSONL Nuclei | Identité typée de template et hôte validé à partir des champs lus. Sévérité ramenée aux valeurs connues ou `unknown`. Contexte d’actif et fait de résultat non vérifié, avec détail du nom, matcher et valeurs. Un résultat de template n’établit pas le statut vérifié d’un constat. |
| JSONL ProjectDiscovery httpx | URL HTTP(S) valide, service, fait et IP si disponible. Statut et longueur positifs peuvent rejoindre l’actif. Le titre et les technologies alimentent **aussi** l’actif. Le détail conserve notamment serveur Web et champ TLS d’origine. Ce contrat corrige la description qui réservait certains champs au détail. |
| JSON ffuf | Objet racine et séquence `results`. URL valide donnant service et fait, détail d’entrée et redirection, métriques d’octets, mots et lignes. Un objet valide sans `results` peut rendre zéro élément. Une erreur après ouverture peut rendre une troncature avec préfixe, éventuellement vide. La fixture de préfixe avec un événement ne couvre pas le préfixe vide. |
| JSONL BBOT | Seule une `scope_distance` présente et égale à zéro conduit à une proposition d’actif si le type et les données de l’événement sont projetables. Une distance absente ou différente conduit à des faits `third_party_intel`. Une distance zéro non projetable est comptée à part. Les champs libres restent des données citées. La cohérence entre URL et hôte typé est vérifiée dans la voie concernée. |

Le scanner contrôle un seuil de 50 000 actifs et faits avant l’ajout d’un enregistrement. Le dernier enregistrement admis peut générer plusieurs éléments. Les listes notables sont bornées à 20 par catégorie et les lecteurs JSONL bornent chaque ligne. BBOT accumule ses événements et faits selon ses voies et ne reprend pas le seuil scanner dans le chemin audité. Les hôtes sont normalisés et l’userinfo est écartée des URL projetées. La suppression des données sensibles dans les détails est limitée aux champs traités. Les compteurs de clés URL, d’upserts acceptés et de créations uniques restent distincts. Un import scanner peut échouer au balayage de faits après écriture d’actifs. Les faits scanner rapprochent des pages de 500 faits existants à l’échelle de l’exploration et dédupliquent `summary` et `detail`. Ce contrat de rejeu séquentiel ne démontre pas une unicité sous concurrence. BBOT rend l’état imbriqué des actifs et compte séparément les écritures et erreurs de faits tiers. [Parseurs scanners](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go) · [Écritures scanner](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L167-L275) · [Écritures BBOT](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_tool.go#L126-L179)

La provenance de parseur `tool_output` et la source persistée répondent à des contrats distincts. Sur le chemin scanner sans référence `Evidence`, le handler peut conserver le fait comme `inference` non corroborée.

La migration 0017 appelle la réparation sur toutes les explorations (`target_exploration` vaut `NULL`). Elle sélectionne les nœuds `fact` dont le payload JSON est un objet et porte `provenance = 'captured_traffic'` ou la clé `provenance_traffic_id`. Elle retire cette clé, fixe la source à `inference` et la provenance à `unverified`, consigne le motif et incrémente `content_version`. Une confiance `observed`, reconnue sans distinction de casse et avec espaces périphériques admis, devient `inferred`. La provenance historique reste non reconstituée.

Un nœud `digest` à l’état `active` passe à l’état `superseded` si une relation sortante `covers` le relie à au moins un fait réparé dans la même exploration. La migration conserve ce nœud et supprime toutes ses relations `covers` sortantes dans cette exploration, y compris vers des faits qui n’ont pas été réparés. Le prédicat de suppression porte sur l’exploration, l’identité source du digest passé à `superseded` par cette opération et le type `covers`. [Migration de provenance](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0017_legacy_fact_capture_provenance.sql#L6-L34) · [Clause de provenance historique](#clause-147)

La migration d’enveloppe et la réparation de schéma à la publication répondent à d’autres conditions. ScopeSentry importe des textes JSON de réponses MCP avec des mappers par dimension, pagination bornée, erreurs et avertissements séparés. La synchronisation peut écrire la portée de société issue d’un projet et utilise directement l’AssetStore. L’enrichissement applicatif utilise une file et des upserts best effort distincts de l’écriture d’origine de l’actif.

[Bornes d’import et file d’indexation](#support-ingestion-contrats)

<a id="mcp"></a>
## MCP et outils personnalisés — T08 et T09

Activation serveur, liaison d’agent, accès via skill, cache de découverte, santé du serveur, montage par run et résultat réel sont des états séparés. L’administration peut déclencher une découverte best effort. Le cache remplaçable transactionnellement conserve noms et descriptions et son champ de schéma n’est pas alimenté par cette voie. La santé et le remplacement du cache ont des écritures propres. L’assemblage ouvre le client puis découvre les outils live. Un client ouvert peut rester sous la responsabilité du run pour fermeture après un listing échoué. Si l’accès direct et l’accès via skill coexistent, le gating skill intervient sur le montage concerné. Les fonctions de plateforme et les routes d’administration partagent des données, avec des différences de découverte et de contexte. Par exemple `update_mcp` peut acquitter une mise à jour sans ligne affectée et le store applique le délai par défaut lorsque la surface ne le porte pas.

<a id="confidentialite-mcp"></a>
La confidentialité des données transmises à un service MCP externe dépend des champs effectivement envoyés, de la destination, de son autorité de réception et des règles indépendantes de flux et de rétention. Visibilité, santé, canal TLS et contrôle d’origine donnent chacun une information limitée. Aucun de ces états ne vaut permission de transmettre un secret ni garantie de confidentialité effective. La validation de ces contrôles par voie relève de l’[étude EXECUTION_AND_TRUST](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/EXECUTION_AND_TRUST.md).

| Transport | Contrat observé |
| --- | --- |
| stdio | Processus et pipes Norma, JSON-RPC borné par ligne, offre 2024-11-05. Contexte d’identité et d’environnement fourni par l’hôte. La fermeture attend le processus direct après sa terminaison demandée. |
| Streamable HTTP | `mcphttp` ARTEX, offre initiale 2025-11-25 puis 2025-06-18 dans la branche de refus ciblée, session et version mémorisées. JSON ou SSE avec limites distinctes. Délai de requête par serveur, 120 s par défaut. Fermeture distante best effort. Un refus ne réinitialise pas automatiquement la session. |
| SSE historique | Flux de réception de durée propre, endpoint d’envoi de même origine, offre 2024-11-05 et corrélation des réponses en attente. Appels sérialisés sur la voie lue. La fin du flux ne déclenche pas automatiquement un remontage. |

Les contrôles d’adresse de connexion, d’origine de redirection et de vérification TLS ont des responsabilités propres. La voie HTTP JSON borne le corps à 8 Mio et sa vérification explicite d’identité de réponse diffère du filtrage de l’ID dans la voie SSE. Les adaptateurs construisent un schéma et un callable `CoreTool`, concatènent les blocs texte et transmettent `isError`. La pagination de liste et la fidélité pour les sorties structurées, prompts et ressources ne sont pas établies dans le montage lu. La fin d’un client ne garantit pas la fin d’un effet distant. [Client HTTP ARTEX](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go)

Les types personnalisables `command`, `script` et `http` créent des handlers avec définition et schéma persistés, puis validés selon la voie. `command` utilise le mécanisme de processus avec les contrôles hôtes, `script` possède un fichier temporaire, un environnement, un délai et un nettoyage, `http` possède son propre client et rend statut et corps borné. `shell` ajoute une description à la surface Bash présente. Le test administratif délègue avec son propre contexte. Le stockage scelle les données d’exécution et la lecture masque certaines valeurs. Le traitement d’une valeur masquée lors d’une modification de destination ou de type fait partie des contrôles locaux. La fixture de refus vérifie aussi l’absence de réception de la valeur par son serveur. Les choix d’isolation et de confidentialité restent à qualifier par voie d’appel.

### Skills et ressources uploadées

Distinguer création d’un répertoire, sérialisation du descripteur, écriture d’une ressource et chargement effectif. La création peut préparer un répertoire puis échouer au descripteur et tenter un nettoyage. L’édition d’un fichier peut laisser les répertoires créés avant une erreur. La lecture ultérieure applique visibilité et sélection des ressources. Le rattachement déclaratif d’un serveur MCP n’est qu’une étape de composition. Les mentions de ressources passent par un snapshot serveur avec contrôles d’identité, de type et de bornes. Le transport multipart, la sérialisation des métadonnées et la décision d’accès restent des responsabilités distinctes. La fixture client vérifie le plafond cumulé 512 Mio et l’admission de la limite exacte. L’ouverture Unix vérifie le composant final avec `O_NOFOLLOW` alors que la variante Windows utilise un précontrôle séparé. Ce statut ne prouve ni équivalence entre plateformes ni exclusion atomique de collision. [Ouverture Unix](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/upload_open_unix.go) · [Ouverture Windows](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/upload_open_windows.go)

<a id="traffic"></a>
## Navigateur, capture et restitution — T10

Le CLI Playwright, le serveur MCP navigateur stdio déclaré désactivé par défaut, le navigateur partagé et l’extension DevTools ont des circuits propres. Une migration vise des configurations stock antérieures. Le navigateur partagé possède le processus, le profil et le relais CDP. La sélection du profil dépend de la tâche ou de la session, avec repli propre au run. Unix et non-Unix diffèrent par transport CDP et contrôle de chemins. Un échec de préparation du partage laisse la configuration privée d’origine. Les signaux d’état du navigateur, du partage et du contrôle opérateur sont distincts. Un bail arbitre l’accès au relais et le flux de vue est séparé du canal de commande. La révocation du canal porte sur la suite du trafic et ne permet pas de déduire une annulation rétroactive.

Le lot DevTools est une représentation textuelle. Le serveur borne l’enveloppe à 32 Mio et chaque corps à 256 Kio dans cette voie. Il traite les entrées séparément et génère l’identité côté Traffic. Les corps peuvent être externalisés avant la transaction qui écrit métadonnées, références et FTS. Un succès HTTP peut porter des refus d’éléments et le client peut remettre un lot en file après certaines erreurs. Des callbacks tardifs peuvent brouiller la file ou les compteurs d’une génération de capture remplacée. Aucun oracle dédié n’a été identifié pour cette attribution. La voie HAR 1.2 borne séparément octets décodés et enveloppe. Elle préserve l’identité dans des allers-retours ARTEX ou calcule une identité déterministe à partir des valeurs normalisées. La comparaison au plafond peut précéder la détection de doublon et le débit du compteur dépend des insertions réussies. Les fixtures de doublon et de plafond ne démontrent pas toutes les combinaisons. Les imports HAR et extension n’ont donc pas la même identité de répétition.

Les échanges HTTP indexés, flux TCP bruts et datagrammes UDP bruts ont des représentations différentes. `traffic_search` lit l’index d’échanges et le plein texte peut être partiel pendant un rattrapage ou après des erreurs. `traffic_get` projette les métadonnées, aperçus et marqueurs disponibles. Les corps complets et la preuve liée ont leur accès propre. `get_finding_traffic` distingue absence de `binding_id` et présence de ce champ. L’aperçu borne la longueur à 8 192 octets, accepte la fin exacte et traite la terminaison UTF‑8 et l’indication binaire. L’archive V2 conserve des informations de réécriture que le format V1 ne recrée pas. La projection archive porte une partie des informations live. Le résultat de vérification de capture ne peut pas être déduit du seul marqueur.

La pagination de messages différencie le total qui inclut les pertes et le nombre d’événements. Un avertissement et une page vide peuvent coexister avec un total positif. La vue Web affiche et pagine des valeurs distinctes et invalide des réponses anciennes après changement de sélection. Le transport SSE relit le jeton et transmet le dernier ID connu à la reconnexion. Les statuts 401, 403 et 204 mettent fin au flux, avec traitement propre à 401. L’oracle utilise un transport simulé. La capture, le flux Web et le transcript ont chacun leur propre mécanisme de corrélation. Les dispositions de P2 permettent d’expliquer un résultat orphelin, un marqueur de perte, un état périmé maintenu à l’écran et un retard d’indexation sans les assimiler.

[Identités d’appel dans le transcript](#clause-a-13555) · [Conservation et représentation Traffic](#support-traffic-contrats)

<a id="argos-v2"></a>
## Enseignements pour Argos V2 — T11

Argos V1 distinguait cinq identifiants historiques, Nmap, Gobuster, ffuf, Hashcat et John, et trois outils opérationnels au sens de son registre. Son registre vérifie notamment un binaire ELF, son digest et les ressources, accepte un registre TOML versionné après contrôle de fichier et propriétaires, et prévoit un repli vers des exécutables locaux sans sondage de version. Les adaptateurs historiques Gobuster et ffuf observent identité d’exécutable, états de sortie, code retour et empreintes des sorties dans leur propre cadre de budget et de contrôle réseau. ARTEX fournit des lecteurs d’artefacts indépendants de l’identité d’un processus. Le lecteur V1 de Nmap exige le marqueur de fin réussie pour l’état complet et distingue indisponible, incomplet, limite dépassée et rejet. L’import ARTEX peut conserver un préfixe valable avec troncature déclarée. Le registre historique des wordlists sélectionne des sous-ensembles bornés déterministes, exclut les collections de mots de passe et garde profils, digest et recouvrements. Le contrat signé de mission porte ses propres bornes. Ces éléments sont des repères historiques de responsabilité. [Registre V1](https://github.com/JN13012/argos/blob/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/argos/backend/core/tool_registry.py#L74-L237) · [Lecteur Nmap V1](https://github.com/JN13012/argos/blob/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/argos/backend/attack/pentest/nmap_reader.py#L371-L439) · [Wordlists V1](https://github.com/JN13012/argos/blob/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/argos/backend/attack/recon/wordlists.py#L110-L228) · [Adaptateurs V1](https://github.com/JN13012/argos/blob/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/argos/backend/attack/recon/tools.py#L107-L189)

| Question de conception | Enseignement et coût à évaluer |
| --- | --- |
| Inventaire et présentation | Un inventaire simple peut porter version, licence, chemin, format et disponibilité. Ajouter un catalogue de session quand les besoins de schéma, exposition et projections le justifient. Une source de vérité distincte est requise pour l’autorisation. |
| Contrats d’ingestion | Séparer artefact, état de complétude, observation et preuve. Donner un sens explicite aux compteurs et à l’effet partiel. Le coût d’adaptation réside dans les incompatibilités effectives et les oracles par format, y compris les reprises et troncatures. |
| Résultat et durabilité | Un résultat typé peut exprimer mutation, erreur et statut partiel séparément. Les transactions, notifications et effets distants méritent des preuves par autorité. La conception doit décider où sont les seuils de cohérence et de reprise. |
| MCP et navigateur | Poser les transports et surfaces nécessaires, les propriétaires de fermeture, la portée des sessions et la minimisation des données. Comparer les primitives disponibles avec le coût d’un cache, d’une projection ou d’un relais spécifique. |
| Rôle de la preuve | Décider quelle donnée établit disponibilité, exposition, invocation, autorisation, réussite et preuve durable. Tester les branches de refus et les succès partiels avec des attentes indépendantes. |

Ces questions complètent les décisions de conception ouvertes. Les choix architecturaux finaux relèvent de 12, après les études de frontière et de qualification.

<a id="couverture-technique"></a>
## Niveaux et principaux dénominateurs

L1 établit l’inventaire et l’identité. L2 mesure la structure extraite dans le périmètre déclaré. L3 qualifie la lecture sémantique du contrat ou passage. L4 porte sur un **prédicat d’assertion effectivement examiné** dans sa fixture, avec ses conditions et branches hors oracle. L5 est la validation dynamique et reste NE. C signifie complet sur l’unité bornée, P partiel, NE non évalué et NA non applicable. Un transfert ne crée aucun crédit. Un contrat local peut être établi même si son fichier complet demeure partiellement lu.

| Population | Unité et dénominateur | Ventilation |
| --- | --- | --- |
| Inventaire L1 | 1 251 blobs ARTEX et 232 Norma F | 1 483 chemins de blobs. Le registre historique 02 porte 1 638 objets en incluant 155 arbres. |
| Catalogue fixe et helper | 66 fiches | 65 clés fixes et un constructeur historique délégué. |
| Spécialisé P1-A | 486 chemins ARTEX | L2 70 C, 416 P. L3 16 C, 273 P, 179 NE, 18 NA. L4 40 C, 138 P, 1 NE, 307 NA. |
| Spécialisé P1-B | 315 chemins ARTEX | L2 38 C, 175 P, 102 NE. L3 166 P, 10 NE, 139 NA. L4 111 P, 2 NE, 202 NA. |
| Union des crédits déclarés | 1 251 chemins ARTEX | L2 103 C, 398 P, 750 NE. L3 326 P, 893 NE, 32 NA. L4 224 P, 696 NE, 331 NA. |
| Appui L3 localisé au pin | 1 251 ARTEX et 232 Norma F | 363 ARTEX et 13 Norma. Comptage distinct de l’union des crédits déclarés. |
| Crédit L4 localisé au pin | 1 251 ARTEX et 232 Norma F | 263 ARTEX et 3 Norma. Le nombre 264 ARTEX mesure la présence documentaire d’ASSERTION, dont le cas neutralisé. |
| Tests ARTEX par convention de nom | 518 chemins | 264 avec présence documentaire, 263 avec un crédit L4 au prédicat. |
| Fiches avec au moins un appui cité | 66 fiches | 62 en P1-B et 63 dans l’état P3/P4-FIX avec l’ajout P2 de pause_task. |
| Regroupements d’oracles P2-A | 194 chemins | Localisateurs documentaires, sans nouvelle assertion ni promotion de niveau. |

Le repérage lexical des tests ARTEX sélectionne les suffixes _test.go, .test ou .spec pour JS/TS, extensions préfixées c/m et suffixées x le cas échéant, ainsi que les scripts Python/Shell dont le nom commence par test_, test- ou selftest. Le crédit L4 localisé est compté par chemin et commit avec un ancrage URL ou blob et une qualification C/P portée par un appui. Les huit prédicats P2 repris par P4-FIX sont crédités partiellement à leur branche. Le scénario capture_approval neutralisé par Skip inconditionnel reste une présence documentaire sans crédit qualifié. Les dénominateurs d’appui, de fichier déclaré et de fiche ne s’additionnent pas.

<a id="frontieres"></a>
## Couverture et frontières inter-études

| Étude | Contrat documenté en 06 à sa portée locale | Responsabilité à réconcilier ou à étudier |
| --- | --- | --- |
| 05 DOUBLE_GRAPH | Paramètres et projections d’outils, écritures locales, clauses de provenance et unités de comptage observées. Ces contrats sont validés pour publication à leur portée statique locale. | Lignée directe et héritée, identités de nœud, cardinalité, provenance et dénominateurs du graphe. Les propositions dépendantes gardent leur portée locale tant que la réconciliation interétudes reste ouverte. Leur publication comme conclusions globales exige cette réconciliation. [REC-05-06](../../../synthesis/AUDIT_COVERAGE.md#rec-05-06) |
| 07 KNOWLEDGE_AND_SKILLS | Disponibilité, CRUD, sérialisation, visibilité, chargement, références MCP et accès aux ressources. | Autorités du corpus, contenu des référentiels, politique de publication et exploitation des skills. |
| 08 MEMORY_AND_LESSONS | Projection de sorties, trace d’appel d’accès différé, copie de contexte et consommation locale. | Fidélité de la mémoire, rétention, production et supersession des digests, effets de compaction et règles d’usage des enseignements. |
| 09 EXECUTION_AND_TRUST | Conditions d’appel, refus observés, contrôles par voie et comportement local de fermeture ou de révocation. | Garanties indépendantes de sécurité, contrôle de flux et validation des frontières d’autorisation et d’isolation. |
| 10 OBSERVABILITY_LIFECYCLE | Compteurs, callbacks, projections, journalisation, artefacts et comportement de fermeture d’un composant. | Corrélation inter-stores, durabilité, rétention, restauration et coordination globale. |
| 11 BENCHMARKS | Formats, fixtures, conditions et assertions effectivement lues, limites de distribution et de fidélité. | Disponibilité effective, mesure, interopérabilité, charge, partage navigateur et validation dynamique reproductible. |

Les études 01, 02, 03 et 04 sont clôturées à leur portée documentaire. Les études 01 et 02 portent la carte des dépendances et l’[index des responsabilités](../02_COMPONENTS/COMPONENTS.md#index-responsabilites). En 03, les [contrats natifs du SDK](../03_NORMA_SDK/NORMA_SDK.md#autorites-outils), la [composition par l’hôte](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#assemblage) et la [filiation des versions](../03_NORMA_SDK/NORMA_SDK_DIFF.md#identités-et-filiation) ont chacun leur référence. L’étude 04 porte les [autorités du cycle agentique](../04_AGENT_ARCHITECTURE/AGENT_ARCHITECTURE.md#autorites), notamment admission, règlement, échéances et supervision. Ses transferts repris dans 06 portent une clause locale et gardent leur provenance. La présence d’un chemin ou un résultat de projection peut étayer un contrat borné. Les preuves de garanties générales et les décisions de conception conservent leurs propres exigences.

Les contrats locaux de 06 sont validés pour publication à la portée statique de P4-FIX. Les responsabilités du tableau restent ouvertes à la portée indiquée. L’étude 05 est suspendue jusqu’à la clôture de R7 selon les [arbitrages documentaires](../../../methodology/R2_ARBITRAGES.md#décisions). Les études 07 à 11 restent à auditer selon l’[index des études](../README.md#index-des-études).

<a id="arbitrages-locaux"></a>
## Arbitrages locaux de périmètre

Les renvois localisent le prédicat restitué ou la disposition de transfert. Les chemins regroupés qui consomment des interfaces différentes précisent leur renvoi dans le tableau. La qualification demeure celle du handler, du store ou de l’oracle désigné.

<a id="arbitrage-p2a-10873"></a>
**P02 — Transport fournisseur, budgets et résolution LLM (19) — agent/provider_capture_test.go.** Le test compare schéma envoyé, corps brut et SSE transmis. Dans la variante quota, il exige la conservation du corps à travers la réécriture du statut du transport.
Portée de l’arbitrage. Famille provider, Bedrock, clé/URL modèles, réseau fournisseur, quotas et retry NOA: transfert 03/04/08. Le contrat outil local est composition par options, résultat/erreur, choix de profil et sonde sans outils; tests fournisseur ne deviennent pas oracles de CoreTool.
Appuis : [P2B-O31](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/provider_capture_test.go#L29-L98).

<a id="arbitrage-p2a-10960"></a>
**D01 — Activité, conversation, logs et Side Questions (6) — db/activity_page_test.go.** La fixture de pagination du store est un appui voisin de [l’attribution seq et tool_use_id dans l’activité projetée](#clause-a-13514). [Le transcript associe ensuite le résultat par identité d’appel](#clause-a-13555), indépendamment de la contiguïté. Le store et la reprise relèvent de 04/10. Aucun crédit d’exécution ni de regroupement client à cette fixture.

Appuis : P2B-CHEMIN-0446.

<a id="arbitrage-p2a-10977"></a>
**D05 — Recherche de références chat (1) — db/chat_mentions.go.** Le lookup de db/chat_mentions.go fournit les objets au [composeur serveur](#clause-a-13516), qui vérifie type/ID, résout l’objet, refuse une référence manquante ou incohérente et injecte le snapshot borné comme données. Recherche, tri SQL et catalogue de données relèvent de 05. Appui P2A-13516/13517 au composeur et à sa fixture. Aucun crédit propre au lookup.

Appuis : [P2A-10977](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/chat_mentions.go).

<a id="arbitrage-p2a-10981"></a>
**D03 — Actifs, companies, scope et couverture (7) — db/companies_test.go.** Les collisions normalisées et le rollback décrits pour la fixture de store se rapportent à cette dépendance. [Le handler upserte la société avant le traitement de scope](#outil-add-company-scope). La transaction de la dépendance n’établit pas l’atomicité de cet enchaînement. 05/10 gardent la qualification de la mutation du store.

Appuis : P2B-CHEMIN-0467.

<a id="arbitrage-p2a-10985"></a>
**D03 — Actifs, companies, scope et couverture (7) — db/company_scope_test.go.** Pour la fixture du store de scope de société, [la voie Checked remonte l’erreur système que la voie historique convertit en résultat d’item](#clause-327). [Le handler upserte la société puis traite le scope](#outil-add-company-scope). [Le dénominateur de couverture est calculé dans une lecture distincte](#clause-322). Appui de dépendance, sans crédit du handler à ce test. Propriétés du store et graphe en 05/10.

Appuis : P2B-CHEMIN-0471.

<a id="arbitrage-p2a-10993"></a>
**D03 — Actifs, companies, scope et couverture (7) — db/coverage_graph_large_test.go.** Le test de grand graphe porte sur la projection du store, dont actifs et ancres. [Le consommateur expose agrégat et page avec conditions et erreurs distinctes](#clause-322) et [la vue masque la marque tested lorsque la couverture est désactivée](#arbitrage-p2a-11809). Réemploi voisin, sans crédit de performance ni d’exhaustivité. Définition globale en 05.

Appuis : P2B-CHEMIN-0479.

<a id="arbitrage-p2a-11010"></a>
**D04 — Cycle des intents et tâches / héritage (12) — db/fact_only_intents_test.go.** La migration ou restitution de l’historique peut préserver ou dégrader la provenance. [Le write path qualifie cette provenance](#clause-235) et [le handler refuse certaines preuves selon leurs ancres et leur contexte](#outil-prove-goal), indépendamment de la lisibilité du fait. Le test d’intentions historiques reste en 04/05/10. Aucun crédit de preuve courante tiré de la fixture de migration.

Appuis : P2B-CHEMIN-0496.

<a id="arbitrage-p2a-11088"></a>
**D01 — Activité, conversation, logs et Side Questions (6) — db/side_questions.go.** Le store de questions latérales persiste le fil auxiliaire. [Le montage agent part du checkpoint parent et exerce le refus d’action et la préservation du transcript principal dans une fixture distincte](#clause-218). P2B-O01 porte sur cette fixture agent. Le store et la reprise sont transférés en 04/10, sans nouveau crédit de refus au chemin DB.

Appuis : P2B-CHEMIN-0574.

<a id="arbitrage-p2a-11316"></a>
**S05 — Projection des rapports et exports (4) — report/report_test.go.** Assertions de distinction missing/lookup failed, avertissement stale, troncature UTF-8 vs export intégral, présence qualité et binding count, BOM et préfixage CSV.
Portée de l’arbitrage. Rendu Markdown, métadonnées de qualité et export CSV: complément local de report_finding/update_finding_report, sans confondre rendu et vérification. Les assertions portent sur rendu.
Appuis : [P2A-13521](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/report/report_test.go#L122-L194).

<a id="arbitrage-p2a-11367"></a>
**D03 — Actifs, companies, scope et couverture (7) — server/assets_scope_test.go.** Le test exige HTTP 400 pour une expression invalide et HTTP 500 pour une défaillance de DB.
Portée de l’arbitrage. Store/test de sociétés, scope, verrou, graphe et relations: 05/10. Contrats d’outils add_company_scope/add_task_scope/insert_assets/list_assets/list_untested_assets/record_coverage établissent paramètres, erreurs et effets partiels; aucun besoin de réauditer les relations ou coûts SQL pour 06.
Appuis : [P2B-O34](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assets_scope_test.go#L194-L218).

<a id="arbitrage-p2a-11380"></a>
**H07 — Ressources référencées dans chat (2) — server/chat_mentions_test.go.** Vérifie marqueurs de troncature, 101 éléments comprenant le marqueur, JSON et UTF-8 valides.
Portée de l’arbitrage. Snapshot de références structurées, bornes et refus; données non-instructions, pas invocation. Le lookup DB et la sélection client restent des projections; étudie les clauses nécessaires à l’entrée fournie au modèle.
Appuis : [P2A-13517](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/chat_mentions_test.go#L209-L224).

<a id="arbitrage-p2a-11406"></a>
**H08 — Bornes d’entrée HTTP (1) — server/decode_limit_test.go.** Fixtures JSON trop gros 413, multipart reste borné mais distinct du cap JSON, limites des handlers comparées au maximum, insert assets multipart dépassement 413 avant branche store (petit corps sans store 503).
Portée de l’arbitrage. Oracle middleware/handlers: limite JSON, multipart distinct et borné, erreur avant store. Le parsing des champs non génériques est déjà dans les contrats effectifs des outils et routes d’import.
Appuis : [P2A-13529](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/decode_limit_test.go#L13-L127).

<a id="arbitrage-p2a-11437"></a>
**D07 — Gestion et rendu des findings/goals (6) — server/finding_reasoning_test.go.** La fixture de reasoning concerne le modèle/projection du constat. [Le DTO distingue nœud, métadonnées et finding_id autonome](#clause-a-13514). [La vérification après rapport applique un autre prédicat aux citations et corps liés](#clause-277). [La fixture du store examine la restitution de counterevidence et confidence_rationale](#contrat-frontiere-144). Cette projection garde un oracle distinct du test serveur et ne qualifie pas la qualité du texte. Appui de frontière à P2B-CHEMIN-0923. Triage, workflow et store en 04/05/10.

Appuis : P2B-CHEMIN-0923.

<a id="arbitrage-p2a-11489"></a>
**P02 — Transport fournisseur, budgets et résolution LLM (19) — server/llmrec_raw_test.go.** La fixture llmrec_raw concerne la capture d’octets avant projection. [L’oracle fournisseur compare schéma envoyé, corps et SSE de sa propre fixture](#arbitrage-p2a-10873). [Le résultat métier et IsError relèvent du CoreTool](#clause-033). Réemploi de frontière sans nouveau crédit d’oracle au fichier voisin. Transport et restauration du transcript en 03/04/08/10.

Appuis : P2B-CHEMIN-0975.

<a id="arbitrage-p2a-11501"></a>
**H10 — Spill, cleanup et variantes de durabilité (6) — server/manager_delete_files_test.go.** Vérifie suppression du spill ciblé et conservation des chemins voisins; distingue workspace et spill.
Portée commune H10. La ressource persistée est distincte du workspace. La famille traite l’oracle de suppression ciblée, le mode, le partage et la lecture sous identité d’exécuteur. Sur Unix, `syncDir` appelle la synchronisation du répertoire. Hors Unix, la variante retourne sans synchroniser. La qualification de la durabilité globale, de l’archivage et du rollback complet relève de 10.
Appuis : [P2A-13535](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager_delete_files_test.go#L126-L167).

<a id="arbitrage-p2a-11528"></a>
**H11 — Identité des ressources et isolation du run (1) — server/rundir_root_linux_test.go.** La fixture Linux borne la responsabilité du chemin de run à la racine, au propriétaire et à la restauration de ses ressources. [La préparation locale des répertoires et scripts a ses préconditions](#clause-312). [Le fichier de débordement dépend de la voie de restitution](#clause-231). La fixture de répertoires ne qualifie ni la restitution complète ni le confinement du processus, qui relève de 09/10.

Appuis : P2B-CHEMIN-1014.

<a id="arbitrage-p2a-11567"></a>
**H10 — Spill, cleanup et variantes de durabilité (6) — server/sync_dir_unix_test.go.** La fixture, réservée aux builds `unix`, attend un retour sans erreur pour le répertoire temporaire existant et une erreur pour un sous-répertoire absent.

Sur Unix, [`syncDir`](#clause-a-13530) ouvre le répertoire, renvoie l’erreur d’ouverture le cas échéant, puis agrège les erreurs de `Sync` et de `Close`. Hors Unix, [`syncDir`](#clause-a-13531) retourne `nil` sans synchroniser le répertoire.

La synchronisation du répertoire vise à préserver une entrée nouvellement créée ou renommée en cas de crash. L’oracle de la fixture se limite aux deux retours ci-dessus. La [portée commune H10](#arbitrage-p2a-11501) situe le spill par rapport au workspace et renvoie à l’étude 10 pour la qualification de la durabilité globale, de l’archivage et du rollback complet.

Appuis : [P2A-13532](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_dir_unix_test.go#L10-L18).

<a id="arbitrage-p2a-11610"></a>
**H18 — Résolution de profil LLM (1) — server/task_resolution.go.** Projection de résolution du profil par rôle/tâche/global et disponibilité déclarée, distincte du registre effectif. Contrat local de list_llm_profiles et spawn_task déjà borné; sélection provider et bascule dans 03/08.

Appuis : [P2A-11610](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_resolution.go).

<a id="arbitrage-p2a-11637"></a>
**H03 — Prompts, revue, contexte et session (8) — server/triage_review_test.go.** La fixture de revue concerne le retour du modèle et la projection des candidats. [La déduplication et la persistance du constat](#clause-122) et [l’évaluation qui suit le rapport](#clause-277) ont leurs propres prédicats. Le contrôle de revue appartient à 04/08, sans crédit d’invocation ou de preuve métier additionnel.

Appuis : P2B-CHEMIN-1123.

<a id="arbitrage-p2a-11797"></a>
**U06 — Vues assets/coverage/scope (7) — web/src/app/(main)/function/assets/page.tsx.** La page générale est un consommateur de sélection et restitution d’actifs. [Le store porte le filtre DSL en contexte et la normalisation du retour par IDs](#clause-279), [le CoreTool applique ses propres priorités de sélecteurs](#outil-list-assets). Réemploi de ces contrats. Rendu et sélection utilisateur transférés à 05/UI, sans crédit de handler ou d’exhaustivité pour la page.

Appuis : P2B-CHEMIN-1283.

<a id="arbitrage-p2a-11803"></a>
**U07 — Vues findings, rapport, retest et graphe (9) — web/src/app/(main)/function/findings/detail/page.tsx.** L’interface de sélection et liaison emploie finding_id autonome et une sélection ou fenêtre de trafic propre. Les contrôles d’accès et la transaction sont ceux du store, indépendamment de l’accusé Web.
Portée commune U07. Les interfaces API et les composants spécialisés (viewer, panel, picker, retest) portent les contrats d’autorité de preuve, de version, de projection d’identifiant et d’export pour les pages et onglets de constats, de lignée, de retest, de rapport et de graphe. Le rendu des listes, les filtres, les regroupements et la navigation relèvent de l’interface et des études 04, 05 et 10.
Appuis : P2B-CHEMIN-1289.

<a id="arbitrage-p2a-11808"></a>
**U08 — Vues et cycle des tâches/sessions (7) — web/src/app/(main)/function/tasks/detail/_tabs/broadcast-tab.tsx.** L’onglet broadcast consomme les traces. [Le serveur ignore une publication si le buffer d’abonné est plein](#clause-a-13540) et [la projection associe résultat et appel par identité](#clause-a-13555). Ce renvoi ne crédite pas le consommateur d’un rejeu exhaustif. Cycle et restitution UI en 04/10/UI.

Appuis : P2B-CHEMIN-1294.

<a id="arbitrage-p2a-11809"></a>
**U06 — Vues assets/coverage/scope (7) — web/src/app/(main)/function/tasks/detail/_tabs/coverage-graph-tab.tsx.** Avec couverture désactivée, les nœuds restent visibles et leur propriété tested est forcée à faux dans la vue. Une erreur de lecture conserve l’ancienne donnée. Le callback n’écarte pas une réponse tardive de sa propre initiative.
Portée de l’arbitrage. Pages actifs et onglets d’actifs/couverture, éditeurs DSL/scope/company : composition/présentation de données et sélection utilisateur, transférées à 05/UI. La logique métier est dans handlers et store; clauses de pagination, source et erreurs des outils sont établies. Aucune conclusion sur validation frontend intégrale.
Appuis : [P2B-P85](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/coverage-graph-tab.tsx#L486-L519).

<a id="arbitrage-p2a-11816"></a>
**U07 — Vues findings, rapport, retest et graphe (9) — web/src/app/(main)/function/tasks/detail/_tabs/retests-tab.tsx.** L’interface distingue lancement, suivi de la conversation et transition terminale observée. Le panneau peut arrêter son polling sur erreur. La transition dans la vue ne prouve pas la finalisation par le store.
La [portée commune U07](#arbitrage-p2a-11803) situe le suivi du retest parmi les contrats de restitution.
Appuis : P2B-CHEMIN-1302.

<a id="arbitrage-p2a-11818"></a>
**U08 — Vues et cycle des tâches/sessions (7) — web/src/app/(main)/function/tasks/detail/page.tsx.** La page de détail assemble plusieurs projections. [Identités et héritage relèvent du DTO serveur](#clause-a-13514). [Tested est modifié dans la seule vue de couverture](#arbitrage-p2a-11809). Aucun crédit de couverture ou de contrôle de tâche à la page d’assemblage. Transfert 04/10/UI.

Appuis : P2B-CHEMIN-1304.

<a id="arbitrage-p2a-11826"></a>
**U10 — Configuration des agents et fournisseurs (7) — web/src/app/(main)/system/agents/detail/page.tsx.** L’éditeur de détail appelle séparément [le chargement des outils, MCP, skills et réglages, la visibilité et saveTool](#clause-a-13563). [Les routes de visibilité et de configuration persistée portent ces effets](#clause-a-13528). Réemploi d’interface, sans crédit de montage d’une session existante. Autorité d’assemblage en 03/04 et contrôles en 09.

Appuis : P2B-CHEMIN-1312.

<a id="arbitrage-p2a-11865"></a>
**U11 — Side Questions et chat bridge client (3) — web/src/components/side-question-workspace.tsx.** Le workspace affiche le fil auxiliaire. [Le hook porte l’invalidation, la relecture et la fermeture du flux](#arbitrage-p2a-11936). [Le montage agent porte le refus d’exécution et la préservation du parent](#clause-218). Réemploi de ces interfaces, sans crédit d’exécuteur ni de persistance au composant. Transfert 04/10/UI.

Appuis : P2B-CHEMIN-1351.

<a id="arbitrage-p2a-11936"></a>
**U11 — Side Questions et chat bridge client (3) — web/src/hooks/use-side-questions.ts.** Le hook combine relecture périodique ouverte et flux d’une réponse active. Les réponses d’ancienne génération et les identités discordantes sont ignorées. L’état terminal, l’effacement et le démontage ferment le flux.
Portée de l’arbitrage. Composants de question latérale et hook, UI bridge: contrats locaux d’entrée, snapshot, annulation/clear et absence d’outils ainsi que décision opérateur sont établis. Rendu, événements, persistance et livraison relèvent de 04/10/UI.
Appuis : [P2B-P78](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/hooks/use-side-questions.ts#L122-L151).

| Décision | Clause locale ou disposition |
| --- | --- |
| SCOPE:P2A-10768 | [agent/antipoll.go](#clause-a-13512) |
| SCOPE:P2A-10866 | [agent/prompt.go](#clause-a-13513) |
| SCOPE:P2A-10873 | [agent/provider_capture_test.go](#arbitrage-p2a-10873) |
| SCOPE:P2A-10960 | [db/activity_page_test.go](#arbitrage-p2a-10960) |
| SCOPE:P2A-10977 | [db/chat_mentions.go](#arbitrage-p2a-10977) |
| SCOPE:P2A-10981 | [db/companies_test.go](#arbitrage-p2a-10981) |
| SCOPE:P2A-10985 | [db/company_scope_test.go](#arbitrage-p2a-10985) |
| SCOPE:P2A-10993 | [db/coverage_graph_large_test.go](#arbitrage-p2a-10993) |
| SCOPE:P2A-11010 | [db/fact_only_intents_test.go](#arbitrage-p2a-11010) |
| SCOPE:P2A-11088 | [db/side_questions.go](#arbitrage-p2a-11088) |
| SCOPE:P2A-11089 | [db/side_questions_test.go](#arbitrage-p2a-11088). La fixture db/side_questions_test.go est un appui de persistance du fil auxiliaire. Le [refus de l’appel proposé et la non-mutation du transcript et du checkpoint principal](#clause-218) relèvent de P2B-O01 dans agent/side_questions_test.go. Réemploi de la séparation des responsabilités, sans crédit L4 additionnel au test DB. Cycle 04/10. |
| SCOPE:P2A-11313 | [report/findings.go](#clause-a-13520) |
| SCOPE:P2A-11314 | [report/quality.go](#clause-a-13518) |
| SCOPE:P2A-11315 | [report/report.go](#clause-a-13519) |
| SCOPE:P2A-11316 | [report/report_test.go](#arbitrage-p2a-11316) |
| SCOPE:P2A-11367 | [server/assets_scope_test.go](#arbitrage-p2a-11367) |
| SCOPE:P2A-11373 | [server/broadcast.go](#clause-a-13540) |
| SCOPE:P2A-11379 | [server/chat_mentions.go](#clause-a-13516) |
| SCOPE:P2A-11380 | [server/chat_mentions_test.go](#arbitrage-p2a-11380) |
| SCOPE:P2A-11406 | [server/decode_limit_test.go](#arbitrage-p2a-11406) |
| SCOPE:P2A-11437 | [server/finding_reasoning_test.go](#arbitrage-p2a-11437) |
| SCOPE:P2A-11450 | [server/goal_gate.go](#clause-a-13525) |
| SCOPE:P2A-11489 | [server/llmrec_raw_test.go](#arbitrage-p2a-11489) |
| SCOPE:P2A-11501 | [server/manager_delete_files_test.go](#arbitrage-p2a-11501) |
| SCOPE:P2A-11528 | [server/rundir_root_linux_test.go](#arbitrage-p2a-11528) |
| SCOPE:P2A-11565 | [server/sync_dir_other.go](#clause-a-13531) |
| SCOPE:P2A-11566 | [server/sync_dir_unix.go](#clause-a-13530) |
| SCOPE:P2A-11567 | [server/sync_dir_unix_test.go](#arbitrage-p2a-11567) |
| SCOPE:P2A-11610 | [server/task_resolution.go](#arbitrage-p2a-11610) |
| SCOPE:P2A-11611 | [server/task_scope_description_test.go](#arbitrage-p2a-10985). La fixture server/task_scope_description_test.go concerne la description exposée du scope de tâche. [Le handler valide et écrit des entrées](#outil-add-task-scope) et [l’agrégat exige un dénominateur positif et traite une lecture scope séparément](#clause-322). Réemploi d’interface. La description ne démontre ni les écritures ni le dénominateur, sans nouveau crédit à ce fichier. Définition du scope en 05/10. |
| SCOPE:P2A-11637 | [server/triage_review_test.go](#arbitrage-p2a-11637) |
| SCOPE:P2A-11797 | [web/src/app/(main)/function/assets/page.tsx](#arbitrage-p2a-11797) |
| SCOPE:P2A-11803 | [web/src/app/(main)/function/findings/detail/page.tsx](#arbitrage-p2a-11803) |
| SCOPE:P2A-11807 | [web/src/app/(main)/function/tasks/detail/_tabs/assets-tab.tsx](#arbitrage-p2a-11797). L’onglet d’actifs d’une tâche consomme une vue située dans ce contexte. [Les liens et sources task-assets relèvent du store](#clause-308), [la projection de l’outil distingue sélecteurs et contexte](#outil-list-assets). Réemploi d’interface sans crédit de pagination du CoreTool pour l’onglet, transféré à 05/UI. |
| SCOPE:P2A-11808 | [web/src/app/(main)/function/tasks/detail/_tabs/broadcast-tab.tsx](#arbitrage-p2a-11808) |
| SCOPE:P2A-11809 | [web/src/app/(main)/function/tasks/detail/_tabs/coverage-graph-tab.tsx](#arbitrage-p2a-11809) |
| SCOPE:P2A-11816 | [web/src/app/(main)/function/tasks/detail/_tabs/retests-tab.tsx](#arbitrage-p2a-11816) |
| SCOPE:P2A-11818 | [web/src/app/(main)/function/tasks/detail/page.tsx](#arbitrage-p2a-11818) |
| SCOPE:P2A-11826 | [web/src/app/(main)/system/agents/detail/page.tsx](#arbitrage-p2a-11826) |
| SCOPE:P2A-11827 | [web/src/app/(main)/system/agents/page.tsx](#arbitrage-p2a-11826). La page de liste d’agents affiche des rôles et leur configuration. [Les bindings filtrent ensuite au résolveur hôte](#clause-021). Le rendu du catalogue ne qualifie ni le registre effectif ni la session. Réemploi d’interface. Page transférée à UI/04. |
| SCOPE:P2A-11841 | [web/src/app/(main)/system/settings/noise-profile-card.tsx](#arbitrage-p2a-11826). La carte de réglage est un consommateur du profil de bruit. Le [test de projection](#contrat-frontiere-114) vérifie le texte vide lorsque le profil est inactif, les variantes de prompt et l’exclusion des orchestrateurs visés. La production du texte n’établit ni cadence ni limite réseau. Réemploi sans crédit d’application du profil par le client. Réglage et contrôles en UI/09. |
| SCOPE:P2A-11842 | [web/src/app/(main)/system/settings/page.tsx](#arbitrage-p2a-11826). La page de réglages est une surface de configuration. [Les routes et leurs réglages portent les mutations persistées](#clause-a-13528). [La session ajoute ses capacités à partir de ses propres options](#clause-257). Réemploi sans crédit de mutation ni d’activation à la page. Transfert UI/03/04/08/09. |
| SCOPE:P2A-11853 | [web/src/components/asset-dsl-search.tsx](#arbitrage-p2a-11797). Le composant de saisie DSL transmet une expression. [Le store effectue la lecture filtrée ou le fallback sans contexte](#clause-279). [La fixture du parseur porte sur taille et profondeur](#oracle-b4-a022). Réemploi du contrat consommé, sans crédit de validation serveur à la saisie cliente. Transfert 05/UI. |
| SCOPE:P2A-11864 | [web/src/components/scope-text-editor.tsx](#arbitrage-p2a-11797). L’éditeur de scope prépare du texte. [La validation et l’écriture des entrées relèvent des handlers et du store](#clause-327). Une édition affichée ne qualifie ni l’écriture ni sa projection durable. Réemploi d’interface sans nouveau crédit. Transfert 05/UI. |
| SCOPE:P2A-11865 | [web/src/components/side-question-workspace.tsx](#arbitrage-p2a-11865) |
| SCOPE:P2A-11935 | [web/src/hooks/use-record-history.ts](#arbitrage-p2a-11808). Le hook consomme l’historique et ses rafraîchissements. [Le DTO d’activité expose seq et identité d’appel](#clause-a-13514). [La fusion par seq en restitution est un contrat voisin](#clause-a-13557). L’historique client ne qualifie ni la livraison du producteur broadcast ni le rejeu complet. Transfert 04/10/UI, sans crédit de flux au hook. |
| SCOPE:P2A-11936 | [web/src/hooks/use-side-questions.ts](#arbitrage-p2a-11936) |
| SCOPE:P2A-11953 | [web/src/lib/company-scope.ts](#arbitrage-p2a-11797). Le helper client représente le scope de société. [Le handler porte l’upsert puis le traitement de scope](#outil-add-company-scope) et [le store porte les écritures et validations](#clause-327). Aucun crédit d’autorité ou de mutation au helper. Transfert 05/UI. |
| SCOPE:P2A-11983 | [web/src/lib/types.ts](#clause-a-13556) |

<a id="frontieres-historiques"></a>
## Contrats locaux à la frontière des études 02 et 04

Le registre conserve chaque identité et ses appuis d’origine. Un rattachement peut renvoyer à plusieurs prédicats lorsque l’interface, son consommateur et l’autorité relèvent de clauses distinctes. Les renvois de réemploi et de transfert ne confèrent aucun crédit supplémentaire. Un oracle demeure borné à sa fixture et au prédicat désigné.

<a id="contrat-frontiere-001"></a>
**Rattachement.** L’activité émise porte seq, identité d’appel et état d’erreur dans [le DTO](#clause-a-13514). Le transcript rapproche ensuite les blocs [par identité d’appel, même non contigus](#clause-a-13555). Journal, conservation et reprise relèvent de 04/10. Renvoi de restitution sans crédit de complétude.

Provenances historiques : H02:A-ACTIVITY, H02:A-LOGS, H02:N-TRANSCRIPT.

<a id="contrat-frontiere-002"></a>
**Rattachement.** [Le bail et les effets de contrôle local](#clause-042) et [le règlement de tâche et son tour terminal](#clause-288) distinguent demande, admission et fin. Les compteurs de budget et le cycle de tâche relèvent de 04/10. Leur présence ne certifie pas la transition du handler.

Provenances historiques : H02:A-ADMISSION, H02:A-BUDGET, H02:A-ENGINE, H02:A-TASK.

<a id="contrat-frontiere-003"></a>
**Rattachement.** [La composition hôte par rôle](#clause-140) ajoute des ensembles différents avant résolution. Le choix du rôle et son cycle relèvent de 04. Renvoi de montage sans crédit d’invocation.

Provenances historiques : H02:A-AGENT.

<a id="contrat-frontiere-004"></a>
**Rattachement.** [Les bindings filtrent par rôle](#clause-021) et [le repli est conditionné par l’échec ou l’absence de données de résolution](#clause-022). [Le jeu de session dépend ensuite des options](#clause-257). Ces prédicats servent au réemploi des origines de configuration et d’amorçage. Le cycle de session relève de 04.

Provenances historiques : H02:A-AGENT-CONFIG, H02:A-AGENT-ROLES, H02:A-BOOT, H02:A-CONFIG, H02:A-CONVERSATION, H02:A-SERVER.

<a id="contrat-frontiere-005"></a>
**Rattachement.** [Le compteur d’usage stocké](#clause-313) et [les identités de provenance exposées](#clause-a-13514) bornent la reprise côté lecteur. Le paquet d’archivage, sa maintenance et la cohérence de restauration relèvent de 10. Aucun crédit d’archivage déduit de ces lecteurs.

Provenances historiques : H02:A-ARCHIVE, H02:A-OPS.

<a id="contrat-frontiere-006"></a>
**Rattachement.** [Le masquage de paramètres configurés](#clause-155) porte sur la projection. [La politique du SDK et les gardes raccordées par l’hôte](#autorites-montage-norma) ont des points de décision séparés. Authentification, permission effective et confidentialité relèvent de 09. Aucune autorité déduite d’un champ visible.

Provenances historiques : H02:A-AUTH, H02:A-SECRET, H02:N-PERM.

<a id="contrat-frontiere-007"></a>
**Rattachement.** [La recette d’évaluation est séparée des variantes de distribution](#clause-128). Son existence ne qualifie ni l’installation ni la disponibilité réelle pour un benchmark, qui relève de 11.

Provenances historiques : H02:A-BENCH.

<a id="contrat-frontiere-008"></a>
**Rattachement.** [Le cadrage du contenu non fiable est une option de restitution, active par défaut](#clause-321). Sa présence ne fournit aucune autorisation ni garantie de fidélité. L’autorité indépendante relève de 09.

Provenances historiques : H02:A-BOUNDARY.

<a id="contrat-frontiere-009"></a>
**Rattachement.** [Le callback d’approbation de messagerie remonte la décision au service d’approbation](#clause-266). Le service reçoit la décision après le contrôle local qui consomme l’autorisation. Une erreur à ce point laisse la décision sans acquittement de réussite. [La demande opérateur et son effet de pause](#outil-ask-operator) forment un autre contrat. Livraison, reprise et droits du canal relèvent de 04/09. Réemploi de ces points de raccordement sans crédit du bridge entier.

Provenances historiques : H02:A-BRIDGE.

<a id="contrat-frontiere-010"></a>
**Rattachement.** [Le relais CDP contrôle la référence de run et le bail avant les commandes](#clause-099), tandis que [la vue lit le statut avant d’ouvrir son flux et sépare image et état](#clause-163). L’isolation et sa qualification par plateforme relèvent de 09. Aucune déduction à partir du rendu.

Provenances historiques : H02:A-BROWSER.

<a id="contrat-frontiere-011"></a>
**Rattachement.** [Les jobs et déclencheurs déclarés](#clause-298) et [l’émission déclarée de SBOM et d’attestation](#clause-115) bornent le constat de provenance. Une réussite de publication ou l’identité d’un artefact effectivement reçu exigent leurs propres preuves.

Provenances historiques : H02:A-CI.

<a id="contrat-frontiere-012"></a>
**Rattachement.** [ListCommands joint l’événement usage au résultat par identité d’appel. Le total de page et ToolStats ont leurs propres projections](#clause-260). [La page lit liste et agrégat séparément](#clause-271) et une page dégradée ne prouve pas l’absence d’usage. [Le wrapper tente d’incrémenter le compteur avant de déléguer, et laisse se poursuivre l’appel si le journal échoue](#clause-030). Ce compteur porte sur la tentative, indépendamment de la réussite métier. Rétention et reprise relèvent de 10.

Provenances historiques : H02:A-COMMANDS.

<a id="contrat-frontiere-013"></a>
**Rattachement.** [Le handler écrit un lot de contraintes avec erreurs indexées](#outil-set-constraints), avec [deny par défaut et conservation des écritures réussies](#clause-126). [Le wrapper délégué résout la destination avant écriture et le lot n’ajoute ni notification, ni reprise, ni IsError explicite](#clause-275). La déclaration stockée et l’enforcement ont des autorités distinctes en 05/09.

Provenances historiques : H02:A-CONSTRAINTS.

<a id="contrat-frontiere-014"></a>
**Rattachement.** [La lecture de digest expose une projection bornée](#outil-expand-digest). [Le montage de question auxiliaire refuse l’exécution et préserve le transcript principal dans la fixture](#clause-218). Contexte, mémoire, leçons et compaction relèvent de 04/08. Ces deux effets locaux ne qualifient pas la conservation de tout le contexte.

Provenances historiques : H02:A-CONTEXT, H02:A-LESSONS, H02:N-COMPACT, H02:N-MEM, H02:N-NOA, H02:N-NOA-ADAPT, H02:N-NOA-STATE.

<a id="contrat-frontiere-015"></a>
**Rattachement.** [Le résultat peut signaler une lacune après une écriture](#outil-record-coverage) et [l’agrégat exige un dénominateur positif pour le rapport](#clause-322). Le dénominateur de couverture du graphe appartient à 05. Renvoi aux clauses locales sans preuve d’exhaustivité.

Provenances historiques : H02:A-COVERAGE.

<a id="contrat-frontiere-016"></a>
**Rattachement.** [Les effets fichier des snapshots peuvent précéder la transaction](#clause-222). [Un lot de faits conserve les écritures réussies](#clause-125) et [la lecture de couverture a ses propres échecs](#clause-322). Réemploi des interfaces de stockage sans crédit transactionnel global. 05/10 portent la cohérence du store.

Provenances historiques : H02:A-DATA.

<a id="contrat-frontiere-017"></a>
**Rattachement.** [La distribution a plusieurs étapes](#clause-001) et [la voie native et Docker suivent des prérequis distincts](#clause-110). La constatation porte sur les déclarations, ressources et modes de build. L’artefact effectivement installé se qualifie séparément.

Provenances historiques : H02:A-DEPLOY.

<a id="contrat-frontiere-018"></a>
**Rattachement.** Ce rattachement réemploie séparément [la politique SDK et les gardes hôtes](#autorites-montage-norma), [l’identité système conditionnelle](#clause-143), [le transport CDP et ses pertes possibles](#clause-159) et [le cadrage de sortie](#clause-231). Autorisation, isolation et effets réseau relèvent des contrôles indépendants de 09. Aucun crédit de bout en bout.

Provenances historiques : H02:A-EGRESS, H02:A-EGRESS-SIDECAR, H02:A-GUARD, H02:A-HARDEN, H02:A-HOOKVM, H02:A-INTERCEPT, H02:A-ISOLATION, H02:A-NET-INBOUND, H02:A-TRAFFIC-TRANSFORM, H02:A-WORKSPACE, H02:N-HOOK, H02:N-PTY, H02:N-TOOLS-EXEC, H02:N-TOOLS-FILES.

<a id="contrat-frontiere-019"></a>
**Rattachement.** [L’écriture d’actif est suivie d’un raccordement d’enrichissement](#clause-208). [La file peut perdre un job sous saturation](#clause-264). Le consommateur n’établit ni exécution ni reprise. Le cycle des jobs est transféré sans nouveau crédit.

Provenances historiques : H02:A-ENRICH.

<a id="contrat-frontiere-020"></a>
**Rattachement.** [L’écriture de rapport précède le statut de vérification](#outil-update-finding-report) et [les snapshots ont des effets fichier et de stockage distincts](#clause-222). Une écriture locale peut subsister après un échec aval. Les garanties globales de preuve et de reprise relèvent de 05/10.

Provenances historiques : H02:A-EVIDENCE.

<a id="contrat-frontiere-021"></a>
**Rattachement.** [La voie d’import externe borne enveloppe et corps](#clause-073) et [peut produire un effet fichier avant l’échec SQL](#clause-151). Réemploi du contrat d’ingestion. La complétude de livraison et la conservation relèvent de 10/11.

Provenances historiques : H02:A-EXT.

<a id="contrat-frontiere-022"></a>
**Rattachement.** [Le lot de faits décode avant mutation et conserve ses erreurs indexées et écritures partielles](#clause-125). [Le write path peut dégrader la provenance déclarée](#clause-235). Le modèle des nœuds et la lignée relèvent de 05.

Provenances historiques : H02:A-FACTS.

<a id="contrat-frontiere-023"></a>
**Rattachement.** [Un nœud peut être projeté sans finding_id autonome](#clause-a-13514). [La version et l’évaluation de preuve suivent leurs propres contrôles](#outil-update-finding-report). Identités globales, triage et droits restent en 05/09.

Provenances historiques : H02:A-FIND.

<a id="contrat-frontiere-024"></a>
**Rattachement.** [La recherche peut précéder le rattrapage de l’index. Done avance même après échec d’une tentative](#clause-310). Cette limite borne le lecteur. Reprise et réconciliation du stockage relèvent de 10.

Provenances historiques : H02:A-FTS.

<a id="contrat-frontiere-025"></a>
**Rattachement.** [Le décomposeur assemble ses mutations selon le contexte et hors résolveur hôte](#clause-210). [Les ajouts SDK dépendent des options de session](#clause-257). Les montages dédiés ne démontrent aucune exposition à tous les rôles.

Provenances historiques : H02:A-GOALS, H02:N-PLAN, H02:N-TODO.

<a id="contrat-frontiere-026"></a>
**Rattachement.** [graph_overview compose des fenêtres et lectures bornées, certaines best effort](#clause-118). [Le DTO garde l’origine et l’héritage](#clause-a-13514). Ces lectures bornent projection et totaux. 05 garde le modèle et la complétude du graphe.

Provenances historiques : H02:A-GRAPH.

<a id="contrat-frontiere-027"></a>
**Rattachement.** Réemploi UI sans nouveau crédit. [Les identités et l’état d’erreur viennent du DTO](#clause-a-13514). [L’interface regroupe les résultats par appel](#clause-a-13555). Traduction, préférences et rendu restent de la présentation.

Provenances historiques : H02:A-I18N, H02:A-UI-DESIGN, H02:A-UI-PREF.

<a id="contrat-frontiere-028"></a>
**Rattachement.** [Le choix du format porte sur un fichier existant](#clause-056) et [le lecteur peut écrire les actifs avant une erreur globale de lecture des faits](#clause-066). Fidélité des producteurs et qualification de jeu de données relèvent de 11.

Provenances historiques : H02:A-INGEST.

<a id="contrat-frontiere-029"></a>
**Rattachement.** [La recherche expose fenêtre, classement, total et erreurs de lecture](#outil-knowledge-lookup). Le corpus et sa gouvernance relèvent de 07. Le nombre projeté n’est pas une garantie de pertinence globale.

Provenances historiques : H02:A-KNOWLEDGE.

<a id="contrat-frontiere-030"></a>
**Responsabilité historique et contrat local.** Les interfaces du modèle et leur capture ont des unités distinctes des capacités effectivement invoquées. Les oracles portent sur schéma transmis, corps reçu et variantes de capture.

Provenances historiques : H02:A-LLM, H02:A-LLMREC, H02:N-LLM, H02:N-LLM-WIRE, H02:N-LOOP.

<a id="contrat-frontiere-031"></a>
**Rattachement.** [Le listing sans suivi de curseur](#clause-082), [la projection de texte et d’erreur](#clause-083) et [la fermeture des connexions détenues](#clause-088) portent chacun un effet local. Isolation distante à qualifier en 09.

Provenances historiques : H02:A-MCP.

<a id="contrat-frontiere-032"></a>
**Rattachement.** [Les migrations ciblent des bindings identifiés](#clause-135) et [peuvent modifier des schémas ou descriptions](#clause-136). Le marqueur de migration ne prouve pas la résolution d’une session existante. Garanties globales en 10.

Provenances historiques : H02:A-MIGRATIONS.

<a id="contrat-frontiere-033"></a>
**Responsabilité historique et contrat local.** Les canaux de notification et les callbacks du planificateur n’ont pas la même unité de livraison. La tentative sous savepoint, le signal et la consommation aval sont séparés.

Provenances historiques : H02:A-NOTIFY, H02:A-SCHED.

<a id="contrat-frontiere-034"></a>
**Rattachement.** [Le staging précède l’activité, puis la publication précède la demande de pause](#clause-219). Les erreurs d’activité et de pause sont indépendantes. Restitution humaine et cycle réel relèvent de 04.

Provenances historiques : H02:A-OPERATOR.

<a id="contrat-frontiere-035"></a>
**Rattachement.** [La création persistée, la tentative de relation et la demande de lancement sont séparées](#outil-spawn-task). [Les wrappers délégués résolvent la destination selon leur contrat](#clause-043). Cycle et contrôles globaux relèvent de 04/09.

Provenances historiques : H02:A-ORCH.

<a id="contrat-frontiere-036"></a>
**Rattachement.** [La version optionnelle est contrôlée avant rapport, puis le statut est écrit séparément](#outil-update-finding-report). Durabilité et reprise globales relèvent de 10. La projection ne garantit pas la réussite de la dernière écriture.

Provenances historiques : H02:A-REPORT.

<a id="contrat-frontiere-037"></a>
**Responsabilité historique et contrat local.** Retest et triage peuvent informer la restitution de preuve mais ont des prédicats locaux séparés. La déduplication et la finalisation n’attestent pas une livraison externe.

Provenances historiques : H02:A-RETEST, H02:A-TRIAGE.

<a id="contrat-frontiere-038"></a>
**Rattachement.** [La fixture refuse l’action de la question auxiliaire et conserve l’état du parent](#clause-218). Elle porte sur l’exécuteur monté et le transcript de fixture. Le cycle du contexte et le rendu relèvent de 04/08/10.

Provenances historiques : H02:A-SIDE.

<a id="contrat-frontiere-039"></a>
**Rattachement.** [Le chargement d’une ressource de skill](#clause-302), [sa visibilité par l’API](#clause-a-13528) et [le cache de découverte externe](#clause-076) répondent à des conditions séparées. Réemploi de ces interfaces sans présumer une intégration active ni le cycle 07.

Provenances historiques : H02:A-SKILLS, H02:A-SYNC, H02:N-SKILL.

<a id="contrat-frontiere-040"></a>
**Rattachement.** [La page de messages Traffic calcule séparément les totaux avec et sans marqueurs](#clause-262). Le filtre de direction conserve meta. Les bornes du lecteur et la restitution ne qualifient pas la fidélité de capture ni le cycle du flux en 10.

Provenances historiques : H02:A-STREAM.

<a id="contrat-frontiere-041"></a>
**Rattachement.** [La surface projetée ne représente pas nécessairement les objets invocables](#clause-028). [Les DTO portent séparément clé, schéma, activation, caractère différé et compteur](#clause-a-13556). Renvoi documentaire, sans crédit d’autorisation ou d’exécution.

Provenances historiques : H02:A-TOOL-PROJECTION.

<a id="contrat-frontiere-042"></a>
**Rattachement.** [Le catalogue persistant évolue via seed et migrations](#clause-020). [La visibilité résolue dépend notamment des bindings](#clause-021) et [le repli a sa condition propre](#clause-022). Les routes administrent la configuration, le montage hôte détermine les instances.

Provenances historiques : H02:A-TOOLS.

<a id="contrat-frontiere-043"></a>
**Rattachement.** [Les lecteurs de trafic séparent référence, métadonnées et corps](#clause-139). [La lecture d’octets a des bornes propres](#clause-268). Durabilité et collecte à long terme relèvent de 10.

Provenances historiques : H02:A-TRAFFIC.

<a id="contrat-frontiere-044"></a>
**Rattachement.** [Le transcript associe les blocs par identité d’appel](#clause-a-13555) et [la vue de couverture peut conserver l’ancienne réponse sur erreur](#arbitrage-p2a-11809). Ce sont des projections de clients identifiés. Les autres vues et leurs garanties restent en UI, sans crédit des handlers.

Provenances historiques : H02:A-UI, H02:A-UI-DOMAINS.

<a id="contrat-frontiere-045"></a>
**Rattachement.** [Le cadrage et la limite en octets peuvent restituer un préfixe et un artefact, selon les ressources](#clause-231). La frontière de confiance effective nécessite une qualification indépendante en 09.

Provenances historiques : H02:N-BOUNDARY.

<a id="contrat-frontiere-046"></a>
**Rattachement.** [Le montage dépend du rôle](#clause-140) et [les options de session ajoutent leurs capacités conditionnellement](#clause-257). Réemploi documentaire sans nouveau crédit de délégation. Admission, coordination et cycle relèvent de 03/04/09.

Provenances historiques : H02:N-COORD, H02:N-SUB.

<a id="contrat-frontiere-047"></a>
**Rattachement.** [Le nom différé peut être annoncé sans schéma immédiatement monté](#clause-029). [Le rejeu d’un déverrouillage sollicite le callback courant](#clause-051). Le contexte historique relève de 08. Un appel passé ne prouve pas le droit actuel.

Provenances historiques : H02:N-DEFERRED.

<a id="contrat-frontiere-048"></a>
**Rattachement.** [Le client Norma stdio projette le listing et l’erreur selon son interface native](#clause-238), tandis que [l’hôte adapte ses objets MCP en CoreTool](#clause-083). Le réemploi est borné aux deux interfaces. La disponibilité et l’autorisation distantes gardent leurs propres conditions.

Provenances historiques : H02:N-MCP.

<a id="contrat-frontiere-049"></a>
**Rattachement.** [ValidateInput vérifie les champs requis, types et formes structurées](#clause-229). [L’injection de defaults hôte suit ses contraintes propres](#clause-026) et [un appel direct ne garantit pas la même chaîne de validation](#clause-046). Le renvoi 06 porte sur l’interface et ses limites. La qualification SDK relève de 03.

Provenances historiques : H02:N-SCHEMA.

<a id="contrat-frontiere-050"></a>
**Rattachement.** [NewSession distingue Tools nil et liste explicitement vide, puis applique les ajouts conditionnels](#clause-257). [L’assemblage hôte précède la décision de session](#autorites-montage-norma). La durée de la session et ses options hors outils relèvent de 04. Aucun crédit supplémentaire de cycle.

Provenances historiques : H02:N-SESSION.

<a id="contrat-frontiere-051"></a>
**Rattachement.** [Le registre natif remplace l’objet homonyme sans déplacer sa position](#clause-228). [Le résolveur hôte filtre et décore les instances selon ses règles](#clause-021). L’identité du nom ne confère aucune autorité d’appel.

Provenances historiques : H02:N-TOOLS.

<a id="contrat-frontiere-052"></a>
**Rattachement.** [Un Tools nil donne le socle natif. Une liste explicite vide l’écarte mais laisse les ajouts conditionnels](#clause-257). Le jeu final n’est pas déduit du seul état intermédiaire de l’hôte.

Provenances historiques : H02:N-TOOLS-OPTION.

<a id="contrat-frontiere-053"></a>
**Rattachement.** [RunInfo attribue tâche, exploration, intention et session. L’absence de contexte donne des identités zéro](#clause-318). [La composition sélectionne par rôle](#clause-140). [L’autorité d’appel dépend ensuite du raccordement des gardes hôtes](#autorites-montage-norma). [La fixture exerce le montage et des appels directs aux wrappers, sans oracle de traversée du hook](#oracle-b3-a15). Attribution, présence et contrôle sont trois prédicats. Continuité globale en 04/09.

Provenances historiques : H04:X-06-A-CTR-08-E01, H04:X-06-C-RB-C-064, H04:X-06-M-R-CTR-08.

<a id="contrat-frontiere-054"></a>
**Rattachement.** [Chat choisit base et options par rôle, dont le cas orchestrateur](#clause-258). [MainAgent a son propre montage et sa reprise](#clause-285). [Les contrôles hôtes ne portent que sur les routes raccordées](#autorites-montage-norma). [La création déléguée possède un contrat de garde distinct](#outil-spawn-task). Renvois de montage et de contrôle local, sans crédit d’autorisation ou de continuité transversale en 04/09.

Provenances historiques : H04:X-06-A-CTR-15-E01, H04:X-06-M-R-CTR-15, H04:X-06-Q-RB-R-B-L076.

<a id="contrat-frontiere-055"></a>
**Complément local documenté.** Déclaration, filtre, secours et registre final sont des étapes distinctes. Le repli à la liste de base précède les garde-fous d’appel. Une fixture de montage ne rend pas les bindings de production universels.

Provenances historiques : H04:X-06-A-CTR-16-E01, H04:X-06-C-RB-C-014, H04:X-06-M-R-CTR-16, H04:X-06-Q-R-RES-B08.

<a id="contrat-frontiere-056"></a>
**Complément local documenté.** Le workflow Reporter sépare liaison/version, persistance du rapport puis vérification. La projection de preuve et l’événement planificateur ne partagent pas de reçu de livraison.

Provenances historiques : H04:X-06-A-CTR-24-E01, H04:X-06-M-R-CTR-24.

<a id="contrat-frontiere-057"></a>
**Complément local documenté.** L’écriture administrative et l’invalidation ou la reconstruction affectent des objets différents. Une ligne modifiée ne garantit pas la convergence des sessions ou l’absence de jobs précédents.

Provenances historiques : H04:X-06-A-CTR-29-E01, H04:X-06-C-RB-C-A08, H04:X-06-M-R-CTR-29.

<a id="contrat-frontiere-058"></a>
**Contrat local concordant.** La projection publie facts seul. Le décodeur accepte deux formes héritées sous validations propres avant les mutations. Les annotations préservées à l’édition de schéma ne rendent pas effectifs des defaults imbriqués.

Provenances historiques : H04:X-06-A-R-F0070, H04:X-06-F-R-F0070.

<a id="contrat-frontiere-059"></a>
**Contrat local concordant.** Les anciennes descriptions reconnues servent de signatures de migration par niveau. Elles établissent une compatibilité documentaire distincte de l’ensemble des entrées reconnues par le décodeur.

Provenances historiques : H04:X-06-A-R-F0071, H04:X-06-F-R-F0071.

<a id="contrat-frontiere-060"></a>
**agent/fact_input_test.go.** Fixture de validation/résultat partiel ; n’établit pas atomicité globale. Schéma facts only, annotations préservées, idempotence, raw dispatch ; pas preuve d’injection imbriquée. Refus de champs invalides et pas d’écriture partielle selon fixture. Cas de contraintes de champ ; pas couverture exhaustive de tous schémas. Fixture PG de conflits top-level et absence d’écriture ; ne qualifie pas tous états historiques. Assertions de forme de schéma, pas de performance ni d’injection de default. Vérifie les valeurs d’intent retenues selon fixture ; condition PG. Réindex des 9 tests et acquis: malformed/conflicts sans écriture, facts-only, réparation stable, patterns ancrés, numérique-string legacy, ordre des ids et rattachement running intent; priorité intent explicite et planner indépendant. Refus structuraux aucun write; legacy single, batch partiel ids/erreurs/retry. Repair annotations item/facts, top fields retirés, idempotence, raw opt-out; unknown/casse/nested/extra top, null/array/trailing refus, legacy intent accepté. Regex comparée aux échantillons trim et pid, patterns ancrés, IDs numeric strings. Copies top même identiques/vides/dummies refus, shape canonique persistée et yields; provenance dégradée sans activité; conflits et asset invalide refus. Owner intent fallback, legacy top et item prévalent, planner root non lié. Pas preuve générale équivalence regex/parse pour tout entier débordant ni clés dupliquées. L’oracle compare le magasin avant/après les refus structurels, puis exige l’identifiant positif et le lien d’intention pour la forme canonique. Il contrôle le déclassement sans activité corroborante.

Provenances historiques : H04:X-06-A-R-F0072, H04:X-06-F-R-F0072.

<a id="contrat-frontiere-061"></a>
**agent/orchestrator_tools_test.go.** Présence/exclusion selon auto/mainagent/pentest/custom/worker; seed auto conserve bindings historiques; prompt auto nomme update_skill_file et non ancien update_skill. Stub augmentation, Resolve nil: auto sans dix noms d'exécution, pentest/custom defaults + WebFetch, mainagent base et chat sans liste interdite, worker Bash/WebFetch/record_fact/report_finding; auto bindings et prompt keywords. Ne démontre pas filtre PG ni toutes permutations. Le test observe les schémas de deux chats en substituant le fournisseur d’augmentation et en ôtant le resolver. Il vérifie quelques présences et absences attendues.

Provenances historiques : H04:X-06-A-R-F0115, H04:X-06-F-R-F0115.

<a id="contrat-frontiere-062"></a>
**Rattachement.** La fixture de agent/rundir_test.go observe séparation des répertoires main, worker et session, création des ressources et reconnaissance de leurs noms. [L’identité de run attribuée](#clause-318) et [la préparation de ressources sous séparation](#clause-312) sont des clauses voisines, sur leurs propres conditions. P2B-04-011 et P2B-04-084 bornent la fixture aux chemins et noms. Permissions effectives et cycle global restent hors de ce crédit.

Provenances historiques : H04:X-06-A-R-F0139, H04:X-06-F-R-F0139.

<a id="contrat-frontiere-063"></a>
**agent/target_gate_tools_test.go.** Outils métier seedés n'extraient pas de cibles réseau via gate; contrôle positif outil inconnu avec entrée nommant des cibles. Ne prouve pas autorisation globale. Le test applique le lecteur de cible à des entrées d’outils métier du seed et attend l’absence de cible reconnue.

Provenances historiques : H04:X-06-A-R-F0155, H04:X-06-F-R-F0155.

<a id="contrat-frontiere-064"></a>
**agent/tool_page_test.go.** Défaut 10, limite négative ramenée à 50 dans fixture, valeur 20 conservée, plafond toolPageMax, offset/page bornés. Les prédicats vérifient défaut, borne, grande valeur, et distinction entre page et offset.

Provenances historiques : H04:X-06-A-R-F0162, H04:X-06-F-R-F0162.

<a id="contrat-frontiere-065"></a>
**Rattachement.** [Le handler persiste les contraintes](#outil-set-constraints) et [les effets du lot et du wrapper](#clause-275) bornent le consommateur de db/constraints.go. L’injection d’un bloc et l’application de l’autorité sont distinctes. Réemploi du store comme dépendance, sans promotion de l’enforcement en 05/09.

Provenances historiques : H04:X-06-A-R-F0244.

<a id="contrat-frontiere-066"></a>
**Contrat d’interface et transfert.** Validation de catégorie et modèle de tâche conditionne leur relation de gestion, sans mutation locale de catalogue ou d’outil. Le comportement du cycle après création reste traité à son interface.

Provenances historiques : H04:X-06-A-R-F0358, H04:X-06-A-R-F0842, H04:X-06-F-R-F0358, H04:X-06-F-R-F0842.

<a id="contrat-frontiere-067"></a>
**Contrat d’interface et transfert.** Ces fixtures vérifient affectation et modification de catégories de tâches, en store ou route groupée. La catégorie ne constitue pas un argument ni une décision locale d’un CoreTool de 06.

Provenances historiques : H04:X-06-A-R-F0359, H04:X-06-A-R-F0843, H04:X-06-F-R-F0359, H04:X-06-F-R-F0843.

<a id="contrat-frontiere-068"></a>
**Contrat local concordant.** Ce patch du modèle de tâche applique les champs effectivement fournis. Le résultat est la ligne normalisée. Il ne traite pas la configuration d’un outil.

Provenances historiques : H04:X-06-A-R-F0376, H04:X-06-F-R-F0376.

<a id="contrat-frontiere-069"></a>
**Rattachement.** [Le patch applique les champs effectivement fournis et retourne la ligne normalisée](#clause-265). La fixture du preset observe ce patch. Le montage de session garde sa propre autorité, sans nouveau crédit 06 à partir du test de preset. 04/05 conservent le modèle de tâche.

Provenances historiques : H04:X-06-A-R-F0377, H04:X-06-M-R-CTR-37.

<a id="contrat-frontiere-070"></a>
**Contrat local concordant.** Les contraintes rédigées en store et les blocs injectés dans certaines vues répondent à des commutateurs et regroupements différents. Le CoreTool écrit un état déclaré indépendamment de la décision d’autorité publiée.

Provenances historiques : H04:X-06-A-R-F0647, H04:X-06-F-R-F0647.

<a id="contrat-frontiere-071"></a>
**server/fact_input_released_test.go.** Fixture texte release hash vérifié, flag vrai après refresh, schema facts-only, descriptions défaut release remplacées mais opérateur conservées. La fixture oppose anciens textes connus et textes modifiés. Elle exige schéma à propriété facts unique, remplacement des defaults connus et maintien des textes personnalisés.

Provenances historiques : H04:X-06-A-R-F0687, H04:X-06-F-R-F0687.

<a id="contrat-frontiere-072"></a>
**Contrat local concordant.** La réparation de schéma protège contre l’écrasement concurrent, et le refresh de texte suit une autre voie. Les erreurs de lecture, décodage ou mise à jour empêchent la clôture du cas de migration sans effacer les précédentes opérations.

Provenances historiques : H04:X-06-A-R-F0688, H04:X-06-F-R-F0688.

<a id="contrat-frontiere-073"></a>
**server/fact_input_schema_test.go.** Trois tests : migration schema facts-only, batch valide, refresh, erreur ne marque pas flag et conserve description précédente, succès flag true. Dépendance PostgreSQL avec skips ; pas de migration exécutée. PG conditionnel: runtime et startup repair facts-only, additionalProperties false, alias/summary/source et input valide; conservation description/enabled, timestamp idempotent. Deux legacy tool textes remplacés, known facts/item descriptions, annotation confidence default conservée, source enum cinq, opérateur description conservée. Trigger UPDATE simulé et schema array invalide: flag absent et legacy description intacte, reprise après clear, flag true. Pas assertion concurrence réelle CAS. Les cas injectés couvrent panne d’update et schéma mal formé. Le test exige absence de marqueur et préservation de l’ancien texte, puis migration et marqueur après retrait du défaut.

Provenances historiques : H04:X-06-A-R-F0689, H04:X-06-F-R-F0689.

<a id="contrat-frontiere-074"></a>
**server/orchestrator_tools_test.go.** Assemblage rôles auto/main/pentest; auto résout set_goals et set_constraints, écrit sur tâche cible, store lu pour assertion. Fixture PostgreSQL avec anciens flags permissifs : Auto inclut outils orchestration et exclut Bash/fichiers/WebFetch/Skill/shell ; Main exclut liste plus étroite ; Pentest conserve Bash WebFetch Skill shell_open. Calls directs Auto set_goals/constraints vérifient écritures tâche. Ne prouve pas hooks sur appels directs ni toutes combinaisons. PG fixture skill visible et interactive=true. Auto huit noms requis et absence Bash/Read/Write/Edit/MultiEdit/LS/Glob/Grep/WebFetch/Skill/shell_open/shell_send; mainagent cinq requis, absence subset sans assertion Skill absent; pentest Bash/WebFetch/Skill/shell_open. Appels directs Auto set_goals/constraints créent records du task cible. Pas matrice toutes configurations. La fixture compose le vrai serveur et observe les listes Auto, MainAgent et pentest avec options hôtes activées. Elle exerce ensuite la délégation d’objectifs et contraintes et contrôle la tâche de destination.

Provenances historiques : H04:X-06-A-R-F0768, H04:X-06-F-R-F0768.

<a id="contrat-frontiere-075"></a>
**Contrat local concordant.** Les wrappers plateforme ont des valeurs par défaut et conditions propres, et réemploient les stores. Les droits de présence du helper et l’effet d’une édition restent des interfaces séparées.

Provenances historiques : H04:X-06-A-R-F0772, H04:X-06-F-R-F0772.

<a id="contrat-frontiere-076"></a>
**server/platform_tools_test.go.** Création SKILL.md, contenu, doublon/nom invalide refusés; écriture fichier imbriqué, traversée refusée. Les appels directs avec un répertoire temporaire vérifient la création et le contenu du descripteur, l’erreur métier sur doublon et nom invalide, l’écriture imbriquée et le refus d’un chemin remontant.

Provenances historiques : H04:X-06-A-R-F0773, H04:X-06-F-R-F0773.

<a id="contrat-frontiere-077"></a>
**server/record_fact_rawinput_test.go.** Trois variantes guardedTool, meteredTool et chaîne serveur : opt-out AcceptsRawInput propagé ; invocation malformed atteint refus handler et legacy single écrit un fait. Oracle statique avec dépendances DB/provider fixture, pas test exécuté. Raw true/false conservé par guard et meter isolés; PG chaîne Decorate/meter/guard puis harness Query provider fake: malformed facts object donne erreur handler et legacy single écrit un fact. Cas conditionnel PG; non exécuté. L’oracle contrôle la transmission de RawInput vrai et faux dans les wrappers isolés. Dans la chaîne de serveur et harness, il distingue refus sémantique du handler et acceptation de la forme héritée avec une écriture.

Provenances historiques : H04:X-06-A-R-F0777, H04:X-06-F-R-F0777.

<a id="contrat-frontiere-078"></a>
**Rattachement.** [La consultation du digest et de ses membres](#outil-expand-digest) et [la pagination des lectures](#clause-119) bornent les retours des consommateurs. Production du digest, graphe et compaction relèvent de 05/08. Réemploi sans nouveau crédit de production.

Provenances historiques : H04:X-06-A-RULE-R3-T02-E01.

<a id="contrat-frontiere-079"></a>
**Complément local documenté.** Client MCP, livraison distante et archive ont des ressources et acquittements distincts. Les erreurs de listing et de fermeture locales ainsi que les effets de capture sont conservés en 06.

Provenances historiques : H04:X-06-A-RULE-R3-T06-E01.

<a id="contrat-frontiere-080"></a>
**Rattachement.** [Le seed alimente le catalogue par nom](#clause-019). [Le déclencheur d’orchestration a un contexte, une écriture persistée et un lancement demandé distincts](#outil-spawn-task). Réemploi limité aux points de montage et d’attribution établis. Contrôle indépendant en 09, L5 NE.

Provenances historiques : H04:X-06-B-L076, H04:X-06-K-B-02.

<a id="contrat-frontiere-081"></a>
**Complément local documenté.** Le schéma de faits, la migration et l’appel sont trois opérations. Le décodeur s’exécute avant mutation. Les erreurs partielles n’annulent pas les écritures précédentes.

Provenances historiques : H04:X-06-C-RB-C-061, H04:X-06-C-RB-C-062, H04:X-06-M-R-CTR-35, H04:X-06-Q-R-RES-B11.

<a id="contrat-frontiere-082"></a>
**Rattachement.** [Le seed et les migrations modifient seulement les bindings ciblés](#clause-135). [Les écritures de schéma et de description ont leurs propres conditions](#clause-136). Ni le marqueur de migration ni la configuration ne prouvent que [la session déjà ouverte](#clause-257) a reçu ces objets.

Provenances historiques : H04:X-06-C-RB-C-069, H04:X-06-Q-R-RES-A11, H04:X-06-Q-R-RES-A13, H04:X-06-Q-RB-R-A-X-13.

<a id="contrat-frontiere-083"></a>
**Complément local documenté.** Le rejeu du déverrouillage interprète les demandes de skill de l’historique transmis. L’exposition différée et l’autorisation effective suivent le montage courant, avec dépendances distinctes.

Provenances historiques : H04:X-06-C-RB-C-073, H04:X-06-Q-R-RES-B05.

<a id="contrat-frontiere-084"></a>
**Complément local documenté.** Les clauses de scope visibles à l’outil concernent la validation, la provenance, la présentation et la distinction entre ajout au scope et dénominateur de couverture. Les contrôles d’autorité et la consolidation du graphe restent propres.

Provenances historiques : H04:X-06-F-R-F0026, H04:X-06-F-R-F0372, H04:X-06-F-R-F0374.

<a id="contrat-frontiere-085"></a>
**Contrat local concordant.** Les propositions d’actif BBOT viennent d’un nombre limité de types et d’une cohérence du champ hôte pour les URL HTTP(S). Une observation en scope mais non projetable n’est pas promue automatiquement.

Provenances historiques : H04:X-06-F-R-F0027.

<a id="contrat-frontiere-086"></a>
**agent/bbot_ingest_confined_test.go.** Cas de refus, symlink et chemins ; skip possible selon support FS. Cas positifs de fixture, vérifie lecture attendue ; aucune preuve sur toutes plateformes. Réindex des deux tests déjà lus: ouverture confinée, liens et base/workdir, compteurs in-scope/intel/non-asset/skipped; skip liens indisponibles. Oracle existant conservé. La fixture vérifie les refus de configuration de racine et de chemins, puis accepte les formes relative et absolue de la même entrée. Elle exige le même lot projeté et les mêmes compteurs.

Provenances historiques : H04:X-06-F-R-F0028.

<a id="contrat-frontiere-087"></a>
**agent/bbot_ingest_test.go.** Deux événements in-scope, un intel ; projection d’un seul actif, texte cité, pas de promotion de champs libres, valeurs inconnues exclues. Retrait userinfo dans URL service. Scope/intel/skipped 2/1/0, actifs attendus, texte cité verbatim; normalisation userinfo. Le cas contrôle le routage typé, une seule conversion en actif et que le texte libre reste cité, les champs inconnus étant ignorés. L’oracle distingue deux événements dans le scope et un intel, l’extraction de champs typés et la description conservée comme texte cité. Les champs arbitraires n’alimentent pas le résultat et l’URL d’actif est normalisée sans userinfo.

Provenances historiques : H04:X-06-F-R-F0029.

<a id="contrat-frontiere-088"></a>
**Contrat local concordant.** Le lecteur BBOT accumule d’abord les événements. Le handler rend distinctement le périmètre d’actifs et les écritures ou erreurs d’intel. L’absence de mécanisme de déduplication d’intel comparable au scanner ne qualifie pas la sécurité d’un rejeu.

Provenances historiques : H04:X-06-F-R-F0030.

<a id="contrat-frontiere-089"></a>
**agent/bbot_ingest_tool_pg_test.go.** Seuls actifs typés in-scope et scope attendu sont écrits, trois faits intel, texte tiers cité, compteurs vérifiés. Un actif in-scope, scope auto; 3 faits third_party_intel, détail cité, texte non interprété; compteurs asset/intel/non-asset/skipped. Le cas exige un seul actif de scope nul, zéro actif ou scope issu de l’intel ou du texte libre, trois faits third_party_intel et un détail conservé sous forme citée.

Provenances historiques : H04:X-06-F-R-F0031.

<a id="contrat-frontiere-090"></a>
**agent/bbot_ingest_tool_test.go.** Ligne trop longue ignorée/comptée, autres entrées préservées, cas exactement au plafond et fichier à ligne unique. Fichier valide, ligne sur plafond ignorée et lignes voisines conservées, compteurs oversized/skipped 1/1. Les assertions différencient ligne trop longue et JSON invalide, en conservant les lignes admises avant et après.

Provenances historiques : H04:X-06-F-R-F0032.

<a id="contrat-frontiere-091"></a>
**agent/clipbody_test.go.** Assertion suppression des retours de ligne sans perte du texte de fixture. L’oracle exige aplatissement des retours de ligne et conservation du texte d’observation.

Provenances historiques : H04:X-06-F-R-F0047.

<a id="contrat-frontiere-092"></a>
**Rattachement.** [La lecture du digest distingue, lorsque disponibles, digest et membres et garde ses bornes](#outil-expand-digest). La production, les nœuds refroidis et le montage du producteur relèvent de la compaction 08. Réemploi sans crédit de production.

Provenances historiques : H04:X-06-F-R-F0049, H04:X-06-F-R-F0050, H04:X-06-F-R-F0051.

<a id="contrat-frontiere-093"></a>
**agent/conntest_tools_test.go.** Requête de connexion sans outils; réponse OK attendue; variantes refusant appels d'outil et texte blanc avec erreur qualifiée. Le serveur de fixture capture une requête sans outil en mode sonde. Les variantes refusées comprennent l’appel d’outil et la réponse sans texte visible.

Provenances historiques : H04:X-06-F-R-F0052.

<a id="contrat-frontiere-094"></a>
**Contrat local concordant.** Le fallback d’activation maintient la couverture sans magasin ou lors d’une erreur de lecture. Ce point conditionne la liste initiale. Il reste distinct de l’accès au store du handler.

Provenances historiques : H04:X-06-F-R-F0054.

<a id="contrat-frontiere-095"></a>
**agent/coverage_flag_test.go.** Flag off lisible retire record_coverage et list_untested_assets ; erreur lecture garde outils disponibles et journalise, auto scope écrit lors d'erreur mais non lorsque flag off lisible. Contrat de disponibilité fail-open, pas d'autorisation. Un flag lisible off filtre les deux bases. La lecture en échec conserve les outils et le test vérifie que writeIntentAutoScope écrit dans ce cas seulement.

Provenances historiques : H04:X-06-F-R-F0055.

<a id="contrat-frontiere-096"></a>
**Contrat local concordant.** Dans `record_coverage`, si un `discovery_artifact` est fourni ou si le résultat déclaré pour une classe de découverte de routes vaut `no_issue_found` ou `ruled_out`, le handler exige un artefact qui passe `MissingChecks` avant les écritures du fait et du ledger. `MissingChecks` contrôle la complétude déclarative de l’artefact sans établir la réalisation effective des vérifications déclarées. Dans cette branche de traitement de l’artefact, le handler renseigne `evidence` avec le résumé de l’artefact si le champ est vide ou ne contient que des blancs. Avec un `ExplorationStore`, le fait de découverte est inséré et la transaction d’insertion est validée avant l’appel à `AssetStore.RecordCoverage`. Le lien à l’intention est tenté au mieux si son identifiant est positif. En l’absence d’`ExplorationStore`, le helper retourne sans écrire de fait et l’écriture du ledger peut se poursuivre.

Après validation de l’entrée, `AssetStore.RecordCoverage` verrouille la tâche et contrôle le plafond pour une nouvelle clé. Dans cette même transaction, il ajoute une ligne à `coverage_ledger_history`, puis insère ou met à jour la ligne courante de `coverage_ledger` pour le triplet tâche, surface et classe de risque. Un refus ultérieur du ledger, par exemple si son plafond interdit une nouvelle ligne, produit un résultat d’outil en erreur et peut laisser le fait déjà écrit.

Après une écriture réussie du ledger, une branche distincte calcule les lacunes à partir de l’entrée soumise. Cette branche signale une lacune avec un résultat normal si la preuve manque pour `no_issue_found`, si le motif manque pour `ruled_out` ou `not_applicable`, ou si le résultat déclaré est `needs_follow_up`. Voir la [clause du Coverage Ledger](#clause-039).

Provenances historiques : H04:X-06-F-R-F0056.

<a id="contrat-frontiere-097"></a>
**agent/coverage_ledger_test.go.** Option off, projection vide, données de gap cadrées sur une ligne, cap 25, seed ne remplace pas outil existant, écriture et projection attendues. La fixture vérifie présence dans la base filtrée quand actif, retrait quand désactivé, IsError pour le handler appelé directement et bloc planner vide. Un seed recrée la ligne manquante avec system et worker, et conserve l’édition de record_fact. Une autre fixture vérifie un résultat réussi avec missing_evidence et la présence de la lacune dans le rendu planner.

Provenances historiques : H04:X-06-F-R-F0057.

<a id="contrat-frontiere-098"></a>
**Contrat local concordant.** L’index des skills et le bloc de noms différés sont deux projections du texte. L’index trie sa copie et applique sa borne. La séparation de cache ne constitue pas un contrôle d’invocation.

Provenances historiques : H04:X-06-F-R-F0061.

<a id="contrat-frontiere-099"></a>
**agent/deferred_test.go.** Vérifie projection globale et masquage gated. Fixture history/unlock ; ne prouve pas autorisation finale. Réindex des 5 oracles: bloc global présent/absent, gated non annoncé globalement, relecture historique d'unlocks et déblocage par skill. Sans global un segment boundary0 ; avec global bloc noms et boundary len ; gated absent du global ; replay Skill browsing/recon ignore Bash, nil no-op ; fixture unlockSet simule gate et ouverture sur skill (n'appelle pas vrai OnInvoke ni serveur MCP). Ne démontre pas filtrage après résolution catalogue ou succès du précédent appel Skill. Sans nom global, une seule chaîne et borne zéro. Avec noms globaux, deux segments et borne égale à leur nombre. Le cas mixte vérifie présence du nom global et absence du nom restreint dans le bloc. Deux appels Skill restituent leurs noms dans l’ordre sans reprendre l’autre appel. Le callback nul est traversé sans assertion de résultat. L’ensemble simulé part d’un nom global, puis reçoit le nom restreint du seul callback de fixture.

Provenances historiques : H04:X-06-F-R-F0062.

<a id="contrat-frontiere-100"></a>
**Contrat local concordant.** Le garde de découverte relit des faits typés dans une fenêtre bornée et refuse si cette lecture échoue ou manque d’artefact complet. Une branche sans hôte déduit sa condition du seul artefact complet.

Provenances historiques : H04:X-06-F-R-F0063.

<a id="contrat-frontiere-101"></a>
**agent/discovery_gate_extra_test.go.** Refus fixture minuscule, acceptation couverture complète hôte A; ne valide pas fermeture hypothèse, record_fact ou goal_met hôte B; acceptation même hôte. Oracle de données déclarées, pas test réel de scanner. L’oracle SQL oppose artefact incomplet et complet, puis vérifie que le second ne fait pas accepter une déclaration d’une autre surface dans trois handlers distincts. Il observe aussi une acceptation sur la même surface de fixture.

Provenances historiques : H04:X-06-F-R-F0064.

<a id="contrat-frontiere-102"></a>
**Complément local documenté.** L’oracle de qualité de découverte distingue couverture exigée et branches métier sans déclaration d’exhaustivité. Il conditionne des résultats de record_fact, record_coverage et goal_met.

Provenances historiques : H04:X-06-F-R-F0065.

<a id="contrat-frontiere-103"></a>
**agent/enrich_trigger_test.go.** Test dispatch par type DNS ou HTTP, absence du job non applicable et conservation exacte du contexte HTTP ; sans moteur et ID non persisté aucun job. Confirmation primaire de AX-ENRICH, ne démontre pas l'issue de l'enrichissement. L’oracle compare jobs par type et normalisation, contexte transmis au probe, refus des entrées sans identifiant et comportement sans moteur.

Provenances historiques : H04:X-06-F-R-F0066.

<a id="contrat-frontiere-104"></a>
**Contrat local concordant.** Les deux alias d’IDs d’ancres sont normalisés en ensembles positifs triés et dédupliqués. Présents ensemble, ils doivent coïncider avant la restitution d’un seul ensemble.

Provenances historiques : H04:X-06-F-R-F0067.

<a id="contrat-frontiere-105"></a>
**agent/fact_assets_test.go.** Anchors attendus, aliases et schéma facts-only, assets absents erreur actionnable et aucun fait résiduel. Relevé ciblé de déclarations/assertions. Les tests comparent les liens réellement demandés à la table d’ancrage, les deux alias au niveau item du schéma, puis l’erreur exploitable avec les IDs manquants et sans fuite d’erreur SQL. Un lot mêlant un ancrage valide et un absent doit donner un ID, un zéro, une erreur indexée et une seule écriture.

Provenances historiques : H04:X-06-F-R-F0068.

<a id="contrat-frontiere-106"></a>
**agent/fact_capture_scope_test.go.** Assert provenance et activité locale, référence non corroborée supprimée, pas de capture étrangère, état goal et confiance attendus. Fin des assertions de variantes non restituée intégralement. La fixture exige que le fait hérité soit visible dans la lecture, puis refusé par le handler de clôture. Un second cas impose le refus pour les marques de preuve anciennes, manquantes ou non résolues et le maintien de l’objectif ouvert.

Provenances historiques : H04:X-06-F-R-F0069.

<a id="contrat-frontiere-107"></a>
**Contrat local concordant.** Recorder de constat et vérificateur de capture sont deux interfaces distinctes. Le substitut du recorder vérifie un seuil de notification mais ne démontre pas à lui seul la transaction du vrai store.

Provenances historiques : H04:X-06-F-R-F0091.

<a id="contrat-frontiere-108"></a>
**Complément local documenté.** La fixture vérifie l’absence d’une ancienne constante de guidance. Ce prédicat local de source complète la fixture de montage du workflow. Il ne garantit pas la disparition d’une déclaration dans toutes les sessions.

Provenances historiques : H04:X-06-F-R-F0092.

<a id="contrat-frontiere-109"></a>
**agent/finding_recorder_test.go.** TestReportFindingOptionalTrafficWithoutCapture : refs omises/vide/null, texte conservé, trois notifications. TestReportFindingAtomicContract : recorder en erreur ne notifie ni incrémente ; fallback écrit mapping node/finding ; refs non stockables refusées, pas notification supplémentaire. Le chemin sans capture conserve la preuve non HTTP et déclenche une notification de réussite. Le cas atomique vérifie la correspondance entre identifiant du constat autonome et nœud après le scénario d’écriture.

Provenances historiques : H04:X-06-F-R-F0093.

<a id="contrat-frontiere-110"></a>
**Contrat local concordant.** La composition sans liaison retire des surfaces et corrige le schéma présenté y compris les items de lot. La voie active traite les références explicites avant celles d’un hint local. Exposition et disponibilité de la preuve existante restent distinctes.

Provenances historiques : H04:X-06-F-R-F0094.

<a id="contrat-frontiere-111"></a>
**agent/finding_workflow_test.go.** Guidance et schéma suivant switch; description et prompt custom préservés; pas de réintroduction outil désactivé; notice capture off sur outils pertinents, pas add_hint; hook interrogé une fois. Avec un resolver substitué, le passage off/on/off ajuste schémas de preuve y compris imbriqués et notice, et préserve le prompt et la description personnalisés. Le resolver vide ne recrée pas l’outil.

Provenances historiques : H04:X-06-F-R-F0095.

<a id="contrat-frontiere-112"></a>
**agent/insert_assets_test.go.** Neuf tests : domaines/IP multiples, technologies et services, lots mixtes, dedup ID, IP invalide par item, erreurs de lecture de règles. Vérifie 2 actifs valides sur 3 et indice 1 de l'erreur, absence du mauvais IP, refus fail-closed si règles indisponibles. Variantes détaillées encore partielles. Lot 4 types => quatre résultats et rows attendues ; deux inserts root même ID ; hostname dans ip donne erreur index1 et message correctif, deux autres actifs persistent, bad row absente. Helper load failure nil passe ; erreur DB => refusal IsError sans fuite message SQL ; DB fermée Call direct => même refus. Le test mixed vérifie erreurs via []any et compte résultats, pas atomicité globale. PG conditionnel sauf helper pur. Les oracles ciblent le refus de l’import si la lecture des règles échoue et le masquage du diagnostic détaillé. Vérifie plusieurs adresses sur un sous-domaine, projection des technologies et domaines liés, service non HTTP, lot mixte et stabilité de l’ID au second upsert. Un élément IP invalide est isolé avec son index. Une panne de lecture des règles d’interception refuse sans restituer l’erreur interne.

Provenances historiques : H04:X-06-F-R-F0104.

<a id="contrat-frontiere-113"></a>
**Contrat local concordant.** Le profil produit du texte destiné au montage de certains rôles. La projection ne mesure pas un rythme externe ni un effet d’outil.

Provenances historiques : H04:X-06-F-R-F0112.

<a id="contrat-frontiere-114"></a>
**Complément local documenté.** Le test vérifie les cas off et le rendu des profils dans certains prompts, avec exclusion des orchestrateurs visés. Il ne mesure pas l’activité des outils ou un débit réseau.

Provenances historiques : H04:X-06-F-R-F0113.

<a id="contrat-frontiere-115"></a>
**Contrat d’interface et transfert.** La sonde de connexion a un contexte et une échéance propres. Le contrat local de sonde ne qualifie pas les outils visibles dans une session de travail. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0125.

<a id="contrat-frontiere-116"></a>
**Contrat d’interface et transfert.** La fixture démontre que le contexte de capture atteint le transport et que la requête capturée correspond à la requête reçue par le fournisseur simulé. Cet oracle local complète A. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0126.

<a id="contrat-frontiere-117"></a>
**Complément local documenté.** L’assertion sur les requêtes et réponses capturées concerne directement la restitution du schéma et de la trace d’outil en 06. La politique de quotas et de bascule fournisseur conserve son propriétaire.

Provenances historiques : H04:X-06-F-R-F0127.

<a id="contrat-frontiere-118"></a>
**Contrat d’interface et transfert.** Les prédicats portent sur identité du fournisseur, configuration, quota, routage ou fenêtre de modèle. La capture du schéma et de sa réponse est isolée par les fixtures spécifiques conservées en 06.

Provenances historiques : H04:X-06-F-R-F0128, H04:X-06-F-R-F0129, H04:X-06-F-R-F0130, H04:X-06-F-R-F0131, H04:X-06-F-R-F0132, H04:X-06-F-R-F0737, H04:X-06-F-R-F0738, H04:X-06-F-R-F0739.

<a id="contrat-frontiere-119"></a>
**Rattachement.** [Le lecteur contrôle le confinement et la nature du fichier](#clause-057). [Les limites d’entrée distinguent préfixe récupérable et troncature](#clause-058). L’évaluation des producteurs reste en 11.

Provenances historiques : H04:X-06-F-R-F0141.

<a id="contrat-frontiere-120"></a>
**agent/scan_ingest_test.go.** Comptages et champs IP/service/URL, résumé et détail préservé ; adresses IPv4 et IPv6 de fixture. Conserve un hôte déjà traité si XML interrompu ; texte non XML refusé. 30 hôtes, URLs et faits ; chaque groupe notable reste au plafond. Seuil items atteint avec enregistrements à coût fixe de deux éléments. Refuse les chemins hors racine et cas de symlink de fixture ; ne prouve pas toutes les races de FS. Vérifie compteurs et chaîne de détails pour sorties JSONL/JSON ; ne couvre pas toutes variantes de format. Vérifie les états sur fixtures incomplètes et ligne surdimensionnée ; pas de qualification mémoire globale. Vérifie normalisation sur URL de fixture ; pas preuve de redaction globale de secrets. Vérifie résultats normalisés et dedup sur fixture ; pas d’idempotence concurrente. Réindex des 12 tests et acquis: projections, fragments tronqués, plafonds notable/items/ligne, confinement, JSONL/JSON, nettoyage userinfo dans URL et texte, dédup. Le fixture impose la projection attendue des hôtes, ports et URLs, les noms utilisateur projetés et la conservation du PTR et de la bannière dans le détail. Un hôte est conservé sur XML interrompu et un non-document Nmap est rejeté. Les tableaux de cas vérifient les compteurs des trois formats JSON et une projection Nuclei ciblée. Un résultat est conservé après une troncature et une entrée hors JSON est refusée. L’oracle distingue une ligne hors borne, quatre ignorées et quatre événements. Le cas httpx vérifie le plafond avec deux objets par record, dix records rejetés et truncated. Les assertions comparent les URLs résultantes, contrôlent les champs de détail ciblés et observent une URL unique pour deux événements. L’oracle distingue les chemins réguliers dans la racine, les chemins hors racine et les liens internes ou externes, avec un cas sans racine. Les prédicats acceptent chemins relatifs et absolu intérieur, refusent les chemins hors racine, composants de remontée, liens symboliques même intérieurs, dossier, fichier absent et fichier au-delà du cap. Le tableau de fixtures compare six compteurs pour les trois variantes JSON et contrôle la projection Nuclei sans chemin de match dans l’actif pour les cas retenus. Le cas ffuf exige le préfixe et truncated, et une erreur si le flux n’ouvre pas un objet.

Provenances historiques : H04:X-06-F-R-F0142.

<a id="contrat-frontiere-121"></a>
**Contrat local concordant.** L’ouverture vérifie le confinement et la nature du fichier. La voie de base hôte emploie, si active, l’identité d’exécuteur. Un chemin absolu résolu à l’intérieur de la racine est admissible malgré la description en relatif.

Provenances historiques : H04:X-06-F-R-F0143.

<a id="contrat-frontiere-122"></a>
**agent/scan_ingest_tool_pg_test.go.** Vérifie compteurs de répétition et invariants DB sur fixture ; conditionné par PG. Vérifie réimport des formats JSON et compteurs ; conditionné par PG. Vérifie une seule identité d’actif et absence des credentials de fixture dans facts ; conditionné par PG. Réindex des 3 tests: projections PG et réingestion stable; pas actifs issus texte cible/PTR; normalisation identifiants URL et aucun secret conservé dans faits fixture. Les assertions exigent deux IP, trois services HTTP, aucun actif issu du PTR ou texte libre, mêmes cardinalités après réimport et refus des chemins de fixture invalides. Les assertions exigent deux faits par format au premier passage, zéro au second et des cardinalités d’actifs et faits stables. Deux observations httpx qui diffèrent par les informations d’utilisateur de l’URL doivent compter deux événements, une URL, un fait nouveau et un existant. Les autres imports ne multiplient pas l’actif normalisé et les fixtures vérifient l’absence des valeurs interdites dans actifs et faits.

Provenances historiques : H04:X-06-F-R-F0144.

<a id="contrat-frontiere-123"></a>
**Rattachement.** [Le constructeur par nom et le seed ont des rôles séparés](#clause-254). [Les bindings déterminent le filtrage](#clause-021). Le cycle de rôle demeure en 04.

Provenances historiques : H04:X-06-F-R-F0163.

<a id="contrat-frontiere-124"></a>
**agent/toolcatalog_test.go.** Seeds non vides, présence de record_fact lié à worker, absence de certains outils SDK génériques. Les required vides ne sont pas émis. Default scalaire injecté si absent, valeur explicite conservée. Seeds clés/descriptions, record_fact worker, add_task_scope, SDK absent; required non vide, defaults injectés seulement si absent, valeur explicite 9 conservée. Seeds key/desc non vides, record_fact worker, add_task_scope binding, exclusion de six noms SDK, pas énumération 65 exacte. obj required blancs retirés, credentials sans required blanc. Call wrapper injecte limit absent et préserve 9 explicite; pas test null entier, false/0 ni default nested. Le handler de test voit le défaut pour la clé absente et conserve la valeur fournie. Le test exige le seed correspondant et vérifie que le tableau Required décodé ne contient aucune valeur vide.

Provenances historiques : H04:X-06-F-R-F0164.

<a id="contrat-frontiere-125"></a>
**Contrat local concordant.** La projection lexicale est désactivée par défaut. Lorsqu’elle s’applique elle classe le jeu déjà assemblé, retient jusqu’à la borne et préserve le socle et les capacités différées prévues.

Provenances historiques : H04:X-06-F-R-F0165.

<a id="contrat-frontiere-126"></a>
**agent/toolrag_test.go.** Conserve les outils protégés, respecte top K, ne réintroduit pas un outil exclu du résolveur mocké, garde le jeu en repli, déterminisme des noms. Rang lexical fixture, core et k, jamais réintroduction non lié/désactivé, fallback, déterminisme et égalité par nom, conserve outils harness/Skill/deferred. Ranking fixture pertinence, keep core, absent goal_met non ajouté, top-k 1/3; stub resolve retire fort match, jamais réinjecté par RAG. Empty query/petit catalogue/scorer erreur fallback identique; 20 répétitions et tie par nom; harness Skill deferred préservés. Pas oracle DB fail-open, duplicate-name ou longueur score invalide établi. La projection ne réintroduit pas le nom retiré de son entrée et conserve l’entrée complète dans les replis testés.

Provenances historiques : H04:X-06-F-R-F0166.

<a id="contrat-frontiere-127"></a>
**Rattachement.** [La lecture distingue le digest et la projection bornée de ses membres, avec ses propres erreurs](#outil-expand-digest). Compaction et supersession restent en 08.

Provenances historiques : H04:X-06-F-R-F0169.

<a id="contrat-frontiere-128"></a>
**Rattachement.** [Les listes de constructeurs et le catalogue ne coïncident pas nécessairement](#clause-034). [Le helper list_worker_traces reste hors union seed](#clause-201). Le passage P2 crédite ce raccordement, sans crédit d’exposition hôte.

Provenances historiques : H04:X-06-F-R-F0170.

<a id="contrat-frontiere-129"></a>
**agent/tools_nil_store_test.go.** Ensemble métier avec stores nil ne panique pas et pas d'erreur transport; outil d'exploration sans tâche renvoie erreur explicite; panic converti en IsError. Tous outils domaine Call direct deux formes d'input, aucun panic/Go error attendu, ne requiert pas IsError universel. node_detail refus explicatif; synthetic panic guard Result.IsError et Go error nil. N'exerce pas chaque forme de paramètre. Les cas exigent un résultat outil en erreur avec contexte manquant ou panic synthétique.

Provenances historiques : H04:X-06-F-R-F0171.

<a id="contrat-frontiere-130"></a>
**agent/tools_overview_test.go.** Budget de texte par source et global, UTF-8 préservé; statut/état distincts, statut omis si payload vide; liste deux lignes dont une actionable. Le budget global borne le budget par source et la troncature UTF-8 préserve les runes. La projection différencie l’état du nœud du statut de constat et omet un statut absent. Le total actionnable exclut le faux positif que la liste conserve.

Provenances historiques : H04:X-06-F-R-F0172.

<a id="contrat-frontiere-131"></a>
**Contrat d’interface et transfert.** Configuration, accès, intégrité, reprise des plages et nettoyage du stockage distant portent sur le paquet d’archivage. Les clauses locales de segmentation, transaction de preuve et provenance ont leurs appuis propres.

Provenances historiques : H04:X-06-F-R-F0189, H04:X-06-F-R-F0190, H04:X-06-F-R-F0191, H04:X-06-F-R-F0192, H04:X-06-F-R-F0193.

<a id="contrat-frontiere-132"></a>
**Contrat local concordant.** La déclaration stock est inactive au seed et n’écrase pas une ligne existante. Une migration ciblée des anciennes déclarations suit un autre chemin. La disponibilité du navigateur n’est pas vérifiée par cette migration.

Provenances historiques : H04:X-06-F-R-F0225.

<a id="contrat-frontiere-133"></a>
**db/browser_mcp_test.go.** Variantes stock, conservation et non-mutation de la config personnalisée. Vérifie conservation des personnalisations et flag ; condition PG. 13 variantes nommées du premier test: stock, package seul/pinné, proxy conservé, flags browser séparés/égal, méta npx, commande déjà directe, custom -p/autre package, args/commande vides; migration one-shot et sans alias. Acquis repris. Les cas vérifient la migration des valeurs stock, le passage unique, le maintien d’un paquet personnalisé et la conservation des valeurs de proxy. Les oracles couvrent la détection du stock, la conservation de variantes non ciblées, l’absence d’alias entre les tranches, l’ajout de la valeur par défaut si absente, la migration conditionnelle, l’idempotence et la préservation des personnalisations.

Provenances historiques : H04:X-06-F-R-F0226.

<a id="contrat-frontiere-134"></a>
**Contrat d’interface et transfert.** La recherche de références de chat est une projection contextuelle. L’admission du message à une intention en pause et la remise au worker sont établies séparément sur le point d’entrée consommateur.

Provenances historiques : H04:X-06-F-R-F0231, H04:X-06-Q-R-L-L061.

<a id="contrat-frontiere-135"></a>
**Contrat local concordant.** La voie Checked renvoie l’erreur système séparément. La voie historique la transforme dans son enveloppe d’items. Le motif, le scope et l’autorisation d’actions gardent leurs propres contrats.

Provenances historiques : H04:X-06-F-R-F0234.

<a id="contrat-frontiere-136"></a>
**Rattachement.** La fixture de db/companies_test.go borne la responsabilité du store aux collisions normalisées et au rollback des mutations de scope. [L’outil upserte la société puis traite le scope séparément](#outil-add-company-scope). Le test voisin ne qualifie pas cette séquence complète.

Provenances historiques : H04:X-06-F-R-F0235.

<a id="contrat-frontiere-137"></a>
**Contrat local concordant.** Le store et la gestion ont leurs propres garanties sur configuration et état. La sauvegarde remplace ses champs, scelle les données sensibles et ne vérifie pas le nombre de lignes mises à jour. La suppression de configuration ne ferme pas une session déjà assemblée.

Provenances historiques : H04:X-06-F-R-F0240.

<a id="contrat-frontiere-138"></a>
**Contrat d’interface et transfert.** L’oracle de roundtrip du plafond et de son champ de configuration porte sur le profil du fournisseur. La borne propre des résultats de l’outil se vérifie dans son interface.

Provenances historiques : H04:X-06-F-R-F0241.

<a id="contrat-frontiere-139"></a>
**Rattachement.** [Les associations de visibilité de ressources et les réglages portant le montage passent par des routes distinctes](#clause-a-13528). Une valeur d’authentification sans effet de catalogue garde sa propre responsabilité, sans nouveau crédit.

Provenances historiques : H04:X-06-F-R-F0242.

<a id="contrat-frontiere-140"></a>
**Contrat d’interface et transfert.** La contrainte est persistée dans une exploration. Le contrat local de stockage et de tri complète la projection d’erreurs et le comportement de lot du handler. L’enforcement reste en 05/09. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0244.

<a id="contrat-frontiere-141"></a>
**db/customtool_test.go.** Création, liste, update, suppression vérifiés dans fixture ; condition PG. Réindex test CRUD: création, Get, list custom/system false, update, suppression; ne teste pas toutes validations des voies serveur. PG conditionnel, create script system=false/deferred=true/1 agent, list custom, update command disabled/nondeferred/2 agents, delete absent. Commentaire protection builtins mais pas assertion de suppression d'une ligne system dans ce test. Ne couvre pas collision dynamique, default enabled ni reset sur row custom. La fixture PG vérifie création d’une ligne non système et différée, inclusion dans la liste, mise à jour simultanée du kind, de la visibilité et des bindings, puis disparition après suppression.

Provenances historiques : H04:X-06-F-R-F0250.

<a id="contrat-frontiere-142"></a>
**Rattachement.** [Le seed stock du navigateur et sa migration ciblée](#clause-095) modifient la disponibilité déclarée. Le transfert de l’initialisation conserve son origine. Aucun crédit d’activation ou de présence dans la session.

Provenances historiques : H04:X-06-F-R-F0252.

<a id="contrat-frontiere-143"></a>
**Complément local documenté.** La fixture observe l’association entre identité de nœud, identité autonome, qualité et obsolescence de version. Les retours de liaison et de rapport sont les clauses 06 traversant cette vue.

Provenances historiques : H04:X-06-F-R-F0268.

<a id="contrat-frontiere-144"></a>
**Complément local documenté.** La fixture vérifie la restitution de counterevidence et confidence_rationale depuis les vues du store. Le recours à ces champs et la qualité du texte restent des propriétés distinctes.

Provenances historiques : H04:X-06-F-R-F0269.

<a id="contrat-frontiere-145"></a>
**Contrat local concordant.** Une liaison de preuve et sa version, sa lecture segmentée et l’état du rapport sont des étapes indépendantes. Les erreurs de relecture et les écritures hors SQL sont documentées au store.

Provenances historiques : H04:X-06-F-R-F0274.

<a id="contrat-frontiere-146"></a>
**Complément local documenté.** La compatibilité de format et la restauration des identifiants de liaison, des versions et des en-têtes déterminent la lisibilité future de la preuve. Les autres garanties du pipeline d’archives restent en 10.

Provenances historiques : H04:X-06-F-R-F0275, H04:X-06-F-R-F0276.

<a id="contrat-frontiere-147"></a>
**Contrat local concordant.** L’écriture du statut valide son domaine et son niveau et intervient après le rapport dans le wrapper. L’échec se présente donc comme un effet partiel possible.

Provenances historiques : H04:X-06-F-R-F0277.

<a id="contrat-frontiere-148"></a>
**Complément local documenté.** Le store constitue une dépendance des outils de rapport et de constat. État de rapport, suivi attaché et statut de vérification ne sont pas des champs interchangeables. Les endpoints qui consomment ces champs conservent leurs effets propres.

Provenances historiques : H04:X-06-F-R-F0278.

<a id="contrat-frontiere-149"></a>
**Complément local documenté.** Les tests de l’état du rapport et du miroir de triage explicitent des champs différents. Les suppressions du store restent reconnues comme des tests de cycle, sans étendre le crédit au handler de preuve.

Provenances historiques : H04:X-06-F-R-F0279.

<a id="contrat-frontiere-150"></a>
**Contrat d’interface et transfert.** Coût, santé et stratégies de reprise du fournisseur portent des unités de modèle ou de run. Les compteurs de schémas ou d’appels au handler ont leur propre instrumentation. Une tentative de modèle n’est pas assimilable à l’invocation d’un outil.

Provenances historiques : H04:X-06-F-R-F0303, H04:X-06-F-R-F0306, H04:X-06-F-R-F0307, H04:X-06-F-R-F0308, H04:X-06-F-R-F0367, H04:X-06-F-R-F0744, H04:X-06-F-R-F0745, H04:X-06-F-R-F0761, H04:X-06-Q-R-L-L031, H04:X-06-Q-R-L-L033.

<a id="contrat-frontiere-151"></a>
**Contrat d’interface et transfert.** Le DDL introduit un index de scope partiel. Il n’ajoute pas de type d’outil ni de nouvelle sémantique de dénominateur. La formule et la sélection locale sont établies au point consommateur.

Provenances historiques : H04:X-06-F-R-F0314.

<a id="contrat-frontiere-152"></a>
**Contrat d’interface et transfert.** La migration qui fixe l’état du rapport modifie un résultat visible. Le niveau d’exploitation et le versionnement du rapport comme contrats locaux sont rapprochés. Le cycle de migration reste à 10. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0318.

<a id="contrat-frontiere-153"></a>
**Contrat d’interface et transfert.** Schémas de télémétrie, d’indexation et de configuration du modèle appartiennent à leurs producteurs d’activité. Ils ne mesurent pas directement l’appel ou l’effet d’un CoreTool. La capture spécifique de schéma garde son oracle en 06.

Provenances historiques : H04:X-06-F-R-F0320.

<a id="contrat-frontiere-154"></a>
**Contrat d’interface et transfert.** La migration de provenance historique change le sens des preuves acceptables en lecture. La compatibilité des anciennes écritures demeure dans le contrat de lecture de 06 et le modèle d’autorité reste en 05. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0328.

<a id="contrat-frontiere-155"></a>
**Complément local documenté.** Lorsqu’une archive historique ne contient que le compteur de skills, le registre d’agrégats récupère ce compteur sans reconstruire les identités d’agents ni la date. La circulation des paquets d’archive demeure séparée.

Provenances historiques : H04:X-06-F-R-F0350.

<a id="contrat-frontiere-156"></a>
**Rattachement.** Le store rattache le compte à une tâche. [La lecture agent et la projection opérateur ont des conditions de confidentialité distinctes](#outil-list-task-credentials). [La mutation n’expose pas à nouveau la valeur sensible dans son résultat](#outil-save-task-credential). Ce lien local ne confère aucun droit d’accès. Autorité et confidentialité en 09.

Provenances historiques : H04:X-06-F-R-F0363, H04:X-06-F-R-F0846, H04:X-06-Q-R-L-L046.

<a id="contrat-frontiere-157"></a>
**Contrat d’interface et transfert.** L’oracle borne l’admission de sources à la création avant transaction. La sélection des sources directes par les outils reste en 06 et s’appuie sur les clauses de lecture et les pages.

Provenances historiques : H04:X-06-F-R-F0375.

<a id="contrat-frontiere-158"></a>
**Contrat d’interface et transfert.** La fixture des deux mises à jour disjointes vérifie la persistance du gabarit. Le crédit se limite à cette assertion. La politique de contrôle de tâche reste en 04/09. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0377.

<a id="contrat-frontiere-159"></a>
**db/tools_secrets_test.go.** Exec custom chiffré, lecture par 3 getters, nonce frais, exec vide {}, réservé refusé, ciphertext étranger erreur; system non scellé, backfill stable, clés absente/mauvaise refusées. Écriture et modification protègent la configuration non vide et rafraîchissent le nonce. La fixture vérifie le rejet d’un marqueur réservé, l’échec du get et de la liste à clé étrangère, le rattrapage idempotent, les exceptions système/vide et le contrôle de clé au démarrage.

Provenances historiques : H04:X-06-F-R-F0385.

<a id="contrat-frontiere-160"></a>
**Complément local documenté.** Les déclarations d’environnement et la sélection de l’identité de restitution réseau portent sur le montage configuré. Les métadonnées de tâche et le texte du guide ne prouvent pas le transport réellement utilisé.

Provenances historiques : H04:X-06-F-R-F0408.

<a id="contrat-frontiere-161"></a>
**enrich/assessment_identification_test.go.** Fixture HTTP locale, egress profile et legacy UA, observe identité attendue, absence demandes additionnelles après redirection. Assertions statiques et fixtures seulement. Sept variantes HTTP fixture avec DB morte: identité tag/base/unconfigured, priorité tagged vs legacy profile, fallback legacy untagged, redirect sans follow, origine hors liste sans tag. Assertion sur path et UA reçu, aucun appel supplémentaire. Ne prouve pas persistance/enrich DNS ou classification target. L’oracle HTTP local compare la requête reçue et l’identité attendue selon contexte, origine et branche de compatibilité. Il exige l’absence d’une requête supplémentaire à la redirection.

Provenances historiques : H04:X-06-F-R-F0433.

<a id="contrat-frontiere-162"></a>
**enrich/coverage_test.go.** Index complet des noms visibles; assertions visibles titres/host/uniq/IDs, job attendu, timeout client et ErrUseLastResponse. Les variantes DB/moteur, queue et réseau ne sont pas encore toutes lues au niveau assertion. Les prédicats observent la taille du canal après mise en file et après tentative surnuméraire.

Provenances historiques : H04:X-06-F-R-F0434.

<a id="contrat-frontiere-163"></a>
**Contrat local concordant.** Le client d’enrichissement et le wrapper d’appel d’outil ont des contrôles de transport distincts. La première réponse peut être projetée sans suivre de redirection.

Provenances historiques : H04:X-06-F-R-F0435.

<a id="contrat-frontiere-164"></a>
**Contrat d’interface et transfert.** Le fichier prépare l’environnement de la fixture. La preuve du dispatcher et du résultat se trouve dans les assertions qui utilisent ce harnais. L4 NA pour ce rôle de support. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0436.

<a id="contrat-frontiere-165"></a>
**Contrat local concordant.** Les lots et leur acquittement logique étaient déjà décrits. L’absence de lien entre génération de session et callback asynchrone laisse possible une attribution tardive à la nouvelle session, y compris côté compteurs ou réintégration de file.

Provenances historiques : H04:X-06-F-R-F0440.

<a id="contrat-frontiere-166"></a>
**Contrat local concordant.** Le manifeste déclare service worker, action popup et permissions du navigateur. Il établit l’exposition statique de la capacité indépendamment de l’acceptation d’une capture.

Provenances historiques : H04:X-06-F-R-F0441.

<a id="contrat-frontiere-167"></a>
**Contrat local concordant.** Le popup présente les commandes de capture et les compteurs. Le jeton est masqué dans l’affichage mais persiste dans le magasin local d’extension. Le masque et l’état du service worker sont des garanties distinctes.

Provenances historiques : H04:X-06-F-R-F0442, H04:X-06-F-R-F0443.

<a id="contrat-frontiere-168"></a>
**Rattachement.** [Le listing ne suit pas le curseur](#clause-082) et [la projection adapte contenu et état d’erreur](#clause-083). Le client MCP distant garde sa limite d’interopérabilité. Aucune qualification de session de bout en bout.

Provenances historiques : H04:X-06-F-R-F0533.

<a id="contrat-frontiere-169"></a>
**mcphttp/client_sse_test.go.** Fixture serveur SSE, découverte et retour call ; pas conformité générique. Vérifie seuil exact, dépassement et EOF du lecteur de ligne. Fixture endpoints/origine, port par défaut et URL ; pas identité de serveur. Cible refusée non atteinte en fixture ; same-origin autorisé. Pas preuve de tous transports. Réindex des 9 tests: discovery/call, bornage ligne exacte/dépassée/EOF, endpoint relatif et origine, port par défaut, URL invalide, redirects inter-origine refusés et même origine acceptés. L’oracle distingue les endpoints de même origine et hors origine, avec égalité du port effectif. Les variantes couvrent ligne exacte puis trop longue, EOF, normalisation de port, validation de l’URL, origine unique de l’endpoint annoncé et décisions de redirection HTTP. Un compteur vérifie l’absence d’appel pour la redirection externe refusée.

Provenances historiques : H04:X-06-F-R-F0534.

<a id="contrat-frontiere-170"></a>
**mcphttp/client_test.go.** Petit JSON accepté, ID lu ; corps dépassant limite refusé. Payload SSE surdimensionné refusé. Fixture un délai d’une seconde contre délais plus longs/par défaut ; pas mesure de production. Trois versions retournées en fixture, offre initiale toujours version la plus récente ; pas preuve d’un serveur tiers. Erreur reconnue déclenche fallback, erreur sans rapport ne relance pas ; pas couverture de toutes erreurs. Réindex 5 tests: timeout custom/default, versions négociées et headers, fallback limité à rejet de version, caps JSON-RPC/SSE. Serveur factice: call 3s interrompu en <=2s avec timeout1, timeout10/default0 réussissent. Trois versions négociées sans header initialize, header négocié après, une tentative. HTTP400/message protocole et JSON-RPC -32602 fallback deux offres; 401 unrelated non retry. Oversize RPC et SSE refus, petite RPC ID1. Aucune reconnexion après expiration de session ni exécution d'outil tiers démontrée. Le serveur simulé attend une négociation cohérente et la version négociée sur les requêtes suivantes. Les entrées synthétiques exigent le refus de corps JSON et d’événements SSE hors taille. L’oracle attend la coupure de la réponse lente avec délai court et un résultat lorsque le délai est suffisant.

Provenances historiques : H04:X-06-F-R-F0535.

<a id="contrat-frontiere-171"></a>
**Contrat local concordant.** La garde à la résolution de destination et le contrôle d’origine des redirections vérifient des objets distincts du transport. TLS et l’adresse d’appel relèvent de contrôles identifiés séparément. La qualification reste défensive.

Provenances historiques : H04:X-06-F-R-F0536.

<a id="contrat-frontiere-172"></a>
**mcphttp/ssrf_test.go.** Fixtures HTTP et SSE : refus par défaut et opt-out autorisé selon config ; pas couverture réseau exhaustive. Cas metadata/adresses représentées ; ne qualifie pas toutes résolutions possibles. Réindex 3 tests: refus loopback streamable/SSE par défaut, opt-out explicite, classification IP metadata/NAT64. TestMain est setup, non oracle métier. Les deux transports HTTP ont un refus local attendu avec la politique de fixture par défaut. Le changement de politique explicite autorise la fixture Streamable. Une table vérifie séparément le prédicat d’adressage.

Provenances historiques : H04:X-06-F-R-F0537.

<a id="contrat-frontiere-173"></a>
**Contrat d’interface et transfert.** Un retour numérique et une erreur sont deux aspects du contrat de canal. Un acquittement de handler ne démontre ni livraison humaine ni reprise de tâche. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0538.

<a id="contrat-frontiere-174"></a>
**Contrat d’interface et transfert.** La construction du message, ses limites, ses protections et l’envoi parcourent les canaux après mise en file. Le contrat local de report_finding s’arrête à son callback et à la tentative d’événement sous savepoint.

Provenances historiques : H04:X-06-F-R-F0539, H04:X-06-F-R-F0545, H04:X-06-F-R-F0558, H04:X-06-F-R-F0559, H04:X-06-F-R-F0562, H04:X-06-F-R-F0563, H04:X-06-F-R-F0564, H04:X-06-F-R-F0565.

<a id="contrat-frontiere-175"></a>
**Contrat d’interface et transfert.** L’outil de préparation du corpus relève de sa maintenance. La validité du pack et les erreurs effectivement visibles par le consommateur sont traitées dans le contrat local. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0594.

<a id="contrat-frontiere-176"></a>
**Portée locale et différence de périmètre.** La projection de demande, la validation de règle et la décision d’autorité sont distinctes. Les limites de visibilité et les erreurs des demandes sont les clauses 06. La politique de sécurité reste en 09.

Provenances historiques : H04:X-06-F-R-F0619.

<a id="contrat-frontiere-177"></a>
**Contrat local concordant.** La route HTTP et le CoreTool ont deux sources distinctes de task_id. HTTP 200 après décodage peut contenir des erreurs d’item. La provenance API est tentée après succès d’upsert.

Provenances historiques : H04:X-06-F-R-F0620.

<a id="contrat-frontiere-178"></a>
**Complément local documenté.** Les assertions HTTP distinguent défaut de requête et indisponibilité du store, et vérifient le filtre de société. Elles complètent le périmètre d’actifs; le CoreTool conserve son résultat propre.

Provenances historiques : H04:X-06-F-R-F0621.

<a id="contrat-frontiere-179"></a>
**Rattachement.** [currentBuildInfo distingue l’identité injectée de la lecture des métadonnées de build](#clause-303). Complément B de provenance locale, sans crédit de fabrication ou de déploiement.

Provenances historiques : H04:X-06-F-R-F0628.

<a id="contrat-frontiere-180"></a>
**Contrat d’interface et transfert.** L’oracle B couvre l’identité injectée et le cas sans tampon, sans établir le fallback VCS avec tampon.

Provenances historiques : H04:X-06-F-R-F0629.

<a id="contrat-frontiere-181"></a>
**Contrat d’interface et transfert.** Les validations de lot de l’API de triage et de report_state ont un statut opérateur distinct. L’outil d’écriture du rapport et son statut de vérification ont une autre voie.

Provenances historiques : H04:X-06-F-R-F0630.

<a id="contrat-frontiere-182"></a>
**Contrat d’interface et transfert.** La fixture d’intégration de création et de cycle de tâche vérifie le germe d’exploration et ses buts. L’exception de montage et le contrat de décomposition ont leurs assertions spécialisées.

Provenances historiques : H04:X-06-F-R-F0651.

<a id="contrat-frontiere-183"></a>
**Contrat local concordant.** La déclaration shell relève du montage de l’environnement. Les trois autres types ont une adaptation d’objet CoreTool avec leurs schémas. La reconstruction locale d’un objet de paramètres et les autorisations sont distinctes.

Provenances historiques : H04:X-06-F-R-F0655.

<a id="contrat-frontiere-184"></a>
**server/customtool_dial_test.go.** Direct, redirects, transport standard/nonstandard, proxy, endpoint de test opérateur distinct sans demande; nouvelle résolution refusée jusqu'à approbation. Oracle de frontière proxy explicite, pas qualification de sécurité globale. Les cas distinguent transport direct contrôlé, contrôle réappliqué après redirection, transport avec proxy, et endpoint opérateur sans contexte de tâche. Les assertions portent sur le compteur de requêtes, le dialer de fixture et les décisions persistées attendues.

Provenances historiques : H04:X-06-F-R-F0656.

<a id="contrat-frontiere-185"></a>
**server/customtool_test.go.** Schéma vide donne args ; un schéma avec target est préservé ; échappement simple des apostrophes. Vérifie transmission paramètre via stdin/env et scalaire numérique ; skip si python3 absent. Serveur de fixture local : méthode, header et corps interpolés ; retour status 201 et body. Détection interpréteur conditionnelle ; sortie volumineuse inférieure à la borne d’assertion. Rendu et quoting shell, pas de rescannage valeurs, scalaires, schema vide args/non-vide conservé; Python/tempdir, HTTP header/body et capture, corps plafonné. Le test attend une sortie textuelle bornée pour un corps large.

Provenances historiques : H04:X-06-F-R-F0658.

<a id="contrat-frontiere-186"></a>
**Contrat local concordant.** La résolution de privilège distingue désactivation, demande non applicable et absence du défaut. Une dégradation ou erreur de préparation précède la construction d’un objet exécutable.

Provenances historiques : H04:X-06-F-R-F0677, H04:X-06-Q-R-L-L052.

<a id="contrat-frontiere-187"></a>
**Contrat local concordant.** La protection système est appliquée sur le fil appelant lorsque disponible. La variante Unix hors Linux peut retourner une indisponibilité, distincte du chemin qui écarte déjà l’identité par défaut.

Provenances historiques : H04:X-06-F-R-F0678, H04:X-06-F-R-F0680.

<a id="contrat-frontiere-188"></a>
**server/execpriv_nnp_linux_test.go.** Fixture flag NoNewPrivs=1 du thread, injection erreur entraîne refus enterExecutor. Une assertion Linux lit le drapeau du fil, l’autre remplace la primitive par un échec et vérifie la remontée de l’erreur par le setup de l’exécuteur.

Provenances historiques : H04:X-06-F-R-F0679.

<a id="contrat-frontiere-189"></a>
**Contrat local concordant.** Une demande explicite de séparation échoue sur les variantes qui ne disposent pas du mécanisme, tandis qu’un callback à identité nulle et l’environnement hôte conservent leurs voies propres.

Provenances historiques : H04:X-06-F-R-F0681, H04:X-06-Q-R-L-L056.

<a id="contrat-frontiere-190"></a>
**server/execpriv_root_linux_test.go.** Fixture root vérifie identités/exécution via shim, custom, stdio, répertoire script root:gid 0750, pas altération symlink, répertoire Norma 0755, refus fichier/symlink. Les fonctions ultérieures de fichier restent à détailler; root/python nécessaires. Des chemins de fixture distincts observent l’exécuteur Bash, le script personnalisé et l’adaptateur de lancement stdio. Les cas de répertoire Norma distinguent préparation, refus ou préservation selon la présence et les droits. Les projections d’environnement et l’identité des file tools sont vérifiées séparément.

Provenances historiques : H04:X-06-F-R-F0682.

<a id="contrat-frontiere-191"></a>
**server/execpriv_share_race_root_linux_test.go.** Assertions préservation permissions et accès hors répertoire lors de fixture concurrence, refus hardlink, mode/gid externe inchangé. Root nécessaire, non preuve universelle d'absence TOCTOU. Les oracles demandent qu’une modification concurrente du répertoire n’étende pas le partage et que l’alias physique soit refusé avec préservation des métadonnées hors répertoire.

Provenances historiques : H04:X-06-F-R-F0683.

<a id="contrat-frontiere-192"></a>
**server/execpriv_shim_nnp_linux_test.go.** Sous root helper process, programme exec hérite flag1, helper doit exec et non retourner; skips conditionnels. Le harnais attend que le processus de fixture après remplacement conserve le drapeau de non-élévation.

Provenances historiques : H04:X-06-F-R-F0684.

<a id="contrat-frontiere-193"></a>
**server/execpriv_test.go.** UID négatif désactive, identité root refus, non-root default degrade mais explicite refuse; wrapper shim et server field; encodage env garde empty/multiline, nom étranger et non terminé refusés, secretEnv filtré seulement. Variantes root/non-root conditionnelles. Les oracles opposent désactivation, identité inadmissible, défaut impossible et demande explicite, puis comparent l’identité configurée, la conservation de la commande et la transformation du lanceur. Ils vérifient aussi des valeurs d’environnement simples et multilignes et le filtrage des noms.

Provenances historiques : H04:X-06-F-R-F0685.

<a id="contrat-frontiere-194"></a>
**Contrat local concordant.** La préparation des ressources temporaires du SDK vérifie ses préconditions avant usage sous séparation. La préparation du script a ses propres effets sur les permissions.

Provenances historiques : H04:X-06-F-R-F0686, H04:X-06-Q-R-L-L053.

<a id="contrat-frontiere-195"></a>
**Complément local documenté.** L’oracle couvre réparation du schéma, persistance de la configuration opérateur et visibilité de record_fact après résolution. C’est une assertion de 06 même si sa suite est portée par 04.

Provenances historiques : H04:X-06-F-R-F0690.

<a id="contrat-frontiere-196"></a>
**Contrat local concordant.** L’export associe rapports, manifeste, représentation HTTP et octets par liaison. Une erreur de construction ou de relecture invalide la génération du fichier. Cette projection reste distincte de l’outil d’aperçu.

Provenances historiques : H04:X-06-F-R-F0695.

<a id="contrat-frontiere-197"></a>
**server/mcp_health_test.go.** État initial vide, échec et motif enregistrés, succès efface le motif. Initial inconnu, échec -> false+raison, succès -> true+effacement erreur. Ligne neuve LastConnect* nil, UpdateMCPHealth false avec raison puis true et erreur effacée. Test des opérations DB directes, pas tentative réseau ni vérification timestamp avancé à chaque connexion; commentaire de couverture plus large que les assertions. Fixture PG. Le test attend un état absent, un motif d’échec consigné et son effacement après succès. La fixture appelle les écritures de santé et vérifie l’état initial inconnu, une erreur enregistrée puis son effacement après succès.

Provenances historiques : H04:X-06-F-R-F0758.

<a id="contrat-frontiere-198"></a>
**Contrat local concordant.** La découverte de gestion ferme le client connecté. L’échec conserve le cache antérieur. Le démarrage vise les serveurs activés sans cache. La santé positive précédant l’écriture du cache ne garantit pas sa mise à jour.

Provenances historiques : H04:X-06-F-R-F0759.

<a id="contrat-frontiere-199"></a>
**Complément local documenté.** L’oracle HTTP de création et de liaison de visibilité MCP couvre la présentation des relations sur les deux côtés. L’initialisation et la découvrabilité de session demeurent distinctes.

Provenances historiques : H04:X-06-F-R-F0760.

<a id="contrat-frontiere-200"></a>
**Complément local documenté.** Le réglage valide en base a priorité à l’amorçage. Le fallback d’environnement et l’erreur de lecture ont un traitement distinct. La projection de profil ne constitue pas un reçu d’action.

Provenances historiques : H04:X-06-F-R-F0762.

<a id="contrat-frontiere-201"></a>
**Complément local documenté.** Le test borne la priorité du réglage sur le fallback, la validation HTTP et l’absence de remise à zéro des compteurs à la simple lecture. Il ne qualifie aucune limitation réseau.

Provenances historiques : H04:X-06-F-R-F0763.

<a id="contrat-frontiere-202"></a>
**Contrat d’interface et transfert.** Le rapport HTTP compte les actifs propres à la tâche. Cette assertion ne doit pas servir de crédit au périmètre héritant des sources ou au dénominateur des outils de couverture.

Provenances historiques : H04:X-06-F-R-F0778, H04:X-06-Q-R-L-L070.

<a id="contrat-frontiere-203"></a>
**Complément local documenté.** Les préconditions de tâche et d’identifiants expliquent les refus et les portées utilisées par les lecteurs et wrappers. Les écritures transactionnelles de création ou d’association gardent leur portée de store dans 05.

Provenances historiques : H04:X-06-F-R-F0841.

<a id="contrat-frontiere-204"></a>
**server/task_credentials_test.go.** Flux HTTP : username manquant 400, deux credentials créés, API masque password présent mais garde vide, enregistrement agent met à jour en place avec source agent, ajout/suppression, delete credential d'autre tâche 404. Données de fixture uniquement. La fixture vérifie rejet HTTP si utilisateur vide, liste opérateur masquée avec un secret vide conservé, mise à jour en place avec source agent via le store, ajout et suppression opérateur et 404 sur un identifiant absent.

Provenances historiques : H04:X-06-F-R-F0847.

<a id="contrat-frontiere-205"></a>
**server/tools_secrets_api_test.go.** Refus update/test si destination changée, compteur serveur et persistance inchangés ; condition PG. Fixtures keep/replace/clear/refusal et executor ; ne garantit pas tous emplacements de secrets. Cas de maintien/refus par outil plateforme ; distinct des routes HTTP. Réindex 3 tests: changement destination/type et placeholder refusés sans écriture ni sortie de secret, masque au GET, replace/keep/clear, création sans valeur existante refusée, test endpoint et plateforme. Les oracles imposent le refus de réutiliser une valeur masquée après modification de la destination ou du type, le maintien en base du précédent état et zéro requête au serveur de fixture. La fixture rejette le masque à la création et garde la valeur du store lors d’une modification valide avec masque. Elle compare la définition effectivement persistée.

Provenances historiques : H04:X-06-F-R-F0873.

<a id="contrat-frontiere-206"></a>
**server/tools_wire_test.go.** Avec DB conditionnelle et domainReg nil : l’outil non lié est exclu et les changements de schéma/description sont visibles. Bash passe sans décoration, planner sans record_fact non lié, description/default modifiés; heal conserve description/bindings/enabled et idempotent. PG conditionnel, domainReg nil et shell disabled; worker record_fact, planner absent, Bash desc unchanged, override desc et confidence.default nested dans InputSchema. Ne teste PAS injection du default nested dans handler. Heal cible exacte retire required blanc, garde reste, timestamp idem au second, contrôles autres rows non modifiées. Le cas observe seed de record_fact, Bash transmis, filtrage par liaison et schéma décoré. La fixture PostgreSQL compare required supprimé avec type et propriétés maintenus, description, agents et activation préservés, aucune modification à la relance ni sur les deux clés témoins.

Provenances historiques : H04:X-06-F-R-F0874.

<a id="contrat-frontiere-207"></a>
**Contrat local concordant.** Le serveur sélectionne une représentation puis son validateur. Les plages, HEAD et revalidation sont déléguées au serveur de contenu. L’immuabilité s’applique au préfixe versionné.

Provenances historiques : H04:X-06-F-R-F0899.

<a id="contrat-frontiere-208"></a>
**Contrat d’interface et transfert.** Les variantes de représentation et de cache sont assertées à la frontière de distribution des ressources. Les fonctions présentées dans une image réellement installée restent une qualification distincte. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0900.

<a id="contrat-frontiere-209"></a>
**Contrat d’interface et transfert.** Le tag de build conditionne l’intégration de l’artefact Web. L’activation de la distribution reste une qualification distincte.

Provenances historiques : H04:X-06-F-R-F0901.

<a id="contrat-frontiere-210"></a>
**Contrat d’interface et transfert.** Les assertions bornent les en-têtes servis par variante de ressource et de raccordement de confiance. Elles gardent leur portée locale dans 06, la qualification de la frontière réseau relève de 09. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0902.

<a id="contrat-frontiere-211"></a>
**Contrat d’interface et transfert.** La variante sans interface embarquée a un stub qui répond 404. La présence de l’API du backend se juge à ses propres interfaces. Ce cas explique une disponibilité Web différente à sources identiques. Le transfert historique conserve son origine et ne couvre que cette frontière technique.

Provenances historiques : H04:X-06-F-R-F0903.

<a id="contrat-frontiere-212"></a>
**Complément local documenté.** Le transfert d’archives garde sa portée en 10. Les identités et la provenance de capture reprises par les vues locales, ainsi que la préférence de la ligne actuelle quand elle existe, justifient un complément 06.

Provenances historiques : H04:X-06-F-R-F0950.

<a id="contrat-frontiere-213"></a>
**Complément local documenté.** Les oracles portant reprise de traces et conservation de la provenance de réécriture contribuent à la lecture des preuves historiques. Le transport des paquets et le déroulement du journal d’archives gardent leur portée 10.

Provenances historiques : H04:X-06-F-R-F0951.

<a id="contrat-frontiere-214"></a>
**Contrat d’interface et transfert.** Les permissions et leur correction concernent la protection au repos des blobs ou de la CA. Les contrats d’accès au corps d’échange, de vérification et de restitution dans 06 sont établis séparément.

Provenances historiques : H04:X-06-F-R-F0952, H04:X-06-F-R-F0954.

<a id="contrat-frontiere-215"></a>
**traffic/blobrange_test.go.** TestClampBlobRange table de bornes : compare offset, longueur, flag empty attendus. Variantes exactes à inventorier dans la lecture complète. Les prédicats couvrent offsets négatifs et en fin, taille vide, longueur nulle et grande valeur sans dépassement arithmétique.

Provenances historiques : H04:X-06-F-R-F0953.

<a id="contrat-frontiere-216"></a>
**Contrat local concordant.** Le décodage et l’indexation produisent une vue bornée du corps, avec des branches propres à l’encodage et à l’erreur. L’écart de L3 ne qualifie pas une fidélité octet à octet de la restitution.

Provenances historiques : H04:X-06-F-R-F0955.

<a id="contrat-frontiere-217"></a>
**traffic/encoding_test.go.** Recherche du texte compressé, variantes d'encodage, borne de décodage, gzip tronqué indexé, type binaire ignoré, restitution décodée, checksum gzip invalide conserve le texte décodé. Différent du vérificateur de preuve qui refuse certains corps incomplets. La fixture exige la borne décompressée exacte et, dans un autre test, qu’un corps tronqué fournisse encore un résultat de recherche.

Provenances historiques : H04:X-06-F-R-F0956.

<a id="contrat-frontiere-218"></a>
**Contrat local concordant.** Le lecteur d’échanges différencie store en panne et absence, vérifie l’annulation par identité et expose au callback des corps de plusieurs dispositions. Le store de preuve ajoute sa propre copie et ses contrôles.

Provenances historiques : H04:X-06-F-R-F0957.

<a id="contrat-frontiere-219"></a>
**traffic/evidence_search_test.go.** TestResponseContaining : match réponse avec ID, pas de match côté requête, hors fenêtre, absent et store nil. Corroboration par recherche et non preuve de causalité. La recherche de fixture distingue contenu de réponse, contenu de requête, fenêtre temporelle et réponse négative, y compris sans store.

Provenances historiques : H04:X-06-F-R-F0958.

<a id="contrat-frontiere-220"></a>
**Rattachement.** [La validation du trafic externe et le stockage des corps précèdent, selon branche, l’écriture des lignes](#clause-151). Le corps peut subsister après l’échec SQL. Durabilité et cycle restent en 10.

Provenances historiques : H04:X-06-F-R-F0959.

<a id="contrat-frontiere-221"></a>
**traffic/external_test.go.** RecordExternal fixture deux entrées, filtre une ligne, FTS corps spill, entrées invalides refusées et compteur nul. Voie externe distincte d'un HAR et d'une capture directe. Une requête simple et un grand corps doivent être retrouvables via la pagination et le texte du corps externalisé. Les variantes d’URL, méthode et en-têtes invalides doivent produire une erreur avec un compteur final nul.

Provenances historiques : H04:X-06-F-R-F0960.

<a id="contrat-frontiere-222"></a>
**Contrat local concordant.** La recherche peut revenir avant rattrapage. done mesure une tentative, et la fermeture conserve le reste des entrées en pending. L’indexation et l’effet d’entrée gardent leurs propres erreurs.

Provenances historiques : H04:X-06-F-R-F0961.

<a id="contrat-frontiere-223"></a>
**Complément local documenté.** La fixture établit les conditions d’observation de recherche récente, la suppression avant indexation et la reprise de pending. Le compteur de file et la recherche restent deux interfaces.

Provenances historiques : H04:X-06-F-R-F0962.

<a id="contrat-frontiere-224"></a>
**Rattachement.** [Le lecteur HAR vérifie enveloppe et entrées, borne le lot et traite doublons et dépassements séparément](#clause-148). [La transaction et les effets sur les corps ont des limites distinctes](#clause-150). Réemploi des prédicats décrits, qualification de données en 11.

Provenances historiques : H04:X-06-F-R-F0963.

<a id="contrat-frontiere-225"></a>
**traffic/har_test.go.** Import 4 puis réimport 4 skipped, pas rewrite, FTS inline/blob, spill et blob_refs, export 4, pas IP inventée; variantes filtre/limite/cookie/userinfo indexées, assertions exhaustives non restituées. Le cas distingue deux importés, un ignoré et trois échecs, puis vérifie la limite d’entrées et un lot tronqué par octets décodés. Le cas impose quatre entrées importées, quatre doublons au réimport et aucun enregistrement de règle de réécriture. Deux échanges de contenu identique avec IDs distincts doivent survivre à l’aller-retour, puis être ignorés à la réimportation. La fixture contrôle la borne du corps brut avant base64, les en-têtes synthétisés seulement si absents, le formulaire projeté et l’absence de userinfo jusque dans les erreurs, le FTS et l’export.

Provenances historiques : H04:X-06-F-R-F0964.

<a id="contrat-frontiere-226"></a>
**Portée locale et différence de périmètre.** Compilation, restrictions de langage et limites de ressources appartiennent aux garde-fous du moteur de transformation. Le contrat 06 retient uniquement l’effet des transformations sur la provenance et la restitution.

Provenances historiques : H04:X-06-F-R-F0965, H04:X-06-F-R-F0966, H04:X-06-F-R-F0967, H04:X-06-F-R-F0968.

<a id="contrat-frontiere-227"></a>
**Contrat d’interface et transfert.** Le prédicat vérifie la sélection de l’index hôte et temps dans un plan de requête. Le contrat de sélection et les limites de traffic_search restent dans le catalogue. Le plan ne mesure ni latence ni exhaustivité de capture.

Provenances historiques : H04:X-06-F-R-F0969.

<a id="contrat-frontiere-228"></a>
**Complément local documenté.** L’oracle distingue échange absent et résultat de métadonnée muni de son identité. Cette assertion est directement utile à la restitution Traffic.

Provenances historiques : H04:X-06-F-R-F0970.

<a id="contrat-frontiere-229"></a>
**Portée locale et différence de périmètre.** La temporisation est qualifiée comme garde et comptabilité de transport. Les délais et résultats d’outil gardent leur portée. Les détails d’utilisation de la capacité sont exclus du crédit opérationnel.

Provenances historiques : H04:X-06-F-R-F0971, H04:X-06-F-R-F0972.

<a id="contrat-frontiere-230"></a>
**Portée locale et différence de périmètre.** Les tests distinguent la restitution d’un flux brut de la capture HTTP et vérifient des refus avant ouverture. Le crédit 06 porte sur disponibilité opt-in, capture, bornes et erreurs de restitution.

Provenances historiques : H04:X-06-F-R-F0973, H04:X-06-F-R-F0996.

<a id="contrat-frontiere-231"></a>
**Complément local documenté.** Les fixtures distinguent validation de destination de configuration, désactivation de la configuration persistée et projection de l’adresse du proxy. Elles ne démontrent pas un transport vivant dans un déploiement.

Provenances historiques : H04:X-06-F-R-F0974.

<a id="contrat-frontiere-232"></a>
**Portée locale et différence de périmètre.** Les deux types de capture brute portent des unités de provenance distinctes, flux et datagramme. Les métadonnées et limites de leur restitution restent différentes du store de capture HTTP.

Provenances historiques : H04:X-06-F-R-F0975, H04:X-06-F-R-F0976.

<a id="contrat-frontiere-233"></a>
**Contrat d’interface et transfert.** Récupération d’espace et compaction des index portent sur la maintenance du store. Les erreurs et limites de la vue de recherche et de lecture de corps sont traitées par les autres fixtures de restitution.

Provenances historiques : H04:X-06-F-R-F0977.

<a id="contrat-frontiere-234"></a>
**Rattachement.** Le rejeu porte des identités et une restitution propres. [La vue relaie les champs et références de rejeu](#clause-a-13559). Cette projection n’établit aucune nouvelle observation indépendante d’une capture. Réemploi de consommateur sans crédit de capture.

Provenances historiques : H04:X-06-F-R-F0978.

<a id="contrat-frontiere-235"></a>
**Portée locale et différence de périmètre.** Les assertions bornent les protections de corrélation, de provenance et de nettoyage du rejeu. Le crédit d’observation d’une capture réimportée ou transformée reste distinct de l’observation réseau indépendante.

Provenances historiques : H04:X-06-F-R-F0979, H04:X-06-F-R-F0980, H04:X-06-F-R-F0981.

<a id="contrat-frontiere-236"></a>
**Portée locale et différence de périmètre.** Le moteur et les fixtures de validation encadrent la transformation. 06 retient les restrictions, les retours d’erreur et la distinction entre original et restitution. Les tests de petits prédicats ne remplacent pas le contrat de trace aval.

Provenances historiques : H04:X-06-F-R-F0982, H04:X-06-F-R-F0983, H04:X-06-F-R-F0984, H04:X-06-F-R-F0985, H04:X-06-F-R-F0986, H04:X-06-F-R-F0987, H04:X-06-F-R-F0988.

<a id="contrat-frontiere-237"></a>
**Complément local documenté.** Une transformation et sa trace sont des effets distincts. Les fixtures de flux comprennent le rollback sur échec de trace, l’état d’origine et la conservation ciblée de métadonnées. Le crédit reste celui de la provenance et de la restitution.

Provenances historiques : H04:X-06-F-R-F0989, H04:X-06-F-R-F0990, H04:X-06-F-R-F0991, H04:X-06-F-R-F0992, H04:X-06-F-R-F0993.

<a id="contrat-frontiere-238"></a>
**Portée locale et différence de périmètre.** Le crédit local porte sur l’exposition conditionnelle des interfaces de capture, les limites d’enregistrement, les refus et les différences de plateforme. Les types de traces de flux brut restent distincts des échanges HTTP.

Provenances historiques : H04:X-06-F-R-F0994, H04:X-06-F-R-F0997, H04:X-06-F-R-F0998, H04:X-06-F-R-F1005, H04:X-06-F-R-F1006, H04:X-06-F-R-F1007, H04:X-06-F-R-F1008, H04:X-06-F-R-F1009.

<a id="contrat-frontiere-239"></a>
**Portée locale et différence de périmètre.** La fixture distingue refus d’accès et branche locale autorisée du transport brut. Elle borne uniquement la condition de refus testée, sans qualifier l’isolation du réseau.

Provenances historiques : H04:X-06-F-R-F0995.

<a id="contrat-frontiere-240"></a>
**Contrat local concordant.** Deux décomptes sont produits avant pagination, avec et sans marqueurs. Le filtre de direction conserve meta. Les bornes du store et du CoreTool restent distinctes, et la vue Web a sa propre logique d’affichage.

Provenances historiques : H04:X-06-F-R-F0999.

<a id="contrat-frontiere-241"></a>
**traffic/stream_direction_test.go.** 6 messages au total, 3 par sens, ordre et pagination, sens inconnu refusé, ligne meta conservée, compte de messages distinct du total; outil normalise casse et espaces, résultat vide possible. Le test vérifie marqueur conservé dans la vue filtrée, totaux distincts messages et lignes, page vide et séquence conservée. Le caller de fixture distingue sélection directionnelle, casse normalisée, valeur invalide, absence de résultat et total projeté.

Provenances historiques : H04:X-06-F-R-F1000.

<a id="contrat-frontiere-242"></a>
**Complément local documenté.** Les fixtures de capture lues bornent direction, marqueur et coupe de charge utile au store. La page et le compte affiché ont leurs assertions client propres.

Provenances historiques : H04:X-06-F-R-F1001.

<a id="contrat-frontiere-243"></a>
**Rattachement.** [La fermeture de l’index attend le job actif et conserve la file restante selon le store](#clause-310). Réemploi de cette clause locale sous ses propres preuves. Ordre global d’arrêt, ressources de la voie Traffic et persistance complète relèvent de 10, sans nouveau crédit.

Provenances historiques : H04:X-06-F-R-F1002.

<a id="contrat-frontiere-244"></a>
**Complément local documenté.** La fixture couvre préfixes, enveloppe store, plein texte et grandes pièces externalisées. La présence d’un corps indexé ne suffit pas à démontrer sa fidélité d’export ou sa persistance hors capture.

Provenances historiques : H04:X-06-F-R-F1003.

<a id="contrat-frontiere-245"></a>
**Complément local documenté.** Les assertions établissent les projections de métadonnées et certains échecs de suppression avec rollback. Pour les outils qui relisent, l’identité et les corps suivent des contrats distincts.

Provenances historiques : H04:X-06-F-R-F1004.

<a id="contrat-frontiere-246"></a>
**Complément local documenté.** L’ouverture de l’ancienne disposition vérifie lecture et recherche de captures historiques. Ce résultat porte sur la continuité de restitution locale, séparément de la compatibilité générale lors d’un downgrade.

Provenances historiques : H04:X-06-F-R-F1010.

<a id="contrat-frontiere-247"></a>
**Complément local documenté.** Le contrôle d’admission et la création persistée précèdent le lancement demandé. Les relations auxiliaires et la présence de la tâche ne démontrent pas un run effectué.

Provenances historiques : H04:X-06-M-R-CTR-02.

<a id="contrat-frontiere-248"></a>
**Complément local documenté.** Le cadrage de données et la capture d’une requête observée ne convertissent pas la sortie en provenance corroborée ou en autorisation. La session latérale conserve ses prédicats indépendants.

Provenances historiques : H04:X-06-M-R-CTR-27.

<a id="contrat-frontiere-249"></a>
**Contrat d’interface et transfert.** Les tests de gestion de clé et d’initialisation vérifient l’autorité d’authentification de l’hôte. La responsabilité locale des outils dépendants d’une identité reste qualifiée sur leur propre point de contrôle.

Provenances historiques : H04:X-06-Q-R-L-L045.

<a id="contrat-frontiere-250"></a>
**Portée locale et différence de périmètre.** Le montage des ressources et le démarrage conservent les refus et leurs conditions de disponibilité par plateforme. La sonde locale n’établit pas à elle seule l’isolation de chaque appel.

Provenances historiques : H04:X-06-Q-R-L-L048, H04:X-06-Q-R-L-L049.

<a id="contrat-frontiere-251"></a>
**Portée locale et différence de périmètre.** Les fixtures testent les refus et les sondes d’isolation du montage. Leur crédit est conditionnel aux variantes et dépendances de test. L’étanchéité générale demeure une responsabilité de 09.

Provenances historiques : H04:X-06-Q-R-L-L050, H04:X-06-Q-R-L-L051.

<a id="contrat-frontiere-252"></a>
**Contrat local concordant.** L’identité de fichier sous Linux est installée et vérifiée sur le fil exécutant le callback. Un défaut de configuration empêche l’entrée. Cette preuve ne s’étend pas à d’autres fils ou processus.

Provenances historiques : H04:X-06-Q-R-L-L055.

<a id="contrat-frontiere-253"></a>
**Contrat d’interface et transfert.** La décision sur la messagerie externe relève de son adaptateur. La demande opérateur, sa persistance possible et l’admission d’un message au worker conservent leurs effets locaux en 06.

Provenances historiques : H04:X-06-Q-R-L-L064.

<a id="contrat-frontiere-254"></a>
**Contrat d’interface et transfert.** Le test du retour de décision dans un canal de chat est distinct du contrôle de pause et de l’admission du message dans une intention. Les deux parcours ont leurs propres garanties.

Provenances historiques : H04:X-06-Q-R-L-L065.

<a id="contrat-frontiere-255"></a>
**Contrat d’interface et transfert.** Le résultat de tâche et sa carte HTTP assemblent des données de cycle. Le verdict rendu par un handler de preuve et la persistance du lien ou de l’état ne découlent pas de cette projection.

Provenances historiques : H04:X-06-Q-R-L-L074, H04:X-06-Q-R-L-L075.

<a id="contrat-frontiere-256"></a>
**Rattachement.** [Le registre held dépend de la présence d’un appui accepté](#outil-record-capability). [L’hypothèse a ses validations d’état](#outil-upsert-hypothesis), [le but son prédicat de preuve](#outil-prove-goal) et [la couverture ses propres effets partiels](#outil-record-coverage). Les projections ne confèrent aucune autorité d’action.

Provenances historiques : H04:X-06-Q-R-RES-B07.

<a id="contrat-frontiere-257"></a>
**Complément local documenté.** L’admission côté API ne démontre ni l’écriture durable d’activité ni la fin du run. Les réponses et le cycle détaché sont rattachés par leurs propres résultats et erreurs.

Provenances historiques : H04:X-06-Q-RB-R-A-X-31.

<a id="contrats-support"></a>
### Branches complémentaires à la jonction des responsabilités

<a id="support-norma-contrats"></a>
**Processus, supervision et fermeture.** Le terminal interactif dépend du filtre de rôle, des options et du gestionnaire. Les compositions Auto et MainAgent sont écartées dans le montage conditionnel lu. Un échec de lecture peut court-circuiter ce montage. L’arrêt du serveur hôte transmet la cause AbortShutdown puis applique les attentes locales de fermeture. Les attentes HTTP et moteur sont respectivement de 10 et 15 secondes sur la voie lue. Le Manager ignore l’erreur Traffic.Close et retourne celle du store PG. Le join du listener Traffic et le drainage de toutes les tâches d’enrichissement ne sont pas établis. La question auxiliaire prépare une requête de résumé avec bornes et écarte les réponses proposant des appels. [A06-RV0039](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/cmd/artex/main.go#L216-L314) · [A06-RV0186](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L480-L535) · [A06-RV0187](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L990-L998) · [A06-RV0214](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/sidequestion/context.go#L85-L131)

<a id="support-custom-contrats"></a>
**Exécuteurs typés, paramètres et erreurs.** La définition shell enrichit la description si la primitive correspondante existe. Les trois types appelables possèdent des validations propres. La voie command prépare ses paramètres puis délègue à la primitive de processus sans second dispatch de modèle. Le retour script peut porter un code de sortie ou un délai dépassé dans le texte sans erreur Go. Les erreurs de préparation se distinguent de cette voie. Pour HTTP, statut, corps lu et indicateur d’erreur d’outil répondent à des conventions distinctes. Les circuits de transport direct, de proxy et de régulation n’ont pas les mêmes propriétés. 

<a id="support-metier-contrats"></a>
**Contextes de tâche, configuration et suivi aval.** Les routes opérateur de comptes et leur masque ont un contrat différent de la surface agent, avec attribution et contrôles propres. Les contrôles global et local d’actifs sont effectués avant l’écriture et leurs erreurs de chargement affectent le résultat. Le scope de couverture a une autorité distincte. La création HTTP de tâche, l’ajout de comptes via cette route et le constructeur de tâche outil suivent des séquences différentes. L’admission d’intention valide ses ancres visibles puis crée le nœud, et certaines erreurs sur les liens postérieurs restent best effort. Le parent et la demande de lancement ont leurs propres étapes. Le signal de contrôle et la consommation de la file de pilotage restent distincts. Les deux clés de retest portent la conversation et séparent lecture du snapshot, résultat préparé et conclusion de fin. [A06-RV0123](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L487-L493)

<a id="support-traffic-contrats"></a>
**Conservation, transformation et représentation Traffic.** RecordExternal reçoit méthode et en-têtes validés. Un statut zéro est projeté en 200. Une insertion crée son identité par temps et compteur, sans clé de relecture d’origine. La préparation des corps précède la transaction de métadonnées et d’index. Pour le lot d’extension, plus de 50 éléments ou un lot vide sont refusés. Les corps sont tronqués avec indication de limite et la réponse conserve ingested et failed, sans identité de chaque item. La file cliente retire au plus 10 éléments lors d’un flush et la réinsertion après erreur est bornée à 200 à ce point. Après perte d’une réponse HTTP, le rejeu peut enregistrer de nouveaux échanges. Arrêt et détachement restent distincts de la fin des callbacks. Les flux TCP et datagrammes UDP ont d’autres modèles, avec références de bodies et ordre d’écriture propres. La simulation opérateur de la transformation et le rendu de trace se distinguent du rejeu et d’un envoi réseau. [A06-RV0176](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/external.go#L28-L120) · [A06-RV0177](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/traffic_ingest.go#L14-L61) · [A06-RV0180](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/extension/background.js#L69-L170) · [A06-RV0181](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/extension/background.js#L172-L211)

<a id="support-ingestion-contrats"></a>
**Bornes d’import et file d’indexation.** HAR vérifie le document, la version, le journal, les entrées et le contenu résiduel avant écriture. Un nombre d’entrées excessif est un refus global. Le plafond de corps porte sur le traitement des entrées décodées, avec débit seulement lors d’une insertion réussie. Enrichissement et upsert initial sont deux résultats. L’admission en file est best effort, avec rejet lorsque le canal est saturé et ignorance possible par cooldown. Le contexte d’identité HTTP concerne les origines et conditions lues. L’attente FTS compte la fin des tentatives, y compris les échecs indexés ou journalisés. Une entrée pending peut être reprise lors d’une réouverture et la fermeture du worker ne vidange pas nécessairement le backlog. [A06-RV0175](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/har.go#L190-L390) · [A06-RV0178](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L131-L182) · [A06-RV0179](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/fts_queue.go#L43-L168)

<a id="support-mcp-transport"></a>
**Nom, délai de connexion et propriété des clients.** La composition du nom MCP concatène serveur et nom sans échappement à cette étape. L’injectivité et l’identité stable à travers modification ne sont pas établies. La négociation, la corrélation et la santé ont des autorités distinctes. En SSE historique, la préparation du flux a son propre contexte, le verrou est acquis avant le select d’annulation et l’attente porte sur la réponse, l’erreur de flux ou l’annulation de l’appel. Le cleanup ferme séquentiellement les clients gardés, révoque les concessions navigateur et notifie AgentDone. Une découverte échouée peut laisser un client à fermer sans publier de schéma. [A06-RV0182](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L171-L345) · [A06-RV0183](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L532-L678) · [A06-RV0184](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L31-L39) · [A06-RV0185](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L98-L226)

<a id="oracles-fiches"></a>
## Oracles statiques cités par les fiches

Les 66 fiches ont été rapprochées des assertions qu’elles citent. Les fiches terminales P1-B ont 62 appuis sur 66 au sens de fiches avec au moins un lien. La référence consolidée en a 63 sur 66 après intégration du cas P2 de pause_task. Ces nombres comptent des fiches avec référence, y compris vers des tests de refus et de montage. Ils ne désignent ni 63 succès de handler ni 63 branches métier qualifiées. Les assertions sont lues en source et L5 reste NE.

| Référence et nature | Prédicat et condition de fixture | Limite de portée |
| --- | --- | --- |
| <a id="oracle-a04-01"></a> [A04-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/insert_assets_test.go#L454-L494) — Refus du handler, panne simulée du chargement des règles | Les oracles ciblent le refus de l’import si la lecture des règles échoue et le masquage du diagnostic détaillé. | Le cas ne couvre pas toutes les autorités d’autorisation de l’hôte. |
| <a id="oracle-a06-01"></a> [A06-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_nil_store_test.go#L41-L68) — Refus du wrapper en contexte manquant ou après panique injectée | Les cas exigent un résultat outil en erreur avec contexte manquant ou panic synthétique. | Refus de wrapper et panique simulée seulement. Aucune observation du digest, de l’effet métier ni de la consommation d’un message de supervision. |
| <a id="oracle-a07-07"></a> [A07-07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool_pg_test.go#L73-L116) — Import et store PostgreSQL, données de fixture et réimport séquentiel | Les assertions exigent deux IP, trois services HTTP, aucun actif issu du PTR ou texte libre, mêmes cardinalités après réimport et refus des chemins de fixture invalides. | PostgreSQL de test et fixture, réingestion séquentielle. |
| <a id="oracle-a07-08"></a> [A07-08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool_pg_test.go#L174-L199) — Import JSON typé et PostgreSQL, trois formats de fixture | Les assertions exigent deux faits par format au premier passage, zéro au second et des cardinalités d’actifs et faits stables. | PostgreSQL de test et trois fixtures. |
| <a id="oracle-a07-09"></a> [A07-09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_tool_pg_test.go#L88-L151) — Split BBOT dans PostgreSQL, sortie d’événements synthétique | Le cas exige un seul actif de scope nul, zéro actif ou scope issu de l’intel ou du texte libre, trois faits third_party_intel et un détail conservé sous forme citée. | PostgreSQL de test et sortie synthétique. Ne couvre pas le réimport répété. |
| <a id="oracle-a08-05"></a> [A08-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/mcp_health_test.go#L22-L50) — Store de santé, transitions écrites par la fixture | Le test attend un état absent, un motif d’échec consigné et son effacement après succès. | Écritures de santé simulées, connexion de production hors preuve. |
| <a id="oracle-b2-a01"></a> [B2-A01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/toolcatalog_test.go#L65-L88) — Seed et lecture du schéma | Le test exige le seed correspondant et vérifie que le tableau Required décodé ne contient aucune valeur vide. | L’absence stricte de la clé vient du constructeur obj. L’oracle accepte aussi un tableau vide ou une liste de valeurs non blanches. |
| <a id="oracle-b2-a02"></a> [B2-A02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/tools_wire_test.go#L115-L200) — Migration/réparation avec PostgreSQL de fixture | La fixture PostgreSQL compare required supprimé avec type et propriétés maintenus, description, agents et activation préservés, aucune modification à la relance ni sur les deux clés témoins. | Oracles DB conditionnés par disponibilité de PostgreSQL, sans fournisseur LLM ni exécution par B. |
| <a id="oracle-b2-a03"></a> [B2-A03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_credentials_test.go#L14-L119) — Routes HTTP et upsert direct du store, identités de fixture | La fixture vérifie rejet HTTP si utilisateur vide, liste opérateur masquée avec un secret vide conservé, mise à jour en place avec source agent via le store, ajout et suppression opérateur et 404 sur un identifiant absent. | La voie agent appelle directement l’upsert dans le test. Le 404 vise un identifiant inexistant. La persistance après échec de création se lit dans le code et le nettoyage du test, sans oracle direct de l’état résiduel. |
| <a id="oracle-b2-a05"></a> [B2-A05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger_test.go#L143-L199) — Seed, handler et rendu avec PostgreSQL de fixture | Un seed recrée la ligne manquante avec system et worker, et conserve l’édition de record_fact. Une autre fixture vérifie un résultat réussi avec missing_evidence et la présence de la lacune dans le rendu planner. | Fixtures PostgreSQL sur des cas choisis. Le résultat ne mesure pas une couverture réalisée ni les attributions de la liste finale. |
| <a id="oracle-b2-a06"></a> [B2-A06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_flag_test.go#L17-L113) — Présélection et écriture de scope, lecture de configuration simulée | Un flag lisible off filtre les deux bases. La lecture en échec conserve les outils et le test vérifie que writeIntentAutoScope écrit dans ce cas seulement. | Le test vise le circuit des cibles d’intent et la présélection, sans inférence sur l’insert d’actifs ou le resolver final. |
| <a id="oracle-b2-a07"></a> [B2-A07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_workflow_test.go#L12-L95) — Assemblage et projection de schéma avec résolveur substitué | Avec un resolver substitué, le passage off/on/off ajuste schémas de preuve y compris imbriqués et notice, et préserve le prompt et la description personnalisés. Le resolver vide ne recrée pas l’outil. | Le test n’exerce pas le contenu du catalogue réel. Les liaisons et le handler de preuve sont couverts séparément. |
| <a id="oracle-b2-a08"></a> [B2-A08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_workflow_test.go#L268-L331) — Assemblage Reporter, store et preuve de capture locale de fixture | Sur capture de fixture, les outils apparaissent, les deux identifiants sont distingués, la liaison augmente la version puis la version liée est réutilisée par l’écriture du rapport. En off la lecture de snapshots et le rapport restent possibles. | L’oracle SQL via trafic local de fixture n’asserte ni la vérité de l’observation ni le comportement de tous les bindings après reset. |
| <a id="oracle-b2-a09"></a> [B2-A09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests_test.go#L162-L223) — Retest par API et conversation avec verdict simulé | Le fournisseur simulé demande les deux outils. Le test cherche l’évidence initiale dans les messages, attend un seul historique completed/inconclusive, vérifie le constat d’origine, l’omission de snapshot dans la liste et le refus d’une réécriture après clôture. | Le fournisseur injecte un verdict de fixture. L’oracle ne reproduit aucun comportement de sécurité sur une cible. |
| <a id="oracle-b2-a10"></a> [B2-A10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests_test.go#L266-L289) — Changement de triage après clôture, verdict simulé | Le fournisseur simulé produit fixed. Le test attend la clôture puis exige un finding fixed dont l’évidence originale est préservée. | Cette assertion ne mesure que le changement d’état à partir d’un verdict simulé. |
| <a id="oracle-b2-a11"></a> [B2-A11](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests_test.go#L291-L332) — Refus d’entrées et de contexte, reseed sur fixture | Entrées HTTP invalides sans création d’état, les deux handlers refusent un contexte sans conversation de retest, l’agent est éditable sans trigger et son prompt personnalisé survit au reseed. | La validation des entrées exerce des cas définis par la fixture. |
| <a id="oracle-b2-a13"></a> [B2-A13](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_confined_test.go#L80-L138) — Ouverture de fichiers temporaires et résultat projeté | La fixture vérifie les refus de configuration de racine et de chemins, puis accepte les formes relative et absolue de la même entrée. Elle exige le même lot projeté et les mêmes compteurs. | L’oracle est local au contrat de lecture et ne vérifie ni identité du biniaire ni application des règles d’upsert. |
| <a id="oracle-b3-a02"></a> [B3-A02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/record_fact_rawinput_test.go#L28-L119) — Propagation RawInput et handler avec fournisseur scripté | L’oracle contrôle la transmission de RawInput vrai et faux dans les wrappers isolés. Dans la chaîne de serveur et harness, il distingue refus sémantique du handler et acceptation de la forme héritée avec une écriture. | La fixture fournisseur est scriptée. Elle ne démontre pas le comportement de tout wrapper ou fournisseur. |
| <a id="oracle-b3-a05"></a> [B3-A05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/spawn_task_company_test.go#L16-L145) — Schéma, refus et liaison société sur données de fixture | Contrôle du champ de schéma, refus de références choisies, puis présence du lien société, du scope dérivé et des projections de liste filtrées. | La fixture se limite aux références et à l’écriture. Elle n’évalue pas l’autorisation d’invocation ni les effets des agents en aval. |
| <a id="oracle-b3-a06"></a> [B3-A06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/stream_direction_test.go#L75-L130) — Store de messages, filtrage et pagination sur fixture | Le test vérifie marqueur conservé dans la vue filtrée, totaux distincts messages et lignes, page vide et séquence conservée. | Le store de fixture ne mesure pas un flux distant et ses pertes. |
| <a id="oracle-b3-a07"></a> [B3-A07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/stream_direction_test.go#L144-L164) — Handler de consultation et store de fixture | Le caller de fixture distingue sélection directionnelle, casse normalisée, valeur invalide, absence de résultat et total projeté. | Ne porte ni sur l’accès par rôle ni sur l’écriture réseau. |
| <a id="oracle-b3-a10"></a> [B3-A10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/mcp_health_test.go#L13-L50) — Store de santé, appels directs et état simulé | La fixture appelle les écritures de santé et vérifie l’état initial inconnu, une erreur enregistrée puis son effacement après succès. | Aucun échange MCP réel n’est supposé par cet oracle de store. |
| <a id="oracle-b3-a12"></a> [B3-A12](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/blobrange_test.go#L8-L35) — Fonction pure de bornage de plage | Les prédicats couvrent offsets négatifs et en fin, taille vide, longueur nulle et grande valeur sans dépassement arithmétique. | Aucun blob réel n’est lu par ce test de fonction pure. |
| <a id="oracle-b3-a14"></a> [B3-A14](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/tools_secrets_api_test.go#L225-L246) — Routes plateforme et définition persistée en fixture | La fixture rejette le masque à la création et garde la valeur du store lors d’une modification valide avec masque. Elle compare la définition effectivement persistée. | Le résultat n’atteste pas l’appel effectif de l’outil. |
| <a id="oracle-b3-a15"></a> [B3-A15](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestrator_tools_test.go#L67-L202) — Composition du serveur et wrappers appelés directement, fournisseur simulé | La fixture compose le vrai serveur et observe les listes Auto, MainAgent et pentest avec options hôtes activées. Elle exerce ensuite la délégation d’objectifs et contraintes et contrôle la tâche de destination. | Fournisseur simulé, jeu de noms sélectionné et appels directs aux wrappers après assemblage. Les hooks d’appel ne sont pas l’oracle testé ici. |
| <a id="oracle-b3-a17"></a> [B3-A17](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/encoding_test.go#L100-L132) — Décompression bornée et projection indexée en fixture | La fixture exige la borne décompressée exacte et, dans un autre test, qu’un corps tronqué fournisse encore un résultat de recherche. | Recherche et fidélité complète du corps sont deux observables. |
| <a id="oracle-b3-a18"></a> [B3-A18](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/enrich_trigger_test.go#L29-L96) — Admission d’enrichissement, faux moteur | L’oracle compare jobs par type et normalisation, contexte transmis au probe, refus des entrées sans identifiant et comportement sans moteur. | Le faux moteur ne qualifie ni réseau ni écritures différées du moteur réel. |
| <a id="oracle-b3-a20"></a> [B3-A20](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_capture_scope_test.go#L152-L228) — Lecture et refus de clôture par handler, PostgreSQL de fixture | La fixture exige que le fait hérité soit visible dans la lecture, puis refusé par le handler de clôture. Un second cas impose le refus pour les marques de preuve anciennes, manquantes ou non résolues et le maintien de l’objectif ouvert. | Le test sépare visibilité et autorité locale. Les autres cas de vérification restent traités par leurs propres oracles. |
| <a id="oracle-b4-a005"></a> [B4-A005](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools_test.go#L14-L58) — Handlers de skill sur répertoire temporaire | Les appels directs avec un répertoire temporaire vérifient la création et le contenu du descripteur, l’erreur métier sur doublon et nom invalide, l’écriture imbriquée et le refus d’un chemin remontant. | Ni DB, ni résolution de bindings, ni rechargement ou invocation de skill. Les scénarios ne couvrent pas les alias de fichiers. |
| <a id="oracle-b4-a006"></a> [B4-A006](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_overview_test.go#L12-L80) — Projection agrégée, budgets et fixture de store PostgreSQL | Le budget global borne le budget par source et la troncature UTF-8 préserve les runes. La projection différencie l’état du nœud du statut de constat et omet un statut absent. Le total actionnable exclut le faux positif que la liste conserve. | Le cas PG observe deux objets de fixture. Il ne valide ni la lignée ni la visibilité intertâches réelle. |
| <a id="oracle-b4-a007"></a> [B4-A007](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/customtool_test.go#L10-L83) — CRUD en store PostgreSQL de fixture | La fixture PG vérifie création d’une ligne non système et différée, inclusion dans la liste, mise à jour simultanée du kind, de la visibilité et des bindings, puis disparition après suppression. | L’exécution et la collision de suppression avec un outil système sont hors de ces assertions. |
| <a id="oracle-b4-a009"></a> [B4-A009](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tools_secrets_test.go#L77-L184) — Enveloppe persistée, fixture de scellement et refus | Écriture et modification protègent la configuration non vide et rafraîchissent le nonce. La fixture vérifie le rejet d’un marqueur réservé, l’échec du get et de la liste à clé étrangère, le rattrapage idempotent, les exceptions système/vide et le contrôle de clé au démarrage. | L’oracle porte sur l’enveloppe, la restitution et le refus. Gestion de clé et démonstration de confidentialité en 09. |
| <a id="oracle-b4-a010"></a> [B4-A010](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability_ledger_test.go#L15-L232) — Ledger, refus et projection avec observation et fournisseur injectés | Le premier cas sépare constat de capacité vérifié par référence, prétention sans référence refusée par prove_goal, capacités held et required de la synthèse, et rejet du gain manquant en mode strict seulement. Le second contrôle la présence des deux projections dans la requête du second tour et deux intentions dont au moins une a une déclaration consumes. | Fournisseur et observation injectés. Le rapprochement de provenance et la planification relèvent de 05 et 04. |
| <a id="oracle-b4-a011"></a> [B4-A011](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis_ledger_test.go#L10-L74) — Handler et projection synthétique d’hypothèse | La clôture est visible dans la synthèse. Une nouvelle intention est rejetée par identifiant explicite ou direction normalisée, puis acceptée avec les deux champs de réouverture et l’hypothèse réapparaît ouverte. | Fixture de la projection et des refus du handler. Politique de construction du graphe en 05. |
| <a id="oracle-b4-a012"></a> [B4-A012](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief_test.go#L81-L163) — Harness, message et concurrence de fixture avec fournisseur simulé | Le brief expose une donnée attendue et figure parmi les outils worker et les seeds. Le harnais distingue concurrence mutante, lecture seule et attente structurée, et vérifie la présence du brief dans le message transmis au faux fournisseur. | La location du verrou et ses garanties relèvent de 09. Aucun modèle réel n’intervient. |
| <a id="oracle-b4-a013"></a> [B4-A013](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/knowledge_tool_test.go#L9-L90) — Handler de consultation de pack, requêtes de fixture | Les cas vérifient une réponse par identifiant et une recherche texte, la borne de résultats distincte du total, les erreurs sur source inconnue, requête vide et JSON invalide, et le marquage read-only du constructeur. | L’oracle ne qualifie ni l’exhaustivité ni la qualité du contenu documentaire de 07. |
| <a id="oracle-b4-a014"></a> [B4-A014](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_assets_test.go#L14-L181) — Schéma, erreurs et écritures de faits dans PostgreSQL de fixture | Les tests comparent les liens réellement demandés à la table d’ancrage, les deux alias au niveau item du schéma, puis l’erreur exploitable avec les IDs manquants et sans fuite d’erreur SQL. Un lot mêlant un ancrage valide et un absent doit donner un ID, un zéro, une erreur indexée et une seule écriture. | Écritures attendues sur PG de fixture. Les politiques d’héritage des ancres relèvent de 05. |
| <a id="oracle-b4-a018"></a> [B4-A018](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool_pg_test.go#L206-L276) — Normalisation et réimport séquentiel, PostgreSQL de fixture | Deux observations httpx qui diffèrent par les informations d’utilisateur de l’URL doivent compter deux événements, une URL, un fait nouveau et un existant. Les autres imports ne multiplient pas l’actif normalisé et les fixtures vérifient l’absence des valeurs interdites dans actifs et faits. | Essais séquentiels attendus sur un store de fixture, sans garantie de purge de secrets dans des champs arbitraires ni de concurrence. |
| <a id="oracle-b4-a019"></a> [B4-A019](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_test.go#L19-L85) — Parseur BBOT et normalisation d’une sortie synthétique | L’oracle distingue deux événements dans le scope et un intel, l’extraction de champs typés et la description conservée comme texte cité. Les champs arbitraires n’alimentent pas le résultat et l’URL d’actif est normalisée sans userinfo. | Il ne valide ni la provenance de l’artefact ni la justesse du classement initial chez le producteur. |
| <a id="oracle-b4-a020"></a> [B4-A020](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/insert_assets_test.go#L117-L498) — Upsert et refus, store et règles de fixture | Vérifie plusieurs adresses sur un sous-domaine, projection des technologies et domaines liés, service non HTTP, lot mixte et stabilité de l’ID au second upsert. Un élément IP invalide est isolé avec son index. Une panne de lecture des règles d’interception refuse sans restituer l’erreur interne. | Les assertions PG et celle du refus local ne mesurent pas la politique de déploiement ni l’atomicité d’un ensemble d’upserts. |
| <a id="oracle-b4-a021"></a> [B4-A021](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets_test.go#L899-L1282) — Store, normalisation et attribution sur jeux de fixture | Les écritures de service et d’endpoint dédupliquent malgré userinfo et distinguent un arobase dans le chemin. Les variantes montrent un ordre stable par ID, le rejet d’un hostname comme IP, le filtrage par appartenance pour IDs et DSL, et le repli global sans tâche. | P de fichier légitime. Les fixtures d’attribution et d’administration patrimoniale relèvent de 05 et 10. |
| <a id="oracle-b4-a022"></a> [B4-A022](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl_limit_test.go#L8-L23) — Parseur de filtre, taille et profondeur de fixture | La borne de profondeur est franchissable jusqu’à la limite exacte et refusée au-delà. Une requête de taille supérieure à la borne est également rejetée. | Le coût d’exécution SQL n’est pas évalué par ces prédicats. |
| <a id="oracle-b4-a023"></a> [B4-A023](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl_not_null_test.go#L13-L110) — Filtre et store dans les périmètres de fixture | Les variantes de négation conservent les actifs sans la valeur recherchée, en cohérence avec le décompte et dans les périmètres des fixtures. Un opérateur interdit est rejeté. | L’outil reçoit les lignes de ce filtre. Les politiques d’accès aux périmètres restent en 09. |
| <a id="oracle-b4-a024"></a> [B4-A024](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl_or_scope_test.go#L13-L133) — Prédicat SQL et fixtures de périmètre société et tâche | L’assertion structurelle porte sur le groupement de la disjonction. Les deux fixtures vérifient que le résultat reste restreint par périmètre de tâche ou de société malgré cette disjonction. | La preuve reste statique et limitée au filtre et aux fixtures. |
| <a id="oracle-b4-a046"></a> [B4-A046](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/ask_operator_test.go#L337-L413) — Projection de l’activité et description, cas de fixture | L’activité garde type, acteur, texte et pièce jointe dans la forme structurée attendue. Sans étiquette ni pièce jointe, le résumé reste seul. Les variantes étiquetées correspondent à l’analyse de fixture, et l’oracle de description vérifie seulement la présence de chaînes. | La qualification de confiance du contenu et du circuit opérateur reste en 09. Aucun ordre issu d’une fixture n’a été exécuté. |
| <a id="oracle-b4-a050"></a> [B4-A050](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_recorder_test.go#L21-L114) — Handler et cohérence d’identités dans le scénario de persistance lu | Le chemin sans capture conserve la preuve non HTTP et déclenche une notification de réussite. Le cas atomique vérifie la correspondance entre identifiant du constat autonome et nœud après le scénario d’écriture. | Le report et sa liaison ont des contrats distincts. La durabilité en cas de panne est en 10. |
| <a id="oracle-b4-a051"></a> [B4-A051](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/discovery_gate_test.go#L34-L142) — Garde de qualité avec artefact et couverture de fixture | Les cas vérifient que les écritures courantes passent, que les prétentions de couverture insuffisantes sont refusées et que les trois surfaces de fixture changent de résultat selon le justificatif de couverture enregistré. | La précondition de présence d’une wordlist est un contrôle documentaire. Aucun crédit de découverte exhaustive ni d’efficacité du producteur. |
| <a id="oracle-b4-a053"></a> [B4-A053](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/fts_queue_test.go#L11-L95) — Recherche dans l’index après écritures et reprise sur fixture | Les trois cas vérifient visibilité textuelle d’une écriture de fixture, absence d’index orphelin et reprise d’un enregistrement pending au redémarrage simulé. | Le retour n’établit pas l’absence de fenêtres d’incomplétude en production ni la durabilité en cas de faute. |
| <a id="oracle-b4-a059"></a> [B4-A059](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources_test.go#L8-L435) — Projections du store, traces et données de lignée de fixture | Les fixtures distinguent trace et activité d’intention terminale, réouverture, source directe, source indirecte, mutation locale et données parentales. Les projections de périmètre, couverture et ancres ont des assertions distinctes. | Projection propre aux données de fixture. Les wrappers qui la citent conservent leurs prédicats de délégation, autorisation et complétude séparés. La lignée globale reste en 05. |
| <a id="oracle-b4-a064"></a> [B4-A064](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic_test.go#L372-L399) — Raccordement planificateur et résultat d’erreur de fixture | Le planificateur de fixture avance le curseur sur un résultat de report_finding marqué en erreur, sans lancer le reporter. | Le test ne déduit rien de la livraison d’une notification ou de l’état du constat. |
| <a id="oracle-b4-a067"></a> [B4-A067](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic_test.go#L149-L244) — Routes, aperçu, export et lecture du snapshot en fixture | Le bind retourne le résumé borné. Les versions ou ordres invalides sont refusés, les previews distinguent binaire et lecture hors borne, et le corps de preuve reste lisible après retrait du trafic d’origine. La fixture vérifie le refus de lecture transversale et les octets et liens du ZIP. | Interfaces et effet local du snapshot. Restauration réelle et conservation en 10. |
| <a id="oracle-b5-a001"></a> [B5-A001](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/lease_status_test.go#L14-L158) — Appels directs aux handlers de bail avec variantes de fixture | Les assertions lisent le résultat sans bail, avec bail actif ou périmé, et garde désactivée. Le cas d’attente après libération lit l’ID du nouveau titulaire, et le cas désactivé attend un acquis de repli. | Appels directs de fixture. Aucun contrôle de la durée réelle, du harnais complet ou des pannes de la garde. |
| <a id="oracle-b5-a002"></a> [B5-A002](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/lease_status_test.go#L160-L197) — Seeds et noms dans les prompts de fixture | Les deux noms doivent figurer dans les bases Planner et Worker et être liés dans les seeds. Des assertions recherchent des noms dans les prompts de fixture. | Le seed et les chaînes de prompt ne constituent ni un appel ni la preuve d’une réservation. |
| <a id="oracle-b5-a003"></a> [B5-A003](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/intercept/stateful_guard_test.go#L300-L363) — Helper de bail et tri sur états de fixture | Le helper est asserté sur libération, délai avec ancien titulaire conservé, péremption, tri, âge et filtre normalisé. | La dernière tentative à l’annulation est lue en production, sans prédicat de test équivalent établi ici. |
| <a id="oracle-b5-a004"></a> [B5-A004](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_hint_degrade_test.go#L28-L221) — Appels et persistance de constats sur fixture | Les fixtures distinguent absence, zéro, ID périmé et nœud de mauvais type. Elles vérifient la conservation du constat, les références explicites permises ou absentes et le diagnostic de dégradation. | Recorder de fixture. Vérification du trafic à la collecte et restauration restent distinctes. |
| <a id="oracle-b5-a005"></a> [B5-A005](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/company_scope_consistency_test.go#L176-L253) — Store de sociétés et scopes de fixture | Les assertions distinguent limite par valeur et absence d’ancienne borne du nombre d’entrées, société absente et panne de store sans attribution erronée à la validation. | Oracle du store Checked, dont le wrapper historique peut ensuite convertir l’erreur système en message de résultat. |
| <a id="oracle-b5-a006"></a> [B5-A006](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic_store_test.go#L418-L544) — Consommateur d’index, entrées de fixture | Des variantes couvrent l’autorité avec ou sans port, les ports par défaut, le filtre exact et insensible à la casse et les erreurs de normalisation. Les fixtures comparent les populations de résultats. | Test du consommateur d’index. Aucun crédit de fidélité de collecte ni de transport réseau. |
| <a id="oracle-b5-a007"></a> [B5-A007](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/traffic_get_description_test.go#L13-L44) — Migration de descriptions du catalogue | L’oracle compare le traitement d’une ancienne description et la préservation d’une version personnalisée lors de la mise à niveau. | Assertion de catalogue. Aucune lecture de corps via traffic_get dans ce test. |
| <a id="oracle-b5-a008"></a> [B5-A008](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope_company_expansion_test.go#L11-L55) — Store de scope associé à la société de fixture | Une fixture rattache à une tâche un scope déjà couvert par sa société. L’assertion contrôle que le résultat du store n’annonce pas une expansion nouvelle. | Le test ne couvre pas toute décision de périmètre ni le lot du handler. |
| <a id="oracle-b5-a009"></a> [B5-A009](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/fact_source_schema_test.go#L17-L104) — Migration et projection du schéma des faits | La fixture contrôle les champs exposés après mise à niveau, y compris au niveau des items et via le résolveur, en distinguant descriptions de provenance et structure de la forme canonique. | Échantillon de migration et de projection. Ne garantit pas l’origine du contenu enregistré. |
| <a id="oracle-b5-a010"></a> [B5-A010](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/goals_contract_test.go#L77-L200) — Admission du décomposeur avec fournisseur simulé | Les fixtures distinguent réponse texte en lieu d’appel, unique nouvelle tentative, succès d’un appel structuré et échec sur données de but vides. | Le fournisseur est simulé. Le résultat porte sur l’admission de l’appel et non l’exécution ultérieure de la tâche. |
| <a id="oracle-b5-a011"></a> [B5-A011](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_provenance_test.go#L96-L251) — États de provenance, projections et but en store de fixture | Les fixtures distinguent écriture du fait, origine, source et qualification, puis réapparition de ces champs dans les vues de fait. Le but local reste ouvert pour une observation target_response ou sans preuve admissible, alors que les preuves de fixture admissibles font évoluer l’état. | La fixture construit des preuves locales. La source réelle n’est pas validée par l’oracle. |
| <a id="oracle-b5-a012"></a> [B5-A012](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/guard/stateful_heartbeat_test.go#L13-L44) — Hooks et vue de bail, horloge de fixture | Un pré-hook sur une lecture et un post-hook après résultat en erreur font attendre un âge du heartbeat remis à zéro, tout en préservant l’âge du bail. Le test vérifie l’effet en appelant ensuite la vue de statut. | Horloge et appels de fixture. Ce prédicat relie le cycle de vie à lease_status sans mesurer de durée effective en production. |
| <a id="oracle-p2b-o11"></a> [P2B-O11](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_verification_test.go#L125-L162) — Appel historique de rapport et vérification au niveau zéro sur fixture | L’appel historique sans niveau écrit un rapport et un statut non vérifié au niveau zéro. L’échec de lecture produit not_assessed avec rapport sauvegardé. L’entrée hors domaine échoue avant écriture du rapport. | Fixture de l’appel historique et de branches de lecture ou de validation. Elle ne force pas un échec de la dernière écriture après sauvegarde. |
| <a id="oracle-p2b-o42"></a> [P2B-O42](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_admission_test.go#L771-L805) — CoreTool, moteur et persistance sur tâche en file de fixture | Le test appelle le CoreTool puis exige la pause du moteur, la sortie de file, la persistance de la pause et la préservation du mode bootstrap. | Il ne vérifie pas l’arrêt de tous les travaux ou ressources en cours. |

<a id="clauses-complementaires"></a>
## Clauses complémentaires par responsabilité

Les clauses complètent les contrats précédents aux points de branchement, de persistance et de restitution. Les qualifications statiques distinguent constat, limite et disposition de périmètre. Les liens de provenance donnent accès aux passages et aux assertions.

### Distribution et chaîne de fourniture

- <a id="clause-001"></a> **Distribution en étapes.** La recette sépare export frontend Node, compilation Go, préparation des archives tierces et runtime Python. Les copies entre stages déterminent les composants transférés. Le binaire peut embarquer l’export frontend. Les exclusions du contexte Docker et les variantes de développement et de démonstration décrivent des enveloppes de distribution distinctes. La recette identifie les copies attendues, avec disponibilité effective à qualifier séparément. · [T01-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L13-L47) · P2B-UNITE-A-A06-K001
- <a id="clause-002"></a> **Six binaires de release.** Linux amd64 et arm64 sélectionnent six archives distinctes avec SHA-256 déclaré par architecture. Les exécutables distribués ne sont pas des callables natifs. SQLmap suit un contrôle de commit, et les templates Nuclei suivent une identité et des vérifications propres. Le runtime copie les skills, prépare le stockage et retire setuid/setgid des fichiers ordinaires du même système de fichiers. Ces contrôles s’appliquent à la recette, à distinguer du résultat d’un build exécuté. · [T01-08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L73-L136) · P2B-UNITE-A-A06-K002
- <a id="clause-003"></a> **Outils de base et réseau.** La recette système déclare un groupe de 35 paquets Debian parmi les clients, les outils réseau et l’environnement, dont Hashcat, Hydra et John. Elle n’épingle pas chaque révision résultante. Les modules Python de scripts ont une déclaration pip à part, avec huit versions directes relevées et sans verrou d’intégrité transitif dans cette commande. La disponibilité dynamique et le schéma agent restent des propriétés séparées. · [T01-09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L168-L187) · P2B-UNITE-A-A06-K003
- <a id="clause-004"></a> **Utilitaires généraux.** Les utilitaires réseau, de traitement et de maintenance viennent des paquets système du runtime. Leur déclaration ou leur installation ne crée pas une définition de catalogue individuelle. Le [tableau de distribution](#inventaire-externe) conserve les utilitaires et leurs éléments de recette. · P2B-UNITE-A-A06-K005
- <a id="clause-005"></a> **SQLmap et ressources distinctes.** Nuclei, son corpus de templates et SQLmap ont trois identités. Nuclei et les autres binaires d’archive utilisent les SHA déclarés par architecture. Les templates sont contrôlés par tag, commit et volume de ressources. SQLmap suit un commit contrôlé distinct. Les [copies de ressources et permissions](#clause-009) appartiennent au montage de l’image, indépendamment de l’exposition. · [T01-10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L138-L160) · P2B-UNITE-A-A06-K006
- <a id="clause-006"></a> **BBOT.** BBOT 3.0.2 a son environnement Python. Les 68 déclarations du verrou de base sont associées à des hashes. Les installations complémentaires de ses modules ont une résolution séparée, avec variantes d’architecture. Le lecteur JSONL de 06 applique distance nulle explicite et champs typés. Une URL doit concorder avec l’hôte, et un événement de scope nul non projetable n’est pas converti en intel tiers. Le texte libre reste cité. · [T02-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L234-L264) · P2B-UNITE-A-A06-K007
- <a id="clause-007"></a> **Trois surfaces Playwright.** Playwright bibliothèque, CLI et MCP ont des versions directes différentes et la recette prévoit les Chromium attendus côté runtime et module serveur. Les installations npm globales épinglent des versions directes. Voir [verrouillage des installations](#clause-015) pour les différences de résolution entre apt, pip et BBOT. · [T01-11](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L267-L294) · P2B-UNITE-A-A06-K008
- <a id="clause-008"></a> **Variantes de packaging.** Compose local construit l’image depuis le checkout et fixe PostgreSQL par digest. La variante de publication sélectionne par tag une image préconstruite et PostgreSQL. Les montages de skills diffèrent, et Desktop substitue des volumes nommés. Le cycle d’une ressource initialisée peut continuer indépendamment de l’image suivante. · [T01-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docker-compose.yml#L1-L93) · P2B-UNITE-A-A06-K009
- <a id="clause-009"></a> **Ressources distribuées.** La recette copie skills et données, prépare le stockage et retire setuid/setgid sur les fichiers ordinaires du même système de fichiers. Le contexte et les exclusions du build bornent les copies candidates. Une ressource distribuée possède sa propre identité, distincte du binaire ARTEX et de l’exposition dans une session. · P2B-UNITE-A-A06-K010
- <a id="clause-010"></a> **Pin des images de base.** Les images de base et Node runtime ont des digests déclarés, avec des identités Node distinctes par architecture. Les résolutions apt et pip effectuées à l’intérieur restent séparées. La politique de mise à jour des images et actions et les contrôles de pin de CI portent sur la déclaration et son suivi. · [T02-07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L188-L209) · P2B-UNITE-A-A06-K011
- <a id="clause-011"></a> **Sommes des releases.** La recette contrôle les SHA d’archives de binaires par architecture, les commits source, et le volume de templates attendu. La recette déclare également les contrôles de version correspondants. Ces prédicats sont des vérifications prévues par le build. Les résultats d’un build ou d’une installation effective ne sont pas établis par cette déclaration. · P2B-UNITE-A-A06-K012
- <a id="clause-012"></a> **Remplacement Norma.** Le manifeste demande la version historique Norma v0.4.11 sur son chemin d’import puis la remplace par BaaRai/Norma v0.4.12. Le pin F décrit le SDK étudié. Les autres dépendances Go importées gardent leurs propres déclarations et ne deviennent pas des programmes autonomes. Le graphe construit et le binaire distribué ont une preuve différente. · [T02-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.mod#L1-L83) · P2B-UNITE-A-A06-K013
- <a id="clause-013"></a> **Autres dépendances Go.** Le manifeste ARTEX borne la connaissance aux dépendances Go déclarées. Une bibliothèque réseau ou d’analyse n’est pas assimilable à une commande installée ou à une clé de catalogue. Même remplacement du module historique v0.4.11 par BaaRai v0.4.12; pin SDK non résolution exécutée. go.mod confirme individuellement les bibliothèques et le replace ; distinguer dépendances et programmes autonomes. Identité module historique et remplacement épinglé, dépendances SDK déclarées, pas build exécuté. · P2B-UNITE-A-A06-K014
- <a id="clause-014"></a> **Verrou BBOT.** Le verrou de base de BBOT porte les versions et empreintes requises. Les 68 déclarations de version et 2 517 occurrences de hash décrivent deux populations. Les modules supplémentaires sont résolus séparément. 68 déclarations et 2517 SHA concordent; pas autant de paquets. 68 déclarations, verrou à hashes; installation des modules séparée. · [T02-08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/requirements-bbot.lock#L1-L2585) · P2B-UNITE-A-A06-K015
- <a id="clause-015"></a> **Résolution non verrouillée homogènement.** Les groupes apt, pip direct et npm global ont des contraintes hétérogènes. Un pin direct de paquet n’équivaut pas à un verrou d’intégrité complet pour toutes ses transitives. Trois versions directes de Playwright distinctes; B précise les Chromium attendus. APT non versionné par paquet, pip direct sans lock transitif, npm global Playwright à versions directes et BBOT modules résolus séparément : lectures Dockerfile concordantes. · P2B-UNITE-A-A06-K016
- <a id="clause-016"></a> **Frontend.** Le manifeste frontend et le lock nomment respectivement les contraintes directes et les résolutions. Les modes build et export sont déclarés dans ce domaine, indépendamment du runtime Go. Manifest ranges et lock npm distincts; npm ci n'établit pas fermeture du système entier. build.sh confirme Git fallback, Node>=20.9 et UPX conditionnel ; install.sh confirme choix installation Docker amont/apt non épinglés. Comptages JSON distants reproduits 754/747/753 et 86/85/85 ; noms racine lock/package distincts et dépendance puppeteer-core concordante. · [T02-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/package-lock.json#L1-L11) · P2B-UNITE-A-A06-K017
- <a id="clause-017"></a> **Licences.** Les licences déclarées des logiciels et les notices des données de connaissance ont des objets distincts. La licence de l’hôte ne couvre pas à elle seule les notices des corpus embarqués. Même attribution des trois licences; B précise notices de données, pas de conclusion globale de redistribution. Notices des corpus et licences distinctes de code; pas avis juridique global. · [T02-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/knowledge/NOTICE#L1-L28) · P2B-UNITE-A-A06-K018
- <a id="clause-110"></a> **Distribution native distincte de Docker.** Les ZIP natifs couvrent cinq cibles et embarquent le binaire, des ressources et le support de lancement. La boîte à outils du conteneur ne se déduit pas de cette archive. ZIP natif distinct de boîte à outils image; cibles et artefacts séparés. Cinq cibles binaires, publication multiarchitecture séparée; A précise smoke Linux uniquement. · [T01-02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/build.sh#L49) · P2B-UNITE-A-A06-K121
- <a id="clause-111"></a> **Installation locale et frontend optionnel.** L’installation locale prépare PostgreSQL et choisit, selon npm, entre frontend embarqué et backend seul. Ce chemin versionné est distinct de la construction du conteneur. Installation locale PG, npm décide frontend embarqué ou backend seul. Scripts de démarrage et update confirment supervision, arrêt normal, relance et backoff ; pull ff-only optionnel, build Docker et local séparés. Export frontend embarqué, mais variantes développement/démonstration restent complémentaires B. · [T01-03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/install.sh#L187-L224) · P2B-UNITE-A-A06-K122
- <a id="clause-112"></a> **Variantes de packaging.** Bench, egress et SELinux sont des variantes de configuration distinctes. Bench référence une recette absente au pin. Les déclarations de montages et de garde ne démontrent pas les résultats de l’évaluation ou de l’isolation. Bench autonome déclaré, egress et SELinux overlays; rôles distincts. Compose confirme host network et référence Dockerfile.bench ; absence du fichier repose sur inventaire/404 P1 A, non nouvel inventaire ; non reproductible sur seuls fichiers versionnés. · P2B-UNITE-A-A06-K123
- <a id="clause-113"></a> **Cibles de release.** Les cibles natives sont Linux et macOS en amd64/arm64, puis Windows amd64. La recette ne déclare un smoke test du binaire que pour Linux amd64. ZIP natif distinct de boîte à outils image; cibles et artefacts séparés. Cinq cibles binaires, publication multiarchitecture séparée; A précise smoke Linux uniquement. Checksums/SBOM/attestation déclarés; pas résultats de build. · P2B-UNITE-A-A06-K124
- <a id="clause-114"></a> **Supervision et mise à jour.** La supervision locale et la mise à jour du service conteneurisé ont des voies différentes. Une recette de relance n’établit pas la restauration de toutes les ressources. Installation locale PG, npm décide frontend embarqué ou backend seul. Scripts de démarrage et update confirment supervision, arrêt normal, relance et backoff ; pull ff-only optionnel, build Docker et local séparés. · P2B-UNITE-A-A06-K125
- <a id="clause-115"></a> **SBOM et attestation déclarés.** La publication native déclare sommes, SBOM et attestation des artefacts ciblés. L’image multiarchitecture suit une voie de publication distincte. Aucun fichier produit n’est qualifié par cette recette. Cinq cibles binaires, publication multiarchitecture séparée; A précise smoke Linux uniquement. Checksums/SBOM/attestation déclarés; pas résultats de build. · [T01-07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/release.yml#L83-L158) · P2B-UNITE-A-A06-K126
- <a id="clause-116"></a> **Outillage de construction et provenance.** L’identité de build utilise une valeur fournie ou dérivée du contexte du dépôt. Le frontend et la compression sont conditionnels. Cette provenance est distincte de celle des outils externes empaquetés. Manifest ranges et lock npm distincts; npm ci n'établit pas fermeture du système entier. build.sh confirme Git fallback, Node>=20.9 et UPX conditionnel ; install.sh confirme choix installation Docker amont/apt non épinglés. Export frontend embarqué, mais variantes développement/démonstration restent complémentaires B. · P2B-UNITE-A-A06-K127
- <a id="clause-128"></a> **Recette distincte d’évaluation.** Le service d’évaluation déclaré référence Dockerfile.bench, absent de l’inventaire épinglé. Les recettes egress et SELinux ont d’autres fonctions. L’inventaire et la lecture du Compose établissent la déclaration de la variante et l’absence de la recette référencée. La reconstruction et l’existence d’un artefact préparé restent non vérifiées et relèvent de 11. · [T01-13](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docker-compose.bench.yml#L12-L27) · P2B-UNITE-A-A06-K144
- <a id="clause-129"></a> **Image egress distincte.** L’image auxiliaire egress a une base et un paquetage propres. Les versions individuelles des paquets et l’exécution de la garde ne se déduisent pas du pin de base. Image sidecar Alpine épinglée et paquets propres; distinct runtime principal. · [B4-C070](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/egress-guard/Dockerfile#L1-L8) · P2B-UNITE-A-A06-K145
- <a id="clause-130"></a> **Persistance de la variante desktop.** L’overlay Desktop utilise des volumes nommés pour données, clés et skills. Un volume de skills déjà initialisé possède un cycle de mise à jour distinct de la nouvelle image. Compose local/GHCR/Desktop différents sur images et montages; voir K146-147 pour cycle de ressources. Volumes nommés Desktop et cycle indépendant des skills initialisés. · [T01-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docker-compose.desktop.yml#L22-L46) · P2B-UNITE-A-A06-K147
- <a id="clause-131"></a> **Population go.sum.** Les sommes de modules et de fichiers go.mod dans go.sum portent des unités distinctes. Le décompte de lignes et chemins ne démontre ni sélection finale ni import effectif. Comptage distant reproduit 198 lignes h1, 95 chaînes modules ; manifeste et remplacement Norma confirmés ; pas graphe build sélectionné. · [T02-02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.sum#L1-L10) · P2B-UNITE-A-A06-K148
- <a id="clause-203"></a> **Chromium.** La recette déclare la ressource navigateur séparément des trois surfaces Playwright. La présence effective et les versions actives restent à qualifier. · [A06-J056](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L243-L292) · P2B-UNITE-A-A06-J056
- <a id="clause-206"></a> **rea.** La mention dans une ressource documentaire établit une référence. Elle ne démontre ni distribution ni intégration effective. · [A06-J061](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/skills/rea/SKILL.md#L1-L18) · P2B-UNITE-A-A06-J061
- <a id="clause-207"></a> **gobuster.** L’identifiant appartient à l’inventaire historique Argos V1. La recette Docker ARTEX citée ne le déclare pas. La portée de l’absence est cette recette épinglée. · [A06-J062](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L171-L187) · P2B-UNITE-A-A06-J062
- <a id="clause-240"></a> **§5.4 et annexe C.** L’inventaire et les modes de verrouillage ont des appuis propres. Les statuts de licence réutilisés de 01 gardent la portée des objets dont ils proviennent. · [R01](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/ARCHITECTURE.md#L371-L387) · P2B-UNITE-B-R01
- <a id="clause-244"></a> **Correction de l’inventaire Debian.** La recette déclare Hashcat, Hydra et John parmi les paquets Debian de l’image. Leur version résolue et leur disponibilité dans un déploiement particulier restent non qualifiées. · [R08](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/TOOLS.md#L49-L51) · P2B-UNITE-B-R08
- <a id="clause-270"></a> **nextConfig, variante export.** L’image consomme le mode d’export statique. Les recettes de développement et les pages de démonstration sont d’autres modes. Le contrat local de l’artefact dépend du mode retenu. Export frontend embarqué, mais variantes développement/démonstration restent complémentaires B. · [B3-C29](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/next.config.mjs#L10-L31) · P2B-UNITE-B-B3-C29
- <a id="clause-297"></a> **sources de mise à jour et exclusions.** La politique de renouvellement automatique traite images et actions dans deux ensembles, avec contraintes de sauts de version propres. Elle ne constitue pas une attestation de résolution future. B ajoute politique de mise à jour des images/actions; A contrôle pin et CI mais pas la planification Dependabot dans ces fiches. · [B4-C037](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/dependabot.yml#L1-L31) · P2B-UNITE-B-B4-C037
- <a id="clause-298"></a> **jobs et conditions de déclenchement CI.** Les groupes de CI suivent les filtres PR et leurs branches de repli, avec un service PG déclaré pour Go. Contrôle de dépendances et publication sont des surfaces distinctes. CI Go/web/Python/shell et service PG; assertion de configuration, non exécution. · [B4-C038](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L1-L235) · P2B-UNITE-B-B4-C038
- <a id="clause-299"></a> **contexte de build.** Le fichier de contexte écarte certaines dépendances et sorties du frontend, données, clés et artefacts. La recette de build conserve son propre inventaire de ressources copiées. Contexte Docker et exclusions documentées par B complètent distribution A; méta-projet pertinent localement, pas inventaire image réelle. · [B4-C039](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.dockerignore#L1-L21) · P2B-UNITE-B-B4-C039
- <a id="clause-300"></a> **dépendance optionnelle egress-guard.** L’overlay egress déclare la dépendance au service auxiliaire et les paramètres de raccordement DNS et réseau. Ces déclarations ne qualifient pas l’efficacité réelle de la garde. Bench autonome déclaré, egress et SELinux overlays; rôles distincts. · [B4-C041](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docker-compose.egress.yml#L6-L42) · P2B-UNITE-B-B4-C041
- <a id="clause-301"></a> **remplacement des montages du service.** L’overlay SELinux remplace les montages et ajoute un marquage privé des répertoires concernés. La prise en compte du marquage dépend du runtime et de l’hôte. Bench autonome déclaré, egress et SELinux overlays; rôles distincts. · [B4-C042](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docker-compose.selinux.yml#L7-L12) · P2B-UNITE-B-B4-C042
- <a id="clause-303"></a> **currentBuildInfo.** L’identité de build privilégie le commit injecté puis le tampon VCS s’il existe. La fixture sans tampon ne démontre pas le cas de repli renseigné. build.sh confirme Git fallback, Node>=20.9 et UPX conditionnel ; install.sh confirme choix installation Docker amont/apt non épinglés. · [B4-C044](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/buildinfo.go#L14-L40) · P2B-UNITE-B-B4-C044
- <a id="clause-304"></a> **serveWebAsset / webuiImmutable.** Le serveur sélectionne une représentation puis son validateur. Les plages, HEAD et revalidation sont déléguées au serveur de contenu. L’immuabilité s’applique au préfixe versionné. · [B4-C045](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/webui_assets.go#L138-L176) · P2B-UNITE-B-B4-C045
- <a id="clause-305"></a> **webuiHandler.** En mode embarqué la vue cherche représentation du fichier puis index de répertoire ou HTML, avec un repli vers l’index principal s’il existe. Le mode backend seul a un autre handler. · [B4-C046](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/webui_embed.go#L30-L53) · P2B-UNITE-B-B4-C046
- <a id="clause-306"></a> **webuiHandler.** Sans le tag d’embarquement, le frontend utilise une réponse 404. La construction du backend conserve une surface API distincte. · [B4-C047](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/webui_stub.go#L1-L18) · P2B-UNITE-B-B4-C047
- <a id="clause-a-13516"></a> **parseChatMentions/composeChatMentionMessage/loadChatMention/boundChatMentionValue.** Références dédupliquées par type normalisé et ID positif, maximum 10. Charge données par ID/type côté serveur, refus si absence ou incohérence; insère snapshot JSON comme données non-instructions. Bornes 16 000 runes par chaîne, 100 éléments par tableau avec marqueur, 384 KiB sur message enrichi; erreur annule la composition. · [P2A-13516](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/chat_mentions.go#L36-L57)
- <a id="clause-a-13555"></a> **groupSteps/ToolBlock.** Pairing par tool_use_id (pas contiguïté), résultat orphelin affiché séparément, usage non rendu. Status running si résultat absent et succès si !is_error; détail chargé à la demande par seq, clé change quand résultat arrive, erreurs de chargement projetées. · [P2A-13555](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/components/transcript.tsx#L79-L133)

### Catalogue et composition

- <a id="clause-018"></a> **Identité du catalogue.** La clé textuelle identifie la ligne persistée. Schéma, liaisons et activation sont des métadonnées. Ni la ligne ni le nom ne garantissent un constructeur actif. Même clé persistante et champs JSONB; ligne ne prouve pas handler. · [T03-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L976-L990) · P2B-UNITE-A-A06-K020
- <a id="clause-019"></a> **Seeds et union par nom.** Le seed métier fusionne les liaisons par nom et retient les métadonnées du premier constructeur. Une clé peut avoir un rattachement par défaut vide. Les primitives SDK sont recensées par un autre montage. Union par nom et rôles, SDK hors seed, goal_met non lié initialement. Ensembles initiaux union par nom; résolution ultérieure et non matrice permissions. · [T03-02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/toolcatalog.go#L27-L126) · P2B-UNITE-A-A06-K021
- <a id="clause-020"></a> **Persistance et évolution.** Le seed ne remplace pas une ligne déjà présente. Le reset réapplique les valeurs par défaut et peut réactiver. Le refresh des métadonnées système préserve enablement et rôles, avec flags one-time. Les migrations peuvent modifier des bindings, flags et schémas ciblés. record_fact a une réparation dédiée. Les CRUD du catalogue et les données de santé partagées ont des points d’entrée distincts. · [T03-03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tools.go#L25-L105) · P2B-UNITE-A-A06-K022
- <a id="clause-021"></a> **Résolution par rôle.** Le résolveur laisse passer les objets sans ligne de métadonnées et filtre les objets connus par activation et lien au rôle. L’instance déjà dans le jeu d’entrée prévaut sur un objet injecté du registre de secours. Ce registre peut être sollicité hors exploration, avec disponibilité du handler encore conditionnelle. La fusion initiale par nom, la résolution et l’autorisation possèdent leurs propres règles. · [T03-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L288-L338) · P2B-UNITE-A-A06-K023
- <a id="clause-022"></a> **Repli ouvert en erreur.** Une erreur de ListTools conserve la base d’entrée sans les opérations suivantes du filtre de table. Cette branche locale diffère du rejet d’un item connu désactivé. Les priorités d’instance et le fallback hors exploration suivent [la résolution par rôle](#clause-021). La garde applicative est une autorité distincte. · P2B-UNITE-A-A06-K024
- <a id="clause-028"></a> **Projection et non-autorité.** La projection BM25 est conditionnelle, avec seuil de 20 outils et limite de 12 résultats par défaut. Elle conserve l’ordre du jeu d’entrée pour les objets retenus. Le départage et le repli appartiennent à cette vue lexicale. La projection ne crée ni outil ni autorité. · P2B-UNITE-A-A06-K031
- <a id="clause-031"></a> **API de gestion.** L’API rend les métadonnées et statistiques opportunistes, masque l’exécutable custom, et écrit schéma et liaisons sans changer la clé. L’interface d’édition conserve la structure des descriptions et defaults qu’elle manipule. L’API n’applique pas une comparaison structurelle équivalente à celle du handler. Suppression d’un agent et nettoyage des liaisons et triggers sont séparés, avec succès HTTP possible malgré erreur de nettoyage. · [T03-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server_mgmt.go#L846-L950) · P2B-UNITE-A-A06-K034
- <a id="clause-133"></a> **Catalogue fixe borné aux fournisseurs.** La population compte 65 clés fixes par nom malgré plusieurs sites de déclaration. Le helper de traces est un constructeur délégué, distinct du seed actuel. Primitives SDK, capacités personnalisées ou dynamiques et migrations gardent leurs populations propres. · P2B-UNITE-A-A06-K152
- <a id="clause-135"></a> **Historique de bindings et migrations.** Les anciennes liaisons de lecture worker ont fait l’objet de migrations et expliquent la mention du helper de traces. Cette occurrence ne l’établit pas dans le seed actuel. Les migrations de liaison et de flags suivent des voies distinctes du seed, du reset et du refresh décrits en [persistance du catalogue](#clause-020). · P2B-UNITE-A-A06-K154
- <a id="clause-136"></a> **Migration de schémas et description.** Le refresh one-time des métadonnées peut atteindre le flag final après certaines erreurs individuelles journalisées. La réparation dédiée du schéma de record_fact a d’autres conditions de succès. Le [contrat des opérations de catalogue](#clause-020) explique la préservation des valeurs et les opérations qui peuvent les remplacer. · P2B-UNITE-A-A06-K155
- <a id="clause-307"></a> **loadMigrations / applyMigrations.** Le moteur de migrations refuse divergence de nom, version, empreinte ou insertion avant la tête appliquée. Une migration en échec annule son propre apport. Les précédentes restent appliquées. Il s’agit du moteur SQL général, distinct des migrations métier du catalogue. Migrations nom/version/hash, refus avant restantes et rollback unitaire; pas réaudit global DB. · [B4-C049](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrate.go#L61-L177) · P2B-UNITE-B-B4-C049
- <a id="clause-313"></a> **InsertToolUsage / ToolUsageCounts.** L’écriture de comptage porte identité et attribution. Les agrégats cumulent actifs et archives si les lectures aboutissent, sans prouver les effets du handler. Journal avant Call, erreurs journal non bloquantes, archives agrégées; mesure tentative non succès. Usage début appel distinct de tool_use/result et succès; lecture agrégée différente. · [B4-C059](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tool_usage.go#L5-L58) · P2B-UNITE-B-B4-C059

### Outils métier et autorités

- <a id="clause-023"></a> **Injection d’un outil absent.** Le secours peut fournir un nom absent de l’instance de base. Il dispose du store d’actifs, sans exploration locale dans cette construction. La résolution du nom ne garantit donc pas la possibilité d’exécuter chaque contrat. Passage sans ligne, filtrage enabled/binding et priorité à instance; pas politique globale. Erreur ListTools retourne la base avant opérations suivantes; fail-open de ce filtre seulement. Injection via registre sans exploration, instances existantes prioritaires; disponibilité locale conditionnelle. Ensembles initiaux union par nom; résolution ultérieure et non matrice permissions. Registre de secours avec AssetStore et sans exploration; refus explicite local. Filtre avant resolve et injection de secours possibles; instance sans contexte refusée; auto-scope et couverture ne sont pas un contrôle d'autorisation. · [T04-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L385-L405) · P2B-UNITE-A-A06-K025
- <a id="clause-026"></a> **Valeurs par défaut.** DecorateTool applique les defaults scalaires de premier niveau si un champ est absent, null ou une chaîne vide. Zéro et false explicites restent intacts. Les sous-objets restent inchangés. Le wrapper préserve RawInput et délègue. La réparation spécifique du schéma de record_fact suit sa propre voie. · P2B-UNITE-A-A06-K029
- <a id="clause-032"></a> **Famille lecture/écriture.** Les helpers d’outils métier donnent schéma et contrat de retour. Le wrapper de lecture déclare lecture seule et concurrence. La classification est une métadonnée, à confronter à l’effet de chaque handler. ReadOnly/Concurrent vs write defaults et RawInput; callback local ne remplace pas politique globale. Résultat métier JSON textuel et erreur d'outil distincte d'erreur Go. Registre de secours avec AssetStore et sans exploration; refus explicite local. · [T04-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L394-L491) · P2B-UNITE-A-A06-K035
- <a id="clause-033"></a> **Contrat de résultat.** jsonResult encode un objet en bloc texte. Un champ métier error peut coexister avec IsError faux. Le refus actool.Errorf peut retourner une erreur Go nil. ReadOnly/Concurrent vs write defaults et RawInput; callback local ne remplace pas politique globale. Résultat métier JSON textuel et erreur d'outil distincte d'erreur Go. Registre de secours avec AssetStore et sans exploration; refus explicite local. Réemploi étude 03, B explicite dispatch; Call direct ne garantit pas même chaîne de validation. · P2B-UNITE-A-A06-K036
- <a id="clause-034"></a> **Jeux métier.** Les listes WorkerTools, PlannerTools et MainAgentTools, puis leur union, définissent des constructeurs. La composition et les restrictions de session forment une autre étape. Union par nom et rôles, SDK hors seed, goal_met non lié initialement. Ensembles initiaux union par nom; résolution ultérieure et non matrice permissions. Passage sans ligne, filtrage enabled/binding et priorité à instance; pas politique globale. Erreur ListTools retourne la base avant opérations suivantes; fail-open de ce filtre seulement. Injection via registre sans exploration, instances existantes prioritaires; disponibilité locale conditionnelle. · P2B-UNITE-A-A06-K037
- <a id="clause-035"></a> **AssetStore obligatoire.** Le lot d’actifs exige un AssetStore et prépare les validations avant les écritures. Chaque type appelle son upsert. Seuls les succès déclenchent les effets annexes, avec attribution à la tâche par contexte. AssetStore et lot typé, règles avant mutation; tâche dérivée du contexte. Upserts par type et effets annexes, succès/erreurs indexés; API HTTP distincte. SetTaskAssetSource exige association existante et conserve source_node_id si nil ; zéro lignes erreur ; insert_assets ignore cette erreur ; voie manuelle transactionnelle distincte. · [T04-02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L253-L437) · P2B-UNITE-A-A06-K038
- <a id="clause-038"></a> **Faits : effet et provenance.** Le crédit sur les règles de provenance garde son origine historique. La reprise primaire confirme séparément le traitement séquentiel du lot et la conservation des effets réussis. A réemploie étude 03; B réétablit résultat aligné, corroboration et IsError en lot. Source/confidence serveur, corroboration activité locale et rétrogradation. RawInput, validation préalable, batch aligné et IsError partiel spécifique; single historique. · P2B-UNITE-A-A06-K041
- <a id="clause-039"></a> **Coverage Ledger.** Le handler applique les gardes de couverture et de contexte de tâche. Si un `discovery_artifact` est fourni ou si le résultat déclaré pour une classe de découverte de routes vaut `no_issue_found` ou `ruled_out`, le handler exige un artefact qui passe `MissingChecks`. Ce contrôle porte sur la complétude déclarative de l’artefact sans établir la réalisation effective des vérifications déclarées. Dans cette branche, le résumé de l’artefact renseigne `evidence` lorsque le champ est vide ou ne contient que des blancs. Avec un `ExplorationStore`, le handler écrit le fait de découverte dans une transaction validée avant l’écriture du ledger. En l’absence de ce store, le ledger peut être écrit sans fait. Le store de couverture ajoute l’historique puis insère ou met à jour la ligne courante dans une même transaction. Un refus ultérieur du ledger peut laisser le fait déjà écrit. Après persistance de la couverture, une branche distincte dérive les lacunes de l’entrée soumise et signale une éventuelle lacune avec un résultat normal. Filtre avant resolve et injection de secours possibles; instance sans contexte refusée; auto-scope et couverture ne sont pas un contrôle d'autorisation. · [B2-C07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger.go#L13-L70) · P2B-UNITE-A-A06-K043
- <a id="clause-040"></a> **Recherche de connaissance.** Validation de la source et de la requête par le pack, priorité de l’identifiant et bornes dans la [fiche `knowledge_lookup`](#outil-knowledge-lookup). Appuis du rapprochement A. [T04-07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/knowledge_tool.go#L14-L49) · P2B-UNITE-A-A06-K044
- <a id="clause-041"></a> **Lecture de digests.** expand_digest lit le digest local puis admissible hérité, malgré sa déclaration d’écriture. Les membres et l’héritage sont projetés. Une absence peut produire un champ JSON error sans lever IsError, et une erreur de sélection des membres peut être absorbée. Projection digest local puis sources directes; wrapper write sans mutation métier, erreurs JSON distinctes. · [B3-C10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_digest.go#L104-L165) · P2B-UNITE-A-A06-K045
- <a id="clause-042"></a> **Baux de mutation.** La consultation donne le statut local du mécanisme, le bail de la tâche résolue ou une vue vide avec son contexte. Elle ne réserve aucune ressource. L’attribution du run prime sur le repli du ToolSet. Lecture état et attente peuvent acquérir malgré readTool; garde inactive ne prouve pas réservation. · [B5-C001](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2820-L2858) · P2B-UNITE-A-A06-K046
- <a id="clause-043"></a> **Délégation inter-tâches.** La délégation résout une tâche, monte son ToolSet et appelle l’objet local sélectionné. Les wrappers d’écriture conservent les différences du handler local. Le montage du rôle d’appel ne qualifie pas à lui seul la destination. Délégation ToolSet cible et mêmes handlers; set_goals/constraints variantes même nom. Single/batch, erreurs indexées; notification selon callbacks, distinct de record_fact. · [T04-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L43-L200) · P2B-UNITE-A-A06-K047
- <a id="clause-044"></a> **Workflow de finding conditionnel.** La composition sans liaison retire des surfaces et corrige le schéma présenté y compris les items de lot. La voie active traite les références explicites avant celles d’un hint local. Exposition et disponibilité de la preuve existante restent distinctes. Retrait de paramètres, outils Traffic et projection par option; tests de composition, pas permission réelle. findingWorkflowTools confirme retrait du binding et des outils reporter, copie des schémas et décoration ; report_finding neutralise les refs quand off, add_hint les refuse ; description invalide hint trop absolue. · [B4-C004](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_workflow.go#L121-L255) · P2B-UNITE-A-A06-K048
- <a id="clause-118"></a> **Graph overview : projection bornée.** Graph overview constitue ses sections avec des plafonds et lectures distincts. L’absence de donnée après une lecture best effort ne prouve pas son absence en base. Les marqueurs de vue et compteurs restent spécifiques. Projection par fenêtres bornées et lectures best effort; pas snapshot exhaustif. · [B5-C009](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L510-L574) · P2B-UNITE-A-A06-K129
- <a id="clause-120"></a> **Preuve d’objectif : contrat local.** Le handler refuse avant écriture les preuves hors portée ou sans corroboration suffisante. La preuve par constat dépend d’une capture vérifiable. La preuve par fait repose sur sa provenance locale et le contenu préalablement corroboré. Preuve locale, corroboration et refus; états source/triage/traffic, distinction capability. Nouvelle lecture proveGoal. Link et SetNodeState ignorés, succès texte possible; auto-completion sur liste bornée. · P2B-UNITE-A-A06-K132
- <a id="clause-121"></a> **Succès textuel et transition de goal.** Link et SetNodeState sont des opérations distinctes dont le handler ignore les erreurs. Une reliste réussie, non vide et bornée peut alimenter la décision de fin. Le texte favorable ne confirme pas le stockage du lien ou de l’état. Preuve locale, corroboration et refus; états source/triage/traffic, distinction capability. Nouvelle lecture proveGoal. Link et SetNodeState ignorés, succès texte possible; auto-completion sur liste bornée. · [B5-C003](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1548-L1687) · P2B-UNITE-A-A06-K133
- <a id="clause-122"></a> **Finding : déduplication et effet.** Déduplication et triage consultatif interviennent avant l’écriture. Une déduplication positive peut retourner les identités existantes sans nouveau constat. La présence de références ajoute ses propres dépendances de persistance. Handler confirme fingerprint puis triage, force_register et résultat normal doublon ; recorder conditionnel et rejet refs sans recorder. Dépendances du recorder non certifiées par cette seule lecture. Handler confirme première ligne node, ID autonome, bound/not_bound et retrait des heads ; liaison ne vaut pas preuve de but. B complète accès/recorder. · P2B-UNITE-A-A06-K135
- <a id="clause-123"></a> **Finding : résultat et identités.** La première ligne de retour de report_finding garde l’identité de nœud. Le JSON distingue l’identité autonome et l’état de liaison, avec projection réduite des en-têtes. Une écriture sans trafic reste recevable comme constat. Handler confirme fingerprint puis triage, force_register et résultat normal doublon ; recorder conditionnel et rejet refs sans recorder. Dépendances du recorder non certifiées par cette seule lecture. Handler confirme première ligne node, ID autonome, bound/not_bound et retrait des heads ; liaison ne vaut pas preuve de but. B complète accès/recorder. Finding node pour rapport, ID autonome pour preuve; contrôle accès et version distincts. · P2B-UNITE-A-A06-K136
- <a id="clause-124"></a> **Provenance déclarée et corroborée.** La corroboration utilise des activités admissibles du contexte. Une origine déclarée et une confiance peuvent être dégradées si l’activité ne corrobore pas. L’état confirmé porte sur le nœud de fait, indépendamment de la véracité de son contenu. A réemploie étude 03; B réétablit résultat aligné, corroboration et IsError en lot. Source/confidence serveur, corroboration activité locale et rétrogradation. · [T04-03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1949-L2066) · P2B-UNITE-A-A06-K137
- <a id="clause-125"></a> **record_fact : contrat de lot vérifié au primaire.** Enveloppes, résultats alignés, reprise partielle et autorité d’écriture dans la [fiche `record_fact`](#outil-record-fact). [B3-C02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2093-L2143) · P2B-UNITE-A-A06-K138
- <a id="clause-126"></a> **Mutations de contrôle.** Les lots de buts, contraintes et hints séparent écritures et erreurs de chaque élément dans leur résultat JSON. Le type de contrainte omis reçoit deny. Les callbacks montés déterminent notification ou demande de reprise selon l’outil. Les variantes déléguées de set_goals et set_constraints bâtissent un ToolSet de destination et utilisent leurs handlers locaux. Leur indicateur d’erreur ne suit pas la convention du lot record_fact. · P2B-UNITE-A-A06-K139
- <a id="clause-127"></a> **Traces : projection et correspondance.** Sélection des détails, `returned_step_ids` et fenêtres de restitution dans la [fiche `get_worker_trace`](#outil-get-worker-trace). [B5-C008](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2578-L2728) · P2B-UNITE-A-A06-K141
- <a id="clause-139"></a> **Consultations de trafic.** Les quatre CoreTools Traffic correspondent à des formes de lecture différentes. Le seed de leurs métadonnées peut exister indépendamment de la condition de capture et du store au montage. Quatre projections traffic distinctes; blob/flux bornés et pas export wire. Index asynchrone pending et done ≠ écrit, recherche éventuellement incomplète. Vues décompressées et indexées, préfixe/erreur et binaire; pas corps wire. · [T04-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2631-L2838) · P2B-UNITE-A-A06-K161
- <a id="clause-201"></a> **list_worker_traces (helper hors union seed).** Projection, erreurs et limites d’exposition dans la [fiche du helper](#outil-list-worker-traces). Les phases de montage et de liaisons historiques restent dans l’arbitrage acquis au premier checkpoint et la preuve P2 conserve sa portée. [A06-D037](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2736-L2784) · P2B-UNITE-A-A06-D037
- <a id="clause-221"></a> **F1/F3/F4 — kill_work, steer_work, pause_task, ask_operator et reprise.** Signaler, mettre en file, attendre le règlement et admettre la réponse recommencent à des points d’entrée séparés. Une erreur de règlement peut suivre l’annulation du contexte. La réponse requiert son propre état local. A décrit pause/settlement et drainage; B précise horloge et mode final; frontière 04/06 encore locale. Callback approbation messagerie distinct de ask_operator, sans clé CoreTool. Confirmation primaire : consommation autorisation avant Decide, erreurs ne donnent pas décision réussie. Cause métier et annulation générique distinctes; confirmation primaire AbortReason, contexte vivant false, échéance/cancel/autre projetés. Réservation de run, annulation avec cause et attente; échec/timeout ne prouve pas arrêt. · P2B-UNITE-A-A06-RV0083
- <a id="clause-224"></a> **F4 — Propriétaires des ressources et ordre de drainage.** La fermeture du manager appelle Traffic puis retourne le statut de la base PG. La voie Traffic relue ferme des listeners auxiliaires et attend plusieurs workers. La fermeture du listener HTTP principal n’est pas établie par ces passages. A décrit pause/settlement et drainage; B précise horloge et mode final; frontière 04/06 encore locale. Cause métier et annulation générique distinctes; confirmation primaire AbortReason, contexte vivant false, échéance/cancel/autre projetés. Démarrage et options navigateur, WriteTimeout absent pour stream, arrêt séparé. · P2B-UNITE-A-A06-RV0089
- <a id="clause-225"></a> **F1/F4 — Déclenchement reporter et statut de preuve.** Le déclenchement reporter à partir de résultats d’outil et la projection des nouveaux constats suivent des filtres distincts. Un rapport échoué peut faire avancer le curseur sans déclencher le reporter. Lancement et mise à jour du curseur ne forment pas un acquittement unique. · P2B-UNITE-A-A06-RV0090
- <a id="clause-226"></a> **FM0092 — Contrats métier, effets partiels et statut de preuve : disposition actuelle.** Le circuit de contrôle distingue publication de la demande, échec possible de la journalisation, pause effective, admission d’une réponse et traitement détaché. Les autres rappels agrégés ne certifient pas un tour du planificateur. **Portée.** Les détails d’un workflow opérationnel et la preuve de consommation humaine ou distante ne sont pas qualifiés. Le statut des autres variantes reste attaché à leur entrée. · P2B-UNITE-A-A06-RV0117
- <a id="clause-227"></a> **FM0092 — disposition de la reprise terminale.** L’ordre des effets de couverture, de preuve de but et de mise à jour de rapport est établi. Les scénarios de panne qui ne sont pas déclenchés par une fixture sont explicitement qualifiés sur le code. L’écart 65/66 reste un acquis séparé. **Portée.** La synthèse ne confère pas d’oracle aux branches sans assertion ciblée. Les fiches approfondies et les autres variantes restent distinguées dans le registre. · P2B-UNITE-A-A06-RV0232
- <a id="clause-248"></a> **SetCoverageEnabled et DropCoverageTools.** Les deux noms retirés de la base par le filtre de couverture peuvent revenir par injection de catalogue. L’instance de secours sans tâche échoue alors au handler. L’auto-scope d’insertion et la projection de cibles répondent à des conditions différentes. Filtre avant resolve et injection de secours possibles; instance sans contexte refusée; auto-scope et couverture ne sont pas un contrôle d'autorisation. · [B2-C08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L294-L328) · P2B-UNITE-B-B2-C08
- <a id="clause-249"></a> **listWorkerTraces.** Le helper filtre état et résumé dans une fenêtre bornée, omet l’intention héritée active et ne crée aucun compteur de pas. La délégation hôte et les mentions historiques ne prouvent pas une exposition fixe directe. 65/66 déjà arbitré par P2, helper historique hors seed; pas doublon métier. Migrations ciblées, bindings anciens et flags; helper historique et comptes distingués. Helper historique, fenêtre et états, pas step_count; preuve P2 précédente. · [B2-C10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2736-L2783) · P2B-UNITE-B-B2-C10
- <a id="clause-251"></a> **recordCapability.** La capacité est un fait déclaré. Les références admises et la présence de capture sont des conditions de son indicateur local, sans validation sémantique ou nouvelle autorisation. KindFact, held verified par référence présente/validée selon type, pas vérification du corps Traffic dans handler. · [B2-C19](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L72-L172) · P2B-UNITE-B-B2-C19
- <a id="clause-252"></a> **upsertHypothesis.** L’hypothèse exige des conditions distinctes à la fermeture et à la réouverture. Le type et l’état du nœud local sont contrôlés, et le constat de persistance ne confère pas d’effet hors store. Création/fermeture/réouverture et contrôle d'artefact de couverture; lien avec 05 sans effacer validation locale. · [B2-C20](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L41-L119) · P2B-UNITE-B-B2-C20
- <a id="clause-253"></a> **taskBriefData.** Le brief produit une projection composite de fenêtres et peut inclure des intentions paused. Store manquant ou erreur de section bornent la vue sans certifier l’absence du contenu. Projection bornée conditionnelle, erreurs best effort, paused possible et baux distincts; non snapshot. · [B2-C21](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L34-L128) · P2B-UNITE-B-B2-C21
- <a id="clause-254"></a> **builtinToolsByAgent et BuiltinToolSeeds.** Les items de déclaration et les noms distincts donnent deux totaux. Les variantes hôtes goal et constraint réutilisent leurs clés locales. Le helper de traces apporte la différence 65/66. · [B2-D01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/toolcatalog.go#L48-L126) · P2B-UNITE-B-B2-D01
- <a id="clause-259"></a> **pgDeleteAgent.** Suppression de l’agent configurable, retrait des liaisons et retrait des déclencheurs sont des écritures séparées. Un retour HTTP favorable n’atteste pas le nettoyage intégral. Suppression agent et nettoyage bindings/triggers distincts; confirmation primaire P2, succès HTTP malgré erreurs de nettoyage journalisées; responsabilité catalogue locale omise dans résumé A. · [B3-C08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server_mgmt.go#L413-L433) · P2B-UNITE-B-B3-C08
- <a id="clause-269"></a> **clampToolLimit, clampToolOffset, clampToolPage.** L’ajustement d’une limite, d’un offset et d’un numéro de page traite différemment les valeurs non positives. La borne finale appartient à chaque lecteur. List findings cap 500, list facts cursor et bornes; projection et erreurs distinctes. Nouvelle vérification locale listFindings. · [B3-C27](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1237-L1265) · P2B-UNITE-B-B3-C27
- <a id="clause-274"></a> **decodeDiscoveryCoverageNode et hasCompleteDiscoveryCoverageForClaim.** Le garde de découverte relit des faits typés dans une fenêtre bornée et refuse si cette lecture échoue ou manque d’artefact complet. Une branche sans hôte déduit sa condition du seul artefact complet. Déclaration épuisement relit artefacts; goal_met refuse buts non met et erreur lecture, pas fin de round. · [B3-C34](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/discovery_gate.go#L168-L241) · P2B-UNITE-B-B3-C34
- <a id="clause-275"></a> **setConstraints.** set_constraints local et délégué partagent leur clé déclarée. Le wrapper résout le ToolSet destination avant toute écriture. Le lot garde ses erreurs indexées sans positionner explicitement IsError, contrairement au lot de faits. Le handler de contraintes n’émet pas de notification et n’appelle aucun callback de reprise. · [B3-C35](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2320-L2368) · P2B-UNITE-B-B3-C35
- <a id="clause-277"></a> **assessFindingVerification / quoteInBodies.** La vérification dépend des entrées liées par rôle, des citations et du niveau déclaré. Une panne de lecture et une lecture complète sans correspondance ont des statuts différents. Un corps tronqué ou non textuel borne le crédit d’une absence. Vérification après rapport; niveau et citations, corps lus et erreurs, pas atomicité inter-effets. · [B4-C005](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_verification.go#L140-L206) · P2B-UNITE-B-B4-C005
- <a id="clause-287"></a> **ControlWorkWithCause / releaseWorkControl.** La réservation du contrôle porte sur le run. Le timeout d’attente libère la réservation correspondante tandis que le contexte du travail reste annulé. L’oracle de règlement vérifie un canal d’erreur distinct. Réservation de run, annulation avec cause et attente; échec/timeout ne prouve pas arrêt. · [B4-C021](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L496-L554) · P2B-UNITE-B-B4-C021
- <a id="clause-288"></a> **clockCtx / settleTask.** Le règlement différencie drainage, annulation et tour terminal. L’admission du tour final et l’écriture d’état terminal ne se déduisent pas d’une échéance reçue. A décrit pause/settlement et drainage; B précise horloge et mode final; frontière 04/06 encore locale. · [B4-C022](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine_timeout.go#L154-L282) · P2B-UNITE-B-B4-C022
- <a id="clause-311"></a> **RecordFactLegacyDescriptions.** Les anciennes descriptions reconnues servent de signatures de migration par niveau. Elles établissent une compatibilité documentaire distincte de l’ensemble des entrées reconnues par le décodeur. Reconnaissance descriptions historiques, préservation custom et réparation schéma; pas réécriture arbitraire. · [B4-C054](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input_legacy.go#L43-L54) · P2B-UNITE-B-B4-C054
- <a id="clause-326"></a> **AssetStore.DeleteByHost.** Filtre global, effet et limites de qualification dans la [fiche `delete_assets_by_host`](#outil-delete-assets-by-host). [B5-C006](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L1420-L1450) · P2B-UNITE-B-B5-C006
- <a id="clause-328"></a> **compactFinding / listFindings.** Le nombre de constats est borné par exploration. Le handler peut absorber l’erreur de liste, alors qu’une erreur d’hydratation des identités remonte. Des flags et détails annoncés par la description hôte restent absents de la projection. List findings cap 500, list facts cursor et bornes; projection et erreurs distinctes. Nouvelle vérification locale listFindings. · [B5-C012](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1143-L1216) · P2B-UNITE-B-B5-C012
- <a id="clause-329"></a> **toolListTasks / toolListLLMProfiles.** L’outil tâches peut dégrader sa vue si les profils ou activités manquent. La lecture des profils propage l’erreur de store et exclut les données sensibles exposées sur d’autres interfaces. Liste tâches et profils distinctes, cache/activité best effort, pas snapshot cohérent. · [B5-C014](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L202-L264) · P2B-UNITE-B-B5-C014
- <a id="clause-330"></a> **addOneGoal / setGoals.** Chaque but ouvre un nœud puis tente sa liaison d’origine. Les callbacks agrégés après succès et la reprise optionnelle n’attestent pas le traitement par le planificateur. Single/batch, erreurs indexées; notification selon callbacks, distinct de record_fact. · [B5-C015](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2192-L2288) · P2B-UNITE-B-B5-C015
- <a id="clause-334"></a> **FindingRecorder et TrafficCaptureChecker.** Recorder de constat et vérificateur de capture sont deux interfaces distinctes. Le substitut du recorder vérifie un seuil de notification mais ne démontre pas à lui seul la transaction du vrai store. Handler confirme fingerprint puis triage, force_register et résultat normal doublon ; recorder conditionnel et rejet refs sans recorder. Dépendances du recorder non certifiées par cette seule lecture. Handler confirme première ligne node, ID autonome, bound/not_bound et retrait des heads ; liaison ne vaut pas preuve de but. B complète accès/recorder. · [B5-C023](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_recorder.go#L11-L26) · P2B-UNITE-B-B5-C023
- <a id="clause-a-13515"></a> **RetargetTask/retargetTaskHandler.** Après mutation DB, met à jour Goal en mémoire, parcourt jusqu’à 500 intents et traite ceux dont le résumé contient l’ancien hôte; KillWork et certains accès best effort, compte les SetNodeState réussis, seed et Notify. · [P2A-13515](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/retarget.go#L20-L72)
- <a id="clause-a-13520"></a> **FindingsCSV/csvCell.** CSV agrégé trié, BOM UTF-8, champs de synthèse, nombre de bindings et IDs; corps long omis. Certains premiers caractères sont préfixés par apostrophe. · [P2A-13520](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/report/findings.go#L202-L243)
- <a id="clause-a-13525"></a> **goalGateCheck.** Contrôle syntaxique de goal HTTP : marqueur de dérogation explicite, longueur et présence d’un motif cible. P2A-13444 appelle ce contrôle alors que P2A-13436 montre le contrôle local différent de spawn_task. · [P2A-13525](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goal_gate.go#L9-L42)
- <a id="clause-a-13552"></a> **FingerprintTarget/fingerprintTaskAsync.** Probe hôte automatique distinct du catalogue: no-op si store/cible invalide, dédup par fait existant sur fenêtre 100, budget 4 s et client 3 s, garde d’URL et redirections bornées, lecture 256 KiB. Ecrit fait système source tool_output/confidence observed, lien origine best effort et warning non-error; wrapper asynchrone journalise erreur. · [P2A-13552](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/target_fingerprint.go#L95-L166)

### Norma et cycle de vie

- <a id="clause-025"></a> **Décoration et schéma.** Le décorateur peut substituer description et schéma en conservant RawInput et le comportement délégué. record_fact fait l’objet d’une réparation spécifique de projection. L’injection générique reste bornée aux scalaires du premier niveau. Décorateur conserve RawInput et délègue; réparation spéciale record_fact. Defaults scalaires de premier niveau, valeurs absentes/null/chaîne vide; zéro et false non remplacés. Defaults scalaires et top-level, vide/null/absent, zéro/false explicites. Schéma facts, réparation et formes héritées; migration et runtime distincts. Refresh préserve enabled/agents et flags one-time, réparation record_fact spécifique. · [T05-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/toolcatalog.go#L157-L261) · P2B-UNITE-A-A06-K028
- <a id="clause-027"></a> **Projection BM25.** La projection lexicale est désactivée par défaut. Lorsqu’elle s’applique elle classe le jeu déjà assemblé, retient jusqu’à la borne et préserve le socle et les capacités différées prévues. BM25 opt-in, seuil 20, top 12; aucune recherche vectorielle dans cette voie. Projection sans création, conserve ordre et replis; A ajoute départage et protections. · [T05-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/toolrag.go#L22-L197) · P2B-UNITE-A-A06-K030
- <a id="clause-030"></a> **Statistique d’invocation.** Le compteur d’usage enveloppé écrit avant le handler et ignore l’échec du journal pour l’appel. L’attribution est celle du contexte de ce wrapper. Appels directs, résultat effectif et compteurs de transport gardent leur portée propre. Journal avant Call, erreurs journal non bloquantes, archives agrégées; mesure tentative non succès. Usage début appel distinct de tool_use/result et succès; lecture agrégée différente. B projette historique commandes et agrégation, A établit compteur de catalogue seulement; erreur UI vide non réconciliée localement. Meter skills avant handler, erreur journal non bloquante, found et longueur; non succès. · [T03-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/tool_usage.go#L39-L56) · P2B-UNITE-A-A06-K033
- <a id="clause-037"></a> **Faits : forme publiée.** La projection publie facts seul. Le décodeur accepte deux formes héritées sous validations propres avant les mutations. Les annotations préservées à l’édition de schéma ne rendent pas effectifs des defaults imbriqués. Décorateur conserve RawInput et délègue; réparation spéciale record_fact. Schéma facts, réparation et formes héritées; migration et runtime distincts. Refresh préserve enabled/agents et flags one-time, réparation record_fact spécifique. RawInput, validation préalable, batch aligné et IsError partiel spécifique; single historique. Alias anchors normalisés et égalité, refus structure avant toute écriture. · [B3-C01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input.go#L61-L192) · P2B-UNITE-A-A06-K040
- <a id="clause-045"></a> **Composition ordonnée.** L’ordre d’augmentation est base et extras, résolution, projection sélective, workflow de preuve, puis récupération de panic. Les ajouts ultérieurs ne traversent pas nécessairement cette suite. Ordre base/extras, resolve, RAG, finding workflow, panic guard; wrappers conservent RawInput. Panic guard convertit panic de Call; RawInput conservé; pas extension aux goroutines externes. Ordre exact pipeline; RAG ne crée rien, post-traitements peuvent modifier liste. · P2B-UNITE-A-A06-K049
- <a id="clause-046"></a> **Frontière CoreTool.** L’acquis historique distingue objet outillé, registre, spécification, contexte et résultat. Schéma, politique d’appel et effets en store vivent dans des responsabilités séparées. Résultat métier JSON textuel et erreur d'outil distincte d'erreur Go. Réemploi étude 03, B explicite dispatch; Call direct ne garantit pas même chaîne de validation. Norma harness/tools.go et tool/helpers.go confirment capOutput par bloc texte, CaptureOnce, boundary et Extra séparé. A réemploie le comportement SDK ; intégration hôte distincte. · [T05-01](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/tool.go#L22-L175) · P2B-UNITE-A-A06-K050
- <a id="clause-047"></a> **Outils génériques SDK.** Les primitives SDK et les outils d’hôte sont montés en étapes distinctes. Le registre Norma conserve la première position mais remplace l’objet lors d’un ajout homonyme. Neuf defaults SDK, remplacement par nom ordre stable; adaptations ARTEX séparées. Base SDK et options réemployées; gestionnaire processus et nettoyage pas complètement rapprochés dans ces fiches A. Gestion processus SDK réemployée; branches Wait/foreground et cleanup restent à rapprocher au primaire. NewBash/runBash relus : exposition background conditionnelle, commande non vide et timeout120 cap600, managed si Tasks et enabled sinon sync. Gestionnaire lui-même reste frontière T06-04/B4-C032. nil vs vide non nil et ajouts conditionnels du SDK; montage hôte ne clôt pas ensemble final. · P2B-UNITE-A-A06-K051
- <a id="clause-048"></a> **Adaptation des fichiers.** Les adaptateurs hôtes remplacent certaines primitives de fichiers au montage par des objets liés au répertoire de travail, à la position du contexte et à l’identité de run lorsqu’elle est disponible. Sept handlers remplacés; racine, identité, capture après exécution. Sept adaptateurs gardent métadonnées, identité fichier et capture hôte; pas propagation universelle. · P2B-UNITE-A-A06-K052
- <a id="clause-049"></a> **Composition conversationnelle.** Le montage conversationnel distingue les rôles d’orchestration et l’ajout d’un adaptateur Web après l’augmentation. Le champ d’application des wrappers doit suivre ce point de montage. Orchestrateurs sans base SDK fichiers, ajouts options séparés; WebFetch hôte distinct. Composition par rôle avant ajouts session SDK; absence de base n'implique pas absence des ajouts. WebFetch hôte, proxy/garde et projection bornée; pas preuve retry/cache ni temporisation par redirection. · P2B-UNITE-A-A06-K053
- <a id="clause-051"></a> **Replay des unlocks.** Le rejeu extrait le nom des appels historiques à Skill, puis sollicite le callback courant. La présence d’un appel historique ne démontre ni succès ancien ni droit d’accès actuel. Noms différés ≠ schémas immédiats; gating par skill et métas distinctes. Index trié borné et noms différés segment final; cache et schéma ne sont pas visibilité effective. Rejeu des noms Skill depuis historique, ne valide pas succès de l'ancien appel. Registry.Tool relu : schéma name/args, erreur unknown avant callback, instructions Extra distinctes de l’accusé Content et OnInvoke. · [T06-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/deferred.go#L76-L97) · P2B-UNITE-A-A06-K055
- <a id="clause-052"></a> **Contexte de tâche.** Le contrôle d’ExplorationStore et celui d’AssetStore apparaissent dans des handlers distincts. Un nom connu dans le secours taskless peut être refusé par manque de contexte. Injection via registre sans exploration, instances existantes prioritaires; disponibilité locale conditionnelle. Registre de secours avec AssetStore et sans exploration; refus explicite local. ReadOnly/Concurrent vs write defaults et RawInput; callback local ne remplace pas politique globale. Résultat métier JSON textuel et erreur d'outil distincte d'erreur Go. · P2B-UNITE-A-A06-K056
- <a id="clause-053"></a> **Panic et erreurs.** La garde de panic enveloppe l’appel après l’augmentation, conserve RawInput et transforme le panic du handler en résultat d’erreur. Le montage des hooks et la résolution précèdent cette garde. Ordre base/extras, resolve, RAG, finding workflow, panic guard; wrappers conservent RawInput. Panic guard convertit panic de Call; RawInput conservé; pas extension aux goroutines externes. Ordre exact pipeline; RAG ne crée rien, post-traitements peuvent modifier liste. Norma harness/tools.go et tool/helpers.go confirment capOutput par bloc texte, CaptureOnce, boundary et Extra séparé. A réemploie le comportement SDK ; intégration hôte distincte. findingWorkflowTools confirme retrait du binding et des outils reporter, copie des schémas et décoration ; report_finding neutralise les refs quand off, add_hint les refuse ; description invalide hint trop absolue. · [T05-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/assembly.go#L62-L121) · P2B-UNITE-A-A06-K057
- <a id="clause-055"></a> **Annulation et capture non homogènes.** Les types déclarés d’outils personnalisés n’emploient pas tous la même enveloppe de temps ni le même canal de résultat. Le crédit porte sur le montage déclaré et la limite défensive, indépendamment de l’usage de ces capacités. Les trois handlers confirment leurs budgets distincts et projections ; script exit/timeout textuel, HTTP cap 1MiB et read error ignorée, command délègue Bash. HTTP rendu, délai, proxy/garde, retour status/body; erreurs de lecture non projetées, statut HTTP distinct de IsError. Proxy/transport direct et régulation distincte; pas mêmes mécanismes queue/cache/retry. · P2B-UNITE-A-A06-K059
- <a id="clause-117"></a> **CI : couverture déclarative.** La CI déclare plusieurs familles de compilation et de tests et des conditions propres à certaines suites. Un workflow versionné n’est pas un résultat de suite. CI Go/web/Python/shell et service PG; assertion de configuration, non exécution. B ajoute politique de mise à jour des images/actions; A contrôle pin et CI mais pas la planification Dependabot dans ces fiches. · P2B-UNITE-A-A06-K128
- <a id="clause-119"></a> **Consultations : identités et pagination.** Le curseur Facts et son total sont indépendants. La lecture par ID préfère le local, avec sources directes admissibles et état terminal pour l’intention héritée. Le plafond Findings vaut par exploration et la projection n’est pas exhaustive. List findings cap 500, list facts cursor et bornes; projection et erreurs distinctes. Nouvelle vérification locale listFindings. Couverture agrégée, dénominateur positif et lecture scope best effort, scope hérité direct. Source directe et local prioritaire, fusion/tri/pagination, exclusion selon état source. · [B4-C065](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go#L117-L283) · P2B-UNITE-A-A06-K130
- <a id="clause-140"></a> **Composition par rôle.** La composition du planificateur utilise store et identité de tâche, puis filtre la base de couverture avant augmentation et libération différée. Worker, main agent et chat ont des bases propres. Une preuve pour le planificateur ne porte que sur ce rôle. Orchestrateurs sans base SDK fichiers, ajouts options séparés; WebFetch hôte distinct. Composition par rôle avant ajouts session SDK; absence de base n'implique pas absence des ajouts. Montage MainAgent et options, cleanup et replay après reprise; ne pas assimiler base à registre final. nil vs vide non nil et ajouts conditionnels du SDK; montage hôte ne clôt pas ensemble final. · [B4-C058](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/planner.go#L586-L608) · P2B-UNITE-A-A06-K162
- <a id="clause-141"></a> **WebFetch hôte.** L’adaptateur hôte de la lecture Web porte des contrôles de transport et de redirection selon le contexte. Il reste distinct de l’objet natif Norma et de l’outil HTTP personnalisé. Orchestrateurs sans base SDK fichiers, ajouts options séparés; WebFetch hôte distinct. WebFetch hôte, proxy/garde et projection bornée; pas preuve retry/cache ni temporisation par redirection. · [T06-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/webfetch.go#L25-L63) · P2B-UNITE-A-A06-K164
- <a id="clause-142"></a> **Sept adaptateurs de fichiers.** Les sept primitives de fichiers substituées gardent leur interface SDK. L’hôte ouvre la racine du run sous l’identité applicable, ferme la ressource et garde son propre contrat de capture. Sept handlers remplacés; racine, identité, capture après exécution. Sept adaptateurs gardent métadonnées, identité fichier et capture hôte; pas propagation universelle. Capture, CaptureOnce et spillOutput relus : limite octets, notice slack, chemin absolu et permissions, repli truncate. Oracle spécifique demeure P1, non exécuté. Identité fichier et répertoire run; B précise préparation temporaire Norma et refus local. · [T05-03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/filetools.go#L34-L100) · P2B-UNITE-A-A06-K165
- <a id="clause-143"></a> **Identité système conditionnelle.** L’identité de fichier sous Linux est installée et vérifiée sur le fil exécutant le callback. Un défaut de configuration empêche l’entrée. Cette preuve ne s’étend pas à d’autres fils ou processus. Identité thread Linux, autres OS refus explicite, lien physique variante other; pas garantie portable. Identité fichier et répertoire run; B précise préparation temporaire Norma et refus local. Linux drapeau système et erreur setup, assertions locales; non garantie portable. Variante non Linux retourne indisponibilité, résolution évite normalement cette voie. · [B4-C024](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/filetools_identity_linux.go#L26-L71) · P2B-UNITE-A-A06-K166
- <a id="clause-145"></a> **Session, événements et propriétaire.** Attribution du run, session propriétaire de la capture et événements de terminaison sont des objets distincts. Une enveloppe vide possède ses valeurs zéro. La fermeture est une opération propre à l’objet. Client retenu même si listing échoue; cleanup ferme/révoque/libère. DELETE conditionnel best effort, attente bornée et cleanup; pas fermeture certifiée de toutes ressources. Attribution contexte zéro si absent, ownership cleanup des ressources et événements séparés. · P2B-UNITE-A-A06-K168
- <a id="clause-208"></a> **Raccordement de l’enrichissement après écriture.** La note historique signale un appelant absent. Au pin ARTEX, le chemin Engine–Worker–insert_assets raccorde une demande d’enrichissement après upsert. Admission de l’actif, mise en file et achèvement du job sont trois effets distincts. · [A06-SA0001](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docs/scanner-user-agent.md) · P2B-UNITE-A-A06-SA0001
- <a id="clause-209"></a> **Réparation/migration record_fact : reprise et préservation.** La réparation de schéma protège contre l’écrasement concurrent, et le refresh de texte suit une autre voie. Les erreurs de lecture, décodage ou mise à jour empêchent la clôture du cas de migration sans effacer les précédentes opérations. Décorateur conserve RawInput et délègue; réparation spéciale record_fact. Schéma facts, réparation et formes héritées; migration et runtime distincts. Refresh préserve enabled/agents et flags one-time, réparation record_fact spécifique. Reconnaissance descriptions historiques, préservation custom et réparation schéma; pas réécriture arbitraire. · [B3-C03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/fact_input_schema.go#L28-L94) · P2B-UNITE-A-A06-FM0084
- <a id="clause-210"></a> **Décomposition goals : exception au montage.** La décomposition monte directement les écritures goals et contraintes, et le scope si ses dépendances sont disponibles. La liste est remise à la session hors résolveur ARTEX. Le retry est attaché à l’absence de but persisté et à des assertions propres. Décomposeur monte directement trois outils selon contexte, sans augmentation/résolution/meter; commentaire ne prévaut pas sur code. · [B2-C09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/goals.go#L154-L195) · P2B-UNITE-A-A06-FM0088
- <a id="clause-211"></a> **Bail : différence entre consultation et acquisition.** Le statut de l’attente peut signifier observation, réservation ou branche sans mécanisme. Le drapeau ReadOnly et le champ acquired ne démontrent donc pas à eux seuls une réservation réelle. Lecture état et attente peuvent acquérir malgré readTool; garde inactive ne prouve pas réservation. · [B5-C002](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2864-L2908) · P2B-UNITE-A-A06-FM0089
- <a id="clause-212"></a> **Catalogue persistant, résolution et reset.** Seed, migration de liaisons, refresh de schéma et reset peuvent aboutir à des états différents. Les preuves de convergence restent attachées à leur opération, notamment pour les liaisons de preuves spécialisées. Seed non destructif, refresh préserve activation/liaisons, reset et migrations distincts. CRUD plateforme et santé, mêmes stores mais surface et binding distincts de routes web. Migrations ciblées, bindings anciens et flags; helper historique et comptes distingués. Refresh préserve enabled/agents et flags one-time, réparation record_fact spécifique. · [T03-07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L558-L725) · P2B-UNITE-A-A06-FM0090
- <a id="clause-213"></a> **Compositions de rôles et délégation cross-task.** Les différences entre rôles sont voulues dans les montages documentés. Les injections génériques et la différence liste nil ou vide empêchent de déduire la capacité finale de la liste de base. L’exception du décomposeur et le parcours des questions latérales restent distincts. Décomposeur monte directement trois outils selon contexte, sans augmentation/résolution/meter; commentaire ne prévaut pas sur code. Montage MainAgent et options, cleanup et replay après reprise; ne pas assimiler base à registre final. · P2B-UNITE-A-A06-FM0091
- <a id="clause-214"></a> **Contrats métier : effets partiels et statut de preuve.** Les lots préservent leurs effets propres. Les appuis directs établissent la séparation corps et lignes SQL, le savepoint d’événement, les retours du registre de couverture et les deux écritures indépendantes de la preuve de but. Création/fermeture/réouverture et contrôle d'artefact de couverture; lien avec 05 sans effacer validation locale. **Portée.** La clôture des variantes cataloguées se lit dans chaque fiche. Les fiches qui gardent un contrat entier à vérifier ne sont pas promues par cette synthèse. · P2B-UNITE-A-A06-FM0092
- <a id="clause-215"></a> **Projections et lecture inter-task.** Les lectures du graphe, du digest et des traces ne partagent pas un curseur. Les différences de limites, d’identités héritées et d’erreurs absorbées sont conservées dans chaque fiche. · P2B-UNITE-A-A06-FM0093
- <a id="clause-216"></a> **Catalogue persistant, résolution et reset — suite FM0090.** La portée du reset forcé exclut la réécriture de system, kind, exec et deferred en cas de conflit. Les deux écritures de configuration personnalisée remplacent leurs données, avec une gestion différente du champ enabled omis. · P2B-UNITE-A-A06-VF0091
- <a id="clause-228"></a> **Registry et DefaultTools.** Registry remplace un objet homonyme sans déplacer sa première position. Les DefaultTools et la fusion de textes destinés au fournisseur décrivent d’autres étapes du SDK. Neuf defaults SDK, remplacement par nom ordre stable; adaptations ARTEX séparées. · [T05-02](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/registry.go#L12-L67) · P2B-UNITE-B-T05-02
- <a id="clause-229"></a> **ValidateInput.** La validation native vérifie requis, types et formes structurées. Une contrainte de schéma non contrôlée à cet étage peut être traitée par le handler, selon le contrat. · [T05-07](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/schema.go#L13-L83) · P2B-UNITE-B-T05-07
- <a id="clause-230"></a> **execOne.** Le harness résout, valide selon le mode de l’objet et applique ses décisions avant l’appel. Le contexte, les hooks et le traitement de la sortie sont distincts du retour du handler. · [T06-01](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/tools.go#L28-L124) · P2B-UNITE-B-T06-01
- <a id="clause-231"></a> **capOutput.** La sortie texte est capturée et bornée en octets, puis cadrée selon l’option en vigueur. En présence du répertoire approprié, le dépassement peut produire une restitution préfixe et un artefact. Cela n’établit pas le succès métier. Capture, CaptureOnce et spillOutput relus : limite octets, notice slack, chemin absolu et permissions, repli truncate. Oracle spécifique demeure P1, non exécuté. Norma harness/tools.go et tool/helpers.go confirment capOutput par bloc texte, CaptureOnce, boundary et Extra séparé. A réemploie le comportement SDK ; intégration hôte distincte. · [T06-02](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/tools.go#L100-L150) · P2B-UNITE-B-T06-02
- <a id="clause-232"></a> **assemblage et cleanup du run.** Le cleanup travaille sur les ressources réellement acquises au montage. Clients MCP, références navigateur et bail s’arrêtent sur des voies distinctes. Client retenu même si listing échoue; cleanup ferme/révoque/libère. DELETE conditionnel best effort, attente bornée et cleanup; pas fermeture certifiée de toutes ressources. Attribution contexte zéro si absent, ownership cleanup des ressources et événements séparés. · [T06-03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/worker.go#L586-L587) · P2B-UNITE-B-T06-03
- <a id="clause-233"></a> **gestion du cycle de vie des sous-processus.** Le SDK suit l’état des sous-processus de session. Une échéance de Wait ne signifie pas l’arrêt, contrairement à sa voie d’annulation. Cleanup dispose de sa propre responsabilité. Base SDK et options réemployées; gestionnaire processus et nettoyage pas complètement rapprochés dans ces fiches A. Gestion processus SDK réemployée; branches Wait/foreground et cleanup restent à rapprocher au primaire. · [T06-04](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/task.go#L484-L639) · P2B-UNITE-B-T06-04
- <a id="clause-234"></a> **NewStdioClient et stdioCloser.Close.** La fermeture stdio libère stdin et contrôle le processus direct, avec certaines erreurs ignorées. L’échec de handshake suit cette voie de nettoyage. Le devenir des descendants demande un crédit distinct. Stdio Norma avec identité et environnement hôte; HTTP/SSE client ARTEX, délais et fermeture distincts. · [T06-07](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/mcp/stdio.go#L11-L60) · P2B-UNITE-B-T06-07
- <a id="clause-256"></a> **AugmentTools.** Les liaisons du résolveur et le post-traitement de preuve peuvent modifier le jeu de base ou le jeu déjà projeté lexicalement. · [B2-D03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/assembly.go#L60-L94) · P2B-UNITE-B-B2-D03
- <a id="clause-257"></a> **NewSession, options et registre final.** Dans Norma, une liste nil sélectionne les outils par défaut et une liste vide explicite les écarte. Les options ajoutent ensuite des capacités sous leurs propres conditions. La présence d’un gestionnaire et l’ajout tardif des méta-outils ont des conditions distinctes. Composition par rôle avant ajouts session SDK; absence de base n'implique pas absence des ajouts. nil vs vide non nil et ajouts conditionnels du SDK; montage hôte ne clôt pas ensemble final. · [B3-C04](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/agentcore/agentcore.go#L283-L363) · P2B-UNITE-B-B3-C04
- <a id="clause-258"></a> **Chat, capacités ajoutées par les options.** Le chat sélectionne base, options et TodoStore selon le rôle. Une exclusion de la base immédiate ne prouve pas l’absence du nom dans toutes les voies de résolution. Orchestrateurs sans base SDK fichiers, ajouts options séparés; WebFetch hôte distinct. Composition par rôle avant ajouts session SDK; absence de base n'implique pas absence des ajouts. · [B3-C05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/chat.go#L172-L248) · P2B-UNITE-B-B3-C05
- <a id="clause-283"></a> **AbortReason.** La restitution de l’annulation distingue cause typée, délai et annulation générique. Cette cause projetée n’est pas une preuve indépendante de fermeture de ressources. Cause métier et annulation générique distinctes; confirmation primaire AbortReason, contexte vivant false, échéance/cancel/autre projetés. · [B4-C017](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/cancelcause.go#L74-L94) · P2B-UNITE-B-B4-C017
- <a id="clause-284"></a> **resumeSession.** La reprise de session distingue chargement initial et erreur de lecture. Le wrapper propage l’erreur en donnant l’identifiant concerné. Erreur de reprise contextualisée, distinction premier chargement et transcript. · [B4-C018](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/session.go#L9-L19) · P2B-UNITE-B-B4-C018
- <a id="clause-285"></a> **MainAgent.Chat, options et reprise.** Le chat principal raccorde ses états différés, transcript et options de sortie, puis ferme sa session. La question latérale qui n’exécute pas de tool_use constitue une autre voie. Montage MainAgent et options, cleanup et replay après reprise; ne pas assimiler base à registre final. · [B4-C019](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/mainagent.go#L144-L216) · P2B-UNITE-B-B4-C019
- <a id="clause-286"></a> **TestConnection.** La sonde utilise une liste vide, un délai et aucun travail de fond. Elle rejette un appel d’outil ou un résultat textuel vide. Sa réussite ne qualifie pas la disponibilité de la session standard. A oracle d'absence de tools et refus tool call; B décrit options de sonde. Oracle non preuve de tous paramètres. · [B4-C020](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/provider.go#L663-L739) · P2B-UNITE-B-B4-C020
- <a id="clause-289"></a> **RunAsFileToolIdentity.** La lecture d’identité prend un instantané. Le cas nul appelle directement le callback, et l’identité non nulle sélectionne l’implémentation de plateforme. Sept adaptateurs gardent métadonnées, identité fichier et capture hôte; pas propagation universelle. · [B4-C023](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/filetools_identity.go#L15-L36) · P2B-UNITE-B-B4-C023
- <a id="clause-290"></a> **runWithFileIdentity.** Une demande explicite de séparation échoue sur les variantes qui ne disposent pas du mécanisme, tandis qu’un callback à identité nulle et l’environnement hôte conservent leurs voies propres. Identité thread Linux, autres OS refus explicite, lien physique variante other; pas garantie portable. Env filtré sous privilège séparé, keep MCP et variantes OS; pas inventaire global secrets. · [B4-C025](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/filetools_identity_other.go#L7-L14) · P2B-UNITE-B-B4-C025
- <a id="clause-292"></a> **setNoNewPrivileges.** La protection système est appliquée sur le fil appelant lorsque disponible. La variante Unix hors Linux peut retourner une indisponibilité, distincte du chemin qui écarte déjà l’identité par défaut. Linux drapeau système et erreur setup, assertions locales; non garantie portable. Variante non Linux retourne indisponibilité, résolution évite normalement cette voie. · [B4-C029](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/execpriv_linux.go#L15-L26) · P2B-UNITE-B-B4-C029
- <a id="clause-293"></a> **webFetchRunner.** La primitive de lecture Web projette statut et texte borné, avec traitement spécifique du HTML et erreur de transport rendue via le statut de l’outil. WebFetch hôte, proxy/garde et projection bornée; pas preuve retry/cache ni temporisation par redirection. · [B4-C033](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/webfetch.go#L208-L282) · P2B-UNITE-B-B4-C033
- <a id="clause-294"></a> **NewWebSearch / WebSearchProbe / webSearchRunner.** La construction de recherche vérifie le fournisseur déclaré. L’insuccès de préparation conditionne la présence de la capacité en session. Le retour du handler est une vue bornée. Options WebSearch et commutateurs A; B précise construction/probe/runner et bornes, pas tous oracles raccordés. · [B4-C034](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/websearch.go#L80-L222) · P2B-UNITE-B-B4-C034
- <a id="clause-318"></a> **RunInfo / WithRunInfo / RunInfoFrom.** L’attribution de run sépare tâche, exploration, intention et session. L’absence de contexte donne les identités zéro. La présence de l’attribution est contrôlée par les outils qui en dépendent. Attribution contexte zéro si absent, ownership cleanup des ressources et événements séparés. · [B4-C066](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/runinfo.go#L18-L47) · P2B-UNITE-B-B4-C066
- <a id="clause-319"></a> **extraHardLinks.** Sous Unix le prédicat utilise un nombre de liens lorsqu’il dispose d’un Stat_t. Le test du prédicat et le contrat global de confinement sont distincts. Identité thread Linux, autres OS refus explicite, lien physique variante other; pas garantie portable. · [B4-C067](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/filetools_unix.go#L1-L14) · P2B-UNITE-B-B4-C067
- <a id="clause-320"></a> **extraHardLinks.** La variante sans support retourne toujours faux pour le prédicat de liens physiques. Elle ne reçoit pas le crédit porté par l’implémentation Unix. Identité thread Linux, autres OS refus explicite, lien physique variante other; pas garantie portable. · [B4-C068](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/filetools_other.go#L1-L9) · P2B-UNITE-B-B4-C068
- <a id="clause-321"></a> **UntrustedBoundaryEnabled.** Le cadrage des données non fiables est actif par défaut dans la configuration locale. Cette option de restitution ne confère pas d’autorité au contenu cadré. Boundary active par défaut et valeurs normalisées, tests statiques; ne garantit pas innocuité des données. · [B4-C069](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/untrusted_boundary.go#L8-L24) · P2B-UNITE-B-B4-C069
- <a id="clause-324"></a> **module et dépendances directes déclarées.** Le manifeste Norma porte ses propres contraintes de version Go et dépendances. Le module intégrateur ARTEX choisit à son tour une révision de résolution. Les deux déclarations ont leur propre provenance. Identité module historique et remplacement épinglé, dépendances SDK déclarées, pas build exécuté. · [B4-C074](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/go.mod#L1-L11) · P2B-UNITE-B-B4-C074
- <a id="clause-325"></a> **beginSettlement / filterToolSchemas.** Le règlement retire certains schémas de la projection émise selon sa garde de prompt. Le registre d’exécution et les contrôles d’autorité restent des étapes distinctes. beginSettlement et filterToolSchemas relus : config/prompt, message et état settling, filtre noms dans schémas, pas retrait du registre ni preuve d’interdiction effective. · [B4-C075](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/query.go#L606-L639) · P2B-UNITE-B-B4-C075
- <a id="clause-331"></a> **résolution d’outils et ajout interactif.** L’instance de tâche précède le secours. Le raccordement du terminal est un ajout conditionnel postérieur au filtre. L’ordre démontre une différence de montage, avec qualification défensive de l’exposition. Erreur ListTools retourne la base avant opérations suivantes; fail-open de ce filtre seulement. Injection via registre sans exploration, instances existantes prioritaires; disponibilité locale conditionnelle. · [B5-C019](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L319-L373) · P2B-UNITE-B-B5-C019
- <a id="clause-a-13512"></a> **pollLoopDetector.onToolUse/onToolResult.** Le détecteur corrèle les résultats par toolUseID; ne compte pas les résultats en erreur; normalise la sortie sans fences puis compare signature et hash, avec présence de sleep et seuil de répétition. · [P2A-13512](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/antipoll.go#L12-L100)
- <a id="clause-a-13536"></a> **enabledToolsFromSetting/IsToolEnabled/GetEnabledTools/SetEnabledTools.** Liste d’entrée dans matching intercept distincte du registre d’outils. Lookup runtime défaut si absent/malformé; échec load retourne true pour entrer dans matching. Lecture admin retourne erreur JSON; sauvegarde puis invalidation cache. · [P2A-13536](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/intercept/intercept.go#L349-L443)
- <a id="clause-a-13537"></a> **interceptGet/SetToolConfig/interceptDetail/interceptExecution.** API expose enabled_tools, nil normalisé en [] avant Set; détail et navigation distinguent approval invalide, absent, supprimé ou exécution indisponible (400/404/410/409), renvoie session/seq/items pour exécution trouvée. · [P2A-13537](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/intercept.go#L685-L712)
- <a id="clause-a-13556"></a> **Activity/ChatAttachment/Tool.** Types clients distinguent tool_use/result, intent synthétique et usage, seq/id/error/detail/source; pièce jointe chemin relatif et abs optionnel; Tool stocké key/system/schema/agents/enabled/kind/exec/deferred/calls. · [P2A-13556](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/types.ts#L639-L683)

### Ingestion et provenance

- <a id="clause-036"></a> **Insertion et effets partiels.** Un upsert peut précéder une erreur sur un effet auxiliaire. L’index de réponse compte la projection de l’écriture de l’item, indépendamment du nombre d’objets dérivés que les catégories spécialisées peuvent écrire. AssetStore et lot typé, règles avant mutation; tâche dérivée du contexte. Upserts par type et effets annexes, succès/erreurs indexés; API HTTP distincte. SetTaskAssetSource exige association existante et conserve source_node_id si nil ; zéro lignes erreur ; insert_assets ignore cette erreur ; voie manuelle transactionnelle distincte. Upserts et faits séparés, compteurs ne désignent pas uniquement créations; pas transaction globale. Wrapper historique convertit erreur système du Checked en messages; upsert company antérieur, partiel. · P2B-UNITE-A-A06-K039
- <a id="clause-056"></a> **Formats confirmés dans le code.** Quatre formats alimentent le lecteur de scanners. BBOT est un import séparé. Le choix du format porte sur un fichier existant et ne prouve pas l’identité de son producteur. Quatre formats scanner et BBOT séparé; ingestion ≠ exécution producteur. Upserts et faits séparés, compteurs ne désignent pas uniquement créations; pas transaction globale. Imports appellent handlers directs et corroboration, non wrapper batch record_fact complet. Format choisi, pas attestation producteur; ouverture confinée, appel direct et compteurs/erreurs distincts. · [T07-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L144-L231) · P2B-UNITE-A-A06-K061
- <a id="clause-057"></a> **Lecture de fichier scanner.** L’ouverture vérifie le confinement et la nature du fichier. La voie de base hôte emploie, si active, l’identité d’exécuteur. Un chemin absolu résolu à l’intérieur de la racine est admissible malgré la description en relatif. Racine, ouverture identité, fichier régulier/limites; chemin absolu sous racine possible. Racine/base BBOT stricte vs fallback scanner et ouverture sous identité; limites distinctes. · [T07-02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L19-L137) · P2B-UNITE-A-A06-K062
- <a id="clause-058"></a> **Limites d’ingestion.** La sélection des exemples notables est bornée à 20 par famille. Le plafond de 50 000 actifs et faits se vérifie avant l’enregistrement source. Un dernier enregistrement admissible peut franchir le plafond par ses dérivés. 20 notables, seuil 50000 avant record et fan-out peut dépasser; pas plafond strict. JSONL par ligne, rejet hors borne et blancs; distinction limites globales. Seuil scanner avant record, BBOT accumule sans plafond global; pas preuve maximum strict. · [T07-07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L27-L309) · P2B-UNITE-A-A06-K063
- <a id="clause-059"></a> **Hôtes et URL.** La normalisation distingue hôte, URL HTTP(S) et suppression d’identifiants intégrés à certains champs. Elle conserve chemin et requête pour l’URL admissible. Elle ne s’étend pas à tous les détails fournis par les producteurs. Normalisation hôte/URL HTTP(S) et userinfo; préservation chemin/requête. · [T07-17](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L74-L131) · P2B-UNITE-A-A06-K064
- <a id="clause-060"></a> **Nmap XML : streaming.** La fin XML sans erreur exige le marqueur par nom local. Une erreur survenue après un hôte déjà traité peut produire un préfixe exploitable et truncated. Ce crédit ne vaut pas validation de schéma producteur. XML tronqué peut conserver hôtes complets; pas validation schéma XML; nmaprun requis en fin propre. Hôtes up/IP, ports ouverts, hostnames user, PTR détail; services web et autres distincts. Contrat historique V1 qualification complète vs import préfixe ARTEX; réemploi V1 non revalidé, différence de finalité. · [B2-C26](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L168-L200) · P2B-UNITE-A-A06-K065
- <a id="clause-061"></a> **Nmap XML : projection.** Les actifs viennent des hôtes actifs à IP valide et ports ouverts valides. Les noms utilisateur et les PTR n’ont pas la même destination dans la projection. Le service TCP reconnu comme Web reçoit sa projection URL. XML tronqué peut conserver hôtes complets; pas validation schéma XML; nmaprun requis en fin propre. Hôtes up/IP, ports ouverts, hostnames user, PTR détail; services web et autres distincts. Contrat historique V1 qualification complète vs import préfixe ARTEX; réemploi V1 non revalidé, différence de finalité. · [T07-03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L135-L282) · P2B-UNITE-A-A06-K066
- <a id="clause-062"></a> **JSONL borné par ligne.** Le lecteur JSONL commun traite ligne par ligne, ignore les vides et compte les surdimensionnées. La limite avec séparateur tient à la lecture par ligne, indépendamment de la borne de fichier ou d’objets. 20 notables, seuil 50000 avant record et fan-out peut dépasser; pas plafond strict. JSONL par ligne, rejet hors borne et blancs; distinction limites globales. Seuil scanner avant record, BBOT accumule sans plafond global; pas preuve maximum strict. · P2B-UNITE-A-A06-K067
- <a id="clause-063"></a> **Nuclei JSONL.** Le parseur Nuclei garde les résultats en observations. La sévérité normalisée et le détail du matcher décrivent le fichier. Un actif éventuel et un fait de scanner n’emportent pas création d’un constat confirmé. Nuclei observation non vérifiée; cible et détail matcher, corroboration séparée. · [T07-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L313-L369) · P2B-UNITE-A-A06-K068
- <a id="clause-064"></a> **HTTPX JSONL.** Le parseur httpx projette les champs typés dans un service HTTP. Titre et technologies peuvent figurer à la fois dans l’actif et le fait, indépendamment des autres données de détail. URL, IP, statut/longueur/titre/technologies; détail et actif distincts. · [T07-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L373-L420) · P2B-UNITE-A-A06-K069
- <a id="clause-065"></a> **ffuf JSON.** L’ouverture de l’objet et le décodage de results sont deux conditions. Une coupure après ouverture peut rendre truncated avec zéro résultat. Un objet valide sans results reste possible. Le service projeté et le détail ont des champs distincts. results[] streaming; objet sans résultats ou erreur après ouverture, préfixe et truncated. Objet results, préfixe et truncated; B précise cas sans résultats et détails de projection. · [T07-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L424-L506) · P2B-UNITE-A-A06-K070
- <a id="clause-066"></a> **Réutilisation du handler métier.** L’import scanne le fichier, délègue directement les actifs à insert_assets puis écrit les faits. L’erreur globale de lecture des faits peut venir après les actifs. Les succès d’upsert ne sont pas un nombre de créations distinctes. Upserts par type et effets annexes, succès/erreurs indexés; API HTTP distincte. Upserts et faits séparés, compteurs ne désignent pas uniquement créations; pas transaction globale. Quatre formats scanner et BBOT séparé; ingestion ≠ exécution producteur. Imports appellent handlers directs et corroboration, non wrapper batch record_fact complet. Format choisi, pas attestation producteur; ouverture confinée, appel direct et compteurs/erreurs distincts. · [B2-C23](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L167-L231) · P2B-UNITE-A-A06-K071
- <a id="clause-067"></a> **Déduplication de faits scanner.** Clé du rapprochement séquentiel dans la [fiche `ingest_scan_output`](#outil-ingest-scan-output). La lecture historique par pages est décrite avec les [compteurs d’ingestion](#ingestion). [T07-08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L234-L275) · P2B-UNITE-A-A06-K072
- <a id="clause-068"></a> **Provenance du scanner.** Le libellé de provenance du parseur peut être abaissé par la corroboration du write path. Les deux imports contournent le décodeur de lot de record_fact en appelant la méthode d’écriture ciblée. Le fichier ne prouve pas une exécution réelle. Quatre formats scanner et BBOT séparé; ingestion ≠ exécution producteur. Upserts et faits séparés, compteurs ne désignent pas uniquement créations; pas transaction globale. Imports appellent handlers directs et corroboration, non wrapper batch record_fact complet. Source déclarée tool_output peut être rétrogradée faute Evidence; ne pas traiter import comme preuve. · P2B-UNITE-A-A06-K073
- <a id="clause-069"></a> **BBOT : autorité du champ typé.** Le champ scope_distance explicitement zéro conditionne la projection typée en actif. Une valeur autre ou absente alimente l’intel de la voie prévue. Cette classification d’artefact ne décide pas d’une autorisation. BBOT 3.0.2 distribué dans son environnement et importeur séparé; dépendances modules distinctes du lock de base. Distance explicitement zéro et champs typés; données libres citées, pas autorité de scope implicite. Types projetables bornés, host URL cohérent, en-scope non projetable non reversé comme intel tiers. · [T07-10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest.go#L52-L181) · P2B-UNITE-A-A06-K074
- <a id="clause-070"></a> **BBOT : projection limitée.** Les propositions d’actif BBOT viennent d’un nombre limité de types et d’une cohérence du champ hôte pour les URL HTTP(S). Une observation en scope mais non projetable n’est pas promue automatiquement. BBOT 3.0.2 distribué dans son environnement et importeur séparé; dépendances modules distinctes du lock de base. Distance explicitement zéro et champs typés; données libres citées, pas autorité de scope implicite. Types projetables bornés, host URL cohérent, en-scope non projetable non reversé comme intel tiers. Événements accumulés, conversion d'actifs et faits tiers séparés; non projetables avant upsert. · [B2-C27](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest.go#L96-L181) · P2B-UNITE-A-A06-K075
- <a id="clause-071"></a> **BBOT : différences de confinement.** BBOT exige la base et la racine du run. Son ouverture et sa borne de ligne sont distinctes du fallback, du plafond de fichier et du parcours de composants du lecteur de scanners. Racine, ouverture identité, fichier régulier/limites; chemin absolu sous racine possible. Racine/base BBOT stricte vs fallback scanner et ouverture sous identité; limites distinctes. BBOT 3.0.2 distribué dans son environnement et importeur séparé; dépendances modules distinctes du lock de base. BBOT ne réutilise pas dédup scanner, compteurs propres. Pas plafond global BBOT équivalent ni dédup des faits scanner; accumulation locale. Seuil scanner avant record, BBOT accumule sans plafond global; pas preuve maximum strict. · [T07-11](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_tool.go#L59-L179) · P2B-UNITE-A-A06-K076
- <a id="clause-072"></a> **BBOT : mémoire et réingestion.** Le lecteur BBOT accumule d’abord les événements. Le handler rend distinctement le périmètre d’actifs et les écritures ou erreurs d’intel. L’absence de mécanisme de déduplication d’intel comparable au scanner ne qualifie pas la sécurité d’un rejeu. BBOT ne réutilise pas dédup scanner, compteurs propres. Pas plafond global BBOT équivalent ni dédup des faits scanner; accumulation locale. Événements accumulés, conversion d'actifs et faits tiers séparés; non projetables avant upsert. · [B2-C24](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/bbot_ingest_tool.go#L126-L178) · P2B-UNITE-A-A06-K077
- <a id="clause-073"></a> **Import de trafic externe.** La route externe limite le corps JSON et la taille du lot et tronque les corps texte avant délégation. Elle rend des compteurs par entrée distincts de ceux du scanner ou de HAR. JSON externe borné, corps tronqués et compteurs; RecordExternal distinct de HAR. RecordExternal confirme enveloppe sans tâche, host exigé, validation token/header, status0=>200, têtes synthétiques et ID arrivée ; spill avant transaction. Ne pas assimiler aux validations HAR. · [T07-13](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/traffic_ingest.go#L14-L61) · P2B-UNITE-A-A06-K078
- <a id="clause-074"></a> **HAR.** HAR possède des plafonds distincts à l’interface et dans le store, ainsi que des limites propres à l’export. L’adaptateur différencie store absent, entrée invalide, volume dépassé et erreur interne. HAR 1.2, limites et états par entrée, transaction SQL; import/export non interchangeables. HAR 1.2, limites, erreurs par entrée, import partiel; A ajoute budget décodé et plafond d'erreurs. Identité canonique et ID ARTEX préservé; A précise champs exclus et granularité timestamp. Transaction SQLite index/corps/réfs/FTS; A ajoute spill avant transaction et limite rollback fichiers. Import/export HAR, body borné et statuts HTTP; format distinct des CoreTools. · [B4-C008](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/traffic_har.go#L14-L96) · P2B-UNITE-A-A06-K079
- <a id="clause-146"></a> **Source des liens task-assets.** L’attribution enrichit une association existante et conserve l’ancien nœud source quand le nouveau est absent. Le handler insert_assets ignore le retour. Le succès de l’actif ne prouve pas l’attribution. AssetStore et lot typé, règles avant mutation; tâche dérivée du contexte. Upserts par type et effets annexes, succès/erreurs indexés; API HTTP distincte. SetTaskAssetSource exige association existante et conserve source_node_id si nil ; zéro lignes erreur ; insert_assets ignore cette erreur ; voie manuelle transactionnelle distincte. Association manuelle distincte de l'upsert agent; confirmation AttachAssetsToTask transaction, tous IDs et tâche vivante, provenance écrite après trigger; RegisterTaskAssetScopes non relu ici. · P2B-UNITE-A-A06-K169
- <a id="clause-147"></a> **Retrait de provenance historique.** La migration historique retire les associations de capture affectées, dégrade provenance et confiance et détache les compactions touchées. La migration ne reconstitue pas les preuves manquantes. Omission individualisée B : migration 0017 confirmée au primaire, capture ID retiré, provenance dégradée, digest actif concerné superseded et covers retirés. Aucune reconstruction de provenance. · P2B-UNITE-A-A06-K170
- <a id="clause-148"></a> **HAR : validation et limites.** L’import HAR valide l’enveloppe et les entrées. Le plafond est comparé avant reconnaissance du doublon, puis le budget débité lors des insertions réussies. Les erreurs d’item et la troncature du suffixe ont des compteurs séparés. HAR 1.2, limites et états par entrée, transaction SQL; import/export non interchangeables. HAR 1.2, limites, erreurs par entrée, import partiel; A ajoute budget décodé et plafond d'erreurs. Identité canonique et ID ARTEX préservé; A précise champs exclus et granularité timestamp. · P2B-UNITE-A-A06-K171
- <a id="clause-149"></a> **HAR : reconstruction et identité.** L’identité et l’enveloppe reconstruites dépendent des champs canoniques et des corps. Le timestamp et les URL sont normalisés. Un identifiant ARTEX valide peut être conservé au réimport. Cette identité ne démontre pas l’origine réseau. HAR 1.2, limites et états par entrée, transaction SQL; import/export non interchangeables. HAR 1.2, limites, erreurs par entrée, import partiel; A ajoute budget décodé et plafond d'erreurs. Identité canonique et ID ARTEX préservé; A précise champs exclus et granularité timestamp. · [T07-14](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/har.go#L201-L446) · P2B-UNITE-A-A06-K172
- <a id="clause-150"></a> **HAR : frontière transactionnelle.** La voie HAR vérifie le doublon avant la préparation des corps. Les métadonnées et références sont transactionnelles, avec l’index selon sa disponibilité. Les fichiers déjà externalisés restent hors de ce périmètre. HAR 1.2, limites et états par entrée, transaction SQL; import/export non interchangeables. Transaction SQLite index/corps/réfs/FTS; A ajoute spill avant transaction et limite rollback fichiers. · [T07-15](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/har.go#L611-L667) · P2B-UNITE-A-A06-K173
- <a id="clause-151"></a> **Trafic externe : sémantique distincte de HAR.** La voie externe vérifie méthode, en-têtes et présence d’un hôte, avec statut zéro ramené à 200. Ses enveloppes sont synthétiques. Le stockage de corps peut précéder un échec des lignes SQL, et ses règles d’URL diffèrent de HAR. JSON externe borné, corps tronqués et compteurs; RecordExternal distinct de HAR. RecordExternal confirme enveloppe sans tâche, host exigé, validation token/header, status0=>200, têtes synthétiques et ID arrivée ; spill avant transaction. Ne pas assimiler aux validations HAR. URL host, validation méthode/en-têtes, défaut status et identité arrivée; pas HAR ni idempotence. · [B4-C009](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/external.go#L32-L150) · P2B-UNITE-A-A06-K174
- <a id="clause-156"></a> **Extension Chrome, surface indépendante.** L’extension capture des événements, met en file des lots et envoie du texte normalisé. Échec HTTP et refus par item sous réponse réussie sont deux traitements différents. Arrêt et épuisement de la file ont des contrats distincts. A couvre démarrage/stop/queue et config; B précise persistance popup, comparer état de formulaire. Extension capture et lot, retries HTTP et absence de réinjection erreurs item; manifest et token distincts. Manifest v3, debugger/storage/tabs et all_urls; capacité déclarative seulement. · [T10-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/extension/background.js#L10-L207) · P2B-UNITE-A-A06-K185
- <a id="clause-202"></a> **nuclei.** La dépendance correspond à une déclaration nommée dans le dossier B. La recette, la famille de distribution et les crédits d’installation restent des preuves distinctes. Enrichisseur interne bibliothèque dnsx/client HTTP, mise en file et upserts; pas invocation CLI ni réussite attestée. · [A06-J001](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/Dockerfile#L72-L137) · P2B-UNITE-A-A06-J001
- <a id="clause-204"></a> **HTTP Go natif.** Le client HTTP d’enrichissement est une dépendance intégrée. Sa construction ne constitue pas un résultat observé de traitement. Enrichisseur interne bibliothèque dnsx/client HTTP, mise en file et upserts; pas invocation CLI ni réussite attestée. · [A06-J059](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L104-L127) · P2B-UNITE-A-A06-J059
- <a id="clause-205"></a> **ScopeSentry.** La voie d’import serveur et le contrat du catalogue MCP sont des responsabilités distinctes. Le nom partagé ne valide pas les effets ni la présence effective. · [A06-J060](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_scopesentry.go#L32-L115) · P2B-UNITE-A-A06-J060
- <a id="clause-217"></a> **Effets métier et preuve — suite FM0092.** Les dépendances de capture, d’accès et de stockage de preuve sont confrontées jusqu’à la relecture transactionnelle et à la projection segmentée. Les oracles distinguent l’atomicité SQL exercée et la simple substitution du recorder. Commutateur, constat autonome et portée task si présente, refus mutation héritée; pas permission universelle. KindFact, held verified par référence présente/validée selon type, pas vérification du corps Traffic dans handler. **Portée.** La disponibilité et l’autorité des montages sensibles conservent leurs limites. La couverture de chaque variante est portée par sa fiche. · P2B-UNITE-A-A06-VF0093
- <a id="clause-235"></a> **factProvenance et recordOneFact.** Le fait scanner sans Evidence peut perdre son origine tool_output faute de corroboration. Le libellé third_party_intel de BBOT est préservé même quand la corroboration manque. Les deux imports n’ont donc pas la même règle de provenance. Imports appellent handlers directs et corroboration, non wrapper batch record_fact complet. Nuclei observation non vérifiée; cible et détail matcher, corroboration séparée. Source déclarée tool_output peut être rétrogradée faute Evidence; ne pas traiter import comme preuve. Source/confidence serveur, corroboration activité locale et rétrogradation. · [T07-09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1949-L2055) · P2B-UNITE-B-T07-09
- <a id="clause-236"></a> **clés d’upsert des services.** L’identité d’un service HTTP porte sur l’URL normalisée. Les autres services et les hôtes ont leurs propres clés. Un résultat d’upsert ne garantit pas une nouvelle création. Upserts par type et effets annexes, succès/erreurs indexés; API HTTP distincte. Upserts et faits séparés, compteurs ne désignent pas uniquement créations; pas transaction globale. · [T07-12](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L706-L956) · P2B-UNITE-B-T07-12
- <a id="clause-237"></a> **New, doDNS et doHTTP.** Le moteur projette les résultats DNS et HTTP selon leur format. Les échecs d’upsert des projections n’ont pas le même retour que la demande ayant déclenché l’enrichissement. Enrichisseur interne bibliothèque dnsx/client HTTP, mise en file et upserts; pas invocation CLI ni réussite attestée. · [T07-16](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L67-L268) · P2B-UNITE-B-T07-16
- <a id="clause-245"></a> **Données et ingestion.** La confirmation des cinq lecteurs concerne leurs formats d’entrée. B complète les limites et les erreurs partielles et garde la source de synchronisation serveur distincte. · [R09](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/TOOLS.md#L61-L75) · P2B-UNITE-B-R09
- <a id="clause-247"></a> **Projection de httpx dans les actifs.** Les champs de titre et de technologies alimentent l’actif et le détail cité. Le schéma descriptif du tool ne restitue pas entièrement cette projection. Un fait scanner peut être persisté avec une provenance inference faute de référence Evidence admissible. · [R12](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest_tool.go#L148-L152) · P2B-UNITE-B-R12
- <a id="clause-255"></a> **addFfuf.** Le détail ffuf garde input et redirection, avec d’autres champs projetés ailleurs. L’objet résultat entier n’est pas le détail restitué. · [B2-D02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/scan_ingest.go#L478-L506) · P2B-UNITE-B-B2-D02
- <a id="clause-261"></a> **Traffic.Tools, search, get et blob.** La recherche exige son filtre et peut dépendre de l’index plein texte. Le détail rend un préfixe décodé ou des métadonnées. Le blob a ses bornes et un aperçu hexadécimal si binaire. Les trois enveloppes ne certifient pas un export complet. Quatre projections traffic distinctes; blob/flux bornés et pas export wire. · [B3-C12](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2631-L2761) · P2B-UNITE-B-B3-C12
- <a id="clause-263"></a> **decodeBody et indexBody.** La vue décodée et l’index peuvent utiliser un préfixe disponible même après erreur de décodage. Les codages composites et corps binaires suivent d’autres branches. L’index ne préserve pas les octets d’origine. Vues décompressées et indexées, préfixe/erreur et binaire; pas corps wire. · [B3-C14](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/encoding.go#L18-L71) · P2B-UNITE-B-B3-C14
- <a id="clause-264"></a> **New, enqueue, Close, worker.** L’échec de construction de la bibliothèque DNS n’éteint pas le volet HTTP. La file en mémoire peut abandonner un job sous saturation. Le compteur d’actifs ne confirme pas son traitement. · [B3-C15](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L67-L179) · P2B-UNITE-B-B3-C15
- <a id="clause-267"></a> **coverageOn.** L’absence de store ou l’erreur de lecture laisse l’activation de couverture à vrai. Le montage consomme ce résultat avant la résolution des objets. couverture active par défaut/erreur de lecture; filtre base précède resolver. · [B3-C25](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage.go#L9-L22) · P2B-UNITE-B-B3-C25
- <a id="clause-268"></a> **BlobRange et clampBlobRange.** Une plage de blob se borne à la taille et peut être vide en fin de contenu. Ce comportement au store est repris par plusieurs projections, avec des statuts d’interface propres. Hash/offset/longueur et fin vide, assertions lecture distinctes du rendu outil. · [B3-C26](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L1188-L1233) · P2B-UNITE-B-B3-C26
- <a id="clause-272"></a> **syncSSRun.** Une erreur de pagination est agrégée par couple type et cible, dont le préfixe n’alimente pas le mapper dans cette branche. Cela diffère du préfixe conservé par certains lecteurs de fichiers. Pagination plafonnée par couple, erreur d'un couple écarte son préfixe; plafond conserve préfixe et avertissement. ScopeSentry client direct, pagination et mapping par couple; A précise enabled non vérifié dans helper. · [B3-C31](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_scopesentry.go#L258-L362) · P2B-UNITE-B-B3-C31
- <a id="clause-273"></a> **buildClient.** Le client d’enrichissement et le wrapper d’appel d’outil ont des contrôles de transport distincts. La première réponse peut être projetée sans suivre de redirection. Client enrichissement avec transport contextualisé; redirection non suivie distincte de WebFetch/custom. · [B3-C33](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L104-L128) · P2B-UNITE-B-B3-C33
- <a id="clause-276"></a> **factAssetAnchors / parseFactAssetIDs.** Les deux alias d’IDs d’ancres sont normalisés en ensembles positifs triés et dédupliqués. Présents ensemble, ils doivent coïncider avant la restitution d’un seul ensemble. Alias anchors normalisés et égalité, refus structure avant toute écriture. · [B4-C003](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_assets.go#L12-L41) · P2B-UNITE-B-B4-C003
- <a id="clause-279"></a> **QueryDSLInScope / GetByIDsInScope.** La voie d’expression et la voie par IDs utilisent des conditions propres de sélection et pagination. La restitution est ensuite rattachée au périmètre d’actifs et à son origine. DSL filtrée avec scope SQL et OR parenthésé; lecture par ID même frontière, pas gate réseau. · [B4-C007](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl.go#L609-L696) · P2B-UNITE-B-B4-C007
- <a id="clause-308"></a> **RegisterTaskAssetScopes / AttachAssetsToTask.** La voie opérateur associe le scope et les sources dans ses propres opérations transactionnelles après validation. Les contrôles de tâche vivante et d’existence des IDs ne doivent pas être déduits du résultat de l’outil d’upsert. Association manuelle distincte de l'upsert agent; confirmation AttachAssetsToTask transaction, tous IDs et tâche vivante, provenance écrite après trigger; RegisterTaskAssetScopes non relu ici. · [B4-C051](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L133-L311) · P2B-UNITE-B-B4-C051
- <a id="clause-309"></a> **ExchangeExists / ReadEvidence / readEvidence.** Le lecteur d’échanges différencie store en panne et absence, vérifie l’annulation par identité et expose au callback des corps de plusieurs dispositions. Le store de preuve ajoute sa propre copie et ses contrôles. Absence vs panne, lecture/corps et sérialisation; contrat preuve local. · [B4-C052](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/evidence.go#L22-L125) · P2B-UNITE-B-B4-C052
- <a id="clause-317"></a> **SyncWorkbench.runSync.** Le Workbench vérifie la sélection de dimensions et types et réserve la création de société au parcours projet. Son total visible additionne les synced projetés, indépendamment du détail d’échec de la pagination. Backend par projet/type et avertissements; UI préconditions et total notification distincts. · [B4-C064](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/%28main%29/function/sync/page.tsx#L273-L295) · P2B-UNITE-B-B4-C064
- <a id="clause-322"></a> **TaskCoverageWithSources / ListUntestedAssetsWithSources.** L’agrégat exige un dénominateur positif pour le rapport. L’échec de lecture du seul nombre de lignes de scope est absorbé. La page des actifs non testés peut échouer après calcul du total. Couverture agrégée, dénominateur positif et lecture scope best effort, scope hérité direct. · [B4-C071](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L126-L197) · P2B-UNITE-B-B4-C071
- <a id="clause-327"></a> **AddScope / AddScopeInputsChecked.** La voie Checked renvoie l’erreur système séparément. La voie historique la transforme dans son enveloppe d’items. Le motif, le scope et l’autorisation d’actions gardent leurs propres contrats. Wrapper historique convertit erreur système du Checked en messages; upsert company antérieur, partiel. · [B5-C011](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L323-L386) · P2B-UNITE-B-B5-C011
- <a id="clause-335"></a> **insertAssets HTTP.** La route HTTP et le CoreTool ont deux sources distinctes de task_id. HTTP 200 après décodage peut contenir des erreurs d’item. La provenance API est tentée après succès d’upsert. Upserts par type et effets annexes, succès/erreurs indexés; API HTTP distincte. SetTaskAssetSource exige association existante et conserve source_node_id si nil ; zéro lignes erreur ; insert_assets ignore cette erreur ; voie manuelle transactionnelle distincte. · [B5-C024](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assets.go#L479-L585) · P2B-UNITE-B-B5-C024

### MCP, outils personnalisés et ressources

- <a id="clause-029"></a> **Outils différés.** Un nom différé visible ne vaut pas schéma en contexte immédiat. Les méta-outils de recherche et d’appel consultent le registre associé et l’état de déverrouillage dans leur montage. Noms différés ≠ schémas immédiats; gating par skill et métas distinctes. Index trié borné et noms différés segment final; cache et schéma ne sont pas visibilité effective. Rejeu des noms Skill depuis historique, ne valide pas succès de l'ancien appel. Client retenu même si listing échoue; cleanup ferme/révoque/libère. Visibilité directe ou skill, gating prioritaire et découverte live; Auto exclu de ce montage. · [T08-08](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/deferred.go#L102-L272) · P2B-UNITE-A-A06-K032
- <a id="clause-050"></a> **Exposition des noms et cache.** L’index des skills et le bloc de noms différés sont deux projections du texte. L’index trie sa copie et applique sa borne. La séparation de cache ne constitue pas un contrôle d’invocation. Noms différés ≠ schémas immédiats; gating par skill et métas distinctes. Index trié borné et noms différés segment final; cache et schéma ne sont pas visibilité effective. Rejeu des noms Skill depuis historique, ne valide pas succès de l'ancien appel. Registry.Tool relu : schéma name/args, erreur unknown avant callback, instructions Extra distinctes de l’accusé Content et OnInvoke. · [B4-C002](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/deferred.go#L21-L97) · P2B-UNITE-A-A06-K054
- <a id="clause-075"></a> **Configuration MCP.** La ligne persistée distingue transport, activation, délai et état mémorisé. Les données de configuration varient selon le mode. Ce registre ne décrit pas l’état de la connexion en cours. Configuration transport, env polymorphe et délai; store vs exposition distincts. Stdio Norma avec identité et environnement hôte; HTTP/SSE client ARTEX, délais et fermeture distincts. Plateforme SaveMCP direct, délai défaut et pas contrôle RowsAffected; pas découverte ni montage. · P2B-UNITE-A-A06-K080
- <a id="clause-076"></a> **Cache de découverte.** Le cache remplace noms et descriptions d’un serveur dans une transaction. Sa colonne de schéma ne démontre pas la conservation de chaque schéma découvert. Santé mémorisée et découverte de session ont des cycles propres. Cache remplacé transactionnellement par serveur; santé distincte et listing live non cache. · [T08-06](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/config.go#L951-L1002) · P2B-UNITE-A-A06-K081
- <a id="clause-077"></a> **Découverte de gestion.** La découverte de gestion ferme le client connecté. L’échec conserve le cache antérieur. Le démarrage vise les serveurs activés sans cache. La santé positive précédant l’écriture du cache ne garantit pas sa mise à jour. Découverte admin ferme le client; cache ancien conservé si échec; santé avant écriture cache. Création activée déclenche découverte best effort, update non, refresh distinct; cache et santé propres. · [T08-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/mcpdiscover.go#L54-L100) · P2B-UNITE-A-A06-K082
- <a id="clause-078"></a> **Sélection à l’assemblage.** L’assemblage croise activation, visibilité et références de la skill. Les serveurs rattachés à une skill gardent le gating correspondant. Auto ne reçoit pas ce montage. Noms différés ≠ schémas immédiats; gating par skill et métas distinctes. Client retenu même si listing échoue; cleanup ferme/révoque/libère. Visibilité directe ou skill, gating prioritaire et découverte live; Auto exclu de ce montage. · [T08-07](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L38-L226) · P2B-UNITE-A-A06-K083
- <a id="clause-079"></a> **Transports distincts.** Stdio passe par le SDK avec un contexte d’exécution d’hôte. HTTP et SSE passent par les adaptateurs ARTEX. La configuration de délai ne signifie pas la même chose dans tous les transports. Configuration transport, env polymorphe et délai; store vs exposition distincts. Stdio Norma avec identité et environnement hôte; HTTP/SSE client ARTEX, délais et fermeture distincts. · [T08-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/mcpdiscover.go#L18-L51) · P2B-UNITE-A-A06-K084
- <a id="clause-080"></a> **Origine et adresse.** La garde à la résolution de destination et le contrôle d’origine des redirections vérifient des objets distincts du transport. TLS et l’adresse d’appel relèvent de contrôles identifiés séparément. La qualification reste défensive. Garde d'adresse à la connexion, LAN privé non globalement refusé, origine et dérogation distinctes. Origine et filtre destination distincts; A précise URL absolue et borne redirections. · [T08-10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/ssrf.go#L20-L95) · P2B-UNITE-A-A06-K085
- <a id="clause-081"></a> **Négociation de protocole.** La négociation HTTP offre deux versions en cas de refus ciblé. Le legacy SSE et le stdio ont leur propre version. Identité de session et version retenue appartiennent au contrat du transport. JSON non corrélé ID, SSE corrélé ; legacy fermeture attente max1s ; DELETE Streamable si session, erreur/statut ignorés et aucun close idle explicite. POST JSON-RPC, session et version, choix JSON/SSE; fermeture corps. Versions de protocole selon transport, session HTTP et négociation; pas support général MCP. decodeRPC ne compare pas ID ; SSE Streamable corrèle ID et borne scanner/payload ; différences de transport confirmées. · [T08-02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L347-L388) · P2B-UNITE-A-A06-K086
- <a id="clause-082"></a> **Listing non paginé.** Le listing HTTP local lit une réponse et ne poursuit pas le curseur. L’adaptation conserve les métadonnées et concatène le texte. IsError est représenté différemment par l’objet outil et par l’appel Go direct. tools/list sans suivi de curseur; inventaire de première réponse seulement. Projection texte et isError, perte du structuré et autres modalités. Listing sans pagination, projection texte, IsError, backend direct et perte du structuré. Nom namespacé, schéma fallback object et adaptation; permission locale non politique globale. Appel direct backend différent du wrapper agent; ScopeSentry consommateur. Listing première page, résultat texte; JSON/SSE distinction corrélation et erreurs. · [T08-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L392-L491) · P2B-UNITE-A-A06-K087
- <a id="clause-083"></a> **Projection MCP vers CoreTool.** Le nom est adapté à son serveur et le schéma peut recevoir un objet de repli. La projection textuelle de résultat préserve IsError mais perd les autres modalités et le contenu structuré. tools/list sans suivi de curseur; inventaire de première réponse seulement. Projection texte et isError, perte du structuré et autres modalités. Listing sans pagination, projection texte, IsError, backend direct et perte du structuré. Nom namespacé, schéma fallback object et adaptation; permission locale non politique globale. Appel direct backend différent du wrapper agent; ScopeSentry consommateur. Listing première page, résultat texte; JSON/SSE distinction corrélation et erreurs. · P2B-UNITE-A-A06-K088
- <a id="clause-084"></a> **Appels backend directs.** La méthode backend directe reçoit le texte et expose l’erreur Go du résultat distant. Le wrapper outil et le contrôle de cette voie doivent être analysés dans leurs propres contextes. Nom namespacé, schéma fallback object et adaptation; permission locale non politique globale. Projection texte et isError, perte du structuré et autres modalités. Appel direct backend différent du wrapper agent; ScopeSentry consommateur. Listing sans pagination, projection texte, IsError, backend direct et perte du structuré. · P2B-UNITE-A-A06-K090
- <a id="clause-085"></a> **JSON-RPC Streamable HTTP.** Streamable HTTP choisit le décodeur JSON ou SSE selon la réponse. Il conserve l’identité de session et transmet la version négociée. Les réponses et leurs erreurs HTTP suivent le chemin de fermeture du corps. POST JSON-RPC, session et version, choix JSON/SSE; fermeture corps. · P2B-UNITE-A-A06-K091
- <a id="clause-086"></a> **Corrélation et bornage.** La taille de JSON et de SSE est bornée. La branche SSE recherche une réponse de l’ID demandé, tandis que le décodeur JSON ne fait pas ce rapprochement explicite. Les règles de fermeture de ces transports restent propres. JSON non corrélé ID, SSE corrélé ; legacy fermeture attente max1s ; DELETE Streamable si session, erreur/statut ignorés et aucun close idle explicite. Legacy fermeture bornée, HTTP DELETE session best effort, pas propagation erreur. Listing première page, résultat texte; JSON/SSE distinction corrélation et erreurs. decodeRPC ne compare pas ID ; SSE Streamable corrèle ID et borne scanner/payload ; différences de transport confirmées. · P2B-UNITE-A-A06-K092
- <a id="clause-087"></a> **Cycle de connexion SSE historique et limites HTTP.** Le client SSE historique ouvre un flux de réception et utilise un endpoint d’envoi de même origine. Les appels s’attendent via des canaux par ID, avec sérialisation des appels, erreur du flux et annulation de l’appel. La fermeture locale du flux attend au plus une seconde. Pour Streamable HTTP, le DELETE conditionnel à la présence d’une session est best effort. Les réponses Streamable SSE sont corrélées par ID et bornées. decodeRPC ne compare pas explicitement cet ID dans la voie JSON. · [T08-09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L496-L680) · P2B-UNITE-A-A06-K093
- <a id="clause-088"></a> **Fermeture de session.** La fermeture legacy annule et ferme la lecture avec attente bornée. HTTP tente la fin de la session connue en best effort. Le retour ne prouve pas une fermeture distante. Client retenu même si listing échoue; cleanup ferme/révoque/libère. DELETE conditionnel best effort, attente bornée et cleanup; pas fermeture certifiée de toutes ressources. Attribution contexte zéro si absent, ownership cleanup des ressources et événements séparés. Legacy fermeture bornée, HTTP DELETE session best effort, pas propagation erreur. · [B4-C011](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L496-L528) · P2B-UNITE-A-A06-K094
- <a id="clause-089"></a> **Fonctions non qualifiées.** Le crédit démontré porte sur l’inventaire et les appels d’outils. Les autres familles de ressources MCP demanderaient des appuis distincts. La recherche d’appels sans résultat a une portée explicitement bornée. Sous-ensemble tools établi; absence de ressources/prompts dans recherche bornée, pas preuve universelle d'inexistence. · [T08-12](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L347-L491) · P2B-UNITE-A-A06-K095
- <a id="clause-090"></a> **Quatre types personnalisables.** La déclaration shell relève du montage de l’environnement. Les trois autres types ont une adaptation d’objet CoreTool avec leurs schémas. La reconstruction locale d’un objet de paramètres et les autorisations sont distinctes. Shell enrichit Bash, command/script/http produisent handlers; pas de test présence binaire. Shell déclaratif, trois kinds exécutables et propriétés HTTP requises; schéma fallback distinct. · [B5-C020](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/customtool.go#L361-L443) · P2B-UNITE-A-A06-K096
- <a id="clause-091"></a> **Création et modification.** La clé personnalisée reste stable. Les routes et outils contrôlent type, existence et protection d’une ligne système avant mutation selon leur montage. Créer et mettre à jour n’ont pas la même sémantique du masque. Identité et lignes système, stockage/secret et différence création/mise à jour. CRUD plateforme et santé, mêmes stores mais surface et binding distincts de routes web. CRUD/store et test non sauvé confirmés ; seal exec, système protégé, pas RowsAffected ; test plafond10min, cwd projet, erreur Go ignorée, shell refusé. Masquage ciblé et placeholder compatible type/destination; pas protection d'un secret arbitraire. Shell déclaratif, trois kinds exécutables et propriétés HTTP requises; schéma fallback distinct. Shell enrichit Bash, command/script/http produisent handlers; pas de test présence binaire. · [T09-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/customtool.go#L51-L409) · P2B-UNITE-A-A06-K097
- <a id="clause-092"></a> **ScopeSentry : service externe.** ScopeSentry a une ligne de configuration stock, mais son client backend résout nom et URL par sa voie directe. Le helper lu n’applique pas le même contrôle enabled que la présentation. Pagination plafonnée par couple, erreur d'un couple écarte son préfixe; plafond conserve préfixe et avertissement. ScopeSentry client direct, pagination et mapping par couple; A précise enabled non vérifié dans helper. Backend par projet/type et avertissements; UI préconditions et total notification distincts. Seed désactivé et configuration/sonde conditionnelle confirmés ; client direct n’exige pas Enabled ; reachability et cache distincts. · P2B-UNITE-A-A06-K103
- <a id="clause-093"></a> **ScopeSentry : pagination et projection.** L’import ScopeSentry applique pagination bornée et projection par type et cible. Il s’agit d’une voie de consommation serveur distincte de l’exposition d’un outil MCP à un agent. Pagination plafonnée par couple, erreur d'un couple écarte son préfixe; plafond conserve préfixe et avertissement. ScopeSentry client direct, pagination et mapping par couple; A précise enabled non vérifié dans helper. Appel direct backend différent du wrapper agent; ScopeSentry consommateur. Backend par projet/type et avertissements; UI préconditions et total notification distincts. Seed désactivé et configuration/sonde conditionnelle confirmés ; client direct n’exige pas Enabled ; reachability et cache distincts. · [T08-11](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_scopesentry.go#L47-L504) · P2B-UNITE-A-A06-K104
- <a id="clause-094"></a> **Outils de plateforme.** Les wrappers plateforme ont des valeurs par défaut et conditions propres, et réemploient les stores. Les droits de présence du helper et l’effet d’une édition restent des interfaces séparées. Seed non destructif, refresh préserve activation/liaisons, reset et migrations distincts. CRUD plateforme et santé, mêmes stores mais surface et binding distincts de routes web. Migrations ciblées, bindings anciens et flags; helper historique et comptes distingués. Refresh préserve enabled/agents et flags one-time, réparation record_fact spécifique. Identité et lignes système, stockage/secret et différence création/mise à jour. Plateforme SaveMCP direct, délai défaut et pas contrôle RowsAffected; pas découverte ni montage. · [T09-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L174-L395) · P2B-UNITE-A-A06-K105
- <a id="clause-134"></a> **Reset et seed divergent.** Le reset de l’orchestration et de la plateforme impose auto et réactive, y compris les trois exceptions de seed. Le reset de l’union métier reprend son seed. Traffic et retest restent hors de ces deux parcours. Reset orchestration/plateforme impose Auto, exceptions de seed perdues; traffic/retest hors listes reset. · [B2-C11](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server_mgmt.go#L914-L950) · P2B-UNITE-A-A06-K153
- <a id="clause-137"></a> **UI et autorité de la base.** L’éditeur représente aussi les champs d’items, modifie des valeurs sur une copie de schéma et envoie la mise à jour. La portée du schéma éditable est donc plus large que l’injection effective des defaults. Masquage, compteurs, update et reset; B précise absence de comparaison structurelle du schéma côté handler API. UI édite descriptions/defaults, conserve structure; API accepte schéma sans contrôle structurel équivalent. · [B4-C048](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/%28main%29/system/tools/page.tsx#L62-L144) · P2B-UNITE-A-A06-K156
- <a id="clause-144"></a> **Environnement des processus.** L’environnement du processus et l’identité de fichiers sont distincts. La séparation active utilise un filtre d’environnement et traite les noms explicitement conservés, sans universaliser cette garantie à tous les montages. Env filtré sous privilège séparé, keep MCP et variantes OS; pas inventaire global secrets. · [B4-C027](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/execenv_unix.go#L58-L122) · P2B-UNITE-A-A06-K167
- <a id="clause-152"></a> **Gestion MCP : opérations distinctes.** La création HTTP d’un serveur activé et le rafraîchissement explicite sont deux déclencheurs de découverte. Une édition normale ne lance pas cette connexion. Les données de configuration sensibles suivent la voie de gestion prévue. Découverte admin ferme le client; cache ancien conservé si échec; santé avant écriture cache. Création activée déclenche découverte best effort, update non, refresh distinct; cache et santé propres. Sauvegarde, refresh, enabled/binding séparés; interface env/headers et délai. · [T08-13](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server_mgmt.go#L1062-L1158) · P2B-UNITE-A-A06-K180
- <a id="clause-153"></a> **Écart de gestion MCP par outil plateforme.** Les outils plateforme délèguent au store et ne reprennent pas les mêmes opérations de gestion que la route HTTP. Le délai appliqué vient de leur schéma et des défauts du store. Configuration transport, env polymorphe et délai; store vs exposition distincts. Plateforme SaveMCP direct, délai défaut et pas contrôle RowsAffected; pas découverte ni montage. CRUD plateforme et santé, mêmes stores mais surface et binding distincts de routes web. Create force id zéro, update distinct, defaults booléens et store; pas découverte immédiate. · P2B-UNITE-A-A06-K181
- <a id="clause-154"></a> **CRUD custom et résultats de mutation.** Le store cible les entrées personnalisées et protège les lignes système. Il scelle les données sensibles et certaines mutations ne vérifient pas le nombre de lignes affectées. Le retour ne suffit pas à confirmer une modification de session. Identité et lignes système, stockage/secret et différence création/mise à jour. CRUD/store et test non sauvé confirmés ; seal exec, système protégé, pas RowsAffected ; test plafond10min, cwd projet, erreur Go ignorée, shell refusé. · P2B-UNITE-A-A06-K182
- <a id="clause-155"></a> **Masquage de secrets custom.** Les champs masqués ne sont reconduits depuis la valeur persistée que lorsque le contexte prévu correspond. Le masque de réponse et le scellement en base protègent deux interfaces différentes. Identité et lignes système, stockage/secret et différence création/mise à jour. Masquage ciblé et placeholder compatible type/destination; pas protection d'un secret arbitraire. · [T09-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/customtool.go#L270-L346) · P2B-UNITE-A-A06-K183
- <a id="clause-157"></a> **Skills et services extérieurs : frontières.** La dépendance à un service, la déclaration de référence MCP dans une skill et l’utilitaire de skill sont des formes de ressources différentes. Les trois formes ne déterminent pas de la même façon le montage final. api-recon manifest/lock distincts; les autres skills externes ne sont pas résolus par ces deux fiches. · P2B-UNITE-A-A06-K186
- <a id="clause-218"></a> **F3 — Questions latérales : capacité d’action.** La question latérale peut disposer du schéma et du résultat de checkpoint du parent. L’oracle confirme le refus d’exécution du tool_use proposé et l’absence de mutation du transcript et du checkpoint du parent. · P2B-UNITE-A-A06-VF0096
- <a id="clause-223"></a> **F3 — MCP : catalogue persistant, health, suppression et session.** Le store et la gestion ont leurs propres garanties sur configuration et état. La sauvegarde remplace ses champs, scelle les données sensibles et ne vérifie pas le nombre de lignes mises à jour. La suppression de configuration ne ferme pas une session déjà assemblée. Configuration transport, env polymorphe et délai; store vs exposition distincts. Plateforme SaveMCP direct, délai défaut et pas contrôle RowsAffected; pas découverte ni montage. Sauvegarde, refresh, enabled/binding séparés; interface env/headers et délai. · [B2-C29](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/config.go#L1005-L1029) · P2B-UNITE-A-A06-RV0085
- <a id="clause-238"></a> **initialize, Tools et wrap.** L’adaptateur Norma stdio initialise sur sa version déclarée, lit une réponse de listing puis projette le texte et le drapeau d’erreur. Le crédit ne couvre pas toutes les réponses du protocole. tools/list sans suivi de curseur; inventaire de première réponse seulement. · [T08-03](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/mcp/mcp.go#L179-L248) · P2B-UNITE-B-T08-03
- <a id="clause-241"></a> **AX-TOOLS et AX-PROJECTION.** B confirme la structure historique du catalogue et localise les différences lors d’une erreur de lecture du registre et lors du comptage d’un appel. La projection ne devient pas une politique d’autorisation. · [R02](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/COMPONENTS.md#L959-L981) · P2B-UNITE-B-R02
- <a id="clause-242"></a> **Registre, dispatch et outils différés.** La comparaison Norma réemploie le dispatch et les outils différés là où l’hôte en dépend. Elle ne transpose pas chaque primitive native dans le catalogue fixe ARTEX. · [R03](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK.md#L91-L112) · P2B-UNITE-B-R03
- <a id="clause-243"></a> **Skills, MCP et ressources associées.** Le rapprochement de la skill et du MCP garde la séparation entre montage, permissions, cache et fermeture. Le crédit nouveau du listing reste borné à la page consommée. · [R04](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK_INTEGRATION.md#L95-L124) · P2B-UNITE-B-R04
- <a id="clause-250"></a> **toolMCPStatus.** Contrat de consultation du cache et du dernier état dans la [fiche `mcp_status`](#outil-mcp-status). [B2-C12](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/platform_tools.go#L271-L298) · P2B-UNITE-B-B2-C12
- <a id="clause-265"></a> **PatchTaskTemplate.** Ce patch du modèle de tâche applique les champs effectivement fournis. Le résultat est la ligne normalisée. Il ne traite pas la configuration d’un outil. Patch gabarit valide présence et champs, voie administrative indépendante du schéma spawn_task; réemploi lecture bornée A, pas même contrat de création. · [B3-C22](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_templates.go#L228-L265) · P2B-UNITE-B-B3-C22
- <a id="clause-266"></a> **bridgeApprovalPress.** Le retour d’approbation par la messagerie est un montage dédié. Il remonte sa décision au service d’approbation. Il ne constitue ni une clé fixe additionnelle ni la voie locale d’admission d’un message au worker. Callback approbation messagerie distinct de ask_operator, sans clé CoreTool. Confirmation primaire : consommation autorisation avant Decide, erreurs ne donnent pas décision réussie. · [B3-C23](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/chatbridge_approvals.go#L146-L181) · P2B-UNITE-B-B3-C23
- <a id="clause-280"></a> **Tools / roundTrip / legacyRoundTrip / parseSSE.** Le transport sélectionne son enveloppe et son décodeur. Le wrapper de résultat fournit un schéma objet de repli et préserve le texte sur la page consommée. Types de blocs et curseur de la réponse ne sont pas projetés. Listing première page, résultat texte; JSON/SSE distinction corrélation et erreurs. · [B4-C010](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go#L392-L727) · P2B-UNITE-B-B4-C010
- <a id="clause-291"></a> **ResolveExecPrivilege / execDropCommand.** La résolution de privilège distingue désactivation, demande non applicable et absence du défaut. Une dégradation ou erreur de préparation précède la construction d’un objet exécutable. Identité thread Linux, autres OS refus explicite, lien physique variante other; pas garantie portable. · [B4-C026](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/execpriv.go#L48-L132) · P2B-UNITE-B-B4-C026
- <a id="clause-295"></a> **Registry.Tool.** L’appel Skill sépare l’accusé principal et l’instruction dans Extra. Un nom inconnu est refusé via le résultat. Cette sortie ne se confond pas avec le seuil de déverrouillage d’un autre outil. Registry.Tool relu : schéma name/args, erreur unknown avant callback, instructions Extra distinctes de l’accusé Content et OnInvoke. · [B4-C035](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/skill/skill.go#L100-L162) · P2B-UNITE-B-B4-C035
- <a id="clause-296"></a> **conn.readLoop / conn.call.** La réception retire le waiter de la réponse. Certaines sorties précoces de l’appel ne nettoient pas explicitement leur entrée. L’arrêt du lecteur signale autrement la fermeture aux appels. CDP pipe NUL sans limite explicite, WS32MiB, buffer128 perte possible et cleanup waiter confirmé ; stdio MCP Norma différent, pas même transport. · [B4-C036](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/mcp/mcp.go#L97-L151) · P2B-UNITE-B-B4-C036
- <a id="clause-302"></a> **Path / Load / SkillDir.** La configuration utilise la priorité de l’environnement puis la recherche locale. Fichier absent et fichier invalide ont des retours différents. Le répertoire de skills est un autre objet d’assemblage. Priorité config et erreurs, racine skills distincte et création best effort; dépendance locale d'intégration. · [B4-C043](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/config/config.go#L99-L162) · P2B-UNITE-B-B4-C043
- <a id="clause-312"></a> **prepareNormaTaskDir / prepareExecScript.** La préparation des ressources temporaires du SDK vérifie ses préconditions avant usage sous séparation. La préparation du script a ses propres effets sur les permissions. Identité fichier et répertoire run; B précise préparation temporaire Norma et refus local. · [B4-C056](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/execpriv_unix.go#L143-L250) · P2B-UNITE-B-B4-C056
- <a id="clause-314"></a> **meterSkillTool / Call / record.** L’usage de Skill est compté avant résolution finale de son effet et peut contenir un nom inconnu. La clé résolue peut être le répertoire de skill. Meter skills avant handler, erreur journal non bloquante, found et longueur; non succès. · [B4-C060](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/skill_usage.go#L34-L88) · P2B-UNITE-B-B4-C060
- <a id="clause-315"></a> **secretBox.seal / sealSecret / openSecret.** Le store réserve son marqueur, préserve certaines valeurs JSON vides et protège le contenu. La lecture prend en compte les valeurs claires historiques. Le résultat ne décrit pas l’exposition de ces valeurs à une interface. Secret JSON vide, placeholder, enveloppe et lecture historique; erreur clé distincte. · [B4-C061](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/secrets.go#L212-L268) · P2B-UNITE-B-B4-C061
- <a id="clause-316"></a> **enregistrer, rafraîchir, activer et lier.** Le formulaire distingue variables locales, en-têtes distants et délai. Sauvegarde, activation, association et rafraîchissement du listing sont des opérations distinctes. Sauvegarde, refresh, enabled/binding séparés; interface env/headers et délai. · [B4-C062](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/%28main%29/system/mcp/page.tsx#L152-L235) · P2B-UNITE-B-B4-C062
- <a id="clause-333"></a> **DB.SetFindingVerification.** L’écriture du statut valide son domaine et son niveau et intervient après le rapport dans le wrapper. L’échec se présente donc comme un effet partiel possible. Écriture vérification distincte rapport et bornes niveau; effets partiels. · [B5-C022](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_verification.go#L30-L50) · P2B-UNITE-B-B5-C022
- <a id="clause-336"></a> **Channel et table des types.** Le canal typé distingue un compteur envoyé d’une erreur. Une erreur empêche de donner un crédit au compteur. Ce contrat de canal aval ne détermine pas la réussite de la persistance du constat. · [B5-C029](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/notify/channel.go#L14-L68) · P2B-UNITE-B-B5-C029
- <a id="clause-a-13526"></a> **workspace*/chatUpload.** Workspace list/read/write/mkdir/delete et upload multipart avec erreur HTTP; chatUpload impose le cumul 512 MiB avant fetch, scopes explicites, retourne attachments et propage erreur. Mock distinct. · [P2A-13526](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/api.ts#L527-L561)
- <a id="clause-a-13528"></a> **get/setAgentVisibility/tools/custom/MCP/skills.** Catalogue et bindings éditables, custom test renvoie output/is_error, MCP save distinct de refresh et cache; skills create/zip/meta/file/usage/visibility distincts. · [P2A-13528](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/api.ts#L1344-L1373)
- <a id="clause-a-13564"></a> **SkillsPage (raccordements lus).** Upload ZIP, lecture d’usage/fichier, création/sauvegarde, meta MCP et visibility distinctes. Création puis Promise.all de visibilité; erreur possible après première mutation. · [P2A-13564](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/system/skills/page.tsx#L363-L369)

### Navigateur, capture et restitution

- <a id="clause-054"></a> **Conservation des ressources MCP.** Échec de connexion et échec de découverte ont des effets différents. Un client connecté est enregistré pour fermeture avant le listing. Si le listing échoue, l’hôte ne publie pas ses schémas mais doit encore fermer ce client. Noms différés ≠ schémas immédiats; gating par skill et métas distinctes. Client retenu même si listing échoue; cleanup ferme/révoque/libère. Visibilité directe ou skill, gating prioritaire et découverte live; Auto exclu de ce montage. DELETE conditionnel best effort, attente bornée et cleanup; pas fermeture certifiée de toutes ressources. Attribution contexte zéro si absent, ownership cleanup des ressources et événements séparés. · [B3-C20](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L93-L146) · P2B-UNITE-A-A06-K058
- <a id="clause-095"></a> **Navigateur par défaut.** La déclaration stock est inactive au seed et n’écrase pas une ligne existante. Une migration ciblée des anciennes déclarations suit un autre chemin. La disponibilité du navigateur n’est pas vérifiée par cette migration. Seed navigateur et migration stock distincts; configuration initiale désactivée. Seed et migration stock ciblée, custom non forcé; flag one-time et args invalides précisés par A. · [T10-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/browser_mcp.go#L11-L131) · P2B-UNITE-A-A06-K106
- <a id="clause-096"></a> **Identité du holder et profil.** Le holder représente une attribution de run ou de session. Le profil a une autre portée. L’accès CDP confié au run et la ressource de profil ne partagent pas nécessairement leur identité. Profil tâche/session et référence holder/run; deux identités distinctes. Échec préparation → config privée initiale; garde partagée non garantie dans repli. Repli privé et handoff NoteAsk/émission/pause; pas résolution opérateur ni garantie contrôle partagé en repli. · [T10-02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_guard.go#L83-L176) · P2B-UNITE-A-A06-K107
- <a id="clause-097"></a> **Activation et repli.** Le montage partagé prépare puis obtient une référence de run. Un échec peut conserver la configuration privée initiale. La disponibilité du montage partagé ne s’étend pas à cette voie de repli. Profil tâche/session et référence holder/run; deux identités distinctes. Échec préparation → config privée initiale; garde partagée non garantie dans repli. Repli privé et handoff NoteAsk/émission/pause; pas résolution opérateur ni garantie contrôle partagé en repli. · P2B-UNITE-A-A06-K108
- <a id="clause-098"></a> **Réutilisation ou redémarrage.** Réutilisation sous configuration compatible, refus de replacement face à un détenteur et redémarrage le cas échéant ont des branches propres. Surveillance et arrêt gardent le profil en dehors du cycle du processus. Réutilisation compatible profil/proxy/CA et arbitrage holders; redémarrage si libre. Cycle processus, profil persistant et transport; A précise Stop sans deadline explicite dans cet appel. · [T10-03](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser.go#L342-L549) · P2B-UNITE-A-A06-K109
- <a id="clause-099"></a> **Concession CDP.** Le relais associe une référence au run et un callback de révocation. La commande reçue vérifie l’état d’accès. Les routes opérateur et le processus Chromium ont un cycle distinct. Concession CDP et révocation, contrôle référence/bail avant commande; token par holder. Contrôle exclusivité opérateur et bail; lecture et action distinguées. CDP pipe NUL sans limite explicite, WS32MiB, buffer128 perte possible et cleanup waiter confirmé ; stdio MCP Norma différent, pas même transport. · [T10-08](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_cdp_proxy.go#L182-L243) · P2B-UNITE-A-A06-K110
- <a id="clause-100"></a> **Bail, reprise humaine et lecture.** Les protections locales distinguent contrôle opérateur, bail de run et lecture. La prise de contrôle et une demande de résolution humaine n’établissent pas que le défi ou le blocage a été levé. Concession CDP et révocation, contrôle référence/bail avant commande; token par holder. Contrôle exclusivité opérateur et bail; lecture et action distinguées. CDP pipe NUL sans limite explicite, WS32MiB, buffer128 perte possible et cleanup waiter confirmé ; stdio MCP Norma différent, pas même transport. NoteAsk et émission avant demande de pause; ne prouve pas résolution opérateur. Repli privé et handoff NoteAsk/émission/pause; pas résolution opérateur ni garantie contrôle partagé en repli. · [T10-04](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser.go#L1070-L1123) · P2B-UNITE-A-A06-K111
- <a id="clause-101"></a> **Handoff opérateur.** Le navigateur peut prendre une note d’accusé et traiter sa réservation lors de la demande à l’opérateur. Ce marqueur ne démontre ni l’abandon d’un blocage du côté humain ni la réussite de la pause. Contrôle exclusivité opérateur et bail; lecture et action distinguées. NoteAsk et émission avant demande de pause; ne prouve pas résolution opérateur. Repli privé et handoff NoteAsk/émission/pause; pas résolution opérateur ni garantie contrôle partagé en repli. · P2B-UNITE-A-A06-K112
- <a id="clause-102"></a> **API et flux de restitution.** L’API opérateur et le flux de restitution ont des conditions distinctes. Entrées bornées et session revérifiée au fil des ticks. La fin de la requête libère son abonnement. API contrôle/input et SSE images/état, session revérifiée et désabonnement; canal CDP distinct. UI SSE frame/status et entrée groupée; documentation navigation applicative distincte à ne pas confondre avec CDP. · [T10-05](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_api.go#L23-L187) · P2B-UNITE-A-A06-K113
- <a id="clause-132"></a> **Deux lockfiles npm distincts.** Le verrou du frontend et celui de l’utilitaire de skill sont distincts. Le second a sa dépendance directe et sa version verrouillée propres. Ces mentions ne démontrent pas son inclusion dans les autres distributions. Manifest ranges et lock npm distincts; npm ci n'établit pas fermeture du système entier. Comptages JSON distants reproduits 754/747/753 et 86/85/85 ; noms racine lock/package distincts et dépendance puppeteer-core concordante. api-recon manifest/lock distincts; les autres skills externes ne sont pas résolus par ces deux fiches. · [B4-C078](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/skills/api-recon/scripts/package.json#L1-L9) · P2B-UNITE-A-A06-K150
- <a id="clause-138"></a> **Rapport et trafic : deux identités.** Lire ou lier une preuve exige l’identité autonome. Une attribution positive de tâche déclenche le contrôle de provenance locale. La lecture héritée autorisée ne rend pas la liaison héritée modifiable. L’écriture du rapport suit l’identité de nœud. Handler confirme première ligne node, ID autonome, bound/not_bound et retrait des heads ; liaison ne vaut pas preuve de but. B complète accès/recorder. Finding node pour rapport, ID autonome pour preuve; contrôle accès et version distincts. Commutateur, constat autonome et portée task si présente, refus mutation héritée; pas permission universelle. · [B2-C13](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_workflow.go#L128-L181) · P2B-UNITE-A-A06-K158
- <a id="clause-158"></a> **Lancement et fermeture du navigateur.** La découverte de l’exécutable, la préparation du profil et l’ouverture de la connexion précèdent la restitution des targets. La surveillance réagit aux fins de ressources sans conférer par elle-même une garantie de disponibilité. Réutilisation compatible profil/proxy/CA et arbitrage holders; redémarrage si libre. Cycle processus, profil persistant et transport; A précise Stop sans deadline explicite dans cet appel. Pipes Unix, WebSocket hors Unix et échec attachement, différences de confinement. Démarrage et options navigateur, WriteTimeout absent pour stream, arrêt séparé. · P2B-UNITE-A-A06-K187
- <a id="clause-159"></a> **CDP : file de messages et ressources.** Le transport corrèle les réponses et dispose d’une sortie distincte pour les événements d’abonnement, où une saturation autorise des pertes. Les limites de lecture de pipe et WebSocket ne sont pas les mêmes. Concession CDP et révocation, contrôle référence/bail avant commande; token par holder. Contrôle exclusivité opérateur et bail; lecture et action distinguées. CDP pipe NUL sans limite explicite, WS32MiB, buffer128 perte possible et cleanup waiter confirmé ; stdio MCP Norma différent, pas même transport. Remap ID et abonnements, événements lossy, annulation waiter sans annuler commande; pas fidélité totale. · [B4-C012](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_cdp.go#L151-L370) · P2B-UNITE-A-A06-K188
- <a id="clause-160"></a> **CDP : variantes de plateforme.** Unix utilise deux pipes et la variante non Unix attend les métadonnées d’un WebSocket local. Les opérations sur les descripteurs et le fichier de découverte appartiennent à des branches différentes. Cycle processus, profil persistant et transport; A précise Stop sans deadline explicite dans cet appel. Pipes Unix, WebSocket hors Unix et échec attachement, différences de confinement. Non-Unix WebSocket local via fichier port, suppression best effort et kill à échec. · [T10-09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_pipe_unix.go#L14-L49) · P2B-UNITE-A-A06-K189
- <a id="clause-161"></a> **Profils navigateur par OS.** L’ouverture Unix à base de descripteurs applique les contrôles au point d’ouverture. La branche non Unix contrôle les liens observés par inspection et prépare le profil avec ses propres opérations. Unix descripteurs/permissions, non-Unix Lstat et identité non identique. Lstat des points de profil hors Unix, différent du confinement fd Unix. · [T10-10](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_profile_unix.go#L38-L85) · P2B-UNITE-A-A06-K190
- <a id="clause-162"></a> **Repli privé et handoff opérateur.** L’échec de préparation ou de jeton du montage partagé peut préserver le montage privé initial. La voie privée n’hérite pas automatiquement des conditions de la prise en charge opérateur partagée. Profil tâche/session et référence holder/run; deux identités distinctes. Échec préparation → config privée initiale; garde partagée non garantie dans repli. Repli privé et handoff NoteAsk/émission/pause; pas résolution opérateur ni garantie contrôle partagé en repli. Contrôle exclusivité opérateur et bail; lecture et action distinguées. NoteAsk et émission avant demande de pause; ne prouve pas résolution opérateur. · P2B-UNITE-A-A06-K192
- <a id="clause-163"></a> **UI navigateur et navigation applicative.** L’interface lit le statut puis ouvre le flux, distingue image et état et libère la connexion au démontage. Le groupement client et la livraison de frames ne remplacent pas le contrôle d’autorité et d’état du serveur. API contrôle/input et SSE images/état, session revérifiée et désabonnement; canal CDP distinct. UI SSE frame/status et entrée groupée; documentation navigation applicative distincte à ne pas confondre avec CDP. · [B4-C063](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/%28main%29/function/browser/page.tsx#L92-L159) · P2B-UNITE-A-A06-K193
- <a id="clause-219"></a> **F3 — ask_operator : staging et frontière de reprise.** Le staging et ses refus précèdent l’activité de demande. La publication précède la commande de pause. L’échec d’écriture d’activité et l’échec du contrôle de pause sont deux canaux indépendants. NoteAsk et émission avant demande de pause; ne prouve pas résolution opérateur. Repli privé et handoff NoteAsk/émission/pause; pas résolution opérateur ni garantie contrôle partagé en repli. Callback approbation messagerie distinct de ask_operator, sans clé CoreTool. Confirmation primaire : consommation autorisation avant Decide, erreurs ne donnent pas décision réussie. · [B3-C36](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/ask_operator.go#L32-L92) · P2B-UNITE-A-A06-VF0098
- <a id="clause-220"></a> **F1/F2 — Rapport, révision des preuves et statut de vérification.** Contrôle de version, lectures de preuve, évaluation et écritures séparées dans la [fiche `update_finding_report`](#outil-update-finding-report). La lecture ou la liaison d’une preuve suit le [contrat d’identité et d’accès](#clause-138). [B3-C09](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L480-L538) · P2B-UNITE-A-A06-RV0080
- <a id="clause-222"></a> **F2 — Snapshots : intégrité, transaction et effets fichiers.** Préparation du snapshot et corps précèdent l’association SQL sous verrou. Les opérations de lecture qui composent le résultat participent à la transaction de liaison. Le rollback de lignes n’annule pas les fichiers déjà matérialisés. Absence vs panne, lecture/corps et sérialisation; contrat preuve local. Commutateur, constat autonome et portée task si présente, refus mutation héritée; pas permission universelle. Verrou et snapshot avant liaison transactionnelle; fichiers préparés ne sont pas couverts par seul rollback SQL. · [B2-C17](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L228-L244) · P2B-UNITE-A-A06-RV0084
- <a id="clause-260"></a> **commandFilter, ToolStats et ListCommands.** La projection des commandes joint un événement usage à son résultat par l’identité d’appel. Comptage de liste et agrégats ont des voies distinctes. Ni la liste ni son total ne remplacent l’accusé métier. Usage début appel distinct de tool_use/result et succès; lecture agrégée différente. · [B3-C11](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/commands.go#L22-L126) · P2B-UNITE-B-B3-C11
- <a id="clause-262"></a> **StreamMessagePageByDirection.** Deux décomptes sont produits avant pagination, avec et sans marqueurs. Le filtre de direction conserve meta. Les bornes du store et du CoreTool restent distinctes, et la vue Web a sa propre logique d’affichage. Quatre projections traffic distinctes; blob/flux bornés et pas export wire. Totaux différents avec meta et direction; limites store/outil distinctes. · [B3-C13](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/stream.go#L550-L633) · P2B-UNITE-B-B3-C13
- <a id="clause-271"></a> **CommandsPage.** La vue demande agrégats et page séparément. Échec de page peut donner liste et total dégradés, sans établir l’absence d’usages. B projette historique commandes et agrégation, A établit compteur de catalogue seulement; erreur UI vide non réconciliée localement. · [B3-C30](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/commands/page.tsx#L46-L91) · P2B-UNITE-B-B3-C30
- <a id="clause-278"></a> **writeFindingsZipEntries / buildFindingsEvidenceZip.** L’export associe rapports, manifeste, représentation HTTP et octets par liaison. Une erreur de construction ou de relecture invalide la génération du fichier. Cette projection reste distincte de l’outil d’aperçu. Export ZIP Markdown/manifeste/HTTP/corps et collisions; projection différente d'une invocation. · [B4-C006](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic_export.go#L18-L121) · P2B-UNITE-B-B4-C006
- <a id="clause-281"></a> **configuration du service worker.** Le manifeste déclare service worker, action popup et permissions du navigateur. Il établit l’exposition statique de la capacité indépendamment de l’acceptation d’une capture. Manifest v3, debugger/storage/tabs et all_urls; capacité déclarative seulement. · [B4-C015](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/extension/manifest.json#L1-L10) · P2B-UNITE-B-B4-C015
- <a id="clause-282"></a> **refreshState et callbacks du popup.** Le popup présente les commandes de capture et les compteurs. Le jeton est masqué dans l’affichage mais persiste dans le magasin local d’extension. Le masque et l’état du service worker sont des garanties distinctes. A couvre démarrage/stop/queue et config; B précise persistance popup, comparer état de formulaire. Extension capture et lot, retries HTTP et absence de réinjection erreurs item; manifest et token distincts. · [B4-C016](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/extension/popup.js#L3-L46) · P2B-UNITE-B-B4-C016
- <a id="clause-310"></a> **resume / wait / close / index.** Une tentative d’indexation en échec peut faire avancer done. La fermeture attend le job actif et conserve la file restante selon son store. La recherche peut arriver avant rattrapage. Index asynchrone pending et done ≠ écrit, recherche éventuellement incomplète. · [B4-C053](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/fts_queue.go#L50-L168) · P2B-UNITE-B-B4-C053
- <a id="clause-323"></a> **run, de la préparation au montage du serveur.** Le démarrage résout identité et configuration puis prépare les ressources du gestionnaire. Les responsabilités de chaque option de montage et de chaque fermeture restent propres. Démarrage et options navigateur, WriteTimeout absent pour stream, arrêt séparé. · [B4-C072](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/cmd/artex/main.go#L166-L237) · P2B-UNITE-B-B4-C072
- <a id="clause-332"></a> **Traffic.RewriteInfo.** La lecture des métadonnées de réécriture assemble deux projections distinctes, dont la liste d’IDs. Une erreur se propage à la vue Traffic et à la préparation de snapshot sur leurs voies respectives. Deux requêtes métadonnées rewrite, erreur propagée; projection original/réécriture distincte. · [B5-C021](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/rewrite_flow.go#L733-L750) · P2B-UNITE-B-B5-C021
- <a id="clause-a-13514"></a> **trafficDTOs/taskNodeDTO/findingDTOsForOwner/activityDTO.** Métadonnées Traffic gardent id et rewritten; noeuds et activity gardent origine et héritage; finding sans ligne autonome reste pending sans finding_id, métadonnées par node ID ajoutent l’ID autonome; activity porte seq, tool_use_id et IsError, détail parfois absent de la liste. · [P2A-13514](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/dto.go#L162-L226)
- <a id="clause-a-13522"></a> **CompileMatchers/MatchHead/MatchBody/Fingerprint.** Réutilise le compilateur de matchers selon phase, erreur de compilation propagée, receiver nil/zero donne match true. Expose validations partagées et empreinte HMAC tronquée à 128 bits, vide si clé absente. · [P2A-13522](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/rewrite/matchers_export.go#L11-L80)
- <a id="clause-a-13523"></a> **checkRepeat/callPkg.** Appels virtuels vérifient arité; Repeat refuse compte négatif et charge allocation avant Repeat; Join estime/charge avant construction; Split charge après séparation. · [P2A-13523](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/hookvm/stdlib.go#L17-L86)
- <a id="clause-a-13527"></a> **findingTraffic/bind/edit/remove/order/detail/body/download.** ID de finding et binding distincts, context_task transmis si présent, mutations edit/remove/order transportent version; preview offset/side et download séparé, erreur HTTP remontée. · [P2A-13527](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/api.ts#L695-L753)
- <a id="clause-a-13559"></a> **ReplayPanel (projection des champs lue).** ApplyRules initial false; envoie apply_rules explicite; UI n’autorise pas submit si binary ou preview-only, méthode/URL vides ou envoi en cours. · [P2A-13559](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/traffic/_components/replay-panel.tsx#L45-L49)
- <a id="clause-a-13560"></a> **TamperHooksPanel (appels API et signaux lus).** Distingue CRUD/toggle/version/rollback; charge échange par ID et convertit vers dry-run, conserve indicateurs binary et preview-only pour avertissement. · [P2A-13560](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/traffic/_components/tamper-hooks-panel.tsx#L191-L298)
- <a id="clause-a-13561"></a> **StreamMessagesPanel (raccordement lu).** Instancie pager avec api.trafficStream, état expose total et messageTotal distincts; appel cancel et cas zéro messages. · [P2A-13561](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/traffic/_components/stream-messages.tsx#L112-L139)
- <a id="clause-a-13565"></a> **TrafficPage (appels et composition lus).** Distingue delete all/selected/single, import et export HAR, panneaux stream/replay/hooks. · [P2A-13565](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/traffic/page.tsx#L287-L289)

### Comparaison et questions Argos V2

- <a id="clause-024"></a> **Shell déclaratif.** Les entrées `kind=shell` actives et liées enrichissent la description de Bash lorsqu’il est présent. `customTools` écarte ce type de la construction d’objets `CoreTool` autonomes. La qualification porte sur l’inventaire et les conditions du montage statique. La disponibilité du binaire déclaré et le comportement opérationnel restent hors qualification. [A06-K026-E01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L339-L356) · [A06-K026-E02](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/customtool.go#L349-L399) · `P2B-UNITE-A-A06-K026` · [Types personnalisables](#clause-090)

  **Provenance.** Au pin ARTEX `becc47a58fa8859274a9fcd5cd9e599173f5445b`, `R:006568` et `R:006617` sont invalidées comme rattachements de `K:clause:024` à `P1-A:A06-D022` et à `P2-B:P2B-UNITE-A-A06-D022`. Ces unités décrivent le contrat de lecture de `listTaskCredentials`, documenté dans la [fiche `list_task_credentials`](#outil-list-task-credentials) avec sa [preuve d’origine A06-D022](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_creds.go#L63-L86). Les relations `R:006571` et `R:006620` rattachent la clause à l’unité shell en P1 et P2. Les relations `R:169850` et `R:169851` mènent aux deux chemins d’appui de l’unité P2.
- <a id="clause-103"></a> **Abstraction de catalogue.** L’identité stable de capacité et le manifeste versionné restent une question V2. Dans les preuves, ligne de registre, constructeur et disponibilité sont déjà des objets distincts. · P2B-UNITE-A-A06-K114
- <a id="clause-104"></a> **Adaptateurs de sortie.** La question V2 porte sur contrat de format, source et état partiel. Les imports ARTEX documentent des effets distincts par étape, sans décision de réemploi V1. · P2B-UNITE-A-A06-K115
- <a id="clause-105"></a> **Politique unifiée.** La politique V2 reste une question d’autorité. Les contrôles et les métadonnées des montages lus ne prouvent pas à eux seuls une politique unique pour toutes les voies. · P2B-UNITE-A-A06-K116
- <a id="clause-106"></a> **Résultat et observabilité.** La question Argos compare tentative, refus, erreur et effets persistés. Les voies de résultat mixte montrent l’utilité de la distinction sans établir la métrique à retenir pour V2. · P2B-UNITE-A-A06-K117
- <a id="clause-107"></a> **MCP minimal et compatibilité.** La portée protocolaire à retenir pour Argos reste ouverte. Les adaptateurs lus établissent une projection texte bornée et une découverte partielle, sans imposer de compatibilité cible. · P2B-UNITE-A-A06-K118
- <a id="clause-108"></a> **Projection et coût du contexte.** Le coût de contexte est une question d’évaluation ouverte pour Argos. Le résultat statique porte sur une borne de projection déclarée et ne mesure aucune consommation de session. · P2B-UNITE-A-A06-K119
- <a id="clause-109"></a> **Distribution locale et maintenance.** Les questions V2 de packaging, provenance, coût et fermeture sont des axes d’évaluation. Les déclarations de distribution et les erreurs de lifecycle justifient cette portée, sans décision de réemploi. · [T11-02](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/ROADMAP.md#L101-L109) · P2B-UNITE-A-A06-K120
- <a id="clause-164"></a> **Argos V1 : identité et disponibilité des outils.** Le registre V1 porte son propre état de disponibilité et son contrôle d’intégrité d’exécutable. Les identifiants historiques ne deviennent pas des outils exposés en V2. · P2B-UNITE-A-A06-K194
- <a id="clause-165"></a> **Argos V1 : complétude Nmap distincte.** Le lecteur Nmap historique exige son marqueur de succès pour l’état complet et possède des états explicites d’échec. La lecture de préfixe ARTEX et le contrat de complétude V1 diffèrent. XML tronqué peut conserver hôtes complets; pas validation schéma XML; nmaprun requis en fin propre. Hôtes up/IP, ports ouverts, hostnames user, PTR détail; services web et autres distincts. Contrat historique V1 qualification complète vs import préfixe ARTEX; réemploi V1 non revalidé, différence de finalité. · P2B-UNITE-A-A06-K195
- <a id="clause-166"></a> **Argos V1 : wordlists et provenance.** Les listes V1 sélectionnées et bornées portent une provenance et une empreinte sur leur artefact. Elles n’attestent pas le contenu des ressources distribuées par ARTEX. · P2B-UNITE-A-A06-K196
- <a id="clause-167"></a> **Argos V1 : adaptateurs structurés.** Les adaptateurs V1 observent exécutable et sortie sous leurs propres budgets et politique. Les lecteurs ARTEX traitent un artefact déjà produit. Les deux contrats n’ont pas la même autorité. · P2B-UNITE-A-A06-K197
- <a id="clause-239"></a> **Tools et interopérabilité.** La grille V2 distingue inventaire, présence, enregistrement et invocation, avec couples producteur et lecteur traités à leur propre interface. Ce cadre ne constitue pas un contrat implémenté par cette étude. · [T11-01](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/ARCHITECTURE.md#L207-L229) · P2B-UNITE-B-T11-01
- <a id="clause-246"></a> **Questions issues de Norma.** Les questions issues de Norma se reflètent dans le montage, l’attribution et la fermeture. Ces exemples peuvent éclairer Argos mais ne prescrivent pas un workflow ni une implémentation. · [R11](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/synthesis/QUESTIONS_DE_CONCEPTION.md#L14-L28) · P2B-UNITE-B-R11

### Limites et frontières

- <a id="clause-a-13513"></a> **renderSystem/renderTmpl.** Corps de prompt éditable: override non vide, rendu avec missingkey=error, repli sur défaut rendu puis brut. Les variables de rôle comprennent DataDir; le commentaire distingue le tail possédé par le code. · [P2A-13513](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/prompt.go#L34-L85)
- <a id="clause-a-13518"></a> **qualityFromRows/ReportStale/detailedReportLimit.** Map nil = qualité indisponible; clé absente = ligne manquante. Stale si rapport non vide et versions différentes. Rapport intégré plafonné à 8 KiB, coupe UTF-8 et ferme fence ouverte; export détaillé sans plafond local. · [P2A-13518](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/report/quality.go#L45-L102)
- <a id="clause-a-13519"></a> **Input/Markdown.** Rapport agrégé reçoit findings, counts, ledger éventuellement nil et map Quality distincte, associe qualité par node ID; compteur de findings est len(Input.Findings). · [P2A-13519](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/report/report.go#L15-L39)
- <a id="clause-a-13530"></a> **syncDir.** Variante Unix ouvre répertoire puis combine erreurs Sync et Close. · [P2A-13530](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_dir_unix.go#L1-L18)
- <a id="clause-a-13531"></a> **syncDir.** Variante !unix retourne nil sans sync du répertoire; commentaire précise différence de plateforme. · [P2A-13531](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_dir_other.go#L1-L8)
- <a id="clause-a-13538"></a> **CompleteIntercept.** Met à jour audit JSON avec status/output/truncated/ended_at si id, run_id, tool_use_id, effective_action allow et awaiting_result correspondent; renvoie erreur SQL, pas RowsAffected. · [P2A-13538](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/intercept_detail.go#L169-L182)
- <a id="clause-a-13540"></a> **Broadcaster.Subscribe/Publish.** Canal par tâche, buffer 256, unsubscribe once; fanout non bloquant sous verrou, événement ignoré si buffer plein. Commentaire prévoit rattrapage DB par cursor lors de reconnexion. · [P2A-13540](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/broadcast.go#L9-L62)
- <a id="clause-a-13557"></a> **mergeActivities.** Fusion par seq, entrées incoming remplacent current à même seq, tri croissant. · [P2A-13557](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/activity-merge.ts#L4-L10)
- <a id="clause-a-13562"></a> **ChatView (appels API lus).** Création conversation puis upload de session; pièces jointes conservées dans état et envoyées avec message, restauration des attachments dans branche de réessai; fusion historique et polling par seq. · [P2A-13562](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/chat/page.tsx#L403-L412)
- <a id="clause-a-13563"></a> **AgentEditor (appels et garde locale lus).** Charge outils/MCP/skills/settings, API visibilité et saveTool distinctes; contrôle visuel global capture. · [P2A-13563](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/components/agent-editor.tsx#L79-L97)
