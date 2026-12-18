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

1. **P0 — Cadrage.** Définir les familles de responsabilités, la profondeur
   attendue, les populations à couvrir, les révisions, les preuves et les
   critères de passage.
2. **P1 — Investigations.** Mener deux investigations indépendantes et
   complémentaires sur le même périmètre significatif, puis geler les remises.
3. **P2 — Audits croisés.** Mener deux audits réciproques des remises gelées,
   vérifier les rapprochements aux preuves d’origine et arbitrer les écarts
   significatifs avant P3.
4. **P3 — Consolidation.** Construire le document canonique et vérifier la
   conservation des connaissances significatives, notamment des conditions,
   exceptions, invariants, limites et preuves.
5. **P4 — Validation indépendante.** En **P4-I**, reconstruire des contrats
   représentatifs à partir du canonique dans une nouvelle session indépendante
   de la consolidation, puis geler le jugement. En **P4-II**, confronter le
   canonique et le jugement gelé aux preuves ciblées, puis revalider les
   corrections et leurs dépendances affectées.
6. **P5 — Publication et clôture.** Préparer le canonique validé, les registres
   et les index, vérifier la remise et obtenir l’autorisation Git avant
   publication.

Voir la [méthode P0–P5](methodology/METHODOLOGIE_P0_P5.md), les
[modèles de mandats et de remises](methodology/MODELES_MANDATS_ET_REMISES.md)
ainsi que la [décision R6.4](methodology/R6_4_DECISION_VALIDEE.md) et son
[verdict argumenté](methodology/R6_4_VERDICT_PROPOSE.md), le
[bilan R7.1](methodology/R7_1_CLOTURE.md) et les décisions
[R7.2](methodology/R7_2_DECISIONS_VALIDEES.md) et
[R7.4](methodology/R7_4_DECISION_VALIDEE.md).

Les étapes documentaires intermédiaires se justifient par un besoin démontré.
Une insuffisance significative peut donner lieu à des corrections
supplémentaires. La concision éditoriale préserve la profondeur technique
et les connaissances significatives. Le [registre de couverture](synthesis/AUDIT_COVERAGE.md)
sert à retrouver les preuves et les limites sans restreindre les investigations.

En P2, après les investigations indépendantes, consulter les [registres
cumulatifs](references/artex/registers/README.md) pour confronter les
résultats aux lectures qualifiées et aux transferts antérieurs. Vérifier les
rapprochements dans les registres et preuves d’origine. En P5, actualiser les
deux index à partir des remises validées en conservant les unités de couverture,
les destinations, les limites et les empreintes des sources. Suivre la
[procédure de maintenance](references/artex/registers/README.md#maintenance) à la clôture.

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

- [ARTEX et Norma](references/artex/README.md) · 6 études techniques sur 12 clôturées (50 %). [05 — DOUBLE_GRAPH](references/artex/05_DOUBLE_GRAPH/DOUBLE_GRAPH.md) est clôturée à portée documentaire statique. La prochaine étude est [07 — KNOWLEDGE_AND_SKILLS](references/artex/07_KNOWLEDGE_AND_SKILLS/KNOWLEDGE_AND_SKILLS.md). [TOOLS](references/artex/06_TOOLS/TOOLS.md) est validé pour publication à sa portée statique locale. Voir sa [validation terminale](references/artex/06_TOOLS/traceability/VALIDATION_TERMINALE.md).
- Étude 03 · [SDK natif F](references/artex/03_NORMA_SDK/NORMA_SDK.md), [intégration dans ARTEX](references/artex/03_NORMA_SDK/NORMA_SDK_INTEGRATION.md) et [filiation et écarts C/F/O/P](references/artex/03_NORMA_SDK/NORMA_SDK_DIFF.md).
- [ARTEX_DIFF](references/artex/README.md#artex_diff) · comparaison prévue entre les études 11 — BENCHMARKS et 12 — RECOMMENDATIONS, en amont de la consolidation finale des index.
- [Recommandations issues de l’étude ARTEX](references/artex/12_RECOMMENDATIONS/RECOMMENDATIONS.md) · synthèse existante à consolider lors de l’étude 12.

## Études des frameworks

- [LangChain, LangGraph et Deep Agents](frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md) · lecture des documentations et du code à des versions explicites

## Questions de conception

- [Questions de conception](synthesis/QUESTIONS_DE_CONCEPTION.md) · enseignements et questions ouvertes
