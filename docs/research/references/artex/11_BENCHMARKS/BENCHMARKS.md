# ARTEX — Benchmarks & Performance

Étude documentaire complémentaire pour Argos V2 — 3 décembre 2026.

**Révision étudiée :** `becc47a58fa8859274a9fcd5cd9e599173f5445b` du fork [JN13012/ARTEX](https://github.com/JN13012/ARTEX/tree/becc47a58fa8859274a9fcd5cd9e599173f5445b). Les fichiers source sont examinés statiquement ; aucun benchmark, test ou scanner n'a été exécuté dans cette étude.

## 1. Responsabilités et périmètre

La revue complémentaire, fondée sur Argos `a999eda2a473f3b9b6cd920b15168c0cb91f7adb`, est **partielle**. Elle couvre les règles de mesure déclarées, la sélection des contrôles logiciels et un échantillon d’assertions. Le banc opérationnel et la validation autonome de vulnérabilités sont hors de ce périmètre.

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

| Fichier | Responsabilité observée |
| --- | --- |
| [`scripts/benchmark/README.md`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/README.md) | Protocole d'évaluation L3, règles, limites |
| [`scripts/benchmark/run_bench.py`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/run_bench.py) | Suivi de l'état terminal, admission des verdicts, calcul des taux et restitution examinés statiquement |
| [`scripts/benchmark/drost.py`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/drost.py) | Intégration DrostBench ; présence vérifiée |
| [`scripts/benchmark/ground_truth/juice-shop.json`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/benchmark/ground_truth/juice-shop.json) | Vérité terrain versionnée de huit constats |
| `scripts/benchmark/test_run_bench.py`, `test_drost.py` | Tests du banc ; présence vérifiée |
| [`agent/p43_adversarial_bench_test.go`](https://github.com/JN13012/ARTEX/blob/becc47a5/agent/p43_adversarial_bench_test.go) | Tests adversariaux de garanties applicatives |
| [`.github/workflows/ci.yml`](https://github.com/JN13012/ARTEX/blob/becc47a5/.github/workflows/ci.yml) | Vérifications automatisées |
| [`scripts/verify.sh`](https://github.com/JN13012/ARTEX/blob/becc47a5/scripts/verify.sh) | Vérifications locales du projet |

## 3. Corpus et vérité terrain

Le protocole L3 documente deux corpus principaux : OWASP Juice Shop et DrostBench v1. Ils sont distincts des tests unitaires et d'intégration du logiciel.

| Corpus | Contenu attesté | Portée |
| --- | --- | --- |
| Juice Shop | Huit entrées dans le JSON de référence | Sous-ensemble de constats connus, non inventaire exhaustif |
| DrostBench v1 | Cent applications de laboratoire, selon le README | Diversité de scénarios web ; pas une mesure de tous les domaines cyber |

La vérité terrain est une référence d'évaluation, pas une preuve qu'un produit connaît ou couvre toute la surface applicative. Le fichier Juice Shop porte une version descriptive v1 ; elle ne permet pas, seule, de certifier la version exacte du conteneur effectivement exécuté. La présence d'un corpus ne constitue pas un résultat de benchmark.

## 4. Qualité de l'évaluation

Le protocole L3 sépare plusieurs dimensions du jugement : composant, classe de faiblesse, compréhension du mécanisme et justification. Une mesure agrégée peut masquer des écarts entre ces dimensions.

La documentation prévoit notamment :

- Un évaluateur LLM distinct du modèle évalué par défaut ; une dérogation explicite existe.
- Des cas de contrôle destinés à vérifier que l'évaluateur distingue une réponse correcte d'une réponse erronée ou vague.
- Une distinction entre constat hors vérité terrain et faux positif établi.
- Des dénominateurs explicites et un intervalle de confiance de Wilson à 95 % pour l'agrégat documenté.
- La conservation du rapport et des résultats JSON pour permettre une revue humaine.

Ces mécanismes améliorent la lisibilité de l'évaluation mais ne suppriment pas les erreurs de jugement. Un évaluateur distinct n'est pas nécessairement indépendant au sens statistique : des modèles peuvent partager des biais ou des données d'entraînement.

Le barème déclaré totalise cinq points répartis sur quatre critères. La classe compte double. Le détail par critère est donc nécessaire pour interpréter une différence entre deux scores agrégés. Le protocole annonce trois cas de contrôle du juge (correct, erroné, vague), une dérogation explicite à la séparation des modèles et l’exclusion des signalements dépourvus à la fois de résumé et de rapport du calcul des taux. Les signalements hors référence restent des candidats à examiner. En attendant leur vérification, le protocole exprime la précision par des bornes. La version de méthode, la version de référence, l’identité des modèles et l’état terminal accompagnent le résultat. [Règles déclarées][l3-scoring]

### Contrôle statistique indépendant

Sur des données synthétiques, le calcul de Wilson à 95 % et la vérification de chaque borne par l’équation du score binomial donnent les résultats suivants.

| Comptage synthétique | Taux | Intervalle de Wilson à 95 % |
| --- | ---: | ---: |
| 5 succès sur 8 observations de Bernoulli | 62,5 % | [30,6 % ; 86,3 %] |
| 25 succès sur 40 observations de Bernoulli | 62,5 % | [47,0 % ; 75,8 %] |

Ce contrôle illustre l’effet du dénominateur sur l’incertitude. Les 40 observations de la seconde ligne sont supposées indépendantes. Quarante points de barème issus de huit cas ne fournissent pas, par leur seul nombre, quarante observations indépendantes. Les critères d’un même cas peuvent être liés et la pondération double de la classe ne crée pas une observation supplémentaire. Pour interpréter un intervalle associé à un résultat ARTEX, il faut identifier la variable comptée, l’unité du dénominateur et les dépendances éventuelles. Le contrôle synthétique établit les deux cas de référence ci-dessus. Les sorties produites en exécution restent à vérifier.

### État terminal et traitement d’une interruption

Cette vérification statique complète le canonique d’Argos à partir du dépôt de travail sur `a999eda` et du pin ARTEX indiqué en tête. Elle porte sur l’interface entre l’état lu par le banc, les résultats disponibles et le rapport d’une exécution individuelle. [États terminaux][bench-status] · [Attente][bench-wait] · [Enchaînement côté banc][bench-main]

| Situation | État lu et effet sur le résultat |
| --- | --- |
| Une valeur reconnue par le banc est lue | Le script accepte `done`, `timeout`, `failed`, `stopped`, `archived` et `canceled`. L’API du même commit n’expose que les trois premiers comme états terminaux de tâche. L’attente retourne la valeur normalisée en minuscules. Le banc récupère les constats et, en mode avec juge, applique le même calcul pour tous ces états si la suite aboutit. Le statut figure dans `task_status` dans le JSON et dans l’en-tête du rapport Markdown. Le champ de résultat ne qualifie pas le taux comme partiel et le dénominateur reste la totalité de la référence. |
| Aucun état terminal n’est observé avant la limite d’attente du banc, ou la requête d’état échoue | L’expiration de l’attente et les erreurs HTTP interrompent le parcours avant la collecte et l’écriture des résultats. Ce chemin ne produit pas de nouveau rapport d’interruption ni de score. Le bloc de nettoyage du banc traite le corpus selon le mode et les options, sans appeler l’API pour annuler la tâche ARTEX. |
| État terminal reçu, mais collecte au format inattendu ou verdict du juge invalide | Une liste de constats au format inattendu provoque un arrêt avant l’écriture du rapport. Le juge dispose de trois tentatives en cas de verdict malformé. Si la collecte fournit une liste sans constat exploitable, le banc produit des verdicts de non-détection pour chaque entrée de référence et calcule le taux sur cette base. |

[Erreurs HTTP][bench-http] · [Collecte][bench-findings] · [Validation des verdicts][bench-verdicts] · [Jugement][bench-judge] · [Restitution][bench-report] · [Nettoyage][bench-cleanup]

Sur huit entrées de référence et un seul constat crédité, le taux vaut **1/8 (12,5 %)** après `timeout` comme après `done`. Le statut permet de distinguer les deux situations à la lecture du rapport. Les valeurs du score et du dénominateur, prises seules, donnent la même information. Le mode DrostBench sans juge annonce des critères non mesurés. [Référence Juice Shop][bench-juice] · [Calcul][bench-tally] · [Restitution][bench-report] · [Branche sans juge][bench-main]

#### Origine et persistance de l’état

- Le banc lit le détail de la tâche. Cette API renvoie un état terminal si l’état persistant vaut `done`, `failed` ou `timeout`. Sinon, elle résout l’affichage en `queued`, `paused`, `running` ou `created`. La commande de contrôle de tâche accepte la pause et la reprise. La pause ne déclenche pas la notation et laisse avancer le temps mural d’une échéance déjà fixée. Les valeurs supplémentaires acceptées par le banc ne décrivent donc pas des résultats terminaux de cette API au pin étudié. [Détail API][bench-task-get] · [Statuts exposés][bench-task-view] · [États terminaux en base][bench-task-terminal] · [Pause et reprise][bench-task-control] · [Échéance absolue][bench-task-clock]
- Deux horloges interviennent. La base fixe l’échéance lors du premier démarrage effectif, à partir de la durée configurée et uniquement si elle est positive. Le banc fixe sa propre limite dès le début de l’attente à cette durée plus 1 800 secondes et interroge l’API toutes les 20 secondes en l’absence d’état terminal. Le temps passé à attendre ce premier démarrage réduit la marge disponible côté banc. [Écriture de l’échéance][bench-task-persist] · [Attente du banc][bench-wait] · [Appel du suivi][bench-main]
- Le chemin de clôture sur échéance enregistre `timeout` par défaut et peut enregistrer `done` si l’objectif est déclaré atteint à la clôture. L’épuisement du budget réutilise la même clôture et écrit `end_reason=budget` avec le statut. L’écriture conditionnelle conserve le premier état terminal déjà persisté. Le résultat du banc ne conserve que l’identifiant et l’URL renvoyés par sa création de tâche, puis le statut interrogé. Il ne restitue ni la raison de clôture ni les horodatages du serveur. Un `done` peut donc masquer l’intervention d’une limite dans le résultat publié. [Clôture et raison][bench-task-settle] · [Écriture conditionnelle][bench-task-persist] · [Identité de la tâche][bench-task-id] · [Restitution][bench-report]

#### Unité de campagne et traces de sortie

L’unité prise en charge par `run_bench.py` est une exécution pour un corpus ou un défi, avec une seule création de tâche et un seul appel à l’écriture. L’inventaire du répertoire d’évaluation contient le programme, l’adaptateur DrostBench, deux modules de tests, la référence et le README. Le protocole DrostBench demande de procéder un défi à la fois. Dans ce périmètre, aucune consolidation multi-exécutions ne suit le nombre d’essais planifiés, terminés ou manquants. Un champ `task_status` dans un rapport individuel ne permet pas de vérifier la complétude d’une campagne. [Arborescence épinglée][bench-tree] · [DrostBench][bench-drost-mode] · [Point d’entrée et identifiant d’exécution][bench-args] · [Exécution et écriture][bench-main]

Le dossier de sortie dépend du corpus et de l’identifiant d’exécution, horodaté à la seconde par défaut. Le rédacteur ouvre le dossier avec `exist_ok=True` et écrit le JSON puis le Markdown par deux écritures distinctes. Si la seconde échoue après la première, il peut rester un JSON sans nouveau Markdown. Si le couple corpus-identifiant est réutilisé, le script réécrit les fichiers et, en cas d’arrêt avant l’écriture, les sorties antérieures peuvent encore être présentes. L’existence du dossier seul ne suffit donc pas à établir l’achèvement d’un nouvel essai. [Identifiant et dossier de sortie][bench-args] · [Chemin de sortie][bench-main] · [Écriture et nettoyage][bench-report]

### Conformité du calcul de bench-v2

| Contrat examiné | Lecture du code et effet sur le résultat |
| --- | --- |
| Barème et crédit partiel | Les poids appliqués sont bien **1 + 2 + 1 + 1**, soit un maximum de **5**. Le champ `mean_gate_score_of_6` et le rapport annoncent pourtant 6. La moyenne porte uniquement sur les détections créditées. La preuve est un prérequis, de même qu’une correspondance valide et unique par constat et, si la vérification des preuves est active, son acceptation par ce contrôle. Un verdict à 4 points théoriques sans le critère de preuve est écarté de la moyenne et du taux de détection. En cas de réutilisation d’un même constat, la première entrée admissible dans l’ordre de la référence reçoit le crédit. |
| Verdict incomplet | Le parseur exige un verdict par entrée de référence, des identifiants de référence connus et uniques et quatre critères booléens. Une détection doit référencer un constat fourni au juge. Une non-détection impose une correspondance nulle et quatre critères à faux. Un verdict malformé est rejeté avant le calcul. Le Markdown restitue les verdicts bruts, tandis que le calcul applique les conditions de crédit supplémentaires. |
| Constats invalides | Les constats sans résumé ni rapport sont retirés des entrées du juge. Le calcul les ajoute au dénominateur de la précision. Le rapport déclare leur exclusion de tous les taux, conformément au README, alors que le calcul de précision contredit cette déclaration. |
| Constats hors référence | La liste des candidats contient les constats valides non crédités, y compris ceux dont la correspondance a été écartée. La précision divise le nombre de constats crédités uniques par la somme des crédités, des non crédités valides et des invalides. Le code renseigne les deux bornes de précision avec la même valeur. Ces bornes ne représentent donc pas l’incertitude sur le devenir des candidats. |
| Wilson et dénominateurs | L’intervalle à 95 % emploie la formule de Wilson avec `z = 1,96`. Pour la détection, son unité de calcul est l’entrée de référence. Pour la précision, le calcul reprend le dénominateur de précision, invalides compris. Le Markdown affiche le dénominateur de détection et omet celui de précision. Aucun intervalle n’est calculé sur les points du barème. À dénominateur nul, le code renvoie conventionnellement `0` et `[0, 0]`, alors que la proportion est indéfinie. L’intervalle n’estime pas la variabilité entre exécutions. |

[Règles déclarées][l3-scoring] · [Validation des verdicts][bench-verdicts] · [Wilson et calcul][bench-tally] · [Restitution][bench-report]

Exemple synthétique déduit du code, sans exécuter ARTEX. Avec un constat crédité, un candidat non tranché et un constat invalide, le banc affiche une précision de **1/3 (33,33 %)**, deux bornes identiques à **33,33 %** et un intervalle de Wilson d’environ **[6,15 % ; 79,23 %]**. En excluant l’invalide, comme le demande le README, il resterait deux constats. Si le candidat était le seul résultat non tranché, les hypothèses « candidat rejeté » et « candidat confirmé » donneraient des bornes de **50 % et 100 %**. Cet encadrement exprime l’incertitude sur les candidats et l’intervalle de Wilson quantifie l’incertitude statistique sous son modèle. [Règles déclarées][l3-scoring] · [Wilson et calcul][bench-tally]

#### Assertions du banc et preuve d’exécution

Les deux modules déclarent 43 méthodes de test (`30 + 13`). Les assertions examinées ciblent le calcul et la restitution. Une simulation d’un jugement invalide vérifie l’arrêt après trois tentatives et l’absence d’appel à l’écriture. Le test sur les candidats non crédités exige explicitement que les deux bornes soient égales à la précision calculée. Le test des intervalles réutilise `wilson` du programme comme valeur attendue et écrit un rapport avec un statut `done` fourni par le test. Il vérifie la restitution des champs et l’appel à la formule, sans constituer un oracle numérique indépendant ni un essai du passage réel d’une tâche à `timeout`. [Jugement invalide][bench-test-invalid] · [Candidats et précision][bench-test-precision] · [Rapport et Wilson][bench-test-report]

La CI et le script local déclarent la découverte de ces tests. L’API des exécutions Actions n’a renvoyé aucune entrée pour ce SHA dans le fork consulté. Cette recherche ne renseigne ni sur les exécutions sous un autre SHA ni sur une exécution hors GitHub Actions. L’étude reste statique. [CI Python][ci-python] · [Script local][verify-shell-python] · [Exécutions référencées au SHA][bench-ci-sha]

## 5. Tests logiciels et intégration continue

Le workflow CI examiné prévoit un service PostgreSQL 16 Alpine, des suites Go, une vérification de concurrence sur un ensemble de packages et un contrôle de vulnérabilités des dépendances Go (`govulncheck`). La vérification locale inclut également des tests frontend, des vérifications Python du banc et, selon les options et outils disponibles, la construction du frontend et ShellCheck.

Les tests PostgreSQL peuvent être ignorés lorsque la configuration nécessaire est absente. La présence d'une suite de tests ou d'un workflow ne permet donc pas d'affirmer que toutes les vérifications passent ni de publier un taux de couverture du code.

Les tests adversariaux identifiés portent notamment sur la validité des liens entre constats, actifs et preuves ainsi que sur la gestion des erreurs de périmètre. Ils documentent des garanties ciblées, sans prouver une sécurité générale.

### Déclenchement et écarts entre la CI et le script local

| Population | CI au commit étudié | Script local |
| --- | --- | --- |
| Sélection | Push sur `main` ou pull request. En pull request, quatre filtres de chemins pilotent les tâches. Les conditions aval prévoient leur exécution si le filtre échoue et si le workflow reste actif. [Déclencheurs et filtres][ci-selection] | Go et web par défaut. Les modes Go seul et web seul écartent la partie shell/Python. Un contrôle en échec arrête le script, sauf en mode de poursuite, qui cumule les échecs. Un prérequis obligatoire manquant interrompt le script même dans ce mode. [Options et erreurs][verify-options] |
| Go et PostgreSQL | Go selon `go.mod`, formatage, build, vet et tests avec PostgreSQL 16 Alpine. Selon le commentaire du workflow, les paquets sont exécutés en série à cause de l’état partagé de la base. Un contrôle SQL initialise une autre base à partir du schéma et des migrations, puis applique et annule le script d’index concerné. La tâche Go stable est consultative et le contrôle de dépendances a sa propre tâche. [Go et SQL][ci-go] · [Go stable et dépendances][ci-go-stable] | Contrôle d’une version minimale de Go, puis formatage, build, vet et tests. Sans DSN, le script annonce que les tests dépendant de PostgreSQL s’ignorent. Le contrôle de dépendances est activé explicitement. [Vérifications Go][verify-go] |
| Détection de courses | 16 paquets explicitement nommés. La tâche définit une base distincte de celle des tests Go ordinaires. [Sélection et base][ci-race] | 15 des 16 paquets en mode complet. `archivestore` manque dans cette liste et ce bloc ne définit pas de DSN dédié. [Sélection locale][verify-race] |
| Web | Node 22, installation depuis le verrou, vérification des types, 12 scripts de test du manifeste et build statique. [Tâche web][ci-web] · [Manifeste][web-manifest] | Vérification des types, 5 des 12 scripts de test et build statique en mode complet. Les scripts CI supplémentaires concernent SSE, l’authentification, les hooks de modification du trafic, l’internationalisation, le filtre du chat, les statuts Bash et la compatibilité des fournisseurs. [Tâches locales][verify-web] |
| Shell et Python | ShellCheck et deux suites shell. Python 3.12, suite de posture et découverte des tests du banc. [Tâche shell][ci-shell] · [Tâche Python][ci-python] | Même sélection déclarée pour les deux suites shell, le contrôle de posture et la découverte des tests Python. ShellCheck dépend de sa disponibilité et l’interpréteur Python est celui du poste. [Contrôles locaux][verify-shell-python] |

Le workflow signale deux tests Go ignorés dans le code. Ce point provient de son commentaire. L’étude 03 établit séparément que le test du cycle d’approbation est sauté avant ses assertions. Un bilan CI ou local doit donc indiquer les suites sélectionnées et les cas ignorés, ainsi que l’environnement de persistance. [Commentaire de la CI][ci-go] · [Étude 03, intégration Norma](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md)

### Assertions lues sur les parcours logiciels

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

Le README indique que les résultats d'une exécution isolée sont bruités. Il rapporte un écart de l'ordre de 14 fois dans des travaux relatifs à un fork de VulnHunter ; ce chiffre n'est pas un résultat mesuré d'ARTEX et ne doit pas lui être attribué.

Le banc conserve les versions de méthode et de vérité terrain, l'identité des modèles sujet et juge ainsi que le statut terminal du travail. Ces métadonnées contribuent à interpréter les résultats, mais ne garantissent pas une reproduction exacte.

Aucune mesure de latence, consommation mémoire, coût LLM, débit ou taux de couverture logicielle n'a été établie ici. Les sources inspectées ne suffisent pas à démontrer une supériorité d'ARTEX sur Strix ou un autre produit. Les sorties de benchmark sont annoncées comme exclues de Git ; l'absence de résultats dans l'arborescence ne prouve pas qu'aucune mesure n'a été effectuée ailleurs.

## 8. Points forts et limites

| Point fort constaté | Limite ou réserve |
| --- | --- |
| Séparation entre tests logiciels et évaluation métier | Les résultats des suites n'ont pas été vérifiés |
| Vérité terrain et méthode versionnées | Le corpus ne couvre pas tous les usages |
| Plusieurs dimensions de qualité | L'évaluateur LLM reste faillible |
| Traçabilité des résultats | Les rapports peuvent contenir des données sensibles |
| Dénominateur de détection et intervalles de Wilson visibles | Huit entrées limitent l’interprétation du taux. Le dénominateur de précision est implicite dans le rapport Markdown et inclut les invalides. |
| Détection de courses et tests adversariaux | Garanties limitées aux cas exercés |

## 9. Questions de recherche pour Argos V2

Sans définir de moteur de benchmark propriétaire ni de seuil arbitraire, retenir la distinction entre tests logiciels, exactitude des analyses documentaires et vérification des preuves. Pour les traitements documentaires et défensifs, examiner les erreurs de classification, les citations non étayées, la fidélité des résumés, la séparation des sessions et la protection des données. Mesurer aussi la latence et les coûts dans des conditions documentées lorsque ces fonctionnalités existent.

La définition du protocole d'Argos, le choix des outils de couverture et les seuils d'acceptation restent à décider. Les conclusions d'ensemble seront consolidées dans [RECOMMENDATIONS.md](../12_RECOMMENDATIONS/RECOMMENDATIONS.md).

## 10. Niveau de preuve

- **Vérifié statiquement :** existence des sources du banc, huit entrées de référence Juice Shop, présence de tests adversariaux, configuration CI et vérifications locales.
- **Documenté par ARTEX :** périmètre DrostBench, règles d'évaluation L3 et limites statistiques.
- **Non démontré dans cette étude :** exécution des suites, précision effective, couverture réelle, performance, résistance générale aux injections, comparaison avec d'autres produits.

### Bilan de la revue complémentaire

- **L1 et L3.** Deux points d’entrée de vérification logicielle sur les deux désignés, le workflow `ci.yml` et le script `verify.sh`, avec rapprochement du manifeste web. Les populations comptées sont les paquets explicitement sélectionnés par les commandes de détection de courses et les scripts de test déclarés dans ce manifeste.
- **L4.** Dix cas dans les trois suites échantillonnées, dont un cas à deux variantes. Le dénominateur de toutes les assertions de qualification reste non établi. [COV-017 et GAP-005](../../../synthesis/AUDIT_COVERAGE.md#6-lacunes-vérifications-restantes-et-maintenance) restent ouverts.
- **Protocole métier.** Règles déclarées, contrôles synthétiques de Wilson et vérification statique depuis l’état exposé par le serveur jusqu’au calcul et au rapport. L’unité restituée est une exécution individuelle. Le rapport publie son statut s’il est écrit et laisse sa raison de clôture implicite. Le barème affiché, le traitement des invalides et les bornes de précision présentent des écarts. La qualification en exécution et les mécanismes autonomes de recherche et de validation restent hors du périmètre vérifié. L5 est NE. Les résultats d’exécution, la latence, les coûts et le taux de couverture du code demeurent ND.

[l3-scoring]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/README.md#L20-L53
[bench-status]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L50-L53
[bench-http]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L58-L79
[bench-wait]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L173-L185
[bench-task-get]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L2137-L2154
[bench-task-view]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L1290-L1311
[bench-task-terminal]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L84-L92
[bench-task-control]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L1334-L1357
[bench-task-clock]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine_timeout.go#L189-L221
[bench-task-persist]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L516-L573
[bench-task-settle]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine_timeout.go#L259-L283
[bench-task-id]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L157-L170
[bench-tree]: https://github.com/JN13012/ARTEX/tree/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark
[bench-drost-mode]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/README.md#L91-L107
[bench-args]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/benchmark/run_bench.py#L700-L725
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
