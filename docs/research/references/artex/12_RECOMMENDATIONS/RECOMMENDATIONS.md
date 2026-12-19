# ARTEX — 12 · Recommandations pour Argos V2

**19 décembre 2026 · Synthèse de recherche clôturée à portée documentaire statique.**
Le [bilan d’audit](BILAN_AUDIT.md) précise les contrôles, les sources et les réserves.
[L’architecture](../../../../ARCHITECTURE.md), la [sécurité](../../../../SECURITY.md)
et la [roadmap](../../../../ROADMAP.md) portent les choix et garanties cibles d’Argos.

## 1. Périmètre et méthode

La synthèse reprend les études 01 à 11 sur [ARTEX et Norma F v0.4.12](../README.md#corpus-étudié)
et l’[étude des frameworks Python](../../../frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md).
Les observations proviennent des lectures statiques antérieures aux révisions
épinglées. Les contrats et témoins proposés ci-dessous orientent la conception
et la qualification sur données synthétiques, documents locaux, analyse
défensive et revue supervisée de résultats fournis. Les mesures d’exécution
restent NE. [Recommandations historiques V1](https://github.com/JN13012/argos/blob/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/docs/research/references/artex/RECOMMENDATIONS.md).

## 2. Socle et responsabilités agentiques

**Cible documentée en M2.** Conserver le monolithe modulaire Python, local-first,
LangChain pour les interfaces agentiques, LangGraph pour l’état technique et
PostgreSQL pour l’état structuré. Dans le code épinglé, `create_agent` compile
un `StateGraph` avec le contexte, le checkpointer et le store fournis. LangGraph
distingue la persistance du thread et la mémoire accessible entre threads.
Deep Agents compose ces primitives, sélectionne `StateBackend` par défaut et
rend le stockage dépendant du backend configuré. Sa délégation et ses
dépendances supplémentaires justifient un examen uniquement pour un besoin
concret. Équivalence avec Norma, compatibilité effective et flux de données
restent à qualifier. [Architecture ARTEX §6](../01_ARCHITECTURE/ARCHITECTURE.md#6-frontière-artex--norma--tiers) · [Inventaire des responsabilités](../02_COMPONENTS/COMPONENTS.md#index-responsabilites) · [Comparaison des frameworks et sources épinglées](../../../frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md#recouvrements-et-dépendance-aux-frameworks).

**Proposition pour M4/M9.** Décrire le besoin d’interaction, d’admission, de revue
et de restitution avant d’affecter un rôle à un LLM, un service applicatif ou
une fonction déterministe. ARTEX distingue Goals, Planner, Worker, Main Agent
et Retester de l’Engine et du SDK. La valeur de cette répartition pour Argos
reste à mesurer sur les parcours documentaires concernés. Faire porter la
décision métier et la validation de la preuve par l’application. Un accusé
de réception, une écriture durable et une décision de clôture ont des
autorités différentes. Par exemple, ARTEX persiste les objectifs par item
avant la notification et la réadmission, dont le succès reste distinct.
Conserver les états partiels et éprouver le cas d’une preuve invalidée après
une première clôture. [Admission](../04_AGENT_ARCHITECTURE/AGENT_ARCHITECTURE.md#admission) · [Supervision](../04_AGENT_ARCHITECTURE/AGENT_ARCHITECTURE.md#supervision) · [Questions Q-01, Q-02 et Q-16](../../../synthesis/QUESTIONS_DE_CONCEPTION.md#questions-ouvertes-issues-de-létude-04).

## 3. Données, preuves et cycle de vie

**M6 · État métier.** Confier à l’application l’Asset Graph (inventaire fourni
ou validé) et l’Exploration Graph (travaux, observations et constats attachés
aux actifs). Le checkpoint et le transcript appartiennent au cycle agentique.
Policy décide de l’accès, y compris pour un actif connu. La conception doit
fixer les identités, les relations, la provenance, la fraîcheur des projections
et les règles de relecture après synthèse. Le Coverage Ledger porte les travaux
prévus sur un périmètre déclaré, ceux documentés et leurs limites. L’absence de
constat laisse ouverte l’existence de faiblesses. PostgreSQL est la cible, le
schéma et les règles de concurrence restent à concevoir. Un moteur graphe
dédié requiert un besoin démontré. [Double Graph §9](../05_DOUBLE_GRAPH/DOUBLE_GRAPH.md#9-maturité-et-implications-pour-argos-v2) · [Rapprochement REC-05-06](../../../synthesis/AUDIT_COVERAGE.md#rec-05-06).

**M6/M10 · Preuves et rapports.** Garder la provenance, la référence et la
version du constat et de la preuve, ainsi que l’original privé. Un contrôle
d’empreinte porte sur l’intégrité relative à une référence fiable. Les traces,
checkpoints et résumés servent à la restitution technique. Un rapport
historique doit signaler une version devenue obsolète ou une preuve
introuvable. Dans ARTEX, l’installation du contenu peut précéder le commit
SQL et laisser un fichier sans liaison. Pour Argos, spécifier les conséquences
d’une coupure de part et d’autre du commit et vérifier qu’une restauration
permet la lecture autorisée de la bonne version, sans lien cassé ni artefact
privé exposé. [Intégrité et portée](../09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md#5-intégrité-et-portée-des-preuves) · [Persistance et rapports](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md#persistance-et-intégrité-des-preuves) · [Reprise](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md#reprise-après-interruption).

**M3/M5/M6 · Observabilité et conservation.** Séparer événements d’audit,
logs techniques, métriques, captures détaillées et rapports. Les mesures
peuvent être collectées indépendamment des captures sensibles, activées
explicitement. La télémétrie externe est désactivée par défaut dans la cible.
Identifier les propriétaires des copies actives, archives et sauvegardes pour
fixer conservation, suppression et restauration. La sélection des fichiers
d’une archive de tâche ARTEX laisse notamment la racine NOA globale hors de
son périmètre. Vérifier les copies réellement restaurées et les droits
correspondants avant l’usage de données réelles. Traffic, compression avancée,
déduplication et stockage d’objets relèvent des besoins démontrés. [Télémétrie](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md#télémétrie-llm) · [Rétention](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md#politique-de-conservation) · [Portée du paquet](../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#portée-du-paquet-de-tâche).

## 4. Outils, connaissances, mémoire et sécurité

**M7 · Outils et interopérabilité.** Distinguer programmes externes utilisés
par l’opérateur, fonctions typées, fonctions métier Python, services MCP et
ressources documentaires. Relever provenance, licence, version, maintenance,
formats et disponibilité. Distinguer installation, raccordement, exposition,
activation et autorisation. Préserver l’origine du résultat importé, les
identités utiles à son rapprochement et les écritures acquises si une étape
ultérieure échoue. Privilégier les formats structurés et les intégrations
existantes. Le catalogue et les formats nécessitent leur étude comparative
prévue en M7. Pour MCP, qualifier séparément compatibilité, erreurs, identité
du service, autorisation et confidentialité des données sur un service de
test sans effets externes. [Catalogue](../06_TOOLS/TOOLS.md#catalogue) · [Ingestion](../06_TOOLS/TOOLS.md#ingestion) · [MCP](../06_TOOLS/TOOLS.md#mcp).

**M8 · Knowledge et Skills.** La cible prévoit ATT&CK Enterprise, WSTG et CWE
dans des fichiers versionnés avec provenance, version, licence et intégrité.
Conserver la recherche en lecture seule par identifiant ou termes, avec
citations vérifiables. Un Top 10 fournit une synthèse de périmètre partiel.
Sources dynamiques et spécialisées, RAG, embeddings locaux et pgvector restent
conditionnels au besoin du corpus. Les `SKILL.md` approuvées, en Markdown avec
métadonnées YAML, apportent des instructions versionnées. Les ressources et
instructions consultées restent des données soumises à Policy. Un registre
natif peut suffire. [Séparation des responsabilités](../07_KNOWLEDGE_AND_SKILLS/KNOWLEDGE_AND_SKILLS.md#2-séparation-des-responsabilités) · [Questions Argos](../07_KNOWLEDGE_AND_SKILLS/KNOWLEDGE_AND_SKILLS.md#8-questions-de-recherche-pour-argos-v2).

**M3/M5 · Contexte et mémoire.** Rattacher chaque thread à une identité de
session applicative. Définir les droits du transcript et de sa vue compactée.
Si une mémoire intersession est requise, définir le périmètre, la provenance,
la correction, la suppression et la rétention, avec contrôle d’accès après
reprise. Vérifier la fidélité des références et la résistance au Memory
Poisoning. Chez ARTEX, l’instantané de Lessons déjà chargé peut survivre au
changement de la sélection SQL. Lessons reste en recherche, RSI et évolution
automatisée du harness sont reportés. Un moteur propriétaire nécessite un
besoin démontré. [Compaction et reconstruction](../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#4-compaction-projection-et-archives-noa) · [Lecture et usage](../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#lecture-et-usage).

**Transversal · Frontières de confiance.** L’application contrôle
l’autorisation à chaque chemin pertinent. Les frontières indépendantes
préservent isolation, révocation, confidentialité et intégrité. Distinguer
règle d’autorisation, interception, contrôle des communications sortantes et
preuve. Vérifier la portée réelle du contrôle via chaque interface et après
reprise, y compris mémoire, copies, caches et réponses tardives. Les
middlewares offrent des points d’intégration applicatifs. Les documents,
skills, résultats d’outils et réponses des modèles sont des données non
fiables. Vérifier les refus, la protection des secrets et l’arrêt en conditions
contrôlées. [Étude 09](../09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md#2-contrôles-au-point-deffet) · [Sécurité Argos](../../../../SECURITY.md).

## 5. Neuf critères transférés de Norma

Le tableau compare les responsabilités observées dans Norma et ARTEX avec la
portée établie par [l’étude Python épinglée](../../../frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md).
Les témoins sont des propositions de qualification sur données ou services
de test, à ratifier dans le jalon concerné. [Transfert de l’étude 03](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#réserves-et-transferts-0412).

| Critère | Observation et limite de l’analogie Python | Contrôle Argos et témoin discriminant proposé |
| --- | --- | --- |
| Reprise avant et après effet | Le règlement hôte ARTEX et les écritures hors SQL ont des frontières distinctes. Le checkpointer LangGraph porte l’état du thread. [Cycle hôte](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#cycle-hote) · [Persistance Python](../../../frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md#langgraph). | M3/M5/M6. Tester une coupure avant une écriture locale synthétique, puis après l’écriture et avant son accusé durable. Vérifier l’état acquis, la réconciliation et l’absence de duplication. Signaler l’incertitude si la source de vérité est indisponible. |
| Budget et terminaison | D-025 relève d’un écart statique entre échéance SQL et cache dans une voie de reprise ARTEX. La revue Python établit la composition du graphe, avec la terminaison physique encore à qualifier. [D-025](../04_AGENT_ARCHITECTURE/AGENT_ARCHITECTURE.md#echeance). | M3/M9. Rapprocher horloge et décision durable après pause et reprise. Sur une fonction locale retardée, observer séparément le seuil atteint, l’annulation, la clôture durable et le retour tardif. |
| Approbation par chemin | L’exposition et les montages SDK/hôte ont des gardes distinctes. Les middlewares LangChain offrent des points d’interception. [Montages et autorités](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#autorites) · [LangChain](../../../frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md#langchain). | M7/M9/M11. Pour une même ressource de test, vérifier refus par interface et après reprise lorsque le droit est absent, expiré ou révoqué. Corréler le refus avec l’absence de lecture et les événements d’audit. |
| Confinement par backend | Le contrôle au point d’effet dépend de l’hôte et de l’environnement. Deep Agents propose des backends dont la portée dépend de la configuration. [Frontières ARTEX](../09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md#2-contrôles-au-point-deffet) · [Deep Agents](../../../frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md#deep-agents). | M3 puis M7/M9 selon intégration. Pour chaque backend retenu, éprouver isolément les accès fichiers et les communications de test, autorisés puis refusés. Confirmer le résultat par un témoin indépendant du modèle. |
| Provenance et rétention | Le transcript, les archives NOA et les magasins métier ont des cycles propres. Un checkpointer et un store Python couvrent des portées différentes. [Magasins hôtes](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#persistance-ax). | M3/M5/M6. Identifier les détenteurs des copies et l’origine des données. Tester le retrait d’une donnée, puis la reprise avec un profil autorisé et un profil sans accès. Vérifier le traitement des archives selon leur politique. |
| Fidélité de la compaction | NOA peut accepter des blocs partiels en application courante alors que la reconstruction écarte le lot en erreur. La revue Python établit des points d’extension, avec fidélité à mesurer. [Durabilité et reconstruction](../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#durabilité-et-reconstruction). | M3/M5. Introduire des références synthétiques connues. Comparer les sources accessibles, les références et les affirmations avant synthèse, après synthèse et après redémarrage, y compris en cas d’erreur d’écriture. |
| Formats et événements terminaux | Les chemins Norma de flux et de réponse synchrone ne donnent pas les mêmes observations. L’intégration Python dépend du fournisseur. [Compatibilité terminale](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#side-questions) · [Télémétrie](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md#télémétrie-llm). | M3. Pour chaque format retenu, observer réponse complète, flux interrompu et flux sans marqueur terminal. Vérifier champs, statut et trace. Un épuisement du flux ou un statut de transport seul laisse la complétude ouverte. |
| Fenêtres de retry et coûts | Les voies hôtes distinguent profil, reprises et capture. Chez ARTEX, l’estimation de coût au tarif courant et l’usage enregistré ont des limites propres. [Fournisseurs hôtes](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#fournisseurs-hotes) · [Compteurs](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md#télémétrie-llm). | M3/M13. Avec un fournisseur de test, provoquer une erreur avant réponse puis une interruption après un résultat partiel. Comparer appels logiques, tentatives physiques et compteurs disponibles. Distinguer estimation et facturation, marquer les valeurs absentes. |
| Délégation et annulation des enfants | La délégation native et son montage hôte laissent ouvertes la portée de l’annulation et les écritures tardives. Deep Agents compose une délégation, dont le périmètre reste à qualifier. [Intégration Norma](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md#cycle-hote) · [Deep Agents](../../../frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md#deep-agents). | M9, si la délégation est retenue. Annuler un parent pendant un travail documentaire enfant. Observer la terminaison effective, le devenir de la réponse tardive et la réévaluation des droits avant publication d’un résultat. |

## 6. Évaluation et décisions à instruire

M3 qualifie les versions, modèles locaux, flux, formats et primitives sur
données synthétiques. M4 transforme les résultats en contrats d’incréments.
M5 à M10 portent les vérifications proches des composants. M11/M12
vérifient les droits et la restitution sur les interfaces concernées. M13
caractérise le système intégré selon les capacités annoncées.
[Roadmap Argos](../../../../ROADMAP.md).

- Distinguer les couvertures du code, des comportements prévus, du travail
  documentaire et des constats étayés. Consigner le dénominateur de chacune,
  les exclusions, les cas en erreur, inconclusifs et non mesurés. Vérifier
  résultats individuels et agrégats sur des jeux dont les nombres attendus
  sont connus. Chez ARTEX, les écarts statiques de barème, de traitement des
  invalides et de bornes de précision justifient ce contrôle.
  [Étude 11 · niveau de preuve](../11_BENCHMARKS/BENCHMARKS.md#10-niveau-de-preuve).
- Utiliser des corpus versionnés et des références indépendantes pour la
  fidélité des citations et des résumés, la classification, l’abstention et
  la vérifiabilité des preuves. Un juge LLM peut compléter des vérifications
  humaines et déterministes. Mesurer aussi la séparation des sessions et
  la confidentialité, puis la latence, les ressources et les coûts lorsque
  le protocole le permet. Conserver versions, configuration, identité des
  exécutions et conditions de comparaison. Les seuils restent à justifier
  pour chaque périmètre. [Stratégie Argos](../../../../ARCHITECTURE.md#stratégie-dévaluation).
- Garder ouvertes la topologie agentique, les versions verrouillées, les
  supports de transcript, les modalités d’isolation, de concurrence et
  de restauration, les formats pilotes et le catalogue d’outils. Deep Agents,
  MCP, la recherche vectorielle et les sources dynamiques demeurent
  conditionnels. Préserver les questions transversales et les réserves de
  preuve pour les jalons propriétaires. [Questions de conception](../../../synthesis/QUESTIONS_DE_CONCEPTION.md).

## 7. Clôture documentaire

L’étude 12 est clôturée au 19 décembre 2026 avec son [bilan d’audit](BILAN_AUDIT.md).
Elle achève la campagne documentaire ARTEX sur le corpus épinglé
([12 études sur 12](../README.md#index-des-études)). La qualification
opérationnelle relève des jalons Argos. Les résultats d’exécution et les
comparaisons de performance restent non évalués dans cette étude.

[ARTEX_DIFF](../README.md#artex_diff) fera l’objet d’un audit distinct après
le développement complet d’Argos.
