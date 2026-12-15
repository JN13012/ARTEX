# Étude 06 TOOLS — Bilan P3 actualisé pour P4-FIX

Statut documentaire **remise corrective P4-FIX pour validation différentielle indépendante**. Le rapport P4 validé par le pilote prononce NON VALIDÉ pour les empreintes P3 examinées. La portée est statique et L5 reste NE.

## Intégrité et conservation

| Entrée | SHA‑256 vérifié |
| --- | --- |
| `historical-downloads:06/TOOLS_A_reprise.md` | `bf18540dfc3a65dbc692123ccb769c295fa56f0a3224238ad32f36572b1390b2` |
| `historical-downloads:06/EVIDENCE_A_reprise.csv` | `80762ee92e393fd4a5228f5afb3fcf346c76ae53c25154cf6a31df6242af201e` |
| `work:argos-06/outputs/research/etude-06-tools/P1-B/TOOLS_B.md` | `b36ca50f0153450510018072f0f8b3bd793c9c3bdaee173bc995476da1b267fb` |
| `work:argos-06/outputs/research/etude-06-tools/P1-B/EVIDENCE_B.csv` | `db69c81ef2b2745d5166046085d43ef439441947c3f1b3303372ff9f6cba2a7d` |
| `historical-downloads:06/RECONCILIATION_A.md` | `aeda36bb1cd90fd718d9e3692cfe0ded7805bc17e4168c07c1e0981cc302bd1b` |
| `historical-downloads:06/RECONCILIATION_A.csv` | `823df3b8d782acfbc8e2de2a0cb7410c791668cc966b444fa4355fd892104cf2` |
| `work:argos-06/outputs/research/etude-06-tools/P2-B/RECONCILIATION_B.md` | `efd897953364b98469311f8f291ed6df4468afd6e34963ebf63f47518cbbcfd2` |
| `work:argos-06/outputs/research/etude-06-tools/P2-B/RECONCILIATION_B.csv` | `4e0ebfa51485ffc336ece462a4023b01c7128c257eae6f4412889842aec07267` |
| `historical-downloads:components/FILES_COVERAGE.csv` | `81f0890461aaf509f2ee0e4114c3892f7da71aa73d8356fa682cf874dab8da5d` |
| `historical-downloads:components/COMPONENTS_COVERAGE.csv` | `e2032104e30e9a15c97314b5c1c6cab2c0d8332e3da396705e3bebed01ff955d` |
| `historical-downloads:components/COUVERTURE.csv` | `5ae708d2a37d661a6b86f64b93b677bd683d537eda10abc3bfecb78c034f7703` |
| `historical-downloads:components/ETUDE_04_FINAL.zip` | `145f19520337cd96c50d73bcaa07d472ca12965fceaa5e6f8307c0418030c093` |

Les manifestes P1‑B et P2‑B sont conformes pour leurs deux membres chacun. Le manifeste racine de l’étude 04 couvre sept membres lus en mémoire. Le test CRC de l’archive réussit. Le document racine de 04 et sa publication documentaire correspondent octet pour octet.

| Registre | Identités qualifiées | Contrôle de provenance |
| --- | ---: | --- |
| P1-A | 6 835 | IDs et valeurs de champs conservés |
| P1-B | 3 267 | IDs et valeurs de champs conservés |
| P2-A | 13 567 | 10 102 charges JSON P1 identiques aux entrées correspondantes |
| P2-B | 12 834 | 10 102 couples provenance et ID, rangs P1 contrôlés |

Le CSV conserve 36 503 entrées d’audit identifiées. Les treize libellés P1 communs restent distincts par registre. Les rangs sont des numéros d’enregistrement à partir de 1, hors en-tête et indépendamment des retours à la ligne contenus dans une cellule. Les relations héritées pointent vers des sources qualifiées lorsque l’identifiant est résolu. Les références mixtes, textuelles ou historiques dont le destinataire ne porte pas d’identifiant exploitable restent récupérables dans les champs d’origine.

Les 66 fiches ont été rapprochées par identité. Il s’agit de 65 clés fixes et du helper historique, avec sites de déclaration multiples dans P1-B. Les 1 251 chemins ARTEX et leurs SHA de blob concordent. Les 232 chemins de blobs Norma F et les 155 objets d’arbre de l’inventaire 02 gardent leur population de référence. Les 104 composants 02 et les 321 transferts 04 sont rapprochés par l’identité historique et leurs sources.

### Structure du registre

