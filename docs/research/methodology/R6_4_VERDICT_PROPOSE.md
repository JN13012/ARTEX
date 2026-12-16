# Argos V2 / ATROX — R6.4 — Verdict terminal proposé

16 décembre 2026 · CP016 · Soumis à validation du propriétaire. Aucun merge ni nouvelle écriture Git effectués par le pilote. Ce document actualise CP015 sans écraser ses pièces ni les résultats des deux campagnes.

## Références et contrôles

- A : `71dc6f5c50e70df1540c0982fafb7f1086d93cf0` ; B : `d5f0d458e4739f9c2a1ffae93ce6a071ad1a2bd5` ; C benchmarké : `1fd697976d40e45f726bb0907ab66c8db5d7080a`.
- C corrigé, candidat documentaire : `27013dc6a861066c5877d5f589d835e6c1c58022`, branche `docs/r5-revision-candidate`, JN13012/argos. C corrigé n'a pas été benchmarké.
- CP015 : SHA-256 `962ae09c175488c4a3fec3c020551d9f6e9b0618ac41062176198ee987765d7a` ; CRC OK ; 25 empreintes vérifiées. Les ZIP à plat inclus sont lisibles ; les 12 manifestes racine SHA256SUMS.txt présents dans ces ZIP ont été vérifiés (R6_2B a une organisation différente et son ZIP est vérifié par l'empreinte CP015 et le CRC). Pas de prétention à une nouvelle validation récursive exhaustive de tous les anciens checkpoints.
- Relecture du handoff, plan R6.2-B §3–5, résultats post-gel, grilles d'arbitrage et réponses sensibles S01/S14/S19. Le recalcul indépendant depuis les 288 atomes et 60 sous-notes S19 reproduit les 32 ratios E/D/U/L, scores et statuts numériques. Pas de nouvelle notation aveugle ; les notes E1/E2 restent gelées. Je retiens les arbitrages CP015 pour l'analyse descriptive : application symétrique de M3 à S01, crédit S14 sur distinction d'identité et portée, S19 agrégation à poids égal et omission explicite des deux propositions 096. Les interprétations de barème restent une limite ; pas de nouvelle modification de note.
- Post-gel : 288 atomes (237 concordants, 40 partiels/implicites, 11 non restitués), 64 items T (57=1, 3=0,5, 4=ND), 76 constats prioritaires ; aucune EC retenue. T2 S19 = ND pour les ouvertures effectives ; résolution canonique établie, causalité non établie.

## R6.3 — Admissibilité et résultats

Première campagne : exploratoire uniquement (ruptures de protocole). Ne pas fusionner avec la seconde. Seconde campagne : 32 réponses, 8 paires par environnement, 7 canoniques couverts. Admissibilité descriptive avec réserves, et non conformité instrumentale complète. Quatre dépassements visibles déclarés/estimés : Browser C S01 60 197 ; Codex A S01 48 841 estimés ; Codex C S01 54 506 ; Codex C S08 50 305 ; plafond 45 000 octets. Indépendance et mesures d'effort/coût partiellement attestées ; ND ≠ 0. Une réponse exploitable sémantiquement n'est pas forcément conforme au protocole. Les quatre tours par session sont une grappe.

| Indicateur | Browser | Codex |
|---|---:|---:|
| Moyenne A | 90,916054 | 91,784109 |
| Moyenne C | 92,067504 | 91,610498 |
| Delta moyen | +1,151450 | −0,173611 |
| Delta médian | 0 | 0 |
| Gains / stables / régressions (±5) | 3 / 4 / 1 | 0 / 8 / 0 |
| PASS A / C | 6/8 / 6/8 | 6/8 / 6/8 |
| Paires sans dépassement déclaré/estimé | 7/8 | 6/8 |
| Delta moyen, sensibilité sans ces paires | −0,644841 | −0,231481 |
| Delta médian, même sensibilité | 0 | 0 |

Le seuil de revue 7/8 n'est pas satisfait en Codex dans la sensibilité stricte. Les autres paires ne sont pas toutes attestées conformes, certaines métriques restant ND. Les gains Browser S06 et S14 sont des contrôles ; S01 +13,725490 comporte une réserve de budget. S19 Browser −15,625 reste un recul de restitution, même après exclusion des paires avec dépassement. Pas de perte canonique démontrée ; pas d'agrégation Browser/Codex comme verdict expérimental. Pas de gain sémantique ≥5 en médiane ni de réduction de coûts démontrée. Aucune généralisation aux 24 scénarios.

## TOOLS — clôture de la vérification ciblée

Trois retouches validées sur `arbitrage-p2a-11567`, `contrat-frontiere-096` et `clause-039`. U07 inchangé : l'essentiel demeure local. Vérification statique des sources ARTEX à `becc47a58fa8859274a9fcd5cd9e599173f5445b`, notamment variantes et fixture de syncDir, contrôle déclaratif et frontière transactionnelle du Coverage Ledger. Restauration de l'autonomie locale, correction de l'imprécision sur le caractère conditionnel du fait, cohérence des clauses et maintien des renvois/provenances. Les 777 ancres sont conservées selon Codex. Vérification GitHub indépendante du diff final, puis comparaison C→candidat corrigé : exactement un commit d'avance, aucun retard, un fichier (`docs/research/references/artex/06_TOOLS/TOOLS.md`), +12/−4. La branche distante a été vérifiée au nouveau pin au tour précédent. Working tree et index propres selon Codex. Aucun test dynamique revendiqué.

## Décision de suite proposée

- G3–G6 : non, critères non remplis ; un seul gain principal ≥5, de surcroît avec réserve de budget. P/D : aucune question de provenance bloquante restante pour la décision. B : non, mutualisation postérieure à la migration structurelle et problème local déjà identifié et traité.
- G1 Browser : la régression S19 ≥10 déclenche la répétition diagnostique selon §3 du protocole. Proposition explicite de dérogation motivée, à valider par Jérémie : ne pas lancer la répétition A/C. Elle mesurerait la variabilité sur C ancien, sans évaluer les retouches ni apporter de connaissance d'ingénierie nouvelle ; le diagnostic documentaire et primaire est déjà résolu. Une vérification sur C corrigé constituerait un autre bras, non une répétition A/C. La régression reste inscrite, non effacée. Le seuil 7/8 strict Codex et les ND restent des réserves. Ne pas qualifier cette décision d'arrêt strictement conforme au protocole sans dérogation.
- R6.4 : FAVORABLE AVEC RÉSERVES pour le choix documentaire, non pour une supériorité expérimentale. R5 et retouches : bénéfice structurel et autonomie/précision améliorées aux points vérifiés ; non-perte favorable à la portée statique ; restitution globalement stable, hétérogène par cas ; accès et navigation favorables sur les parcours vérifiés ; coûts non démontrés.
- Conserver les cinq études closes 01/02/03/04/06 et les registres versionnés, aucune nouvelle révision globale. Les garanties non qualifiées (L5, interétudes, etc.) restent ouvertes à leur portée documentée. Ne pas intégrer/merger sans autorisation explicite. Le propriétaire doit valider la clôture, la dérogation G1 et le passage R7. Ne pas écraser le bilan R5 local récent par la copie ancienne R6.2-A ; proposer plus tard un appendice sur la base de la version effective.

## R7

Le document PREPARATION_R7.md est un cadrage proposé, non la nouvelle méthode. L'ouverture formelle R7 dépend de la validation de R6.4. La prochaine étape est l'inventaire critique des protocoles réels P0–P5 et des preuves d'application, pas la réouverture des études.
