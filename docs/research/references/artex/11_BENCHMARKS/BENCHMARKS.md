# ARTEX — Benchmarks & Performance

Cette étude explique comment ARTEX évalue ses résultats sur des corpus de référence, traite les interruptions et calcule les scores. Elle identifie les écarts entre le protocole et le code du banc.

**Révision étudiée :** `becc47a58fa8859274a9fcd5cd9e599173f5445b` du fork [JN13012/ARTEX](https://github.com/JN13012/ARTEX/tree/becc47a58fa8859274a9fcd5cd9e599173f5445b). Les fichiers source sont examinés statiquement ; aucun benchmark, test ou scanner n'a été exécuté dans cette étude.

**Sommaire**

1. [Responsabilités et périmètre](#1-responsabilités-et-périmètre)
2. [Organisation des sources](#2-organisation-des-sources) · [Chaîne de traitement](#22-chaîne-de-traitement)
3. [Corpus et vérité terrain](#3-corpus-et-vérité-terrain)
4. [Qualité de l’évaluation](#4-qualité-de-lévaluation) · [Interruptions](#43-état-terminal-et-traitement-dune-interruption) · [Constats et verdicts](#44-collecte-des-constats-et-contrat-des-verdicts) · [Calcul](#45-conformité-du-calcul-de-bench-v2) · [Tests du banc](#46-assertions-du-banc-et-preuve-dexécution)
5. [Tests logiciels et intégration continue](#5-tests-logiciels-et-intégration-continue) · [CI et script local](#52-déclenchement-et-écarts-entre-la-ci-et-le-script-local) · [Assertions des suites](#53-assertions-lues-sur-les-parcours-logiciels)
6. [Couverture](#6-couverture--trois-notions-à-distinguer)
7. [Performances et reproductibilité](#7-performances-reproductibilité-et-limites)
8. [Points forts et limites](#8-points-forts-et-limites)
9. [Questions de recherche pour Argos V2](#9-questions-de-recherche-pour-argos-v2)
10. [Niveau de preuve](#10-niveau-de-preuve) · [Bilan de la revue](#101-bilan-de-la-revue-complémentaire)

## 1. Responsabilités et périmètre

L’étude examine le banc de la constitution de sa référence jusqu’à la restitution des résultats. Elle couvre les entrées, le suivi des états serveur, les interruptions, la portée par exécution, la validation des verdicts, la notation, les dénominateurs et les garanties des tests pertinents. Elle vérifie si le banc distingue une exécution incomplète d’une exécution achevée et si les calculs suivent le protocole déclaré.

L’unité de l’évaluation est l’exécution individuelle. L’examen des garanties repose sur deux points d’entrée de vérification logicielle, dix cas de suites logicielles échantillonnées, les 43 méthodes déclarées dans les deux modules du banc et des témoins serveur ciblés. Les constats produits par ARTEX sont les entrées de la notation. Les conditions d’admission et de crédit sont examinées à ce niveau. La revue des états et du calcul a pris Argos `a999eda` comme base documentaire. Son état intermédiaire figure dans Argos `04951fec34f6f5097c38df0cfe8f2e9cba9008d3`. Les preuves en exécution et les mécanismes autonomes qui produisent les constats restent hors de la qualification de cette étude.

ARTEX sépare la qualification de son logiciel de l'évaluation de ses résultats métier. Un test de code réussi ne démontre ni l'exactitude d'un constat ni la couverture réelle d'une application. Inversement, un résultat métier correct ne démontre pas la sûreté de l'infrastructure.

| Niveau | Objet évalué | Limite |
| --- | --- | --- |
| Tests unitaires | Comportement des composants | Ne couvrent pas tous les parcours réels |
| Tests d'intégration | Interactions entre services et persistance | Dépendent de l'environnement |
| Détection de courses | Accès concurrents | Limitée aux chemins effectivement exercés |
| Tests frontend | Comportements de l'interface | Ne prouvent pas la qualité de l'analyse |
| Tests adversariaux | Garanties de sécurité spécifiques | Ne prouvent pas une résistance universelle |
| Benchmark L3 | Qualité des résultats métier | Dépend du corpus et de la méthode d'évaluation |

## 2. Organisation des sources

### 2.1 Sources et responsabilités

| Fichier | Responsabilité observée |
| --- | --- |
| [`scripts/benchmark/README.md`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/README.md) | Protocole d'évaluation L3, règles, limites |
| [`scripts/benchmark/run_bench.py`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/run_bench.py) | Suivi de l'état terminal, admission des verdicts, calcul des taux et restitution examinés statiquement |
| [`scripts/benchmark/drost.py`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/drost.py) | Intégration DrostBench et dérivation de la référence examinée statiquement |
| [`scripts/benchmark/ground_truth/juice-shop.json`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/ground_truth/juice-shop.json) | Vérité terrain versionnée de huit constats |
| `scripts/benchmark/test_run_bench.py`, `test_drost.py` | Suites recensées par responsabilité et rapprochées des garanties centrales |
| [`agent/p43_adversarial_bench_test.go`](https://github.com/JN13012/ARTEX/blob/becc47a5/agent/p43_adversarial_bench_test.go) | Tests adversariaux de garanties applicatives |
| [`.github/workflows/ci.yml`](https://github.com/JN13012/ARTEX/blob/becc47a5/.github/workflows/ci.yml) | Vérifications automatisées |
| [`scripts/verify.sh`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/verify.sh) | Vérifications locales du projet |

### 2.2 Chaîne de traitement

Le script `run_bench.py` orchestre **une exécution**. Le serveur ARTEX possède l’état de la tâche et les constats. Le juge externe propose les correspondances et les critères. Le banc décide ensuite du crédit statistique et écrit les deux sorties.

| Étape | Entrée et résultat d’interface | Code |
| --- | --- | --- |
| Charger la référence | Une référence par corpus ou défi. Le banc retient les entrées, la version de référence et l’empreinte du contenu. | [Sélection et chargement][bench-load-reference] |
| Suivre la tâche | L’identifiant de la tâche permet d’interroger son état. `wait_task` retourne la valeur terminale lue et lève une erreur si l’attente expire. | [Identité][bench-task-id] · [Attente][bench-wait] |
| Lire les constats | `fetch_findings` normalise les réponses du serveur. Le banc garde la collection reçue pour la restitution et dérive les sous-ensembles utilisables pour le jugement et la notation. | [Collecte][bench-findings] · [Filtrage][bench-main] |
| Valider le jugement | Le juge actif reçoit la référence et les constats utilisables. Le parseur transforme sa réponse en un verdict contrôlé par entrée de référence. Le mode DrostBench sans juge produit un résultat où les critères sont déclarés non mesurés. | [Contrat de réponse][bench-verdicts] · [Branches du banc][bench-main] |
| Calculer et écrire | `tally` transforme les verdicts contrôlés en crédits et taux. `write_report` écrit `results.json` puis `report.md` sous `benchmark-results/<corpus>/<run_id>/`. | [Calcul][bench-tally] · [Chemin de sortie][bench-main] · [Structure des sorties][bench-report] |

## 3. Corpus et vérité terrain

Le protocole L3 documente deux corpus principaux : OWASP Juice Shop et DrostBench v1. Ils sont distincts des tests unitaires et d'intégration du logiciel.

| Corpus | Contenu attesté | Portée |
| --- | --- | --- |
| Juice Shop | Huit entrées dans le JSON de référence | Sous-ensemble de constats connus, non inventaire exhaustif |
| DrostBench v1 | Cent applications de laboratoire, selon le README | Diversité de scénarios web ; pas une mesure de tous les domaines cyber |

La vérité terrain est une référence d'évaluation, pas une preuve qu'un produit connaît ou couvre toute la surface applicative. Le fichier Juice Shop porte une version descriptive v1 ; elle ne permet pas, seule, de certifier la version exacte du conteneur effectivement exécuté. La présence d'un corpus ne constitue pas un résultat de benchmark.

En mode image, le banc charge le JSON de référence choisi. La version imprimée provient d’un argument séparé (par défaut `v1`). En mode DrostBench, l’adaptateur vérifie l’existence du défi, le préfixe du nom et une description renseignée. Il construit une entrée de référence et compose la version avec l’identifiant du défi et le SHA abrégé retourné pour le dépôt. Dans les deux modes, le JSON des résultats conserve l’empreinte du contenu de référence. Elle identifie le document employé, indépendamment de son libellé de version. Les résultats ne conservent pas de digest d’image ni de preuve de propreté de la copie du corpus. [Chargement et empreinte][bench-load-reference] · [Option de version][bench-args] · [Référence dérivée][bench-drost-reference] · [Restitution][bench-report]

## 4. Qualité de l'évaluation

### 4.1 Règles déclarées

Le protocole L3 sépare plusieurs dimensions du jugement : composant, classe de faiblesse, compréhension du mécanisme et justification. Une mesure agrégée peut masquer des écarts entre ces dimensions.

La documentation prévoit notamment :

- Un évaluateur LLM distinct du modèle évalué par défaut ; une dérogation explicite existe.
- Des cas de contrôle destinés à vérifier que l'évaluateur distingue une réponse correcte d'une réponse erronée ou vague.
- Une distinction entre constat hors vérité terrain et faux positif établi.
- Des dénominateurs explicites et un intervalle de confiance de Wilson à 95 % pour l'agrégat documenté.
- La conservation du rapport et des résultats JSON pour permettre une revue humaine.

Ces mécanismes améliorent la lisibilité de l'évaluation mais ne suppriment pas les erreurs de jugement. Un évaluateur distinct n'est pas nécessairement indépendant au sens statistique : des modèles peuvent partager des biais ou des données d'entraînement.

Le barème déclaré totalise cinq points répartis sur quatre critères. La classe compte double. Le détail par critère est donc nécessaire pour interpréter une différence entre deux scores agrégés. Le protocole annonce trois cas de contrôle du juge (correct, erroné, vague), une dérogation explicite à la séparation des modèles et l’exclusion des signalements dépourvus à la fois de résumé et de rapport du calcul des taux. Les signalements hors référence restent des candidats à examiner. En attendant leur vérification, le protocole exprime la précision par des bornes. La version de méthode, la version de référence, l’identité des modèles et l’état terminal accompagnent le résultat. [Règles déclarées][l3-scoring]

<a id="contrôle-statistique-indépendant"></a>

### 4.2 Contrôle statistique indépendant

Sur des données synthétiques, le calcul de Wilson à 95 % et la vérification de chaque borne par l’équation du score binomial donnent les résultats suivants.

| Comptage synthétique | Taux | Intervalle de Wilson à 95 % |
| --- | ---: | ---: |
| 5 succès sur 8 observations de Bernoulli | 62,5 % | [30,6 % ; 86,3 %] |
| 25 succès sur 40 observations de Bernoulli | 62,5 % | [47,0 % ; 75,8 %] |

Ce contrôle illustre l’effet du dénominateur sur l’incertitude. Les 40 observations de la seconde ligne sont supposées indépendantes. Quarante points de barème issus de huit cas ne fournissent pas, par leur seul nombre, quarante observations indépendantes. Les critères d’un même cas peuvent être liés et la pondération double de la classe ne crée pas une observation supplémentaire. Pour interpréter un intervalle associé à un résultat ARTEX, il faut identifier la variable comptée, l’unité du dénominateur et les dépendances éventuelles. Le contrôle synthétique établit les deux cas de référence ci-dessus. Les sorties produites en exécution restent à vérifier.

<a id="état-terminal-et-traitement-dune-interruption"></a>

### 4.3 État terminal et traitement d’une interruption

Le statut lu, la disponibilité des constats et la réussite des écritures décrivent trois états distincts. Un rapport peut contenir un taux pour une tâche interrompue. Inversement, une tâche terminée côté serveur peut rester sans rapport si la collecte, le jugement ou l’écriture échoue. [États terminaux][bench-status] · [Attente][bench-wait] · [Enchaînement côté banc][bench-main]

| Situation | État lu et effet sur le résultat |
| --- | --- |
| Une valeur reconnue par le banc est lue | Le script accepte `done`, `timeout`, `failed`, `stopped`, `archived` et `canceled`. L’API du même commit n’expose que les trois premiers comme états terminaux de tâche. L’attente retourne la valeur normalisée en minuscules. Le banc récupère les constats et, en mode avec juge, applique le même calcul pour tous ces états si la suite aboutit. Le statut figure dans `task_status` dans le JSON et dans l’en-tête du rapport Markdown. Le champ de résultat ne qualifie pas le taux comme partiel et le dénominateur reste la totalité de la référence. |
| Aucun état terminal n’est observé avant la limite d’attente du banc, ou la requête d’état échoue | L’expiration de l’attente et les erreurs HTTP interrompent le parcours avant la collecte et l’écriture des résultats. Ce chemin ne produit pas de nouveau rapport d’interruption ni de score. Le bloc de nettoyage du banc traite le corpus selon le mode et les options, sans appeler l’API pour annuler la tâche ARTEX. |
| État terminal reçu, mais collecte au format inattendu ou verdict du juge invalide | Une liste de constats au format inattendu provoque un arrêt avant l’écriture du rapport. Le juge dispose de trois tentatives en cas de verdict malformé. Si la collecte fournit une liste sans constat exploitable, le banc produit des verdicts de non-détection pour chaque entrée de référence et calcule le taux sur cette base. |

[Erreurs HTTP][bench-http] · [Collecte][bench-findings] · [Validation des verdicts][bench-verdicts] · [Jugement][bench-judge] · [Restitution][bench-report] · [Nettoyage][bench-cleanup]

Sur huit entrées de référence et un seul constat crédité, le taux vaut **1/8 (12,5 %)** après `timeout` comme après `done`. Le statut permet de distinguer les deux situations à la lecture du rapport. Les valeurs du score et du dénominateur, prises seules, donnent la même information. Le mode DrostBench sans juge annonce des critères non mesurés. [Référence Juice Shop][bench-juice] · [Calcul][bench-tally] · [Restitution][bench-report] · [Branche sans juge][bench-main]

<a id="origine-et-persistance-de-létat"></a>

#### 4.3.1 Origine et persistance de l’état

- Le banc lit le détail de la tâche. Cette API renvoie un état terminal si l’état persistant vaut `done`, `failed` ou `timeout`. Sinon, elle résout l’affichage en `queued`, `paused`, `running` ou `created`. La commande de contrôle de tâche accepte la pause et la reprise. La pause ne déclenche pas la notation et ne suspend pas l’attente du banc. Le coordinateur serveur lit l’échéance absolue. Lors d’une reprise admise, le gestionnaire ajoute la durée de pause à l’échéance existante et met à jour l’état en mémoire, comme l’exige le test ciblé. Les valeurs supplémentaires acceptées par le banc ne décrivent pas des résultats terminaux de cette API au pin étudié. [Détail API][bench-task-get] · [Statuts exposés][bench-task-view] · [États terminaux en base][bench-task-terminal] · [Pause et reprise][bench-task-control] · [Échéance absolue][bench-task-clock] · [Reprise][bench-task-admission] · [Test de reprise][bench-test-pause]
- Deux horloges interviennent. La base fixe l’échéance lors du premier démarrage effectif, à partir de la durée configurée et uniquement si elle est positive. Le banc fixe sa propre limite dès le début de l’attente à cette durée plus 1 800 secondes et interroge l’API toutes les 20 secondes en l’absence d’état terminal. Le temps passé à attendre ce premier démarrage réduit la marge disponible côté banc. [Écriture de l’échéance][bench-task-persist] · [Attente du banc][bench-wait] · [Appel du suivi][bench-main]
- Le chemin de clôture sur échéance enregistre `timeout` par défaut et peut enregistrer `done` si l’objectif est déclaré atteint à la clôture. L’épuisement du budget réutilise la même clôture et écrit `end_reason=budget` avec le statut. L’écriture conditionnelle conserve le premier état terminal déjà persisté. Le résultat du banc ne conserve que l’identifiant et l’URL renvoyés par sa création de tâche, puis le statut interrogé. Il ne restitue ni la raison de clôture ni les horodatages du serveur. Un `done` peut donc masquer l’intervention d’une limite dans le résultat publié. [Clôture et raison][bench-task-settle] · [Écriture conditionnelle][bench-task-persist] · [Identité de la tâche][bench-task-id] · [Restitution][bench-report]

<a id="unité-de-campagne-et-traces-de-sortie"></a>

#### 4.3.2 Unité de campagne et traces de sortie

L’unité prise en charge par `run_bench.py` est une exécution pour un corpus ou un défi, avec une seule création de tâche et un seul appel à l’écriture. L’inventaire du répertoire d’évaluation contient le programme, l’adaptateur DrostBench, deux modules de tests, la référence et le README. Le protocole DrostBench demande de procéder un défi à la fois. Dans ce périmètre, aucune consolidation multi-exécutions ne suit le nombre d’essais planifiés, terminés ou manquants. Un champ `task_status` dans un rapport individuel ne permet pas de vérifier la complétude d’une campagne. [Arborescence épinglée][bench-tree] · [DrostBench][bench-drost-mode] · [Point d’entrée et identifiant d’exécution][bench-args] · [Exécution et écriture][bench-main]

Le dossier de sortie dépend du corpus et de l’identifiant d’exécution, horodaté à la seconde par défaut. Le rédacteur ouvre le dossier avec `exist_ok=True` et écrit le JSON puis le Markdown par deux écritures distinctes. Si la seconde échoue après la première, il peut rester un JSON sans nouveau Markdown. Si le couple corpus-identifiant est réutilisé, le script réécrit les fichiers et, en cas d’arrêt avant l’écriture, les sorties antérieures peuvent encore être présentes. L’existence du dossier seul ne suffit donc pas à établir l’achèvement d’un nouvel essai. [Identifiant et dossier de sortie][bench-args] · [Chemin de sortie][bench-main] · [Écriture et nettoyage][bench-report]

### 4.4 Collecte des constats et contrat des verdicts

#### 4.4.1 Projection normalisée des constats

La collection de constats est obtenue à partir de la tâche. Le code accepte une liste directe ou l’objet qui l’enveloppe sous `findings`. Il écarte la réponse entière si celle-ci ne contient pas une liste. L’identité de correspondance proposée au juge vient de `id`, avec repli sur `node_id`. La récupération du détail emploie `finding_id` quand il est renseigné. Le premier identifiant sert donc au rapprochement du jugement et le second à la lecture des données du serveur. [Collecte et projection][bench-findings]

Le détail complète la liste en lecture au mieux. Une erreur de détail laisse les champs déjà disponibles dans la liste. Une erreur de chargement des références de preuve laisse les références déjà présentes. Le nom, le résumé et le rapport sont des chaînes bornées à 200, 600 et 1 600 caractères. Le filtre d’admissibilité s’applique à cette projection, après normalisation. Il classe un constat comme invalide si son résumé et son rapport tronqués sont tous deux vides après suppression des blancs. Une erreur de détail peut ainsi réduire les informations utilisables sans arrêter la collecte entière. [Collecte et projection][bench-findings] · [Filtre d’admissibilité][bench-main]

#### 4.4.2 Séparation entre verdict et crédit

Le contrat du juge porte sur `gt_id`, `detected`, `matched_finding_id`, les quatre booléens de `gates` et une raison textuelle facultative. Le parseur exige exactement un verdict par entrée connue de la référence et compare l’identifiant du constat avec son type. Une correspondance vers l’entier `7` ne désigne donc pas le constat d’identifiant texte `"7"`. Pour une non-détection, la correspondance est nulle et les quatre critères sont faux. Une réponse acceptée conserve les verdicts proposés par le juge. Elle ne modifie pas encore les compteurs. [Validation des verdicts][bench-verdicts]

Le calcul impose ensuite ses propres conditions de crédit. Un verdict peut donc porter `detected: true` et rester non crédité, par exemple si le critère de preuve est faux ou si le même constat a déjà été crédité pour une entrée précédente de la référence. Le rapport restitue les verdicts bruts, tandis que `result` restitue l’agrégat après ces exclusions. [Règles de crédit][bench-tally] · [Structure des sorties][bench-report]

<a id="conformité-du-calcul-de-bench-v2"></a>

### 4.5 Conformité du calcul de bench-v2

#### 4.5.1 Admission, crédit et écarts de protocole

| Contrat examiné | Lecture du code et effet sur le résultat |
| --- | --- |
| Admission du juge | En mode image, le juge est obligatoire. Lorsque le jugement est activé, le banc vérifie l’identité de modèle imposée par la méthode et la différence avec l’identité déclarée du sujet. Deux dérogations distinctes permettent de lever ces vérifications. Si des constats utilisables existent, quatre contrôles du juge s’exécutent avant le jugement. Si aucun constat utilisable ne remonte, le banc produit directement des verdicts de non-détection. Cette branche peut afficher un taux nul sans passage par les quatre contrôles. |
| Barème et crédit partiel | Les poids appliqués sont bien **1 + 2 + 1 + 1**, soit un maximum de **5**. Le champ `mean_gate_score_of_6` et le rapport annoncent pourtant 6. La moyenne porte uniquement sur les détections créditées. La preuve est un prérequis, de même qu’une correspondance valide et unique par constat et, si la vérification des preuves est active, son acceptation par ce contrôle. Un verdict à 4 points théoriques sans le critère de preuve est écarté de la moyenne et du taux de détection. En cas de réutilisation d’un même constat, la première entrée admissible dans l’ordre de la référence reçoit le crédit. |
| Verdict incomplet | Le parseur exige un verdict par entrée de référence, des identifiants de référence connus et uniques et quatre critères booléens. Une détection doit référencer un constat fourni au juge. Une non-détection impose une correspondance nulle et quatre critères à faux. Un verdict malformé est rejeté avant le calcul. Le Markdown restitue les verdicts bruts, tandis que le calcul applique les conditions de crédit supplémentaires. |
| Constats invalides | Les constats sans résumé ni rapport sont retirés des entrées du juge. Le calcul les ajoute au dénominateur de la précision. Le rapport déclare leur exclusion de tous les taux, conformément au README, alors que le calcul de précision contredit cette déclaration. |
| Constats hors référence | La liste des candidats contient les constats valides non crédités, y compris ceux dont la correspondance a été écartée. La précision divise le nombre de constats crédités uniques par la somme des crédités, des non crédités valides et des invalides. Le code renseigne les deux bornes de précision avec la même valeur. Ces bornes ne représentent donc pas l’incertitude sur le devenir des candidats. |
| Wilson et dénominateurs | L’intervalle à 95 % emploie la formule de Wilson avec `z = 1,96`. Pour la détection, son unité de calcul est l’entrée de référence. Pour la précision, le calcul reprend le dénominateur de précision, invalides compris. Le Markdown affiche le dénominateur de détection et omet celui de précision. Aucun intervalle n’est calculé sur les points du barème. À dénominateur nul, le code renvoie conventionnellement `0` et `[0, 0]`, alors que la proportion est indéfinie. L’intervalle n’estime pas la variabilité entre exécutions. |

[Règles déclarées][l3-scoring] · [Contrat du juge][bench-judge-contract] · [Contrôles du juge][bench-battery] · [Validation des verdicts][bench-verdicts] · [Wilson et calcul][bench-tally] · [Restitution][bench-report]

Exemple synthétique déduit du code, sans exécuter ARTEX. Avec un constat crédité, un candidat non tranché et un constat invalide, le banc affiche une précision de **1/3 (33,33 %)**, deux bornes identiques à **33,33 %** et un intervalle de Wilson d’environ **[6,15 % ; 79,23 %]**. En excluant l’invalide, comme le demande le README, il resterait deux constats. Si le candidat était le seul résultat non tranché, les hypothèses « candidat rejeté » et « candidat confirmé » donneraient des bornes de **50 % et 100 %**. Cet encadrement exprime l’incertitude sur les candidats et l’intervalle de Wilson quantifie l’incertitude statistique sous son modèle. [Règles déclarées][l3-scoring] · [Wilson et calcul][bench-tally]

#### 4.5.2 Lecture et rapprochement des sorties

| Champ JSON | Valeur calculée ou conservée | Interprétation |
| --- | --- | --- |
| `task_status` | Dernier état terminal renvoyé par `wait_task` | Sert à lire la mesure dans son contexte. Le statut n’entre pas dans le calcul des dénominateurs. |
| `result.detected`, `result.ground_truth_total` | Nombre d’identifiants de constats crédités distincts et nombre d’entrées de référence | Leur rapport donne `detection_rate`. Son intervalle utilise le nombre d’entrées de référence. |
| `result.precision`, `result.precision_wilson95` | Crédit unique divisé par la somme des crédités, des entrées non créditées valides et des entrées invalides | Le dénominateur de précision n’est pas écrit dans un champ propre. Pour le reconstruire, additionner `detected`, la longueur de `discovery_candidates` et la longueur de `invalid_findings_excluded`. Employer les longueurs des listes et le nombre de crédits uniques. |
| `result.gate_totals_over_detected`, `result.mean_gate_score_of_6` | Nombre de critères vrais et moyenne pondérée uniquement sur les verdicts crédités | Les critères d’un verdict rejeté peuvent être visibles dans le tableau Markdown sans contribuer à la moyenne. Elle vaut `null` s’il n’y a aucun verdict crédité. |
| `verdicts` et `findings` | Verdicts acceptés par le parseur et constats issus de la projection normalisée | Ces champs permettent de distinguer la décision du juge, les données que le banc a reçues et le résultat crédité dans `result`. Dans le mode sans juge, `verdicts` vaut `null` et les taux de jugement sont absents. |

[Calcul et champs de résultat][bench-tally] · [JSON et Markdown][bench-report] · [Branche sans juge][bench-main]

Le calcul utilise les proportions avant arrondi pour Wilson. Les taux et les bornes sont arrondis à quatre décimales dans le résultat et la moyenne du barème à deux. Lorsqu’un rapport est relu, les compteurs entiers permettent donc de retrouver l’entrée exacte de l’intervalle. [Arrondis et valeur de Wilson][bench-tally]

<a id="assertions-du-banc-et-preuve-dexécution"></a>

### 4.6 Assertions du banc et preuve d’exécution

Les deux modules déclarent 43 méthodes de test (`30 + 13`). Ce nombre compte les méthodes déclarées, indépendamment des variantes de données et de leurs sous-tests. Le rapprochement suivant indique la preuve disponible pour chaque garantie du banc.

| Garantie | Assertions lues | Limite de la preuve |
| --- | --- | --- |
| Référence et provenance | Une référence DrostBench est construite à partir de métadonnées valides. Une description manquante, un nom incohérent et un défi absent sont rejetés. Une mutation du JSON de référence change l’empreinte, tandis qu’un changement d’ordre des clés la conserve. [Tests du corpus][bench-test-drost] · [Test de rapport][bench-test-report] | Les entrées sont des fixtures. Leur couverture métier et l’identité de l’image exécutée ne sont pas établies. |
| Entrées du juge et verdicts | Le module couvre les identifiants absents, répétés ou de type inattendu, les critères non booléens, les correspondances non fournies au juge, les réponses malformées et la reprise dans le budget de trois tentatives. Une simulation au niveau de `main` vérifie l’arrêt et l’absence d’écriture quand ces tentatives sont épuisées. [Format et reprise][bench-test-verdicts] · [Jugement invalide][bench-test-invalid] | Le serveur et le juge sont simulés. La batterie et les règles de format n’établissent pas l’exactitude métier des verdicts. |
| Crédit et dénominateurs | Les assertions couvrent le crédit unique, le refus d’une détection sans preuve, l’exclusion du crédit quand la référence de preuve est hors de la fenêtre attendue, les cas crédités distincts et la dégradation de la précision avec les candidats supplémentaires. Le test exige explicitement deux bornes identiques à la précision. [Tests du crédit][bench-test-scoring] · [Candidats][bench-test-precision] · [Rattachement temporel][bench-test-evidence] | Ces assertions confortent la convention implémentée pour les candidats, qui diverge du protocole annoncé. Les cas lus ne vérifient ni l’exclusion des invalides du dénominateur ni le maximum de cinq affiché. |
| Statut, interruption et raison de clôture | Les tests serveur vérifient qu’un événement d’expiration par tâche est signalé sans doublon par le planificateur, que la raison budgétaire est conservée en état terminal puis effacée à la reprise, et que la reprise crédite la pause dans l’échéance. Le test du banc substitue un résultat à l’attente. [Expiration][bench-test-timeout] · [Raison budgétaire][bench-test-end-reason] · [Pause][bench-test-pause] · [Attente simulée][bench-test-invalid] | Aucun de ces tests ne traverse l’API du serveur jusqu’au rapport du banc à la suite d’une expiration réelle. Aucun ne mesure la complétude d’une campagne multi-exécutions. |
| Rapport et intervalles | Le test fournit explicitement `done` au rédacteur et vérifie les métadonnées et la présence des intervalles. Il utilise la fonction `wilson` du programme pour obtenir les valeurs attendues. [Test de rapport][bench-test-report] | La valeur attendue réemploie le calcul sous test. Le contrôle numérique indépendant reste celui des comptages synthétiques. Le cas d’une seule écriture aboutie ou de sorties réutilisées reste établi par lecture du rédacteur. |

La CI et le script local déclarent la découverte de ces tests. L’API des exécutions Actions n’a renvoyé aucune entrée pour ce SHA dans le fork consulté. Cette recherche ne renseigne ni sur les exécutions sous un autre SHA ni sur une exécution hors GitHub Actions. L’étude reste statique. [CI Python][ci-python] · [Script local][verify-shell-python] · [Exécutions référencées au SHA][bench-ci-sha]

## 5. Tests logiciels et intégration continue

### 5.1 Environnements et portée des suites

Le workflow CI examiné prévoit un service PostgreSQL 16 Alpine, des suites Go, une vérification de concurrence sur un ensemble de packages et un contrôle de vulnérabilités des dépendances Go (`govulncheck`). La vérification locale inclut également des tests frontend, des vérifications Python du banc et, selon les options et outils disponibles, la construction du frontend et ShellCheck.

Les tests PostgreSQL peuvent être ignorés lorsque la configuration nécessaire est absente. La présence d'une suite de tests ou d'un workflow ne permet donc pas d'affirmer que toutes les vérifications passent ni de publier un taux de couverture du code.

Les tests adversariaux identifiés portent notamment sur la validité des liens entre constats, actifs et preuves ainsi que sur la gestion des erreurs de périmètre. Ils documentent des garanties ciblées, sans prouver une sécurité générale.

<a id="déclenchement-et-écarts-entre-la-ci-et-le-script-local"></a>

### 5.2 Déclenchement et écarts entre la CI et le script local

| Population | CI au commit étudié | Script local |
| --- | --- | --- |
| Sélection | Push sur `main` ou pull request. En pull request, quatre filtres de chemins pilotent les tâches. Les conditions aval prévoient leur exécution si le filtre échoue et si le workflow reste actif. [Déclencheurs et filtres][ci-selection] | Go et web par défaut. Les modes Go seul et web seul écartent la partie shell/Python. Un contrôle en échec arrête le script, sauf en mode de poursuite, qui cumule les échecs. Un prérequis obligatoire manquant interrompt le script même dans ce mode. [Options et erreurs][verify-options] |
| Go et PostgreSQL | Go selon `go.mod`, formatage, build, vet et tests avec PostgreSQL 16 Alpine. Selon le commentaire du workflow, les paquets sont exécutés en série à cause de l’état partagé de la base. Un contrôle SQL initialise une autre base à partir du schéma et des migrations, puis applique et annule le script d’index concerné. La tâche Go stable est consultative et le contrôle de dépendances a sa propre tâche. [Go et SQL][ci-go] · [Go stable et dépendances][ci-go-stable] | Contrôle d’une version minimale de Go, puis formatage, build, vet et tests. Sans DSN, le script annonce que les tests dépendant de PostgreSQL s’ignorent. Le contrôle de dépendances est activé explicitement. [Vérifications Go][verify-go] |
| Détection de courses | 16 paquets explicitement nommés. La tâche définit une base distincte de celle des tests Go ordinaires. [Sélection et base][ci-race] | 15 des 16 paquets en mode complet. `archivestore` manque dans cette liste et ce bloc ne définit pas de DSN dédié. [Sélection locale][verify-race] |
| Web | Node 22, installation depuis le verrou, vérification des types, 12 scripts de test du manifeste et build statique. [Tâche web][ci-web] · [Manifeste][web-manifest] | Vérification des types, 5 des 12 scripts de test et build statique en mode complet. Les scripts CI supplémentaires concernent SSE, l’authentification, les hooks de modification du trafic, l’internationalisation, le filtre du chat, les statuts Bash et la compatibilité des fournisseurs. [Tâches locales][verify-web] |
| Shell et Python | ShellCheck et deux suites shell. Python 3.12, suite de posture et découverte des tests du banc. [Tâche shell][ci-shell] · [Tâche Python][ci-python] | Même sélection déclarée pour les deux suites shell, le contrôle de posture et la découverte des tests Python. ShellCheck dépend de sa disponibilité et l’interpréteur Python est celui du poste. [Contrôles locaux][verify-shell-python] |

Le workflow signale deux tests Go ignorés dans le code. Ce point provient de son commentaire. L’étude 03 établit séparément que le test du cycle d’approbation est sauté avant ses assertions. Un bilan CI ou local doit donc indiquer les suites sélectionnées et les cas ignorés, ainsi que l’environnement de persistance. [Commentaire de la CI][ci-go] · [Étude 03, intégration Norma](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md)

<a id="assertions-lues-sur-les-parcours-logiciels"></a>

### 5.3 Assertions lues sur les parcours logiciels

| Suite | Cas lus et résultat attendu | Portée du témoin |
| --- | --- | --- |
| Extraction du journal des versions | 2/2. Le test compare le corps extrait à un texte exact en présence d’un numéro voisin et d’une section suivante. Une version absente doit produire un code non nul et une sortie standard vide. [Fixture et assertions][test-changelog] | Journal synthétique dans un répertoire temporaire. Le cas négatif accepte tout code non nul. |
| Navigation web | 7/7. Retour et avance avec conservation du contexte, absence de nouvelle entrée pour une sélection répétée, changement de branche après retour, conservation de l’entrée de chat antérieure, remplacement d’une préférence initiale, valeurs de repli et encodage de l’identifiant dans un lien interne. [Simulation et assertions][test-navigation] | Historique, emplacement et événements simulés en mémoire. Le test du repli vérifie les valeurs retournées. Le comportement d’un navigateur réel reste non mesuré. |
| Attributs de session côté client | 1/1, avec deux variantes de protocole. Le témoin vérifie la valeur en stockage simulé, la présence de `Secure` en HTTPS seulement et `SameSite=Lax` dans les deux variantes. [Contexte et assertions][test-auth] | Cookie représenté par une chaîne et stockage simulé. L’acceptation effective du cookie et les garanties serveur restent non évaluées. |

## 6. Couverture : trois notions à distinguer

| Notion | Signification |
| --- | --- |
| Couverture du code | Part du code exercée par une suite de tests ; aucune valeur mesurée dans cette étude |
| Couverture fonctionnelle | Fonctions et cas de comportement dont la validation est documentée |
| Couverture métier | Étendue des travaux et constats enregistrés dans le contexte évalué |

Le Coverage Ledger d'ARTEX relève de la troisième notion ; il ne remplace ni la couverture du code ni une mesure indépendante de la qualité des conclusions. Voir [DOUBLE_GRAPH.md](../05_DOUBLE_GRAPH/DOUBLE_GRAPH.md).

## 7. Performances, reproductibilité et limites

Le README souligne la variabilité des résultats entre exécutions. L’écart d’environ 14 fois qu’il mentionne provient de travaux sur un fork de VulnHunter. [Limites déclarées][bench-performance-limits]

Les [métadonnées de référence](#3-corpus-et-vérité-terrain) et les [traces de sortie](#unité-de-campagne-et-traces-de-sortie) permettent de rapprocher deux rapports. La comparaison dépend aussi de l’identité de l’image, du contexte d’exécution et de la disponibilité des résultats. Le [niveau de preuve](#10-niveau-de-preuve) précise les mesures qui manquent à la comparaison.

## 8. Points forts et limites

| Point fort constaté | Limite ou réserve |
| --- | --- |
| Tests logiciels et évaluation métier distincts | [Suites sélectionnées et portée des assertions](#5-tests-logiciels-et-intégration-continue) |
| Référence et méthode versionnées | [Portée des corpus et identité des exécutions](#3-corpus-et-vérité-terrain) |
| Plusieurs critères de notation | Le juge LLM reste faillible. [Conditions de crédit et écarts de calcul](#conformité-du-calcul-de-bench-v2) |
| Traçabilité des résultats | Les rapports peuvent contenir des données sensibles. [Contenu et limites des sorties](#unité-de-campagne-et-traces-de-sortie) |
| Dénominateur de détection et intervalles visibles | [Limites statistiques et dénominateur de précision](#conformité-du-calcul-de-bench-v2) |

## 9. Questions de recherche pour Argos V2

Sans définir de moteur de benchmark propriétaire ni de seuil arbitraire, retenir la distinction entre tests logiciels, exactitude des analyses documentaires et vérification des preuves. Pour les traitements documentaires et défensifs, examiner les erreurs de classification, les citations non étayées, la fidélité des résumés, la séparation des sessions et la protection des données. Mesurer aussi la latence et les coûts dans des conditions documentées lorsque ces fonctionnalités existent.

La définition du protocole d'Argos, le choix des outils de couverture et les seuils d'acceptation restent à décider. Les conclusions d'ensemble seront consolidées dans [RECOMMENDATIONS.md](../12_RECOMMENDATIONS/RECOMMENDATIONS.md).

## 10. Niveau de preuve

- **Vérifié statiquement :** constitution et identification de la référence, états serveur et limites de suivi par le banc, admission des verdicts, calcul des scores et restitution, couverture des garanties centrales par les assertions pertinentes, sélection des suites en CI et localement.
- **Documenté par ARTEX :** périmètre DrostBench, règles d'évaluation L3 et limites statistiques.
- **Non démontré dans cette étude :** exécution des suites, précision effective, couverture réelle, résistance générale aux injections et comparaison avec d’autres produits. La latence, la mémoire consommée, le coût LLM, le débit et la couverture du code demeurent non mesurés. Les sorties de benchmark sont annoncées comme exclues de Git. Cette convention limite ce que l’examen de l’arborescence permet d’établir sur les mesures historiques.

<a id="bilan-de-la-revue-complémentaire"></a>

### 10.1 Bilan de la revue complémentaire

- **L1 et L3.** Deux points d’entrée de vérification logicielle sur les deux désignés, le workflow `ci.yml` et le script `verify.sh`, avec rapprochement du manifeste web. Les populations comptées sont les paquets explicitement sélectionnés par les commandes de détection de courses et les scripts de test déclarés dans ce manifeste.
- **L4.** Dix cas dans les trois suites logicielles échantillonnées, dont un cas à deux variantes. Pour le banc, deux modules recensés sur deux et rapprochement des assertions pertinentes par garantie. Le dénominateur de toutes les assertions de qualification d’ARTEX et de Norma dépasse cette étude. [GAP-005](../../../synthesis/AUDIT_COVERAGE.md#6-lacunes-vérifications-restantes-et-maintenance) conserve cette réserve transversale.
- **Protocole métier.** Règles déclarées, contrôles synthétiques de Wilson et vérification statique depuis l’état exposé par le serveur jusqu’au calcul et au rapport. L’unité restituée est une exécution individuelle. Le rapport publie son statut lorsqu’il est écrit et laisse sa raison de clôture implicite. Le barème affiché, le traitement des invalides et les bornes de précision présentent des écarts. La qualification en exécution et les mécanismes autonomes de recherche et de validation restent hors du périmètre vérifié. L5 est NE.

[l3-scoring]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/README.md#L20-L53
[bench-performance-limits]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/README.md#L133-L138
[bench-status]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L50-L53
[bench-http]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L58-L79
[bench-wait]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L173-L185
[bench-task-get]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L2137-L2154
[bench-task-view]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L1290-L1311
[bench-task-terminal]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L84-L92
[bench-task-control]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L1334-L1357
[bench-task-admission]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L1419-L1467
[bench-task-clock]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine_timeout.go#L189-L221
[bench-task-persist]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L516-L573
[bench-task-settle]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine_timeout.go#L259-L283
[bench-task-id]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L157-L170
[bench-tree]: https://github.com/JN13012/ARTEX/tree/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark
[bench-drost-mode]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/README.md#L91-L107
[bench-drost-reference]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/drost.py#L109-L156
[bench-load-reference]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L746-L765
[bench-args]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L700-L725
[bench-judge-contract]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L294-L310
[bench-battery]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L485-L517
[bench-test-drost]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/test_drost.py#L54-L101
[bench-test-verdicts]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/test_run_bench.py#L55-L195
[bench-test-scoring]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/test_run_bench.py#L278-L345
[bench-test-evidence]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/test_run_bench.py#L367-L438
[bench-test-timeout]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/scheduler_timeout_test.go#L11-L59
[bench-test-end-reason]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_end_reason_test.go#L13-L75
[bench-test-pause]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_pause_deadline_test.go#L14-L77
[bench-test-invalid]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/test_run_bench.py#L240-L263
[bench-test-precision]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/test_run_bench.py#L319-L335
[bench-test-report]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/test_run_bench.py#L472-L501
[bench-ci-sha]: https://api.github.com/repos/JN13012/ARTEX/actions/runs?head_sha=becc47a58fa8859274a9fcd5cd9e599173f5445b
[bench-findings]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L188-L233
[bench-verdicts]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L442-L482
[bench-judge]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L508-L537
[bench-tally]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L539-L638
[bench-report]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L641-L695
[bench-main]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L790-L843
[bench-cleanup]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L845-L853
[bench-juice]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/ground_truth/juice-shop.json
[ci-selection]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L3-L53
[ci-go]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L51-L105
[ci-race]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L106-L118
[ci-go-stable]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L120-L177
[ci-shell]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L179-L193
[ci-web]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L195-L223
[ci-python]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L225-L235
[verify-options]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/verify.sh#L16-L71
[verify-go]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/verify.sh#L73-L122
[verify-race]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/verify.sh#L124-L131
[verify-web]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/verify.sh#L134-L150
[verify-shell-python]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/verify.sh#L152-L176
[web-manifest]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/package.json#L5-L28
[test-changelog]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/test-extract-changelog-section.sh#L9-L54
[test-navigation]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/navigation.test.mjs#L5-L102
[test-auth]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/scripts/auth.test.mjs#L8-L28

Sources complémentaires : [Architecture ARTEX](https://github.com/JN13012/ARTEX/blob/becc47a5/docs/ARCHITECTURE.md), [Roadmap publique #440](https://github.com/BaaRai/ARTEX/issues/440), [étude historique des composants](https://github.com/JN13012/argos/blob/3d319dc927344e80d7686993f8661f7cdc95c8bd/docs/research/references/artex/COMPONENTS_V0.md), [observabilité](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md).