| Type | Lignes |
| --- | ---: |
| ARBITRAGE | 72 |
| ASSERTION | 558 |
| CONNAISSANCE | 741 |
| COUVERTURE | 43 |
| LIMITE | 5 |
| NON_REGRESSION | 30 |
| PREUVE | 1 180 |
| RELATION | 198 737 |
| SOURCE | 37 259 |
| TRANSFERT | 431 |

Une ligne de restitution technique regroupe des origines et peut contenir plusieurs clauses. Les lignes de provenance, de preuve, de relation et de frontière ne forment pas un total de connaissances uniques. Les dispositions natives A et B restent disponibles. Les regroupements par clause et les renvois d’assertions valent pour le prédicat indiqué. Ils n’impliquent pas une bijection entre affirmations significatives et identifiants.

## Arbitrages terminalement appliqués

| Contrôle | Disposition |
| --- | --- |
| 49 différences de périmètre | Sur les 315 lignes terminales P2-A, **31** frontières A sont des compléments ou concordances B avec clause locale, et **18** clauses locales A sont des transferts B. Les 49 fiches SCOPE conservent les deux positions, les familles et les appuis. Le crédit local porte sur le passage qui établit l’effet. Le transfert s’applique à l’autorité voisine. |
| 104 composants 02 et 321 transferts 04 | Les statuts provisoires A restent dans la provenance. La disposition terminale B est reprise à la portée de son appui. Le registre distingue passage sur le chemin, appui de consommateur ou voisin et réemploi d’identité. Les 321 rattachements restent liés au registre 04 et à leurs sources historiques. |
| Correction de digest | Champ id, lecture et projection héritée malgré la classe d’écriture. L’erreur de lecture de liste peut devenir une projection vide. |
| Rapport et vérification | Identité de nœud, version de preuve facultative contrôlée avant écriture, évaluation et statut séparés après le rapport, y compris au niveau 0. |
| Skills et provenance | La clé facultative de création de skill est instructions. Sérialisation YAML et nettoyage sont des effets bornés. Les ressources uploadées ont des variantes par plateforme. La migration 0017 dégrade la provenance plutôt que de la reconstruire. |
| FM0092 en aval | Les corps préparés avant transaction, savepoint de notification, callback post-persistance, retest staged et règlement de la pause sont restitués par autorité. Les pannes de stages différents ont des effets différents. |
| Omissions communes | Cas ffuf à préfixe vide, identité du compteur de capture, changements de génération, statut et pagination client, provenance archive/live, reconnexion SSE et cohérence de cache ont des dispositions à la clause. |
| Branches sans assertion propre | Le lien et la transition après prove_goal, la panne de couverture après fait créé, l’échec du statut après sauvegarde, la terminaison tardive de capture et la préparation partielle des corps gardent leur limite. Une assertion de store et une assertion de handler restent distinctes. |

Parmi les 49 écarts, 20 ont un passage P2 relié directement sur le chemin par la relation de la ligne. Les autres s’appuient sur le contrat décrit et ses relations à la responsabilité. Les appuis directs et voisins restent identifiables pour P4.

| Population historique | Passage sur chemin historique | Appui voisin ou consommateur | Identité seule |
| --- | ---: | ---: | ---: |
| 02 | 88 | 16 | 0 |
| 04 | 202 | 111 | 8 |

La colonne du passage historique joint les localisations de 02 et les chemins de 04 aux preuves reliées à partir des remises A et B. Plusieurs localisations peuvent porter des responsabilités différentes. Le passage est crédité à l’interface ou au prédicat cité. Les origines A, les dispositions B, les appuis liés et les unités historiques restent accessibles pour chaque décision. Pour un passage voisin, une qualification locale se lit dans le contrat de consommation concerné. Elle ne s’étend pas à l’autorité d’origine.

## Non-régression et continuité

La baseline est `docs/research/references/artex/TOOLS.md` à `9e2749947dcf4990be6775c7dd42f98ceeeab348`, blob `9b1158250fb10837197a7f10dab440d20000e35e`. Les **19** dispositions `NR:` couvrent les propositions de cette version, des catégories d’outils aux limites de qualification. La correction Debian et l’approfondissement des parseurs, licences, transports et états de preuve sont traçables. Les sujets de comparaison et de qualification restent reliés à 11 et 12.

Le corpus de référence 01, 02 et 03 est celui du pin Argos V2. La version définitive de 04 est prise à 1118c9e44150bc7c48783b6f883d2761e9d3eb4c et l’archive racine fournit le registre exact. Les lignes COHERENCE donnent les interfaces mises en relation. La comparaison avec V1 est indépendante et repose sur les observations P1/P2 au pin V1. Elle couvre registre d’exécutables, adaptateurs, ressources et lecture typée des résultats.

## Couvertures et populations

