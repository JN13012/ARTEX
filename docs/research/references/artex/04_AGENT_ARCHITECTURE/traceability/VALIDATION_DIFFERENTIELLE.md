# **Étude 04 — Validation différentielle finale**

**Contrôle d’intégrité : conforme.**

| Entrée                                  | SHA-256  |
| --------------------------------------- | -------- |
| Archive corrective                      | Conforme |
| AGENT_ARCHITECTURE.md corrigé           | Conforme |
| RECONCILIATION_CONSOLIDATED.csv corrigé | Conforme |
| VALIDATION.md de référence              | Conforme |

Les quatre empreintes correspondent aux références attendues. Les contrôles structurels déjà validés par le pilote ne sont pas recommencés.

## **1. Disposition des 26 corrections**

| Identifiant | Contrat vérifié                            | Disposition                       |
| ----------- | ------------------------------------------ | --------------------------------- |
| VAL-04-001  | Démarrage et premier réveil                | Conforme                          |
| VAL-04-002  | Quiet mode et heartbeat                    | Conforme                          |
| VAL-04-003  | Durée Worker et plafond seed               | Conforme                          |
| VAL-04-004  | Frontier, dépendances et claim             | Conforme                          |
| VAL-04-005  | Prédicat d'admission budgétaire            | Conforme                          |
| VAL-04-006  | Budget effectif par intent                 | Conforme                          |
| VAL-04-007  | Scheduler et politiques de fusion          | Conforme                          |
| VAL-04-008  | Création et héritage                       | Partiellement conforme            |
| VAL-04-009  | Recevabilité des preuves de goals          | Partiellement conforme            |
| VAL-04-010  | Claims, fencing et automate                | Conforme                          |
| VAL-04-011  | Règlement terminal et revival              | Conforme                          |
| VAL-04-012  | Composition des rôles et catalogue         | Conforme                          |
| VAL-04-013  | Judge, Triage et Compactor                 | Conforme                          |
| VAL-04-014  | Intervention opérateur et confidentialité  | Conforme                          |
| VAL-04-015  | Questions latérales et mémoire             | Conforme                          |
| VAL-04-016  | Reporter et Retester                       | Conforme                          |
| VAL-04-017  | Archives et restauration                   | Conforme                          |
| VAL-04-018  | Réouverture de goals et contrôle d'intents | Conforme                          |
| VAL-04-019  | Readiness, rotation et engagement LLM      | Conforme                          |
| VAL-04-020  | Décomposition et mutations par lot         | Conforme                          |
| VAL-04-021  | Watermarks et déclenchements               | Conforme                          |
| VAL-04-022  | Démarrage et arrêt du processus            | Conforme                          |
| VAL-04-023  | Contraintes, retarget, preset et triage    | Conforme                          |
| VAL-04-024  | NOA et télémétrie                          | Conforme                          |
| VAL-04-025  | Références et diagrammes                   | Partiellement conforme            |
| VAL-04-026  | Emplacement du registre                    | Condition de publication restante |

# **22/26**

Corrections intégralement conformes

22 conformes

3 partielles

1 condition matérielle

Les 26 corrections ont effectivement été traitées. Aucune n'est entièrement absente.

## **2. Écarts résiduels**

### **VAL-04-008 — Précisions mineures**

**Section concernée :** §2.1, ligne 89 et §3.1, ligne 212.

Le filtre lexical HTTP et son asymétrie avec `spawn_task` sont correctement restitués. Toutefois, le marqueur littéral `[targetless]` n'est pas nommé.

La transmission des règles de blocage à une tâche enfant gagnerait également à préciser sa condition : scope appelant activé et identité de tâche appelante valide.

