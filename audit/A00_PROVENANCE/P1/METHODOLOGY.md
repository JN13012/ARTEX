# 3. Méthode et reproduction

## 3.1 Geler les entrées par lecture

Relever `HEAD`, la branche, les références, les remotes, l’arbre de HEAD, le stage et les objets de chaque entrée d’index ainsi que toutes les entrées non suivies et ignorées. Utiliser des séparateurs NUL avec Git. Employer `GIT_OPTIONAL_LOCKS=0`, `GIT_NO_REPLACE_OBJECTS=1`, `GIT_NO_LAZY_FETCH=1` et `-c core.fsmonitor=false` pour le relevé maîtrisé. Le contrôle `git config --name-only` n’a relevé aucune commande de filtre ou de diff externe. La comparaison brute se fait via les objets et le système de fichiers, indépendamment des attributs de conversion.

Relever par `lstat` la structure du disque et les modes POSIX. Ouvrir les fichiers avec `O_NOFOLLOW` et relever les éventuels liens avec `readlink`. Ne pas traverser les liens ou les répertoires nommés `.git`. Pour le relevé avant/après, calculer une empreinte sur les fichiers ordinaires et les cibles textuelles des liens, conserver le type et le mode de chaque entrée, puis comparer les deux jeux de données. Le périmètre mesuré exclut les métadonnées Git générales et les nouveaux livrables. `.git/index`, `.git/config`, HEAD et les références sont relevés séparément. Les données privées restent dans le relevé temporaire.

## 3.2 Acquérir la référence indépendante

1. Lire avec l’intégration GitHub les endpoints REST `/repos/BaaRai/ARTEX/branches/main`, `/git/commits/<commit>` et `/git/trees/<commit>?recursive=1`. Refuser un arbre partiel. Confirmer l’arbre racine avec `/git/trees/<arbre>` et les métadonnées du commit. Pour chaque objet tree, trier les enfants selon l’ordre Git, en ajoutant un `/` aux noms de répertoires pour le tri, puis hacher la représentation Git brute. Pour reproduire cette représentation, concaténer pour chaque enfant le mode octal sans zéro initial, une espace, le nom, un octet NUL et les 20 octets de l’identifiant d’objet. Préfixer `tree <taille>\0`. La reconstruction doit produire `7355eaaff01d1e31f79383cf7a91441fdcb0db61`.
2. Créer un répertoire privé sous `/tmp`. Acquérir le tarball épinglé et calculer son SHA-256. Avec `tarfile`, lire les membres réguliers en mémoire à l’aide de `extractfile()`, sans les extraire sur le disque et sans lancer leur contenu. Contrôler le préfixe, les doublons, le commentaire PAX, le type et le bit exécutable. Comparer pour chaque membre son identifiant `SHA-1("blob " + taille + NUL + octets)` et sa taille à l’arbre.
3. Pour chaque membre manquant ou différent, récupérer le fichier par GitHub au commit épinglé en base64, décoder ses octets et vérifier sa taille et son identifiant de blob. Utiliser les octets du blob pour la comparaison. Ici, les compléments sont `start.bat` et `skills/edr-bypass-re/SKILL.md`. `.gitattributes` a aussi été récupéré par le connecteur et comparé à l’archive. Expliquer tout effet d’export dans le différentiel.

Le répertoire temporaire utilisé est `/tmp/atrox-a00.nYW3yldC`. Il contient l’archive et les blobs complémentaires, deux utilitaires d’audit rédigés pour A00, les réponses GitHub utilisées et les relevés privés. Les preuves pérennes sont le pin, les empreintes, les identifiants et les recettes des livrables. Le dossier temporaire peut être purgé par l’environnement.

## 3.3 Comparer les trois états

Construire l’union des chemins Git amont, des chemins effectivement présents sous `ATROX/` et de ceux du stage 0 sous `argos/`, après avoir retiré leurs seuls préfixes locaux. Récupérer l’octet brut du disque et l’objet par `git cat-file --batch`, à partir de l’identifiant donné par `git ls-files --stage -z`. En présence de stages conflictuels, consigner chacun séparément. Pour les fichiers réguliers, comparer les octets directement, calculer SHA-256 et contrôler la taille et la classe du mode. Le mode Git distingue le type et le caractère exécutable. Les bits POSIX détaillés ne sont disponibles que sur disque.

Une différence de préfixe est relevée séparément de la jointure par chemin relatif. Les 2 186 appariements constatés utilisent le suffixe identique, la taille, les octets et le mode. Le rapprochement de préfixes décrit l’état observé. Git porcelain présente les entrées comme des ajouts indexés et des chemins absents du disque. Tous les chemins de la référence restent représentés dans l’inventaire, y compris le modèle ignoré de l’index.

Compter `CRLF`, les `LF` seuls et les `CR` seuls sur les octets des fichiers texte. Cette mesure ne transforme aucun des états. Pour `start.bat`, vérifier *ensuite* si retirer les `CR` qui précèdent les `LF` de la version exportée suffit à reproduire le blob brut. Examiner `git check-attr --cached -a`, `git ls-files --eol` et la règle effective d’ignorance avec `git check-ignore -v --no-index`.

Repérer les liens et gitlinks par les modes Git `120000` et `160000`, les pointeurs LFS par leur en-tête et les fichiers binaires par signatures, présence de NUL et validité UTF-8. Les catégories indicatives distinguent les images, le code, les tests, les scripts, les notices et les configurations. Les contenus éventuellement encodés dans un fichier ou une fixture ne sont pas interprétés. Les lectures ciblées servent à constater la conservation des licences et des attributions.

## 3.4 Couverture et clôture

| Niveau | Définition A00 |
|---|---|
| D0 | Non examiné |
| D1 | Inventorié |
| D2 | Provenance et intégrité vérifiées dans le périmètre déclaré |
| D3 | Comparaison différentielle complète |
| D4 | Investigation approfondie d’un écart ou d’une preuve d’attribution |

Attribuer le plus haut niveau atteint à chaque ligne. Les registres utilisent un CSV UTF-8, avec un champ vide lorsque l’état considéré est absent. Les identifiants du différentiel renvoient à une ligne d’inventaire ou à un composant du registre de couverture. Les valeurs d’empreinte représentent les octets mesurés. Vérifier la cohérence des compteurs et des liens relatifs, comparer les relevés avant/après puis contrôler les empreintes des livrables avec `sha256sum -c SHA256SUMS.txt` depuis P1. Les niveaux de profondeur concernent la provenance et l’intégrité A00.
