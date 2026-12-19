# Bilan d’audit 10 — Observabilité et cycle de vie

Audit documentaire statique du [canonique](../OBSERVABILITY_LIFECYCLE.md) sur ARTEX `becc47a58fa8859274a9fcd5cd9e599173f5445b` et Norma `6f8b270a424f028cd4657b6a91dd92277b13163b`. La comparaison documentaire prend pour base Argos `71317641fc689bf79a28f57e1f2239cd8f319baa`. Les sources externes ont été consultées via l’intégration GitHub en lecture seule.

## Couverture

Les arbres complets retournés pour les deux pins comptent respectivement 1 251 et 232 blobs, hors entrées de type arbre. **L1 C pour ces deux inventaires**, qui servent au repérage. La revue a ouvert 88 chemins ARTEX, dont 31 fichiers de test, et 5 chemins Norma. Une ouverture compte un chemin rendu accessible. La lecture sémantique et les assertions retenues sont décrites ci-dessous. Le nombre exhaustif de chemins pertinents pour les parcours transversaux est ND.

| Population | Unités bornées et résultat |
| --- | --- |
| Journaux et activité | L2/L3 P sur le branchement du sink, les trois lecteurs de journaux, le chemin d’émission et de rejeu des activités, et le verrou de publication. Les producteurs des routes et les branches critiques ont été rapprochés. Couverture exhaustive de tous les producteurs d’activité et clients ND. |
| Télémétrie | L2/L3 P sur deux points de montage, deux modes d’appel, trois écritures, l’agrégation de contexte et le coût par profil. L’instrumentation de chaque transport et de chaque profil n’est pas inventoriée. |
| Preuve et rapport | L2/L3 P sur l’installation, la liaison, la lecture, l’export, la concurrence de version et la collecte. Le contrôle de provenance métier est raccordé à sa source et aux études voisines. Les APIs de rapports hors de la filière examinée ne sont pas dénombrées. |
| Archivage | L2/L3 C pour la liste de 22 sélections SQL du snapshot, les trois formats de paquet admis et les deux branches de stockage de tâche. L2/L3 P pour les variantes de schéma historique, le remappage et les points d’échec inter-magasins détaillés. |
| Reprise | L3 P sur le worker, les trois reprises de staging local, le journal objet, la reprise de staging du trafic et le court-circuit de restauration après commit. Les états de la fixture à 14 phases bornent une population L4 distincte de l’ensemble des points d’interruption. |
| Conservation et sauvegarde | L2/L3 P sur la suppression active et froide, les clés de rattachement, le GC des preuves, le script de sauvegarde et les limites des copies NOA et Lessons. Les purges globales hors de ces parcours et l’inventaire exhaustif des copies sensibles restent hors couverture. |

## Assertions et limites

L4 P à portée des cas ci-dessous. Les assertions sont lues dans les sources, avec PostgreSQL, un magasin de trafic de test ou un serveur objet simulé selon le cas. La définition CI prévoit PostgreSQL 16 et une suite Go sérialisée. La sélection sous détecteur de courses couvre notamment `archivestore`, `db` et `evidence`, avec une liste explicite de packages. Aucune exécution ni aucun résultat de CI attribué au pin dans cet audit. **L5 NE.** [Définition de CI][ci]

| Cas statique | Assertions effectivement relevées et borne |
| --- | --- |
| Journal et activité | Le test du sink observe la fermeture concurrente sans panique dans son scénario. Les tests de parsing vérifient le niveau et le tag. L’outbox teste la conservation du détail, le rejeu unique dans la fixture et l’abandon d’une ligne bloquée. La pagination d’activité exerce la sélection par session. Ces cas ne garantissent pas la complétude sous saturation ou sous accès concurrent des consommateurs de l’outbox. [Sink][sink-test] · [Parsing][parse-test] · [Outbox][outbox-test] · [Pagination][activity-test] |
| Télémétrie | La fixture compare les tailles et les modes de frontière, teste l’activation et vérifie trois écritures de contexte (flux réussi, synchrone réussi, flux en erreur), sans lignes de capture ni contenu de requête dans la table. Le test d’écho vérifie le comptage unique et le test de coût distingue les tarifs entrée fraîche, cache et sortie. Ces fixtures ne chiffrent pas le coût de collecte en production. [Mesure et activation][context-test] · [Écho][echo-test] · [Coût][cost-test] |
| Preuves et rapport | Les essais inspectés vérifient notamment le partage des snapshots, la conservation des octets, le rejet des versions périmées, l’absence d’écriture SQL partielle pour les erreurs provoquées, la collecte après grâce et l’exclusion de la collecte pendant la restauration. Le test v3 vérifie la disponibilité de la preuve restaurée et le retry de restauration après un échec injecté. Le ZIP et l’API permettent la relecture des pièces après retrait de la source dans la fixture. [Store][evidence-test] · [API, export et archive v3][evidence-api-test] |
| Paquet, SQL et trafic | Les essais de paquet distinguent les fichiers restaurables, le refus des chemins non admis et la reprise de déplacements. Le round trip SQL vérifie les associations restaurées et les variantes héritées. La fixture de trafic vérifie que l’échange actif prévaut, la compensation ou finalisation du staging autour du commit PostgreSQL et les deux formats de provenance. [Paquet][package-test] · [SQL][db-test] · [Trafic][traffic-test] |
| Interruption et stockage objet | Les 14 phases déclarées de la fixture de stockage distant construisent des états intermédiaires, puis passent par les résolveurs de démarrage. Le contrôle porte sur les octets du workspace attendu, l’absence des copies locales temporaires, la présence attendue de l’objet et, dans les branches concernées, le marqueur de restauration. Une seconde passe s’exécute pour chaque phase. Deux autres cas injectent un conflit de rollback ou un échec de nettoyage et vérifient la conservation du journal et la reprise. Un test dédié observe l’échec du job et la conservation des sources quand l’upload panique. Les tests objet ciblent aussi relecture interrompue, contrôle du chiffrement et abandon multipart. Les états et erreurs sont simulés par fixtures, avec portée distincte d’un redémarrage matériel et d’un bucket réel. [Phases et assertions][interrupt-test] · [Deux obstructions][obstruction-test] · [Panique][panic-test] · [Objet][s3-test] |
| Suppression active | Le test concurrent vérifie l’usage du verrou de transaction lors de la sélection des hôtes. Le Manager restaure les fichiers et le trafic après l’échec SQL injecté. Le test API vérifie la restitution de l’avertissement de nettoyage après commit. [Verrou][delete-db-test] · [Manager][delete-manager-test] · [API][delete-api-test] |

