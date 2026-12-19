# Recherche

L’index rassemble les références de recherche. Les décisions validées pour Argos V2 figurent dans les documents principaux, notamment l’[architecture](../ARCHITECTURE.md) et la [roadmap](../ROADMAP.md).

## Méthodologie des études externes

Depuis le 11 décembre 2026, toute étude d’ARTEX, de Norma ou d’un autre dépôt
externe passe exclusivement par l’intégration GitHub distante, en lecture
seule. Les autorisations antérieures de récupération et d’analyse locale
d’ARTEX et de Norma sont définitivement révoquées.

- Consulter les arbres, fichiers et métadonnées via l’intégration. Consigner
  les liens GitHub épinglés au commit, les chemins, les éléments probants et
  les limites de lecture. Si l’intégration ne donne pas accès à une source,
  signaler la lacune dans l’étude.
- Le clonage et le téléchargement local des corpus sont interdits, y compris
  les dépôts nus, archives et extractions de sources. L’installation
  d’outillage ou de dépendances pour les corpus, la compilation, l’exécution
  de scripts, de programmes ou de tests, ainsi que le téléchargement et le
  lancement d’images Docker associées sont interdits.
- Conserver les documents d’analyse et les données de preuve inertes utiles
  à la traçabilité. Les méthodes locales consignées dans les études
  historiques décrivent uniquement les travaux passés.

Les agents ne peuvent accorder aucune exception. La maintenance d’Argos et
la consultation des documents historiques assainis restent autorisées.

Chaque étude suit un audit unique. Le document canonique, les mises à jour
utiles des registres existants et un bref bilan des écarts et réserves
constituent la remise.

### Cadrer

Fixer en quelques lignes la question, les commits des sources et la révision
documentaire Argos servant de référence. Définir les responsabilités, le
périmètre, les populations, les unités de couverture et la profondeur attendue.
Les études et registres existants aident à retrouver les preuves et les
transferts utiles. Les objectifs et les sources primaires guident le périmètre.

### Auditer et rédiger

Examiner chaque responsabilité du périmètre et rédiger directement le canonique
avec ses preuves épinglées. Pour chaque contrat central, préciser les
responsabilités, conditions, états, invariants, exceptions, erreurs, effets
partiels et limites pertinents. Pour les dépendances périphériques, préciser
le rôle, l’interface et la portée des observations.

La couverture décrit les populations effectivement examinées, leur dénominateur
et leurs lacunes. La profondeur décrit les contrats que le document permet de
comprendre et de reconstruire. Réutiliser les conventions L et M existantes
selon le besoin. Chaque responsabilité doit aboutir à une conclusion étayée
ou à une question ouverte avec sa limite. Distinguer vérifications statiques,
interprétations, résultats rapportés et propositions pour Argos. Le niveau L5
reste NE pour les études externes statiques.

### Vérifier la non-régression

Comparer le diff au canonique versionné et aux passages concernés des autres
études. Vérifier la conservation des contrats, conditions, exceptions,
limites, preuves et décisions applicables. Pour chaque correction de fond,
indiquer le passage, l’écart et la preuve qui justifie la modification.
Vérifier aussi les liens, ancres et références de registre touchés. En cas
d’écart, corriger la partie en cause et revérifier ses dépendances.

### Publier et clôturer

