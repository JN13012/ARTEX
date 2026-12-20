# ATROX — Index des preuves et des décisions

Le [registre priorisé](POINTS_A_REVOIR.md) regroupe les actions et leur état. La [roadmap](roadmap.md) ordonne les passes. Cet index permet de retrouver le point de suivi de chaque constat, sans maintenir une seconde liste de statuts.

## Références

- A01 P1 sur `6d520ee` — [rapport](A01_EXECUTION_SURFACE/P1/REPORT.md) et [16 constats](A01_EXECUTION_SURFACE/P1/FINDINGS.md).
- A02 P1 sur `0b0a4e8` — [rapport](A02_MALWARE/P1/REPORT.md) et [22 constats](A02_MALWARE/P1/FINDINGS.md). Publication des pièces dans `4829ad0`.
- A02 P2-A sur `ffefc12` — [rapport](A02_MALWARE/P2-A/REPORT.md), [six nouveaux constats et contre-vérifications des 22 précédents](A02_MALWARE/P2-A/FINDINGS.md), [preuves par chemin](A02_MALWARE/P2-A/COVERAGE.csv) et [évolutions](A02_MALWARE/P2-A/DIFFERENTIAL.csv).
- [Registre initial R01–R06](https://github.com/JN13012/ATROX/blob/4829ad089c1ae0cc57b631f3378cf500be5065c9/audit/findings_for_review.md) et [complément R07–R23](https://github.com/JN13012/ATROX/blob/4829ad089c1ae0cc57b631f3378cf500be5065c9/audit/POINTS_A_REVOIR.md) conservés dans l’historique.

Les rapports de passe font foi pour les conditions, lignes de code, niveaux de confiance et limites. Les numéros R désignent des actions. R02 et R03 restent des hypothèses à vérifier, R04 et R06 dépendent du déploiement. R23 suit la couverture globale.

## A01 — Surfaces d’exécution

| Constat | Observation | Suivi |
|---|---|---|
| A01-F01 | Le profil du poste ajoute des capacités au-delà du checkout | R20 |
| A01-F02 | Ouverture active d’une page de licence et capture navigateur | R03, R08 |
| A01-F03 | L’installation web peut installer une chaîne de hooks Git si l’agencement change | R24 |
| A01-F04 | Le workspace SDK et la copie ARTEX ont des chaînes Go différentes | R26 |
| A01-F05 | L’installateur peut modifier durablement l’hôte | R24 |
| A01-F06 | Plusieurs étapes de build exécutent du code de dépendances | R24 |
| A01-F07 | Deux scripts traitent le fichier `.env` comme du code shell | R02, R01, R21 |
| A01-F08 | Le runner et certains overlays touchent directement des ressources de l’hôte | R25, R06, R02, R10, R22 |
| A01-F09 | CI importée inactive, avec exécution du checkout si elle est transposée | R27 |
| A01-F10 | Le bot CI exporte du contenu GitHub puis peut publier la réponse | R27 |
| A01-F11 | Le pipeline release demande des droits de publication et d’attestation | R27 |
| A01-F12 | Mise à jour manuelle sur une référence mobile et contrôle de version distinct | R28 |
| A01-F13 | Les MCP persistés peuvent être découverts automatiquement au démarrage | R05, R07 |
| A01-F14 | Une recherche du SDK peut installer un exécutable global | R26 |
| A01-F15 | Démarrer avec des données existantes peut rétablir des effets métier | R04, R12 |
| A01-F16 | Le README racine décrit un état applicatif antérieur | R30 |

## A02 — Malware et comportements sensibles

| Constat | Observation | Qualification P1 | Suivi |
|---|---|---|---|
| A02-F001 | ScopeSentry peut réutiliser une clé après changement de destination | Défaut de sécurité | R07 |
| A02-F002 | L’extension peut transmettre des données étrangères à la mission | Comportement légitime mais risqué | R03, R08 |
| A02-F003 | Le test LLM inscrit une réponse brute dans le journal | Défaut de sécurité | R09 |
| A02-F004 | La sonde Compose place le jeton du runner dans les arguments | Défaut de sécurité | R10 |
| A02-F005 | Des auxiliaires de skill manipulent une session sans authentifier le serveur | Défaut de sécurité | R11 |
| A02-F006 | Telegram peut piloter une tâche et porter une décision | Comportement légitime mais risqué | R12 |
| A02-F007 | Une notification SMTP peut partir sans chiffrement | Défaut de sécurité | R13 |
| A02-F008 | Les échanges LLM détaillés peuvent rejoindre une archive distante | Comportement légitime mais risqué | R14 |
| A02-F009 | L’environnement peut activer des traces GenAI | Comportement légitime mais risqué | R15 |
| A02-F010 | Le secret initial est affiché sur stderr | Comportement légitime mais risqué | R16 |
| A02-F011 | Le banc peut recevoir la clé de signature du panneau | Comportement légitime mais risqué | R16 |
| A02-F012 | Le relecteur distant reçoit le rapport et les règles | Comportement légitime mais risqué | R17 |
| A02-F013 | Une skill peut redevenir une consigne après compaction | Comportement légitime mais risqué | R03, R18 |
| A02-F014 | L’environnement des sous-processus dépend du point d’entrée | Comportement légitime mais risqué | R19 |
| A02-F020 | Les transcriptions persistent indépendamment de l’enregistrement de diagnostic | Comportement légitime mais risqué | R14 |
| A02-F021 | Les sauvegardes dépendent des protections du répertoire de sortie | Défaut de sécurité | R21 |
| A02-F022 | L’overlay de sortie peut journaliser le DNS et laisser des règles sur l’hôte | Comportement légitime mais risqué | R22 |
| A02-F015 | Des lanceurs locaux renvoient à un ancien espace de travail | Non qualifié faute de preuves | R20 |
| A02-F016 | Contenus exécutables encodés dans un test et une session optionnelle | Comportement légitime documenté | R29 |
| A02-F018 | Une adresse de modèle peut venir de l’environnement ou d’un repli SDK | Comportement légitime mais risqué | R15 |
| A02-F019 | Effets du SDK autonome et dépendances terminal | Comportement légitime mais risqué | R26 |
| A02-F017 | Vérification de version facultative | Comportement légitime documenté | R28 |

## A02 P2-A — Rattachement des preuves complémentaires

| Constat | Observation | Suivi |
|---|---|---|
| A02-F023 | Sélection de base, suppressions et effets sur les comptes et règles globales des essais | R31, R04, R02 |
| A02-F024 | Copie et restauration du fichier .env du checkout par le banc de sockets | R32 |
| A02-F025 | Résolution DNS et scénario SMTP avec nom non local | R32 |
| A02-F026 | Moteur réel sous option et copie possible de variables dans les journaux | R25, R32 |
| A02-F027 | Nouvelle tentative WebFetch sans le proxy explicite selon la politique initiale | R33 |
| A02-F028 | Lecture de ressources système, identité, signaux et pare-feu dans les tests | R32, R19 |

La [section 2 des constats P2-A](A02_MALWARE/P2-A/FINDINGS.md) distingue les confirmations, les limites et les sujets sans apport nouveau. Les colonnes de qualification du tableau P1 restent historiques.

## Repères techniques à conserver

- **R01/R02** — `ATROX/scripts/backup.sh:38–46` et `ATROX/reset-password.sh:267–282` chargent le fichier `.env` comme du shell. Le reset Docker le lit avant confirmation. Il remplace le mot de passe administrateur sous réserve de droits suffisants sur la base.
- **R03/R08** — L’extension facultative capture le trafic de l’onglet choisi. Le filtre par onglet ne garantit pas une seule origine. Les cookies fournis aux scripts de R11 constituent un flux distinct.
- **R04/R06** — `ATROX/docker-compose.yml:24,136–146,165–201,266` décrit le volume, les ports et le runner. Il ne prouve ni l’état du poste ni les règles réseau effectives.
- **R05/R07** — `ATROX/db/db.go:339–362`, `ATROX/db/schema.sql:948–953` et `ATROX/server/mcpdiscover.go` décrivent les entrées désactivées et la découverte. Vérifier séparément la synchronisation ScopeSentry et la réutilisation de clé après changement d’adresse. Les MCP personnels du poste relèvent de R20.
- **R09/R14** — Le test fournisseur peut journaliser jusqu’à 4 096 octets par tentative hors Bedrock. L’enregistrement détaillé des échanges est désactivé par défaut. L’archivage local, S3 optionnel et les transcriptions suivent des chemins distincts.
- **R10/R25** — Le contrôle de santé du runner interroge le service local. Le secret dans les arguments et les droits sur le moteur sont deux contrôles distincts.
- **R18/R19** — La compaction peut remettre une invocation de skill dans le contexte du modèle. Vérifier sa révocation indépendamment de la transmission de variables aux tâches, shells et MCP.

Ne jamais joindre de secret, de cookie réel ou de journal privé aux preuves publiées. Pour chaque future passe, ajouter les correspondances dans cet index et les décisions dans le registre. Conserver les pièces de passe intactes.