## Rapprochement documentaire

- Dans la [revue V1 archivée][historique], les clauses ARTEX relatives aux journaux, aux preuves, à la mesure LLM, aux copies sensibles, aux archives, aux interruptions et à la rétention ont été reprises dans les parcours documentés. Les décisions, chiffres, propositions de coût et procédures propres à Argos V1 sont consultables à leur emplacement historique. Le volet de benchmark d’ARTEX est suivi en étude 11.
- La formule historique « paquet vérifié » recouvrait deux frontières. Le chemin local calcule l’empreinte à l’écriture, avec vérification à la lecture quand une empreinte est fournie. Le chemin S3 vérifie par relecture avant le commit d’archive. La fixture de coupures étaye les branches explicites, sans établir la durabilité matérielle. [Écriture et extraction][package-src] · [S3][s3-src]
- L’[intégration de Norma](../../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md) porte les callbacks et contrats hôtes. L’étude 10 complète la comptabilité et la projection des enregistrements à froid. Le [Double Graph](../../05_DOUBLE_GRAPH/DOUBLE_GRAPH.md) reste la référence d’identité et de provenance des objets métier.
- L’[étude 08](../../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#portée-du-paquet-de-tâche) portait la question du cycle des transcripts et des Lessons. Les sélections d’archive, la cascade des segments et la lecture de provenance sans jointure au constat précisent la survie des métadonnées sur l’installation source. La restauration autonome de NOA par le seul paquet reste hors du contrat constaté.
- L’[étude 09](../../09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md#transcripts-et-archives) porte l’autorité d’accès. L’étude 10 établit les classes effectivement déplacées, vérifiées et retirées, ainsi que l’effet des échecs entre supports. Les réserves de prévention de divulgation et d’effacement complet des copies persistent.

## Contrôles de remise

Le diff a été relu avec la version de départ et les raccordements voisins. Les destinations locales nouvelles, le sommaire numéroté et les renvois vers le canonique ont été contrôlés. Les 113 références primaires des deux documents ont été rapprochées des chemins et localisateurs lus aux révisions épinglées. Les renvois C.2 de Strix et Hermes passent par l’ancre conservée dans le canonique, qui donne accès au passage historique épinglé. Le contrôle `git diff --check` passe.

## Conclusion

Clôture documentaire statique sur les parcours et variantes établis. La portée n’établit ni la complétude des journaux, ni une restauration autonome de l’installation, ni la cohérence générale en cas de panne matérielle ou d’issue de commit ambiguë. La restauration inter-magasins et la conservation restent des contrats conditionnels aux autorités et copies décrites. Les performances, les backends réels et la récupération après coupure physique restent à qualifier.

[ci]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/.github/workflows/ci.yml#L55-L116
[sink-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/logsink_test.go#L9-L23
[parse-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/logsink_parse_test.go#L6-L43
[outbox-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/activity_outbox_test.go#L5-L99
[activity-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/activity_page_test.go#L8-L128
[context-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/context_telemetry_test.go#L55-L382
[echo-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/usage_echo_test.go#L74-L118
[cost-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/llm_usage_cost_test.go#L42-L126
[evidence-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go#L82-L353
[evidence-api-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic_test.go#L149-L370
[package-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package_test.go#L16-L276
[db-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_test.go#L101-L364
[traffic-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/archive_test.go#L15-L451
[interrupt-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_interrupt_test.go#L22-L229
[obstruction-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_interrupt_test.go#L306-L403
[panic-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_panic_test.go#L26-L131
[s3-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/archivestore/s3_test.go#L154-L420
[delete-db-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_delete_concurrency_test.go#L12-L210
[delete-manager-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager_delete_files_test.go#L224-L331
[delete-api-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_delete_barrier_test.go#L349-L365
[package-src]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L577-L775
[s3-src]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/archivestore/s3.go#L162-L372
[historique]: https://github.com/JN13012/argos/blob/71317641fc689bf79a28f57e1f2239cd8f319baa/docs/research/references/artex/10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md
