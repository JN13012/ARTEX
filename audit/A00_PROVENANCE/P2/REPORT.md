# A00 — P2 — Validation différentielle finale

**Verdict final A00 — PASS.** Les 2 187 fichiers de référence sont présents sous `ATROX/` sur disque, dans l’index et dans le commit publié. Les quatre vues ont les mêmes chemins relatifs, les mêmes octets et les mêmes modes Git. Les deux réserves techniques de P1 sont levées.

## 1. Références et périmètre

| Vue | Référence |
|---|---|
| ARTEX amont | [`95c5cea79bcfecdaf46328d8a84e78f73ba9bf49`](https://github.com/BaaRai/ARTEX/commit/95c5cea79bcfecdaf46328d8a84e78f73ba9bf49), arbre racine `7355eaaff01d1e31f79383cf7a91441fdcb0db61) |
| Disque ATROX | `/home/cyber/work/ATROX/ATROX/` |
| Index local | Stage 0 sous `ATROX/`, branche `feat/norma-faithful-baseline`. HEAD `beac5703c58b0da59af3564edc4eaddf52f7d96b) |
| Commit publié | [`beac5703c58b0da59af3564edc4eaddf52f7d96b`](https://github.com/JN13012/ATROX/commit/beac5703c58b0da59af3564edc4eaddf52f7d96b), 20 décembre 2026 à 09:13:00 UTC, arbre racine `80830def35437c63dac779403f1ae83d166f97f9) |

Le sous-arbre `ATROX/` du commit publié porte exactement l’identifiant de l’arbre racine ARTEX. Le commit local et le commit obtenu par le connecteur GitHub ont le même identifiant et le même arbre racine. Le périmètre est celui de [P1](../P1/SCOPE.md). Le SDK et les composants préexistants restent hors comparaison.

## 2. Contrôles effectués

1. **Référence ARTEX**. Vérification du manifeste SHA-256 de P1, réutilisation de son inventaire, de l’arbre GitHub non tronqué, de l’archive épinglée et des deux blobs bruts complémentaires. La racine a été reconstruite à partir de la sérialisation des entrées Git. L’empreinte de l’archive réutilisée est `e8c4cc72da091b1c1a1b13bad074204fbc169ca711b6066ac4f7b50c57ea3821`.
2. **Publication**. Vérification des objets commit et tree par le connecteur GitHub en lecture seule. L’arbre récursif publié compte 2 776 entrées hors racine et n’est pas tronqué. Sa racine et ses sous-arbres ont été reconstruits. Les octets de la vue publiée ont été acquis indépendamment dans l’[archive GitHub du commit ATROX](https://codeload.github.com/JN13012/ATROX/tar.gz/beac5703c58b0da59af3564edc4eaddf52f7d96b), SHA-256 `23bf7dc979b07ebba983c07cc327b797c6ee28967fd12d2fa54cf77f49b404d3`. Pour les deux exceptions d’export, les blobs bruts ATROX ont aussi été obtenus séparément via GitHub.
3. **Comparaison**. Chaque archive a été lue en mémoire, avec contrôle du commentaire PAX, de la taille et de l’identifiant Git de chaque blob retenu. Les vues locales ont été lues par `lstat` et ouverture sans suivi des liens pour le disque, puis par `git ls-files --stage -z` et `git cat-file --batch` pour l’index. La jointure retire seulement le préfixe local `ATROX/`. Les quatre SHA-256 ont été calculés sur les octets de chaque vue, avec comparaison brute et contrôle des modes.
4. **Régression et clôture**. L’inventaire P1 a été rapproché ligne par ligne. `git diff-tree --no-commit-id --name-status -r -M100%` entre le parent `355d626d69ba02f38b40cc5c238ea44e3fae8487` et le commit attendu a servi à constater les corrections. Le relevé du dépôt a été répété après production des livrables P2. Outils locaux principaux, Git 2.53.0 et Python 3.14.4.

Les deux archives convertissent `start.bat` en 42 CRLF et excluent le fichier marqué `export-ignore` documenté en P1. Les deux blobs bruts récupérés pour chaque dépôt ont été utilisés dans la comparaison des états Git. Les quatre vues de `start.bat` contiennent les mêmes 42 LF. La conversion d’export a été vérifiée séparément.

## 3. Résultats

| Contrôle | Résultat |
|---|---:|
| Chemins de référence contrôlés | 2 187 / 2 187 (100 %) |
| Fichiers identiques dans les quatre vues, octets et modes Git | 2 187 |
| Fichiers modifiés, manquants ou supplémentaires | 0 / 0 / 0 |
| Modes identiques | 2 141 fichiers `100644`, 46 fichiers `100755` |
| Répertoires relatifs vérifiés sur le disque | 208 |
| Corrections du commit ATROX | 2 186 renommages `R100` de `argos/` vers `ATROX/`, 1 ajout `ATROX/.env.example` |
| Entrées résiduelles au préfixe structurel `argos/` | 0 dans le disque, l’index et l’arbre publié |
| Licences et attributions conservées | Les 10 pièces relevées en P1 et l’ensemble des mentions intégrées, par égalité des octets |

Les références textuelles et les imports éventuels à l’ancien nom sont hors du contrôle de structure. Les chemins historiques présents dans le parent du commit restent visibles dans l’historique Git.

### Modèle d’environnement

`.env.example` correspond au fichier ARTEX dans les quatre vues. Il fait 17 019 octets, en mode `100644`, de SHA-256 `e854da71922980a20d9997eb7f75c718c79b16b7b98d318b9e34cf2cc5f84d1c`. L’examen statique des 285 lignes, dont 16 affectations actives et 57 exemples commentés reconnus, n’a identifié aucun secret réel. Les champs sensibles sont vides, portent une valeur explicitement destinée à être remplacée ou figurent dans des exemples d’en-têtes commentés. Le balayage a couvert les marqueurs de clé privée, les formats usuels de jetons fournisseurs, les JWT, les URL avec identifiants, les Bearer compacts et les chaînes opaques mixtes dans les valeurs ou commentaires. Ce contrôle n’a fait appel à aucun service de validation d’identifiants. Il qualifie le modèle d’environnement, les autres fichiers étant couverts par la comparaison d’intégrité.

Les détails par fichier figurent dans [DIFFERENTIAL.csv](DIFFERENTIAL.csv) et [COVERAGE.csv](COVERAGE.csv). Les 2 187 fichiers ont atteint D3 ou D4 au sens de P1.

## 4. Limites historiques et clôture

P2 démontre l’identité avec la révision épinglée et la publication de la copie corrigée. Le canal, les commandes et l’instant exact de la copie initiale restent non attestés. La vérification historique de P1 portait sur les références locales examinées et un échantillon de l’ascendance distante. Les droits et la chaîne de création antérieurs à ARTEX pour certains actifs tiers restent en dehors de la preuve. [Provenance P1](../P1/PROVENANCE.md).

Le manifeste de P1 et ses pièces ont été revérifiés. Les relevés avant et après P2 concordent pour HEAD, la branche, les références, les remotes, la configuration, les octets de l’index et le disque hors livrables et métadonnées Git générales. Le SHA-256 brut de l’index est `947f6840470da7de5c4bc14cb95da050e720089f8a09b8a3a535f44add530d83`. Les seuls nouveaux fichiers sont les quatre livrables P2.

Le verdict porte sur la provenance et la fidélité de la copie. A01 attend la validation explicite du pilote.