**Preuves :** [goal_gate.go:29–42](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goal_gate.go?utm_source=chatgpt.com#L29-L42) · [orchestration.go:340–358](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go?utm_source=chatgpt.com#L340-L358).

**Gravité : mineure, non bloquante isolément.**

### **VAL-04-009 — Valeurs littérales de provenance incorrectes**

**Section concernée :** §2.1, ligne 97.

Le document restitue correctement le mécanisme de validation, mais emploie deux valeurs de provenance incorrectes.

| Valeur documentée | Valeur exacte du code |
| ----------------- | --------------------- |
| `recorded`        | `recorded_activity`   |
| `operator`        | `operator_input`      |

Les associations admissibles entre provenance et source doivent donc être :

| Provenance          | Source           |
| ------------------- | ---------------- |
| `recorded_activity` | `tool_output`    |
| `operator_input`    | `operator_input` |

**Preuve :** [agent/tools.go:1904–1912](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go?utm_source=chatgpt.com#L1904-L1912).

Cette imprécision provient également de ma formulation initiale dans VALIDATION.md, qui utilisait des raccourcis terminologiques. Le consolidateur les a repris comme valeurs littérales.

**Gravité : bloquante avant publication**, car de futurs agents IA pourraient réutiliser ces valeurs comme un contrat exact.

### **VAL-04-025 — Références ponctuelles à ajuster**

Les principaux rattachements erronés identifiés lors de la validation précédente ont été corrigés. Deux références restent matériellement inadaptées.

| Ligne                                                   | Référence actuelle         | Référence correcte                                                                                                                                           |
| ------------------------------------------------------- | -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| 103 — Contrôle de couverture de `goal_met`              | `agent/tools.go:1548–1647` | [agent/tools.go:1689–1717](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go?utm_source=chatgpt.com#L1689-L1717) |
| 243 — Réservation et abandon d'attente de `ControlWork` | `server/engine.go:614–703` | [server/engine.go:496–555](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go?utm_source=chatgpt.com#L496-L555) |

La référence `engine.go:614–703` reste pertinente pour les hooks de steering et de continuation de la ligne 245.

Les deux diagrammes corrigés sont conformes à leur périmètre.

**Gravité : mineure.** Les mécanismes décrits sont exacts ; ce sont les rattachements documentaires qui doivent être ajustés.

## **3. Conservation des acquis historiques**

### **§6.5 — Ancien AGENT_ARCHITECTURE.md d'Argos V2**

Validé

La comparaison avec les neuf sections du [document V2 épinglé](https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/AGENT_ARCHITECTURE.md?utm_source=chatgpt.com) confirme la conservation des connaissances significatives.

Les responsabilités des rôles, la séparation Engine/SDK, les frontières de confiance, les limites de qualification et les questions de conception sont reprises ou approfondies.

L'ajout des critères de comparaison entre agent unique, rôles spécialisés et frameworks génériques est pertinent. Aucun choix architectural prématuré n'est introduit.

### **§6.6 — Acquis historiques Argos V1**

Validé

| Document historique        | Disposition validée                   |
| -------------------------- | ------------------------------------- |
| ARCHITECTURE.md            | Mutualisation pertinente              |
| COMPONENTS.md              | Conservation et approfondissement     |
| OBSERVABILITY_LIFECYCLE.md | Conservation et transfert justifié    |
| EXECUTION_AND_TRUST.md     | Conservation et approfondissement     |
| RECOMMENDATIONS.md         | Mutualisation historique et transfert |

L'arbre Git épinglé de V1 confirme également l'absence d'un document autonome `AGENT_ARCHITECTURE.md` à cette révision.

Les décisions historiques de V1 ne sont pas présentées comme des décisions applicables à V2.

**Aucune perte significative identifiée dans cette comparaison documentaire ciblée.**

## **4. Absence de régression majeure**

Les réserves précédemment validées sont maintenues :

| Réserve                              | État      |
| ------------------------------------ | --------- |
| D-025 et divergence des échéances    | Conservée |
| Atomicité des mutations de goals     | Conservée |
| Écrivains terminaux concurrents      | Conservée |
| Fencing et effets tardifs            | Conservée |
| Invalidation des caches LLM          | Conservée |
| Compactor et drainage                | Conservée |
| Scheduler et Outbox                  | Conservée |
| Restauration et rollback interstores | Conservée |
| Confidentialité et révocation        | Conservée |
| ED-002                               | Conservée |

Les qualifications statiques n'ont pas été transformées en garanties opérationnelles.

## **5. Couverture**

Les compteurs validés par le pilote restent inchangés.

| Niveau | Couverture  |
| ------ | ----------- |
| L1     | 1 251/1 251 |
| L2     | 144/338     |
| L3     | 134/338     |
| L4     | 160/496     |
| L5     | NE          |

## **6. Verdict final**

Favorable sous réserve d'errata ponctuels

**Je ne recommande aucune nouvelle phase d'audit ou de consolidation générale.**

La validation différentielle est achevée. Les travaux techniques de fond sont suffisants pour clôturer l'étude 04 après application des derniers errata.

Le pilote doit uniquement :

1. Appliquer les précisions de VAL-04-008.
2. Corriger les deux valeurs de provenance de VAL-04-009.
3. Ajuster les deux références de VAL-04-025.
4. Valider l'emplacement définitif du registre pour VAL-04-026.
5. Recalculer les empreintes des livrables modifiés.

La conformité documentaire de VAL-04-026 est acquise. Seule sa mise en œuvre matérielle reste à décider.

**Après ces corrections ponctuelles, je considère AGENT_ARCHITECTURE.md apte à publication comme référence technique autonome pour les futurs agents IA d'Argos V2.**

Aucun nouveau fichier créé, aucun dépôt modifié, aucun crédit supplémentaire attribué et aucune exécution de corpus externe.