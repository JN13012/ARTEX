# 4. Constats et impacts

## 4.1 L’index et le disque portent des préfixes différents

**Preuves**. Les 2 186 nouvelles entrées de l’index sous `argos/` sont toutes en statut porcelain `AD`. Les fichiers correspondants sont présents sous `ATROX/` et non suivis. La jointure sur le chemin relatif est bijective pour ces entrées, avec les mêmes octets et modes. L’arbre de HEAD ne contient aucun de ces deux préfixes.

**Impact**. Un commit de l’index inscrirait les fichiers sous `argos/`. Un inventaire limité à l’index ne décrirait donc pas les chemins utilisables dans le disque actuel. Les 2 186 lignes par fichier et le constat global `A00-D-STRUCT` sont dans le [différentiel](DIFFERENTIAL.csv). Aucun renommage interne à l’arborescence ARTEX n’a été observé.

## 4.2 Le modèle `.env.example` est absent de l’index

**Preuves**. `A00-F0002` est présent sous `ATROX/.env.example`, avec 17 019 octets, le mode `100644` et le SHA-256 `e854da71922980a20d9997eb7f75c718c79b16b7b98d318b9e34cf2cc5f84d1c`. Il correspond au blob source. `git check-ignore -v --no-index` désigne `.gitignore:3`, motif `.env.*`, pour les deux préfixes. La règle effective explique l’omission dans une indexation ordinaire.

**Impact**. Le modèle d’environnement serait absent d’un commit issu de l’index actuel. Le disque contient encore le modèle complet.

## 4.3 `start.bat` présente un écart d’export

| Vue | Taille | Fins de ligne | SHA-256 |
|---|---:|---|---|
| Blob GitHub brut `c6fcc2c832cedd0096b63ddd104f6237979caa75` | 1 211 | 42 LF | `a546cfc0bcb82f86dbae5d55f84ddfb8a08af436d6dfd702baf26f4fe7317770` |
| Disque `ATROX/start.bat` | 1 211 | 42 LF | `a546cfc0bcb82f86dbae5d55f84ddfb8a08af436d6dfd702baf26f4fe7317770` |
| Index `argos/start.bat` | 1 211 | 42 LF | `a546cfc0bcb82f86dbae5d55f84ddfb8a08af436d6dfd702baf26f4fe7317770` |
| Archive épinglée | 1 253 | 42 CRLF | `d23da0f875532e6bfb0e1e16100ddf9f245fa537eddd655553aabe85d1f9a815` |

La suppression des 42 `CR` précédant les `LF` de la version exportée retrouve exactement le blob brut. Le mode Git est `100644` dans les trois vues comparées. `.gitattributes:1` fixe `*.bat text eol=crlf`. L’index rapporte `i/lf` et l’attribut `text eol=crlf`. Le champ relatif au worktree est vide sous `argos/`, où le fichier est absent.

**Impact**. La politique de checkout peut produire du CRLF, ce qui correspond à la nature de l’avertissement signalé. Les octets de `start.bat` coïncident dans le Git amont, le disque et l’index. Le journal d’origine de l’avertissement reste indisponible. Références `A00-F1650` et `A00-D-EXPORT01`.

## 4.4 Un fichier est exclu de l’archive

`skills/edr-bypass-re/SKILL.md` est couvert par la directive `export-ignore` de `.gitattributes:6`. Le blob `333d2a8cba1531327b0b662927b570e6b1a12c4b`, obtenu séparément au commit épinglé, coïncide avec le fichier sur disque et dans l’index. Une comparaison limitée au tarball aurait compté ce fichier comme un ajout local. Références `A00-F1625` et `A00-D-EXPORT02`.

## 4.5 Licences, attributions et fichiers tiers

- `LICENSE` porte GNU AGPL version 3 et la mention de la Free Software Foundation dans le texte de la licence. `web/LICENSE` porte la licence MIT et l’attribution de 2024 à Mohammed Arham Khan. Les deux fichiers sont conservés octet pour octet.
- `knowledge/NOTICE` et les cinq pièces sous `knowledge/licenses/` conservent notamment les attributions MITRE pour ATT&CK et CWE, et OWASP pour WSTG. `.mailmap` et `landlock/notices.go` sont également conservés dans les deux copies. Les identifiants et empreintes des dix pièces figurent dans [INVENTORY.csv](INVENTORY.csv).
- Tous les fichiers présents dans les deux copies ont les mêmes octets que la référence. Cela couvre les mentions intégrées au code, à la documentation et aux données. Le repérage textuel ciblé n’a pas valeur de nomenclature juridique complète.
- Aucun fichier local supplémentaire de provenance inconnue n’a été relevé dans l’import. Certains actifs déjà livrés par ARTEX, dont le logo WebP, l’icône ICO et les captures PNG, ont une provenance établie jusqu’à l’arbre ARTEX. La chaîne de création ou de droits d’origine de chacun de ces actifs reste à établir si nécessaire. Les licences des dépendances externes non installées ne sont pas couvertes.

## 4.6 Structure et autres observations de baseline

Aucun lien symbolique, gitlink, fichier `.gitmodules`, pointeur Git LFS ni `.git` imbriqué n’a été relevé dans les chemins de l’import. Les 17 fichiers classés en images binaires sont identiques. Aucun exécutable natif ou conteneur d’archive n’a été identifié par signature dans les fichiers inventoriés. Les tests, scripts, configurations, fichiers cachés et autres données sont intégralement présents sur disque.

Cinq fichiers texte amont contiennent déjà des CRLF et les états locaux conservent ces octets. Un fichier TSX, `web/src/components/exploration-graph.tsx`, contient deux octets NUL dans chacun des trois états. Ce sont des caractéristiques amont, sans écart enregistré. Le contrôle Git des ajouts indexés a signalé 2 701 fins de ligne avec espace et trois ajouts de lignes vides en fin de fichier. Il s’agit du contrôle de style de Git sur des fichiers entiers ajoutés. Leur fidélité a été mesurée séparément. Le contrôle Git des changements non indexés n’a signalé aucune erreur de ce type.