Mettre à jour les statuts, questions ouvertes et registres concernés.
Suivre la [procédure de maintenance](references/artex/registers/README.md#maintenance)
pour préserver la provenance, les qualifications et les crédits existants.
Vérifier le diff, les liens, les ancres et, selon les fichiers modifiés, les
identifiants, jointures et manifestes. Le bilan consigne les contrôles
effectués, leur portée et les réserves.

Si les contrôles passent et que les contrats centraux sont établis dans le
périmètre annoncé, effectuer un commit atomique et publier sur la branche
autorisée. Le mandat peut autoriser dès le départ le commit et le push pour
ce périmètre et cette branche. Vérifier le SHA distant après publication.

### Transition

Le 05 — Double Graph est clôturé à la portée consignée dans sa
[traçabilité](references/artex/05_DOUBLE_GRAPH/traceability/README.md). Le 07 — Knowledge and Skills
est la première étude menée entièrement selon la méthode ci-dessus et est clôturée à portée documentaire statique.
La méthode P0–P5, ses modèles et les décisions R6/R7 restent consultables
dans l’[historique Git](https://github.com/JN13012/argos/tree/64fc7fdf54e9a2c6b7eec73d2e068ce96f44e05d/docs/research/methodology).

## Études historiques V1

Les dossiers ci-dessous conservent les études détaillées de V1 avec leurs
tableaux, observations, sources et révisions externes. Chaque dossier donne
accès aux analyses d’architecture, de composants et de cycle de vie, ainsi
qu’aux recommandations de l’époque.

- [Revue historique ARTEX](https://github.com/JN13012/argos/blob/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/docs/research/references/artex/README.md) · frontières, preuves et reprise, avec le complément sur Norma
- [Strix](references/strix/README.md) · artefacts par exécution et flux de données
- [Hermes Agent](references/hermes/README.md) · sessions, profils et extensions

Les comparaisons et recommandations propres à Argos V1 sont signalées dans
les études restaurées. Les liens vers le code, la documentation technique
et les synthèses de V1 renvoient à la révision archivée `e28b135aeecbfc5b948efdd1457e7e5f4816ee68`.
[Recherche V1 archivée](https://github.com/JN13012/argos/tree/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/docs/research) ·
[Synthèses historiques](https://github.com/JN13012/argos/tree/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/docs/research/synthesis)

## Études complémentaires V2

- [ARTEX et Norma](references/artex/README.md) · 11 études techniques sur 12 clôturées. [11 — Benchmarks](references/artex/11_BENCHMARKS/BENCHMARKS.md#bilan-de-la-revue-complémentaire) est clôturée à portée documentaire statique. [05 — DOUBLE_GRAPH](references/artex/05_DOUBLE_GRAPH/DOUBLE_GRAPH.md) est clôturée à portée documentaire statique. [07 — Knowledge & Skills](references/artex/07_KNOWLEDGE_AND_SKILLS/KNOWLEDGE_AND_SKILLS.md#9-maturité-et-limites-de-létude) est clôturée à portée documentaire statique. [08 — Memory & Lessons](references/artex/08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md) est clôturée à portée documentaire statique. L’[étude 09 — Execution & Trust](references/artex/09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md) est clôturée à portée documentaire statique. Voir le [bilan et les réserves](references/artex/09_EXECUTION_AND_TRUST/traceability/BILAN_AUDIT.md). [TOOLS](references/artex/06_TOOLS/TOOLS.md) est validé pour publication à sa portée statique locale. Voir sa [validation terminale](references/artex/06_TOOLS/traceability/VALIDATION_TERMINALE.md).
- [Étude 10 — Observabilité et cycle de vie](references/artex/10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md) · collecte, preuves, archives et reprise. [Bilan et réserves](references/artex/10_OBSERVABILITY_LIFECYCLE/traceability/BILAN_AUDIT.md).
- Étude 03 · [SDK natif F](references/artex/03_NORMA_SDK/NORMA_SDK.md), [intégration dans ARTEX](references/artex/03_NORMA_SDK/NORMA_SDK_INTEGRATION.md) et [filiation et écarts C/F/O/P](references/artex/03_NORMA_SDK/NORMA_SDK_DIFF.md).
- [ARTEX_DIFF](references/artex/README.md#artex_diff) · comparaison prévue entre les études 11 — BENCHMARKS et 12 — RECOMMENDATIONS, en amont de la consolidation finale des index.
- [Recommandations issues de l’étude ARTEX](references/artex/12_RECOMMENDATIONS/RECOMMENDATIONS.md) · synthèse existante à consolider lors de l’étude 12.

## Études des frameworks

- [LangChain, LangGraph et Deep Agents](frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md) · lecture des documentations et du code à des versions explicites

## Questions de conception

- [Questions de conception](synthesis/QUESTIONS_DE_CONCEPTION.md) · enseignements et questions ouvertes
