# ATROX — 05 DOUBLE_GRAPH — Bilan de consolidation terminale E

> Le §7 consigne le gel du candidat corrigé et la décision de passage à P5. Les §1–6 conservent le bilan de la remise E initiale.

**Candidat terminal pour validation indépendante.** Consolidation de A, P1-B et P2-B ; pas de publication, pas de requalification dynamique. La reprise a porté sur le delta Codex et les contrats conflictuels, non sur une nouvelle investigation générale.

## 1. Intégrité et filiation

- Candidat précédent : `ATROX_05_DOUBLE_GRAPH_CANDIDATE.zip`, SHA-256 `d98e6f26c9f098df3db2c6bba7ef1f3306339ca1e14ee2b897e89c68d5916250`. Les 7,837 enregistrements restent le préfixe exact du CSV final. Les acquis A inclus dans ce candidat (2 658 enregistrements) ne sont pas réécrits.
- P2-B joint : `ATROX_05_P2_B.zip`, SHA-256 `4275e3fa789fe57ba4065a061771ead71b9a0db00c2ac2bab3fc9b3cc07d1218` conforme à l'empreinte annoncée. Les manifestes des deux archives et leurs CRC sont contrôlés. P2-B contient 3 617 enregistrements, dont 2 240 communs strictement identiques à P1-B ; le registre P1-B est un préfixe exact du registre P2-B et son rapport est un suffixe exact du rapport P2-B. Les 1 377 ajouts P2-B sont repris tels quels, au même ordre et avec les mêmes identifiants, qualifications et filiations. Aucun conflit d'identifiant ni altération de cellule.
- Le registre final a 46 colonnes ; les relations internes sont résolues. Les fragments textuels de P2-B et du candidat D (rapport/canonique, bilan, manifestes) sont reconstituables à l'octet près depuis les lignes SOURCE de conservation ; ils ne sont pas des preuves primaires. Les fragments antérieurs sont conservés.
- Pins inchangés : ARTEX `becc47a58fa8859274a9fcd5cd9e599173f5445b`, Norma F `6f8b270a424f028cd4657b6a91dd92277b13163b`, Argos documentaire `64fc7fdf54e9a2c6b7eec73d2e068ce96f44e05d`. La résolution de l'objet tag Norma `v0.4.12` confirme F ; aucun build ni exécution de code/test externe. Pas de modification GitHub.

| Type | Candidat D | Delta natif P2-B | Consolidation E | Cumul |
|---|---:|---:|---:|---:|
| ASSERTION | 168 | 24 | 0 | 192 |
| CONNAISSANCE | 307 | 55 | 5 | 367 |
| COUVERTURE | 139 | 30 | 0 | 169 |
| LIMITE | 51 | 0 | 0 | 51 |
| PREUVE | 721 | 149 | 2 | 872 |
| RELATION | 3815 | 438 | 436 | 4689 |
| SOURCE | 1997 | 370 | 36 | 2403 |
| TRANSFERT | 639 | 311 | 0 | 950 |
| **Total** | **7837** | **1377** | **479** | **9693** |

Les 55 connaissances P2-B comprennent 26 approfondissements, 19 migrations déjà étudiées et 10 rapprochements ; elles ne sont donc pas 55 connaissances métier nouvelles indépendantes. Les 149 preuves et 24 assertions ajoutées sont conservées à leur qualification native. Les relations de consolidation ne sont pas des crédits d'appui primaires. E ajoute cinq constats bornés (y compris les inférences outbox/payload), des liens et des fragments ; seules les relectures réellement effectuées sont créditées.

## 2. Arbitrages techniques et non-régression

