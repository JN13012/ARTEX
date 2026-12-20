# 1. Périmètre et état initial

## 1.1 Dépôts et références

- Racine du dépôt et du disque physique `/home/cyber/work/ATROX`. Répertoire Git `/home/cyber/work/ATROX/.git`. Format objet SHA-1 et dépôt local non superficiel.
- Branche `feat/norma-faithful-baseline`. HEAD `e438590301cfc2a0378344422f53a6b44330145e`, daté du 20 décembre 2026 à 09:07:55 +01:00. Suivi local de `origin/feat/norma-faithful-baseline`, avance et retard à zéro selon la référence distante locale.
- Remote `origin` en lecture et en écriture configurée sur `git@github.com:JN13012/atrox.git`. Le renseignement du remote provient des paramètres locaux.
- Amont `BaaRai/ARTEX`. L’identification de la révision émane de la comparaison décrite dans [Provenance](PROVENANCE.md).

## 1.2 État Git avant production des livrables

| Ensemble | Nombre | Observation |
|---|---:|---|
| Entrées de HEAD | 333 | Tous les chemins présents, octets égaux aux objets Git |
| Entrées au stage 0 de l’index | 2 519 | 333 entrées de HEAD et 2 186 nouveaux chemins sous `argos/` |
| Entrées d’index en conflit | 0 | Aucun stage 1, 2 ou 3 |
| Entrées `AD` du statut porcelain v2 | 2 186 | Ajout dans l’index et chemin absent sur disque |
| Fichiers non suivis, hors ignorés | 2 186 | Tous sous `ATROX/` |
| Fichiers ignorés, liste non condensée | 4 453 | 4 415 sous `.venv/`, 31 sous `.ruff_cache/`, 5 sous `.pytest_cache/`, 1 sous `.vscode/` et `ATROX/.env.example` |

L’empreinte initiale du fichier brut `.git/index` est `07d165a320e70cb9aebe570a5ddd73fabd0593346748dcf4fdff7db8563d6112`. Les listes de chemins, modes et objets sont dans [COMMANDS.log](COMMANDS.log).

## 1.3 Délimitation

| Composant | Chemins et preuve | Traitement |
|---|---|---|
| ARTEX sur disque | `ATROX/`, soit `/home/cyber/work/ATROX/ATROX/`. 2 187 fichiers et 208 sous-répertoires | Inclus, y compris les fichiers cachés et ignorés |
| ARTEX indexé | `argos/`, soit 2 186 chemins au stage 0. Le répertoire correspondant est absent sur disque | Inclus par lecture des objets de l’index |
| Norma SDK | `sdk/`, 240 fichiers dans HEAD. Import déclaré Norma v0.4.14 au commit ATROX `3206c265cdabdac04327233576e6791ab64df2b4` | Préexistant, hors comparaison de provenance ARTEX |
| PTY | `third_party/pty/`, 65 fichiers dans HEAD, import déclaré au commit ATROX `40fd83ff44c2f0712d4f2362b940f799249bc5f5` | Préexistant, hors comparaison de provenance ARTEX |
| VT10X | `third_party/vt10x/`, 18 fichiers dans HEAD, même commit d’import déclaré | Préexistant, hors comparaison de provenance ARTEX |
| Reste d’ATROX | Fichiers racine, `docs/`, `.github/`, `third_party/README.md`, caches et environnement local | Hors provenance ARTEX, état local relevé pour la clôture |

Le préfixe `argos/` existe aussi dans l’historique du projet antérieur. À HEAD, aucun fichier sous `argos/` ou `ATROX/` n’est commité. L’appariement A00 retire uniquement ces deux préfixes des vues courantes.
