# 2. Provenance de la copie

## 2.1 Révision démontrée par le contenu

| Élément | Valeur |
|---|---|
| Dépôt | [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX) |
| Commit source de référence | [`95c5cea79bcfecdaf46328d8a84e78f73ba9bf49`](https://github.com/BaaRai/ARTEX/commit/95c5cea79bcfecdaf46328d8a84e78f73ba9bf49) |
| Arbre Git racine | `7355eaaff01d1e31f79383cf7a91441fdcb0db61`, reconstruit à partir des entrées GitHub |
| Date d’auteur et de committer | 20 décembre 2026, 00:54:14 UTC |
| Branche associée au relevé | `main` pointait sur le commit ci-dessus |
| Tag | ND. L’interrogation REST de la collection des tags a été refusée par le connecteur |
| Signature | GitHub rapporte `verified=true` et `reason=valid`. Vérification indépendante de signature hors de cette passe |

Le pin de travail est issu de la liste des commits du dépôt amont et a été testé contre les trois états. L’arbre récursif GitHub comporte 2 395 entrées hors racine, dont 208 arbres et 2 187 blobs. Le disque reproduit tous ses chemins, objets et modes Git, avec égalité des octets vérifiée indépendamment des identifiants Git. L’index reproduit les 2 186 objets qu’il contient. Le [parent direct](https://github.com/BaaRai/ARTEX/commit/9e2ae23e1a8db4d135421a2e80cd808b44579c1d) présente neuf chemins en moins et 32 entrées différentes en objets ou modes aux chemins communs. Cette confrontation écarte le parent. Un éventuel commit distinct référant exactement le même arbre ne serait pas distinguable à partir de la seule copie.

Les métadonnées et les blobs complémentaires proviennent de l’intégration GitHub en lecture seule. La référence indépendante est l’[archive GitHub épinglée](https://codeload.github.com/BaaRai/ARTEX/tar.gz/95c5cea79bcfecdaf46328d8a84e78f73ba9bf49). Son SHA-256 est `e8c4cc72da091b1c1a1b13bad074204fbc169ca711b6066ac4f7b50c57ea3821`. Le commentaire global PAX porte le commit attendu. Sur les 2 186 fichiers de l’archive, 2 185 étaient directement utilisables. Deux blobs récupérés par le connecteur, dont un absent de l’archive, complètent la référence brute. Le [détail](FINDINGS.md) explique les deux écarts de l’export.

## 2.2 Méthode d’importation

Les fichiers sont visibles sous forme d’ajouts au stage 0 de l’index et sous un autre préfixe sur disque. Le préfixe indexé absent du disque et l’appariement exact avec le nouveau préfixe sont compatibles avec un déplacement après indexation. La règle racine `.env.*` explique l’exclusion du modèle d’environnement lors d’une indexation ordinaire. Le journal de l’opération initiale et ses commandes ne sont pas attestés. Le mode d’acquisition précis reste **ND**. L’archive seule, sans complément ni transformation, aurait omis un fichier et livré `start.bat` en CRLF.

Le verdict porte sur une révision dont le contenu a été démontré, avec une réserve sur la traçabilité du geste de copie. L’égalité de l’arbre ne permet pas de déduire le canal utilisé, l’instant de copie ou la branche effectivement sélectionnée par son opérateur.

## 2.3 Historique et attribution

La traversée locale `git rev-list --all --reflog` a couvert 483 commits depuis 56 références et les reflogs accessibles. Les 56 références se répartissent en 2 branches, 3 suivis distants, 6 tags et 45 références d’outillage. Comparaison avec 1 290 commits ARTEX distincts fournis par GitHub depuis le pin, à raison de 30 par page sur les pages 1 à 40, 48, 64 et 96. L’intersection est vide. Le commit épinglé est absent du magasin d’objets Git local interrogé. Son arbre racine est absent des objets atteignables par les références et reflogs parcourus. Le manifeste amont et la visite physique n’ont relevé ni sous-module, ni dépôt `.git` imbriqué dans la copie.

Ces preuves couvrent le pin, l’échantillon d’ascendance distante et les références locales examinées. Elles laissent ouverte la question d’anciens objets non atteignables ou d’un éventuel import antérieur sous des identifiants réécrits. L’inventaire et les contrôles d’attribution sont détaillés dans [FINDINGS.md](FINDINGS.md).