| Contrat | Disposition terminale |
|---|---|
| Recherche d'actifs et scope | §3.2–3.3/5.1 : la bibliothèque globale, l'appartenance, le CTE agent et le dénominateur diffèrent. R01/R02 confirmés par le writer et CTE ; provenance auto de première insertion maintenue lors d'un conflit. |
| Rattachement et hypothèses | §3.2/4.5 : attachement manuel après trigger remplace provenance courante ; validation du lot et compteur pré-écriture séparés. Payload hypothèse réécrit avec version sans CAS/RowsAffected : risque conditionnel. |
| Activité et outbox | §4.3/7.3–7.4 : retry, notice non persistée, replay et poison messages, transaction par item ≠ exactly-once inter-instance. Outbox hors manifeste et sans FK ; survie éventuelle de résidus distincte du ledger. |
| Ledger | §5.1–5.2 : fallback on en erreur, store non gardé par ce flag, artefact et ledger séparés ; absence de projection non significative. |
| Findings, retests et leçons | §6.1 : dédup consultative non unique ; single report_state best effort vs batch transactionnel (correction FIND-06), triage/version/attestation distincts, retrait daté et support actif des leçons. |
| Evidence et Traffic | §6.2–6.3 : recorder Manager → checker ID seul, mode exclusif du verrou commun (correction FIND-03), export staging et limites du snapshot, résidus et GC. |
| Projections et rapports | §7.1 : erreurs de qualité HTTP 500, erreurs de liste/count/ledger ignorées ; groupes et findings, ancêtres distincts, fenêtres client et identités persistées distinctes. |
| Runtime Norma | §6.4 : le dispatch teste AcceptsRawInput ; validateur et permissions distincts ; cap/hook/corrélation. Tag confirmé par métadonnée. Refresh one-time et CAS structurel séparés. |
| Compaction et archives | §7.2/7.4 : verrou d'instance, proposition de génération versionnée non validée ; format package 1–3/Traffic 1–2, dépendance différente en file vs commit, import collision ID sans comparaison, reprise fichiers/DB et résidus, absence de portabilité ledger/retest/outbox. |
| Migrations et oracles | §7.3/12.13 : 19 paires A/B de migration rapprochées ; 24 assertions statiques supplémentaires exposées avec leurs limites, aucune nouvelle exécution. |

Les 26 approfondissements, 19 migrations, 10 rapprochements et 24 assertions P2-B sont reliés individuellement à des contrats du candidat et à leurs sections. Les propositions de conception restent conditionnelles. Les contradictions de portée déterminantes relues au pin sont résolues dans le corps, sans supprimer les énoncés originaux : la correction du verrou evidence s'appuie sur le mode exclusif de `pg_advisory_xact_lock`, celle de report_state sur le chemin simple de `setFindingCol`, celle de raw-input sur le dispatch de Norma F, celle de version de payload sur le writer local. Les lectures ciblées ont notamment repris `db/task_scope.go`, `db/task_assets_context.go`, `db/task_assets.go`, `db/schema.sql`, `db/asset_dsl.go`, `agent/tools_insert.go`, `agent/hypothesis.go`, `db/exploration.go`, `db/activity_outbox.go`, `server/engine.go`, `server/server.go`, `server/task_llm.go`, `agent/planner.go`, `agent/coverage.go`, `db/findings.go`, `db/finding_traffic.go`, `db/finding_retests.go`, `db/lessons.go`, `evidence/store.go`, `server/finding_traffic_export.go`, `server/finding_traffic.go`, `traffic/evidence.go`, `traffic/archive.go`, `db/task_archives.go`, `db/task_archives_restore.go`, `db/tasks.go`, `server/task_archives.go`, `server/fact_input_schema.go` et Norma F `harness/tools.go`. Les autres passages P2-B gardent leur provenance de lecture Codex ; la consolidation ne prétend pas avoir relu toutes ses 149 preuves indépendamment.

## 3. Capitalisation historique

311/311 identifiants historiques correspondent exactement entre les dispositions D et P2-B. Une relation DISPOSITION par origine compare les deux qualifications et préserve conditions, motifs, limites et destination, sans réécrire les anciennes lignes.

| D | P2-B | Nombre | Conclusion |
|---|---|---:|---|
| Rapproché | Par responsabilité | 4 | Convergence documentaire, pas réexécution des preuves. |
| Rapproché | Fichier recoupé | 61 | Même identité de fichier ; pas identité de toutes assertions. |
| Rapproché | Origine résolue seule | 191 | Disposition D à sa portée, confirmation sémantique supplémentaire ND. |
| Frontière | Origine résolue seule | 55 | Responsabilité adjacente conservée. |

L'ancien DOUBLE_GRAPH et les interfaces ARCHITECTURE, COMPONENTS (Q-05/Q-17), AGENT_ARCHITECTURE (M-R-CTR, réserves), TOOLS (DEST:05/REC-05-06), NORMA_SDK/INTEGRATION (table:05) ont été rapprochés dans le candidat D et sont conservés ; la consolidation terminale précise leurs contrats pertinents sans prétendre relire ces études intégralement. P2-B donne 1 738 observations RESEARCH_FILES pour 98 identités, non un nouveau crédit de lecture. Les références d'origine plus anciennes restent des filiations, non une autorisation de changer de pin. Les 246 qualifications B d'origine seulement et la revalidation sémantique non exhaustive des preuves historiques ne sont pas promues. COV-006 conserve sa qualification historique jusqu'à validation et intégration ; pas de reclassement silencieux des registres propriétaires.

## 4. Maîtrise et réserves significatives avant publication

