Peut-on intégrer uniquement les changements ?
Oui. Tu peux utiliser un patch Git différentiel.
git fetch https://github.com/BaaRai/ARTEX.git main
upstream=$(git rev-parse FETCH_HEAD)

Vérifier que le patch est applicable :
git diff --binary 6519b6ed "$upstream" | git apply --check --index --directory=ARTEX

Puis, si aucune erreur :
git diff --binary 6519b6ed "$upstream" | git apply --index --directory=ARTEX

git diff --cached --stat
git commit -m "chore: integrate upstream changes"
git push origin main




---

1. Vérifie que ton dépôt est propre
cd /home/cyber/work/ARTEX
git switch main
git status

2. Récupère et remplace la copie applicative
git fetch https://github.com/BaaRai/ARTEX.git main
upstream=$(git rev-parse FETCH_HEAD)

git rm -r -- ARTEX/
git read-tree --prefix=ARTEX/ -u "$upstream"

Cette méthode préserve les fichiers versionnés, leurs permissions et leur contenu, indépendamment des règles .gitignore.
3. Vérifie que les arbres Git sont identiques
git rev-parse "${upstream}^{tree}"
git rev-parse "$(git write-tree):ARTEX"

Les deux SHA doivent être strictement identiques.
4. Enregistre et pousse
git commit -m "chore: sync exact upstream ARTEX snapshot"
git push origin main