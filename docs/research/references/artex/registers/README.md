# Registres transversaux ARTEX

Les registres de ce dossier couvrent plusieurs études. Le
[catalogue](RESEARCH_SOURCES.csv) relie chaque source à son emplacement Git ou
historique. Les registres maîtres, validations et preuves restent sous
`<étude>/traceability/`. Les références et les conditions d’usage se trouvent
dans l’[index ARTEX](../README.md#consultation-des-études-et-registres).

## Schémas et responsabilités

| Registre | Unité et sélecteurs |
|---|---|
| [RESEARCH_FILES](RESEARCH_FILES/MANIFEST.json) | Observation d’une source et d’une vue. `depot,commit,chemin,blob` servent au rapprochement. L’identité de l’observation inclut aussi sa source, son sélecteur et sa vue. Pour Browser Norma, associer `unite_id` à la révision. |
| [RESEARCH_TRANSFERS](RESEARCH_TRANSFERS.csv) | Origine documentaire, transfert émis, disposition associée ou reprise. `etude` désigne l’émetteur historique. `source_ref,id_source` désignent l’enregistrement de cette disposition. `id_origine` désigne l’unité reprise lorsqu’elle est documentée. |
| [RESEARCH_SOURCES](RESEARCH_SOURCES.csv) | Identité stable `source_ref`, propriétaire, rôle, origine, membre et empreintes, schéma de sélection, représentation et chemin courant relatif à ARTEX. `representation_sha256` porte sur le fichier reconstitué lorsque le registre est partitionné. |

Pour une entrée `role=git`, le couple `historical_path` et `pinned_ref`
définit l’identité binaire du document historique. Pour une représentation
`exact`, les empreintes déclarées portent sur les octets de ce document
épinglé. `current_ref` indique où consulter le document courant, sans
garantie d’identité binaire avec la source historique. Une différence
d’empreinte entre le canonique courant et la source historique ne démontre
pas une corruption.

Dans les deux index, `instantane_origine` est le SHA-256 du CSV d’origine et
`rang_index_origine` son rang de données à partir de 1. `source_ref` remplace le
localisateur machine et pointe vers le catalogue. Le sélecteur `rank` désigne un
rang dans le registre source. Les références du type
`chemin?champ=valeur` donnent un fichier et un filtre, avec des valeurs
encodées comme paramètres d’URL. Les ancres `#` désignent des repères Markdown.

`destination`, `statut_destination`, `responsabilite`, qualifications et cellules
vides gardent leur portée d’origine. `codes_destination_confirmes` représente
les codes validés par grammaire ou alias, séparés par des barres obliques. Les
formulations en prose gardent leur disposition et restent à lire à leur portée.
Les références de responsabilité pointent vers des lignes ou ancres attestées.
Les transferts 04, par exemple, ont une destination explicite `T-NN` dans le
maître. Une responsabilité d’arrivée non établie laisse son champ vide.
Les 104 H02 et 321 H04 gardent les deux côtés de leur filiation.

Les états C, P, NE et NA, les dénominateurs et les portées L1–L5 relèvent des
unités d’origine. Une preuve, une observation, une assertion et un résultat
exécuté portent des qualifications distinctes.

Interpréter les relations historiques du maître avec les dispositions
correctives et le canonique propriétaire. L’[extrait V10](../06_TOOLS/traceability/V10.csv)
conserve ainsi les relations invalidées et leurs dispositions à côté des
appuis de la [clause corrigée](../06_TOOLS/TOOLS.md#clause-024).

## Consultation et intégrité

Commencer avec le catalogue, le manifeste ou le canonique propriétaire. Utiliser
le rang lorsqu’il est connu. Une plage du manifeste compte des **enregistrements
CSV de données**, en excluant l’en-tête. Une cellule multiligne occupe plusieurs
lignes physiques. Une recherche par ID peut parcourir plusieurs partitions.
Les manifestes donnent l’ordre, les empreintes, le schéma et les plages.

Le pilote a validé les [neuf parcours Browser de R5.4-C](https://github.com/JN13012/argos/blob/64fc7fdf54e9a2c6b7eec73d2e068ce96f44e05d/docs/research/methodology/R5_4_CAS_BROWSER.md)
sur la révision publiée. Un traitement programmatique distant peut parcourir
toutes les partitions d’un registre épinglé, si l’accès à leur contenu est
disponible. Restituer seulement les enregistrements et les comptes utiles au
contexte conversationnel. Une recherche GitHub indexée sans résultat ne
démontre pas l’absence d’un identifiant. Pour établir une absence, vérifier
le sélecteur exact sur toutes les partitions pertinentes et indiquer celles
qui restent inaccessibles ou non lues.

La commande locale `lookup` donne un aperçu borné à 300 caractères par
champ. Pour restituer un champ complet, lire l’enregistrement CSV à sa
coordonnée source.

Chaque partition répète l’en-tête d’origine. La reconstruction garde le premier
en-tête, enlève celui des partitions suivantes et conserve leurs octets dans
l’ordre. Les registres de plus de 8 000 000 octets visent des partitions de
6 000 000 octets. La dernière peut être plus courte. Le partitionnement validé
conserve les enregistrements complets, sans troncature. Lors d’un ajout en fin
d’index, les frontières des partitions fermées sont conservées.

Les références portables `work:`, `historical-downloads:` et
`fixture-checkout:` identifient les racines locales des copies sources.
Le catalogue et les manifestes distinguent l’original du dérivé. Les
coordonnées historiques exactes restent dans les originaux autorisés.
La revue porte sur les remises documentaires épinglées et les transformations
du lot. Les contrôles lexicaux du générateur détectent des motifs connus.
La revue d’admissibilité est nécessaire pour toute nouvelle remise.

## Maintenance

Depuis la racine d’Argos, avec Python standard. `<espace>` est le répertoire
contenant `argos-research/` et les archives de référence. `<sortie>` est un
répertoire de préparation. `verify` compare le lot recalculé au dépôt par
défaut. Les sorties de consultation sont bornées.

```bash
additions=docs/research/references/artex/05_DOUBLE_GRAPH/traceability/REGISTER_ADDITIONS.json
python3 -B scripts/research/research_registers.py build --workspace <espace> --additions "$additions" --dry-run
python3 -B scripts/research/research_registers.py build --workspace <espace> --additions "$additions" --output <sortie> --report <bilan.json>
python3 -B scripts/research/research_registers.py verify --workspace <espace> --additions "$additions"
python3 -B scripts/research/research_registers.py reconstruct docs/research/references/artex/registers/RESEARCH_FILES
python3 -B scripts/research/research_registers.py lookup docs/research/references/artex/registers/RESEARCH_TRANSFERS.csv --destination 05 --fields id_source,destination,statut_destination --limit 4
python3 -B -m unittest discover -s scripts/research
```

Le [fichier de référence](../../../../../scripts/research/r5_4.json) fixe les
schémas et empreintes admis au départ. Pour une clôture ultérieure, `--additions`
accepte un JSON revu portant `entries`, `containers` et `index_additions`.
Déclarer les registres propriétaires dans `entries` selon le même contrat que
les entrées `register` du fichier de référence. Déclarer les archives et leurs
SHA-256 dans `containers`. Fournir dans `index_additions` des exports de
contribution au schéma historique exact des deux index, avec les clés
`ref, registry, path, sha256, bytes, records`. `registry` prend le nom
logique `RESEARCH_FILES` ou `RESEARCH_TRANSFERS`. La colonne historique
`source` accepte la référence déclarée dans le catalogue. Le générateur
préserve les lignes historiques, vérifie les jointures et ajoute les
observations inédites en fin d’index. Une remise brute de schéma nouveau
demande un adaptateur validé. La revue de l’export s’effectue avant
l’intégration de la clôture, selon les [contrôles de publication](../../../README.md#publier-et-clôturer).

Le lot courant inclut le [registre et les contributions du 05](../05_DOUBLE_GRAPH/traceability/README.md).
Le descripteur du 05 est requis pour comparer le lot courant au dépôt.

Comparer le bilan différentiel, contrôler les références, puis intégrer
seulement les fichiers revus de la sortie dans leur emplacement ARTEX.
Les outils locaux préservent les originaux et la publication reste une
opération distincte. Un archivage après l’étude 12 pourra conserver
les chemins épinglés, les manifestes et la possibilité de reconstruction.