Les dénominateurs A et B restent séparés. A conserve sa population 118 production (55 C, 63 P), 112 tests (12 C, 97 P, 3 NA) et 19 migrations C. P2-B rapporte une union historique A P1+B P1+P2-B à 120/213 L3 C/P, 36/98 L4 C/P et 19/19 migrations L3 C/P : il s'agit des populations de B, pas d'une réévaluation ni d'une union avec tout A terminal. Onze fichiers additionnels hors population historique sont signalés par B. Les 30 lignes COUVERTURE P2-B sont conservées, aucune promotion automatique. L5 NE. La maîtrise M4 est ciblée sur les contrats propriétaires, M5 sur les populations, la preuve/version, la compaction et la portabilité à la portée des raisonnements établis.

Réserves réellement significatives pour la revue indépendante :

- **Cohérence et preuve :** revalidation d'un goal après mutation/retrait de support, sémantique de vérification, course de payload/rapport et effets hors fencing non certifiés ; les contrats divergents sont décrits, non réparés dans ARTEX.
- **Durabilité et reprise :** garanties multi-processus de flush/compaction et compensation interstores non démontrées en exécution ; portabilité des objets omis (ledger, retests, outbox) explicitement non acquise. La vérité d'une attestation et la qualité de synthèse restent ND au-delà des contrôles statiques.
- **Publication documentaire :** le contrôle indépendant de non-régression sémantique, notamment des appuis historiques non intégralement relus, reste nécessaire. Les dénominateurs des writers/consommateurs significatifs ne sont pas exhaustivement fermés. Aucune de ces limites ne justifie de refaire un inventaire général avant la revue.

## 5. Corrections connexes à proposer (non appliquées)

| Propriétaire | Mise à jour ciblée après validation |
|---|---|
| ARCHITECTURE / COMPONENTS | Séparer scopes et autorité, populations DSL/coverage/attaches, conflit de provenance, writers simples/batch et gestion d'erreur des projections ; actualiser Q-05/Q-17 et statut de 05. |
| AGENT_ARCHITECTURE | Raccorder M-R-CTR-03/05/09/10/24/25/34/35/36, claim/admission/retarget, outbox, capture, reporter et retest ; préserver limites d'autorité hôte. |
| NORMA_SDK / NORMA_SDK_INTEGRATION / DIFF | Préciser tag F confirmé, chaîne de validation RawInput/décorateurs et résultat/capture, catalogue vs compatibilité du handler ; pas de conclusion de build. |
| TOOLS | Maintenir les clauses locales validées ; clarifier REC-05-06, recherche vs scope, preuve initiale/maintien, versions et comportements simples/batch. |
| OBSERVABILITY_LIFECYCLE / MEMORY_AND_LESSONS / KNOWLEDGE_AND_SKILLS | Déclarer manifeste et omissions, file d'activité, retry, preuves et support retiré/reconfirmé ; distinguer transcript, digest et mémoire. |
| EXECUTION_AND_TRUST / BENCHMARKS / RECOMMENDATIONS | Gardes d'exécution distinctes, oracles statiques ≠ tests exécutés, populations et propositions de conception à arbitrer. |
| AUDIT_COVERAGE / registres cumulatifs | Intégrer la filiation E et les 311 dispositions comparées seulement après validation ; conserver COV-006 et les qualifications d'origine tant que non arbitrés. |

## 6. Remise

Le document maître est `DOUBLE_GRAPH.md`. Les précisions nouvelles y sont intégrées par mécanisme ; les archives de texte dans le registre servent à l'audit et ne sont pas un canonique concurrent. Le dossier contient les quatre pièces demandées. Candidat soumis à validation indépendante : aucune publication ni mutation GitHub et aucune décision ATROX irrévocable. La présente remise ne certifie pas la non-régression sémantique exhaustive ou la validité dynamique de chaque assertion.

## 7. Gel du candidat corrigé

La remise corrigée part de l’archive E identifiée par le SHA-256 `764aa9113f63351b7ecc92ec6306a796574a93c9387d58423b26f9b8cc54a97e`. Les corrections F01–F05 de l’audit de non-régression rétablissent la nuance de joignabilité, les axes de mesure, les coûts du PostgreSQL commun, les besoins documentaires d’Argos et les renvois vers les études 09, 10 et 12. Le diff du canonique comprend ces ajouts et l’actualisation du statut de validation en §9.

Le registre maître est conservé à l’octet près. Le canonique corrigé et le registre sont identifiés par leurs empreintes dans `SHA256SUMS`.

Le pilote a demandé de passer à la préparation P5 sans conduire P4-I ni P4-II. Le contrôle acquis porte sur la continuité avec le corpus historique Argos, les cinq corrections et l’intégrité du lot. La fidélité sémantique des apports A/B reste sans verdict indépendant. Les réserves techniques de la consolidation et le niveau L5 NE restent applicables.