| Niveau | Univers | Dénominateur | C | P | NE | NA |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| L1 | ARTEX, blobs rapprochés | 1251 | 1251 | 0 | 0 | 0 |
| L1 | Norma F, blobs rapprochés | 232 | 232 | 0 | 0 | 0 |
| L1 | Historique 02, objets ARTEX et Norma F | 1638 | 1638 | 0 | 0 | 0 |
| L1 | Catalogue fixe et helper | 66 | 66 | 0 | 0 | 0 |
| L1 | ARTEX spécialisé P1-A | 486 | 486 | 0 | 0 | 0 |
| L1 | ARTEX spécialisé P1-B | 315 | 315 | 0 | 0 | 0 |
| L2 | ARTEX spécialisé P1-A | 486 | 70 | 416 | 0 | 0 |
| L2 | ARTEX spécialisé P1-B | 315 | 38 | 175 | 102 | 0 |
| L3 | ARTEX spécialisé P1-A | 486 | 16 | 273 | 179 | 18 |
| L3 | ARTEX spécialisé P1-B | 315 | 0 | 166 | 10 | 139 |
| L4 | ARTEX spécialisé P1-A | 486 | 40 | 138 | 1 | 307 |
| L4 | ARTEX spécialisé P1-B | 315 | 0 | 111 | 2 | 202 |
| L5 | ARTEX spécialisé P1-A | 486 | 0 | 0 | 486 | 0 |
| L5 | ARTEX spécialisé P1-B | 315 | 0 | 0 | 315 | 0 |
| L1 | ARTEX, union des crédits fichier déclarés | 1251 | 1251 | 0 | 0 | 0 |
| L2 | ARTEX, union des crédits fichier déclarés | 1251 | 103 | 398 | 750 | 0 |
| L3 | ARTEX, union des crédits fichier déclarés | 1251 | 0 | 326 | 893 | 32 |
| L4 | ARTEX, union des crédits fichier déclarés | 1251 | 0 | 224 | 696 | 331 |
| L5 | ARTEX, blobs rapprochés | 1251 | 0 | 0 | 1251 | 0 |
| L5 | Norma F, blobs rapprochés | 232 | 0 | 0 | 232 | 0 |
| DOC | Fiches terminales P1-B, au moins une référence d’oracle | 66 | 0 | 62 | 4 | 0 |
| DOC | Regroupements documentaires P2-A par chemin | 194 | 194 | 0 | 0 | 0 |
| L4 | Tests ARTEX par convention, crédit L4 qualifié | 518 | 0 | 263 | 255 | 0 |

| L2 | NORMA, chemins avec extraction structurelle tracée | 232 | 1 | 14 | 217 | 0 |
| L3 | NORMA, chemins avec preuves localisées au pin | 232 | 0 | 13 | 219 | 0 |
| L4 | Norma F, chemins avec L4 localisé et qualifié | 232 | 0 | 3 | 229 | 0 |
| L2 | ARTEX, chemins avec extraction structurelle tracée | 1251 | 103 | 398 | 750 | 0 |
| L3 | ARTEX, chemins avec preuves localisées au pin | 1251 | 0 | 363 | 888 | 0 |
| L4 | ARTEX, chemins avec L4 localisé et qualifié | 1251 | 0 | 263 | 988 | 0 |

| DOC | Fiches P3/P4-FIX avec référence d’oracle | 66 | 63 | 0 | 3 | 0 |
| DOC | ARTEX, présence documentaire d’ASSERTION sur un chemin | 1251 | 264 | 0 | 987 | 0 |
| DOC | Tests ARTEX par convention, présence documentaire d’ASSERTION | 518 | 264 | 0 | 254 | 0 |

Les univers « preuves localisées » mesurent la présence d’un appui statique dans le registre au dépôt, commit et chemin déclarés, avec URL ou blob. L2 rapproche les qualifications d’extraction explicites L2-A et L2-B de la matrice CHEMIN. Le seul rapprochement d’un SHA de blob est exclu. L3 reprend les passages sémantiques et les lectures primaires localisées de P2. L4 compte uniquement les appuis à crédit C/P explicite. Les absences et scénarios neutralisés restent NE dans cet univers.

Les qualifications effectives P1 sur chemins spécialisés sont gardées dans leurs univers natifs. L’union retient un crédit partiel L3/L4 à l’échelle du chemin dès qu’il existe un appui natif ou le crédit terminal porté sur BLOB_ARTEX. Les fiches spécialisées de rapprochement, les transferts 04 et les lectures distinctes de preuves ne promeuvent pas automatiquement tout le fichier. La règle de nom de test retient _test.go, .test ou .spec suivi d’une extension JS/TS avec c/m en préfixe et x en suffixe facultatifs, et les scripts de nom test_, test- ou selftest avec extension Python/Shell. Elle identifie 518 chemins ARTEX. Il est distinct des 194 regroupements P2-A et de la population de branches métier. Une assertion sélectionnée ne vaut pas exécution ou succès.

