# 5. Rapport de clôture A00 — P1

**Verdict — PASS AVEC RÉSERVES**

Les 2 187 fichiers du disque et les 2 186 fichiers présents dans l’index reproduisent les octets et modes Git de la révision ARTEX identifiée. L’index est incomplet d’un fichier et les chemins indexés diffèrent des chemins physiques. La séquence exacte du geste d’importation reste sans preuve.

## 5.1 Références et mesures

L’audit porte sur ATROX `e438590301cfc2a0378344422f53a6b44330145e`, branche `feat/norma-faithful-baseline`, et sur ARTEX `95c5cea79bcfecdaf46328d8a84e78f73ba9bf49`, arbre Git `7355eaaff01d1e31f79383cf7a91441fdcb0db61`. L’empreinte de l’arbre, les identifiants de blobs, les métadonnées et les octets ont été contrôlés à partir de la référence GitHub. Les chemins relatifs et le déplacement de préfixe ont été évalués séparément. [Commit ARTEX audité](https://github.com/BaaRai/ARTEX/commit/95c5cea79bcfecdaf46328d8a84e78f73ba9bf49).

| Mesure par chemin relatif | Source / disque | Source / index | Disque / index |
|---|---:|---:|---:|
| Fichiers dans la vue de départ | 2 187 | 2 187 | 2 187 |
| Fichiers présents dans la vue d’arrivée | 2 187 | 2 186 | 2 186 |
| Identiques, octets et mode Git | 2 187 | 2 186 | 2 186 |
| Modifiés | 0 | 0 | 0 |
| Manquants dans la vue d’arrivée | 0 | 1 | 1 |
| Supplémentaires dans la vue d’arrivée | 0 | 0 | 0 |
| Renommés à l’intérieur du périmètre relatif | 0 | 0 | 0 |
| Écarts de modes Git ou fins de ligne sur fichiers communs | 0 | 0 | 0 |
| Écarts binaires sur fichiers communs | 0 | 0 | 0 |

Les **2 186 déplacements apparents de préfixe** entre le disque et l’index sont recensés individuellement. Les deux écarts de l’archive sont expliqués à part. L’inventaire contient 2 187 lignes. Le registre différentiel contient 2 190 lignes, dont 2 186 différences de préfixe, une omission de l’index, un constat structurel de synthèse et deux écarts d’export.

La présence ou l’absence dans les trois états a été contrôlée pour **2 187 sur 2 187 chemins, soit 100 %**. L’égalité entre les trois états sur les octets et les modes atteint **2 186 sur 2 187 chemins, soit 99,95 %**, avec 2 186 sur 2 186 objets indexés effectivement lus et comparés. Pour les fichiers, 2 173 lignes sont au niveau D3 et 14 au niveau D4. Les autres lignes de couverture documentent des contrôles transversaux ou des exclusions.

## 5.2 Réserves et limites

1. **Préfixe**. Le disque expose `ATROX/` et l’index porte `argos/`. Le choix du préfixe de destination relève du pilote.
2. **Omission**. Le modèle `.env.example` est ignoré par la règle locale `.env.*`. Le modèle d’environnement est absent de l’index.
3. **Provenance du geste d’importation**. L’identité du contenu avec l’arbre épinglé est démontrée. Le canal d’acquisition, les commandes d’import et l’instant exact de la copie restent non attestés.
4. **Historique et droits tiers**. Aucun recoupement entre les 483 commits locaux accessibles et les 1 290 commits amont examinés. L’exhaustivité de l’ascendance distante et l’origine de chaque actif tiers au-delà de sa présence dans ARTEX restent ouvertes. Les licences et attributions incluses ont été conservées.

L’archive convertit `start.bat` en CRLF et omet un fichier marqué `export-ignore`. Les deux contenus Git bruts obtenus séparément ont permis de lever ces écarts d’export. [Constats et impacts](FINDINGS.md).

## 5.3 État final et suite

Les relevés avant et après concordent pour la branche, HEAD, les références, les remotes, la configuration et l’index Git, ainsi que pour les chemins, types, modes et octets du disque relevés hors livrables et métadonnées Git générales. Le SHA-256 brut de l’index est resté `07d165a320e70cb9aebe570a5ddd73fabd0593346748dcf4fdff7db8563d6112`. Les seules nouvelles entrées constatées relèvent des livrables A00.

La validation du pilote porte sur la baseline et ses réserves, notamment le préfixe et l’omission indexée. Le verdict est limité à la provenance et à la fidélité mesurées. A01 est en attente d’une validation explicite.
