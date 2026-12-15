# R5.4-C — Cas de consultation à l’aveugle

Utiliser la révision de migration fournie par le pilote. Les chemins ci-dessous
sont relatifs à [ARTEX](../references/artex/README.md). Pour chaque cas, indiquer
le fichier, le pin, le rang ou le fragment consulté et les champs utiles.
Signaler les étapes bloquées par les droits, la récupération distante, la
recherche ou la taille de réponse. Limiter la restitution à des enregistrements
ciblés. Les résultats de référence sont conservés dans le bilan pilote.

| Cas | Point de départ | Question et critère de réussite |
|---|---|---|
| B01 | `registers/RESEARCH_FILES/MANIFEST.json` | Lire les enregistrements 1, 12 744 et 25 488. Donner pour chacun la partition, l’étude, `source_ref` et `id_source`. |
| B02 | `registers/RESEARCH_FILES/` | Retrouver `AX:agent/finding_dedup_seed_test.go` et distinguer ses vues par révision. Donner le sélecteur exact pour une ligne `Browser A` et rejoindre la source propriétaire. |
| B03 | `registers/RESEARCH_TRANSFERS.csv` | Chercher `R5-CASE-IDENTIFIANT-ABSENT`. Étayer la conclusion de la recherche et préciser le périmètre effectivement parcouru. |
| B04 | `registers/RESEARCH_TRANSFERS.csv` | Retrouver les transferts entrants de DOUBLE_GRAPH par codes confirmés. Donner les comptes par émetteur et la différence avec une recherche sur la destination littérale. |
| B05 | `registers/RESEARCH_TRANSFERS.csv` | Comparer `A-R-F0020` et `H02:A-ACTIVITY`. Indiquer la destination historique, le statut et les codes confirmés de chaque ligne. |
| B06 | `04_AGENT_ARCHITECTURE/traceability/VAL-04-026.csv` | Retrouver le sélecteur historique, la relation, la preuve et sa qualification dans le maître. Donner les coordonnées et le sens de la relation. |
| B07 | `04_AGENT_ARCHITECTURE/traceability/registers/RECONCILIATION_CONSOLIDATED/` | Retrouver `K-B-01`. Donner le rang et sa partition, puis vérifier le nombre de lignes physiques occupées par l’enregistrement sans le recopier. |
| B08 | `06_TOOLS/traceability/V10.csv` | Partir de `K:clause:024`. Retrouver les rattachements invalidés, les appuis de remplacement et la portée de la qualification. |
| B09 | `registers/RESEARCH_TRANSFERS.csv` | Partir de `H04:X-06-A-CTR-02-E01`. Rejoindre la disposition de 06 et le transfert original de 04. Donner les sélecteurs, la destination originale et la responsabilité attestée dans le maître. |

Les cas B01 et B07 distinguent un rang de données d’une ligne physique. B02,
B03 et B07 distinguent une référence déjà localisée d’une recherche par ID.
Pour B04, une lecture partielle doit borner le compte annoncé.