| Axe | Contrat restitué | Limite ou transfert principal |
| --- | --- | --- |
| T01 | Recettes, variantes, distributions, ressources | Disponibilité effective et évaluation vers 11 |
| T02 | Versions, provenance, manifestes, verrous, licences | Résolution effective, transitifs et redistribution |
| T03 | Registre, liaisons, activation, résolution et différé | Convergence des sessions et portée d’autorisation vers 09/10 |
| T04 | 65 clés et helper, paramètres, mutations, erreurs et assertions | Atomicité par autorité et branches sans assertion ciblée |
| T05 | Primitives Norma et adaptations hôtes | Étude 03 pour contrats SDK complets, L5 NE |
| T06 | Contexte, wrappers, processus, erreurs, délais et fermeture | Arrêt effectif, isolation et durabilité vers 09/10 |
| T07 | Formats, limites, projections, provenance et écritures partielles | Concurrence et autorités des graphes vers 05/10/11 |
| T08 | Configurations MCP, découverte, transports, montage et cache | Interopérabilité et garanties de connexion vers 09/11 |
| T09 | Contrats custom, ressources, uploads, extensions et skills | Sécurité transversale et autorité du corpus vers 07/09 |
| T10 | Navigateur, CDP, capture, corrélation et restitution Traffic | Comportement dynamique et parité, capture tardive et durabilité vers 09/10/11 |
| T11 | Contrats V1 comparés et possibilités de simplification | Décisions dans 12, preuves comparatives dans 11 |

## Dépendances et remise à P4

La branche documentaire vérifiée est à la publication 04. La référence disponible de DOUBLE_GRAPH reste un repère de cohérence, sans statut de consolidation définitive 05. La lignée directe, l’identité de nœud, la provenance des faits et les dénominateurs partagés sont à réconcilier avant publication des clauses concernées. Les contrats locaux de 06 et leurs réserves sont soumis à P4 dès cette remise. Les transferts 07 à 11 sont décrits dans le document et les lignes DEST, avec leur portée et leurs autorités.

Pour P4, les points déterminants sont les corrections de champs et d’effets, la suffisance locale des appuis voisins, les branches à effet partiel, le crédit d’assertion et les frontières 05. Les sections techniques, les identités d’origine qualifiées, les passages et les dispositions individuelles permettent de reproduire la confrontation indépendamment. Les entrées de preuve et leurs limites gardent leur origine et leur portée. La clôture P4 et les décisions d’architecture sont extérieures à cette remise.

Les vérifications de clôture portent sur les empreintes des entrées, la conservation par champs et par provenance, la résolution des relations, les ancres Markdown, la concordance des dénominateurs et le manifeste des quatre fichiers remis. Les traitements locaux ont porté sur les livrables d’audit inertes et les références documentaires Argos.

## Contrôles de clôture exécutés

- **Intégrité.** 12 empreintes attendues reconfirmées, deux manifestes B conformes et manifeste interne 04 valide sur ses sept entrées. CRC de l’archive conforme.
- **Conservation.** Les 36 503 charges source ont été comparées champ par champ avec les quatre CSV canoniques et les rangs d’origine. Les 470 rapprochements sémantiques P2-A et 617 unités P2-B ont un rattachement de restitution ou une disposition explicite.
- **Cohérence.** 198 737 relations résolues et 777 ancres uniques. Les identifiants, les ventilations et les onze axes restent vérifiables.
- **Dépôt.** HEAD et arbre de travail vérifiés. `git diff --check` passe.

## Delta des qualifications P4-FIX

- ARTEX L4 localisé : 255 chemins avec crédit explicite en P3, huit prédicats P2 individualisés à crédit partiel et total qualifié de 263. Le scénario E:00736 reste NE et la population documentaire de 264 est séparée.
- Fiches avec référence d’oracle : 62/66 en P1-B et 63/66 à l’état P3/P4-FIX, dont la pause de tâche en file. La nature du prédicat et les exclusions sont décrites dans TOOLS.md.
- L’union des crédits fichier déclarés et les dénominateurs historiques restent identiques. Les autorités et dénominateurs dépendants de DOUBLE_GRAPH sont à réconcilier avant publication de leur portée globale. Le détail des corrections figure dans [BILAN_P4_FIX.md](BILAN_P4_FIX.md).
