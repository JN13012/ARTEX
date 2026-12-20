# ATROX — Registre des constats et des actions

[Reprise du pilotage](AUDIT_STATUS.md) · [Diagrammes](diagrams/README.md)

**A03 P1 / S02-A · [Avis FV1-Go](A03_DEPENDENCIES/P1_GO/GO_READINESS.md) examiné. Compilation non autorisée.**

**A02 · NON QUALIFIÉ** — P2-A acceptée. [P2-B avec S01](A02_MALWARE/P2-B/REPORT.md) réalisée, investigation statique S01 terminée. 630 candidats triés. Cumul de 1 110 fichiers sur 2 520 à D3 ou plus (44,05 %). R23 reste ouvert. [Décision par scénario](A02_MALWARE/P2-B/READINESS.md).

[Feuille de route](roadmap.md) · [Index des preuves](#preuves) · [Décisions](#decisions)

Les 66 constats documentés alimentent 35 actions. Les identifiants F renvoient aux observations d’origine et les identifiants R aux décisions de suivi. Une preuve peut justifier plusieurs actions. Tenir à jour les statuts uniquement dans les tableaux de priorité.

**Comment lire les priorités.** Dans chaque groupe, suivre l’ordre des lignes. P0 désigne une condition de qualification ou de confinement. P1 à P3 ordonnent le traitement selon l’exposition prévue sur une installation locale neuve. Ces priorités proposées sont distinctes de la criticité technique des rapports. Toute option P2 utilisée pendant A07 exige son contrôle avant l’essai. Si sa désactivation ou son isolement est incertain, remonter ce point en P0 pour cet essai.

Les échéances indiquent quand instruire le sujet. Conserver le code initial pendant A07. Regrouper les correctifs en A08 puis vérifier en A09. Un critère de sortie décrit le résultat attendu, sans présumer qu’il est déjà satisfait.

## Décision de passage après P2-A

Décision historique appliquée à P2-B. Voir la feuille de route pour la suite.

Reprise historique de la [décision du pilote](https://github.com/JN13012/ATROX/blob/1dded4944c91e1c306898d83b8cc1df30058abdc/audit/findings.md). La décision suivante précise le cas du workspace.

**Continuer P2-B sans corriger le code.** Le contrôle ciblé sur `2b50211` confirme 253 lignes de couverture (208 D3, 45 D4) et les mécanismes ci-dessous. Aucune compilation ni exécution réalisée. Les effets sur le poste, la validité des secrets et la réussite du build restent inconnus. Les lignes citées sont relatives à la racine du dépôt.

| Opération | Preuve et portée | Priorité et décision |
|---|---|---|
| Installation | [install.sh](../ATROX/install.sh#L119-L156) peut installer Docker via un script distant et modifier les groupes. La [voie Compose](../ATROX/install.sh#L334-L337) construit puis démarre les services. | P0 · R24. Ne pas utiliser cet installateur comme simple compilation. Préparer le moteur séparément dans la VM A07. |
| Compilation | [go.work](../go.work#L3) sélectionne seulement le SDK. [go.mod](../ATROX/go.mod) redirige Norma vers BaaRai/Norma v0.4.14. Le [Dockerfile](../ATROX/Dockerfile#L22-L51) exécute le build web et build.sh. Aucun appel aux suites de tests relevé dans ce chemin standard. | P0 · R24, avec R26. Vérifier dépendances et images en A03/A04 avant essai. Aucun échec de compilation prouvé. Ne pas assimiler le SDK local au module résolu par ARTEX. |
| Démarrage | [Compose](../ATROX/docker-compose.yml#L143-L194) exige POSTGRES_PASSWORD et ARTEX_RUNNER_TOKEN, monte le socket du moteur sur le runner et réutilise pgdata. Le [serveur](../ATROX/server/server.go#L384-L397) lance découverte et reprise. | P0 · R25/R04/R06. Moteur jetable sans lien au poste, base neuve documentée, identifiants fictifs propres à la VM, ports contrôlés. R10 reste ouvert pour le jeton de sonde. |
| Tests avec base | F023 · [Suppression forcée](../ATROX/db/migrate_test.go#L64) et [modification du hash admin](../ATROX/server/auth_session_test.go#L240-L247) dans des scénarios distincts. | P0 · R31. Exclure toute base partagée et toute configuration héritée avant les tests. |
| Bancs et réseau | F024 · [copie du .env](../ATROX/scripts/test-docker-sock.sh#L21-L26). F025 · [SMTP non local](../ATROX/notify/email_test.go#L276-L295) et [résolution DNS](../ATROX/enrich/coverage_test.go#L487-L529). | P0 · R32. Checkout jetable, DNS et relais locaux contrôlés, sorties externes bloquées. |
| Tests privilégiés | F026 · [Docker sur option et sortie journalisée](../ATROX/sandbox/docker_e2e_test.go#L16-L85). F028 · [lecture du processus 1](../ATROX/agent/filetools_test.go#L168-L180) dans un scénario privilégié. | P0 · R25/R32. Aucun moteur partagé, processus du poste ou secret réel accessible. |
| Usage de WebFetch | F027 · [second client du SDK local](../sdk/tool/webfetch.go#L210-L254). Une reprise sans proxy explicite est conditionnelle. Sa présence dans le binaire ARTEX reste à établir sur la dépendance réellement résolue. | P0 · R33 avant usage à proxy obligatoire. En A03 comparer le module effectif, en A06 vérifier la politique. Différer ce scénario si le confinement ne peut garantir le trajet. |

Les corrections de fond restent en A08. Si un prérequis manque, différer le scénario concerné. Le classement P0 concerne le périmètre de l’essai et ne désigne pas un défaut de compilation.

## Décision proposée après P2-B

1. **Avant compilation, P0.** R20/R24/R26. Écarter installation, dev, mise à jour et anciens profils. Choisir explicitement le module applicatif autonome pour le témoin. Le workspace parent n’admet que sdk. F029 impose un checkout de construction neuf et sans fichiers privés. Qualifier toolchain, dépendances et ressources intégrées. Les images nécessitent aussi A04.
2. **Avant lancement, P0.** R25/R04 puis R02/R06. F030 et F034 imposent un moteur dédié neuf et l’identification du socket effectif. F031 et F032 imposent une VM sans répertoire partagé et une base vierge cohérente avec les clés et données locales. Confiner aussi R10/R16/R19 et R14/R15 dès le premier essai. R05/R07 restent exclus par absence d’entrée active. Pour F033, isoler les processus et observer l’arrêt et les relances.
3. **Essais séparés.** R31/R32 avant les suites. R33 avant tout usage à capture obligatoire. R01 interdit la maintenance avec fichier non maîtrisé.
4. **Report A08 conditionnel.** Protections d’écriture et de packaging, visibilité des secrets fictifs, supervision et nettoyage des bancs si le confinement est prouvé. Les options R07/R08/R11–R13/R17/R22/R27/R28 restent exclues. Aucune acceptation implicite. Voir les [50 évaluations par exposition](A02_MALWARE/P2-B/FINDINGS.md).

## P0 — Avant les essais concernés

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R34** | FV1-Go du backend autonome | En cours | Avant S05 | A03-F001 à A03-F005 · A03-F011 · [Conditions](A03_DEPENDENCIES/P1_GO/GO_READINESS.md) | Prouver la séparation S04, la chaîne initiale et finale corrigée, la provenance des entrées réellement résolues, les 46 ressources et le confinement hors ligne. Décision spécifique au milieu visé, sans UI ni lancement. |
| **R23** | Couverture insuffisante | En cours | P2-C, P3 et P4 | [P1](A02_MALWARE/P1/COVERAGE.csv) · [P2-A](A02_MALWARE/P2-A/COVERAGE.csv) · [P2-B](A02_MALWARE/P2-B/COVERAGE.csv) | Cumul 1 110/2 520 à D3 ou plus. Instruire les 1 410 D2 dont 63 de P2-B, les flux différés, six alertes incertaines et huit hors lot. Maintenir les limites des contrôles antivirus. |
| **R20** | Poste et anciens lanceurs | À vérifier | Dès maintenant | A01-F01 · A02-F015 · A02-F031 · A02-F033 | Utiliser un profil isolé. Écarter la venv et les chemins Argos hérités, vérifier les extensions et MCP effectifs du poste sans les activer ni supprimer de fichiers. |
| **R24** | Installateur, hooks et build | En cours | A03–A04 | A03-F014 à A03-F016 · A03-F005 à A03-F007 · A01-F05 · A01-F06 · A01-F03 · A02-F029 · A02-F034 | Inventorier scripts, hooks, téléchargements et versions. Séparer le provisionnement privilégié. Prévoir un environnement de build jetable sans secrets ni accès au moteur réel. |
| **R25** | Runner et accès à l’hôte | À vérifier | A04 | A01-F08 · A02-F026 · A02-F030 · A02-F034 | Cartographier socket du moteur, montages et privilèges. Démontrer que les essais restent confinés au moteur et au stockage jetables. |
| **R04** | Base neuve et reprise | À vérifier | Avant A07 | A01-F15 · A02-F031 · A02-F032 | Identifier contexte, projet, volume pgdata et éventuelle base externe. Prouver la création d’un stockage dédié neuf. Tester séparément la reprise avec données synthétiques, sans effacer l’existant. |
| **R31** | Bases et comptes employés par les tests | À vérifier | Avant A07 | A02-F023 | Réserver une instance sans données préexistantes, isoler les droits de maintenance, exclure tout repli sur la configuration du poste et contrôler règles, comptes et événements après interruption. |
| **R32** | Effets des bancs sur le poste, le réseau et les journaux | À vérifier | Avant A07 | A02-F024 · A02-F025 · A02-F026 · A02-F028 · A02-F033 | Séparer les essais privilégiés, imposer un checkout et des espaces PID et réseau jetables, DNS sans relais et services témoins. Exclure les données réelles des sorties et vérifier les ressources résiduelles. |
| **R33** | Trajet de reprise WebFetch | À vérifier | A06 puis avant essai concerné | A02-F027 | Identifier les routes à capture obligatoire. Avec témoins isolés, vérifier les décisions après panne de proxy et changement de politique. Aucun transfert sans autorisation du trajet et aucune perte de trace silencieuse. |
| **R06** | Exposition du panneau | À vérifier | A04 puis A07 | A01-F08 | Vérifier publications 8787/8788, redirections et accès depuis chaque réseau. Seuls les clients prévus doivent atteindre le panneau. |
| **R02** | Droits de maintenance et compte admin | À vérifier | A05–A07 | A01-F07 · A01-F08 · A02-F031 · [WSL](AUDIT_STATUS.md#decision-wsl) | Séparer tâche, runner et panneau. Vérifier que la tâche ne détient ni droits PostgreSQL de maintenance, ni secret admin, ni contrôle du moteur. Contrôler la révocation après reset et redémarrage sur compte fictif. |
| **R03** | Séparation mission et administration | À vérifier | A06–A07 | A01-F02 · A02-F002 · A02-F013 | Séparer les navigateurs et les sessions. Vérifier qu’un contenu externe ne peut ni autoriser une opération admin ni faire agir une tâche sous l’identité de l’opérateur. |

## P1 — À traiter en premier lors du durcissement

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R10** | Jeton du runner dans la sonde | Défaut à traiter | A04/A07 | A02-F004 · A01-F08 | Vérifier les variantes Compose. Aucun jeton dans les arguments observables, sonde toujours authentifiée et commandes de tâches protégées. |
| **R16** | Secret initial et clé de signature | À vérifier | A04/A05/A07 | A02-F010 · A02-F011 | Limiter la remise du secret et prouver son invalidation. Exclure la clé durable du panneau du banc et des journaux partagés. |
| **R19** | Environnement des processus enfants | À vérifier | A06/A07 | A02-F014 | Pour chaque lanceur SDK et ARTEX, vérifier les variables transmises aux tâches, shells et MCP. Seules les données nécessaires doivent être accessibles. |
| **R18** | Skills après compaction | À vérifier | A06/A07 | A02-F013 | Vérifier droits et version de la skill après reprise. Une consigne révoquée reste exclue et le texte réinjecté ne confère aucune permission. |
| **R14** | Historique, corps LLM et archives | À vérifier | A05/A07 | A02-F008 · A02-F020 · A02-F032 | Distinguer transcriptions, compteurs, corps bruts et archives. Vérifier rétention, droits, export explicite et effacement sur chaque support, y compris S3 si activé. |
| **R15** | Fournisseur et télémétrie | À vérifier | A05/A07 | A02-F009 · A02-F018 | Vérifier séparément le choix du modèle, les replis et le collecteur de traces. Prouver les destinations et contenus autorisés avec des marqueurs fictifs. |
| **R09** | Réponse brute du test LLM | Défaut à traiter | A05/A07 | A02-F003 | Tester un fournisseur factice. Aucun marqueur confidentiel dans la console, le flux, les journaux ou la base après le test. |
| **R01** | Interprétation shell du .env | Défaut à traiter | A05/A07 | A01-F07 | Limiter la lecture aux paramètres nécessaires. Vérifier en A09 que les valeurs restent des données ou sont refusées, y compris avant annulation du reset. |
| **R21** | Sauvegardes PostgreSQL et données | Défaut à traiter | A05/A07 | A02-F021 · A01-F07 | Tester permissions privées, confidentialité, rotation et restauration du dump et de l’archive optionnelle sur stockage jetable, indépendamment de R01. |
| **R05** | Découverte MCP et révocation | À vérifier | A06/A07 | A01-F13 | Vérifier les entrées réelles et profils runner. Aucune découverte des entrées désactivées. Réexaminer les changements de commande, adresse, droits ou secrets. |
| **R35** | Avis Go et maintenance | À vérifier | Avant exposition, puis A08 | A03-F008 · A03-F010 · A03-F011 · A03-F013 | Revalider versions, paquets et appels du SDK, de la stdlib et du banc Helm avant usage. Maintenir les voies non qualifiées inactives. Arbitrer les branches YAML et les attributions avant diffusion. |
| **R26** | SDK autonome et terminaux | En cours | A03/A05 | A03-F004 · A03-F007 à A03-F009 · A01-F04 · A01-F14 · A02-F019 | Séparer versions Go, caches et dépendances. Vérifier la résolution de ripgrep sans installation implicite et maintenir la réserve M1 sur VT10X face aux flux non fiables. |

## P2 — Avant activation de la fonction concernée

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R07** | Clé ScopeSentry | Défaut à traiter | A05/A07 | A02-F001 · A01-F13 | Avec clé fictive, exclure toute réutilisation après changement de destination. Vérifier que la désactivation bloque aussi liste et synchronisation. |
| **R08** | Extension et onglet capturé | À vérifier | A06/A07 | A02-F002 · A01-F02 | Isoler le profil, exclure les origines étrangères, interdire le transfert d’une file vers une autre destination et vérifier la suppression du jeton. |
| **R11** | Cookies de session des scripts | Défaut à traiter | A06/A07 | A02-F005 | Vérifier identité TLS et origine à chaque transfert. Utiliser uniquement des cookies fictifs, sans secret dans les arguments ni les scripts. |
| **R22** | Réseau privilégié et journaux DNS | À vérifier | A04/A07 | A02-F022 · A01-F08 | Vérifier les règles résiduelles après arrêt et erreur, le filtrage réel et la rétention DNS. Ne pas activer sur le poste réel. |
| **R12** | Commandes et approbations Telegram | À vérifier | A06/A07 | A02-F006 · A01-F15 | Contrôler la révocation des utilisateurs et conversations, la séparation des tâches et l’indépendance des approbations. |
| **R13** | Notifications SMTP | Défaut à traiter | A05/A07 | A02-F007 | Avec un relais factice sans TLS, vérifier le refus de tout envoi sensible, y compris sur le chemin de test. |
| **R17** | Relecture distante des rapports | À vérifier | A06/A07 | A02-F012 | Vérifier l’expurgation du message complet et le refus de transfert vers un évaluateur non approuvé. |
| **R27** | CI, bot et publication | [Statique terminée, activation non qualifiée](diagrams/05-ci-cd.md) | Avant activation | A01-F09 · A01-F10 · A01-F11 | Maintenir les workflows importés inactifs. Vérifier séparément permissions des PR, données du bot, destinations, tags, artefacts et droits de publication. |
| **R28** | Mises à jour et contrôle de version | À vérifier | A03/A07 | A01-F12 · A02-F017 | Distinguer requête facultative de version et mise à jour. Vérifier le consentement et la provenance de toute nouvelle révision avant admission. |

## P3 — Non-régression et documentation

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R29** | Contenus encodés documentés | À suivre | A02/A09 | A02-F016 | Conserver la provenance et les conditions d’activation du test et de la session optionnelle. Réexaminer tout changement de contenu ou de déclencheur. |
| **R30** | README historique | À suivre | A08/A09 | A01-F16 | Aligner la documentation sur le SDK racine, la copie ARTEX et les limites de qualification sans altérer les sources importées. |

<a id="preuves"></a>

## Index des preuves

- A01 P1 sur `6d520ee` — [rapport](A01_EXECUTION_SURFACE/P1/REPORT.md) et [16 constats](A01_EXECUTION_SURFACE/P1/FINDINGS.md).
- A02 P1 sur `0b0a4e8` — [rapport](A02_MALWARE/P1/REPORT.md) et [22 constats](A02_MALWARE/P1/FINDINGS.md). Publication des pièces dans `4829ad0`.
- A02 P2-A sur `ffefc12` — [rapport](A02_MALWARE/P2-A/REPORT.md), [six nouveaux constats et contre-vérifications des 22 précédents](A02_MALWARE/P2-A/FINDINGS.md), [preuves par chemin](A02_MALWARE/P2-A/COVERAGE.csv) et [évolutions](A02_MALWARE/P2-A/DIFFERENTIAL.csv).
- A03 P1 / S02-A sur `f65f1c0` — [rapport](A03_DEPENDENCIES/P1_GO/REPORT.md), [inventaire](A03_DEPENDENCIES/P1_GO/GO_DEPENDENCIES.csv), [contextes](A03_DEPENDENCIES/P1_GO/GO_BUILD_CONTEXTS.csv) et [13 constats](A03_DEPENDENCIES/P1_GO/FINDINGS.md).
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

## A02 P2-B · S01

[Rapport](A02_MALWARE/P2-B/REPORT.md) · [Preuves détaillées et décisions](A02_MALWARE/P2-B/FINDINGS.md) · [Chaînes](A02_MALWARE/P2-B/EXECUTION_CHAINS.csv)

| Constat | Exposition et effet | Suivi |
|---|---|---|
| A02-F029 | E1 E2 E6 · Remplacement de sorties et diffusion de ressources locales pendant la construction ou la publication | R24 |
| A02-F030 | E3 · Retrait de proxies dès le démarrage du runner et nettoyage conditionnel d’orphelins | R25 |
| A02-F031 | E3 · Permissions et tentative PG avant le verdict d’isolation | R02, R04, R20 |
| A02-F032 | E3 E6 · Récupération et purges locales, nettoyage S3 conditionnel avant réservation d’un job | R04, R14 |
| A02-F033 | E3 E6 · Signal de groupe en développement et relances des superviseurs | R20, R32 |
| A02-F034 | E0 E3 E5 · Une ancienne sélection de socket peut subsister malgré la sonde de l’installateur | R24, R25 |

## A03 P1 · S02-A · Chaîne Go

[Décisions par phase](A03_DEPENDENCIES/P1_GO/FINDINGS.md) · [Dix réponses FV1-Go](A03_DEPENDENCIES/P1_GO/GO_READINESS.md). Conserver tous les composants. Aucun raccordement interne avant FV1 et FV2. Les preuves historiques P2-B sont conservées, y compris le point précisé par A03-F007.

| Constat | Observation | Suivi |
|---|---|---|
| A03-F001 | Workspace incompatible avec la cible locale ARTEX | R34 |
| A03-F002 | Acquisition, auto-sélection de Go et accès aux identifiants | R20, R34 |
| A03-F003 | Outils de compilation et écritures avec les droits du compte | R20, R34 |
| A03-F004 | Projections locales concordantes, artefacts distribués non vérifiés | R26, R34 |
| A03-F005 | Export absent pour embedui, voie sans tag distincte | R24, R34 |
| A03-F006 | Scripts avec effets supplémentaires ou lancement | R24, R28 |
| A03-F007 | Images Go distinctes, imports Norma confirmés dans le pont REA | R24, R26 |
| A03-F008 | Analyse HTML avec x/net v0.55.0 du SDK autonome ou en workspace | R26, R35 |
| A03-F009 | Terminaux et effets conditionnels des outils Norma | R26, R33 |
| A03-F010 | Avis potentiels dans les dépendances indirectes de chartcheck | R32, R35 |
| A03-F011 | Avis réseau de la bibliothèque standard au plancher Go 1.26.11 | R34, R35 |
| A03-F012 | Effets des bancs, vérifications et anciennes toolchains | R27, R31, R32 |
| A03-F013 | Maintenance YAML et avis portant sur les seules sommes | R35 |

## A03 P2 · [Appels externes](A03_DEPENDENCIES/P2_EXTERNAL/REPORT.md)

| Constat | Observation | Suivi |
|---|---|---|
| A03-F014 | Les deux verrous BBOT ne couvrent pas les installations secondaires des modules. | R24 |
| A03-F015 | Requests et Jinja2 du pip général figurent dans deux avis. Exposition conditionnelle, aucune fuite établie. | R24, A05 |
| A03-F016 | Playwright global et Chromium sont hors du verrou web. | R24 |

## Installation WSL · complément R02/R24

[Modèle](../ATROX/.env.example#L18) et [installateur](../ATROX/install.sh#L317-L337) : la génération du mot de passe ne s’applique qu’à la création du fichier. Si un .env copié à la main existe encore avec la valeur publique du modèle, le script le réutilise. Le [Compose](../ATROX/docker-compose.yml#L14-L24) exige une valeur non vide, sans rejeter le modèle. Sur volume neuf, cette valeur peut donc servir à initialiser PostgreSQL en l’absence de surcharge. [Priorité des variables du shell](https://docs.docker.com/compose/how-tos/environment-variables/variable-interpolation/). Aucun secret réel consulté. Aucune exposition publique du port PostgreSQL déduite. Vérifier la configuration effective sans exporter les valeurs. Ne pas déduire le mot de passe d’une base existante du seul fichier.

## Repères techniques à conserver

- **R01/R02** — `ATROX/scripts/backup.sh:38–46` et `ATROX/reset-password.sh:267–282` chargent le fichier `.env` comme du shell. Le reset Docker le lit avant confirmation. Il remplace le mot de passe administrateur sous réserve de droits suffisants sur la base.
- **R03/R08** — L’extension facultative capture le trafic de l’onglet choisi. Le filtre par onglet ne garantit pas une seule origine. Les cookies fournis aux scripts de R11 constituent un flux distinct.
- **R04/R06** — `ATROX/docker-compose.yml:24,136–146,165–201,266` décrit le volume, les ports et le runner. Il ne prouve ni l’état du poste ni les règles réseau effectives.
- **R05/R07** — `ATROX/db/db.go:339–362`, `ATROX/db/schema.sql:948–953` et `ATROX/server/mcpdiscover.go` décrivent les entrées désactivées et la découverte. Vérifier séparément la synchronisation ScopeSentry et la réutilisation de clé après changement d’adresse. Les MCP personnels du poste relèvent de R20.
- **R09/R14** — Le test fournisseur peut journaliser jusqu’à 4 096 octets par tentative hors Bedrock. L’enregistrement détaillé des échanges est désactivé par défaut. L’archivage local, S3 optionnel et les transcriptions suivent des chemins distincts.
- **R10/R25** — Le contrôle de santé du runner interroge le service local. Le secret dans les arguments et les droits sur le moteur sont deux contrôles distincts.
- **R18/R19** — La compaction peut remettre une invocation de skill dans le contexte du modèle. Vérifier sa révocation indépendamment de la transmission de variables aux tâches, shells et MCP.

Ne jamais joindre de secret, de cookie réel ou de journal privé aux preuves publiées. Pour chaque future passe, ajouter les correspondances dans cet index et les décisions dans l’historique. Conserver les pièces de passe intactes.

<a id="decisions"></a>

## Historique des décisions

| Date | Périmètre | Décision | Référence |
|---|---|---|---|
| 2026-12-20 | R01–R06 | Reprise du registre initial, contrôles et hypothèses conservés. | `6d520ee` |
| 2026-12-20 | R07–R23 | Intégration du suivi A02 P1. Aucune correction engagée. | `4829ad0` |
| 2026-12-20 | R01–R30 | Classement initial et rattachement des 38 constats. Aucun risque accepté, aucune clôture technique. | [État avant réorganisation](https://github.com/JN13012/ATROX/tree/4829ad089c1ae0cc57b631f3378cf500be5065c9/audit) |
| 2026-12-20 | R23, R25, R31–R33 | Sur `ffefc12`, [P2-A](A02_MALWARE/P2-A/FINDINGS.md) documente les effets des bancs et la reprise WebFetch. R23 reste ouvert. Aucune admission ni correction. | [Différentiel](A02_MALWARE/P2-A/DIFFERENTIAL.csv) |
| 2026-12-20 | R01–R33 | Fusion des registres, statuts et priorités conservés. | [Documents d’origine](https://github.com/JN13012/ATROX/tree/e79647faccf2705a6965027e984084bdcbd4cf10/audit) |
| 2026-12-20 | R23–R26, R31–R33 | Revue statique ciblée de P2-A. Passage à P2-B autorisé. Aucune admission opérationnelle. | `2b50211` |
| 2026-12-20 | R02, R04, R14, R20, R23–R26, R32 | P2-B avec S01 sur `2b50211`, décision de `1dded49` reprise. Soumission sans autorisation de build, essai ou correction. | [Décision proposée](A02_MALWARE/P2-B/READINESS.md) |
| 2026-12-20 | R20, R24, R26–R28, R31–R35 | A03 P1 / S02-A sur `f65f1c0`. S01 terminée, A02 ouvert. Proposition de différer FV1-Go sur WSL. Aucun essai, correctif ou raccordement. | [Soumission au pilote](A03_DEPENDENCIES/P1_GO/GO_READINESS.md) |
| 2026-12-20 | R24–R26, R34 | P1 Go retenue comme inventaire statique. P2 externe ciblée. Désactivation ripgrep confirmée pour le gestionnaire. Aucun feu vert WSL ni clôture de risque. | [81d8b125 · preuves](A03_DEPENDENCIES/P2_EXTERNAL/REPORT.md) |
| 2026-12-20 | R15, R24, R26, R33 | Provenance BBOT et Meteorjson retenue au niveau PyPI. Fork Norma examiné par différentiel ciblé. Keenable conditionnel. Pas de nouveau risque accepté sur WSL. | [Tri 81d8b125](A03_DEPENDENCIES/P3_PROVENANCE.md) |
| 2026-12-20 | R02, R24, R25, R34 | WSL principal : avis défavorable pour les deux voies. Réemploi possible du mot de passe modèle. Conserver les acquis M1 et Norma. | [Décision et conditions](AUDIT_STATUS.md#decision-wsl) |
| 2026-12-20 | R24, R27, R34, R35 | Provenance ARTEX inventoriée sur 81d8b125. Résultats par source, réserves npm, système et téléchargements indirects conservées. Aucune admission. | [P4](A03_DEPENDENCIES/P4_SOURCES/README.md) |
| 2026-12-20 | R24, R25, R35 | 81d8b125 · Node 2/2, Docker 8/8 références historiques, 803/874 empreintes npm corroborées, 19/19 JEPA par tiers. Playwright alpha déclaré en amont. Absence de preuve sur les artefacts effectifs. | [Complément P4](A03_DEPENDENCIES/P4_SOURCES/README.md) |
| 2026-12-20 | R24, R25 | [71 chemins vers dix projets directs](A03_DEPENDENCIES/P4_SOURCES/NPM_ORIGINS.csv). Arrêt au projet reconnu, réserve Recharts et variante REA. Le socket appartient au runner, absent des montages par défaut du worker. | [P4](A03_DEPENDENCIES/P4_SOURCES/README.md) |
| 2026-12-20 | R24, R25 | Recharts expliqué. 839/874 sommes npm corroborées. Sources dynamiques reconnues acceptées. REA et Ghidra hors scénario standard. | [Contrôles](A03_DEPENDENCIES/P4_SOURCES/NPM_REVIEW.csv) |
| 2026-12-20 | R24, R25, R34 | Provenance standard revue avec réserves. REA optionnel. Browser et ScopeSentry créés désactivés sur base neuve. WSL et moteur inaccessibles pour la vérification du poste. Aucun essai. | [Décision](AUDIT_STATUS.md#decision-wsl) |
| 2026-12-20 | R27 | Cinq workflows imbriqués inactifs. 97 exécutions historiques sur deux anciens chemins. Export DeepSeek et destination GHCR tierce conditionnels. | [CI/CD](diagrams/05-ci-cd.md) |

Pour chaque changement, mettre à jour la ligne du point et ajouter une décision datée avec ID, révision, preuve expurgée et motif. Distinguer « corrigé » de « revalidé ». Une acceptation de risque exige une décision du pilote et une date de réexamen.
