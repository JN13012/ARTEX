# Argos V2 — Étude 06 TOOLS — Validation terminale indépendante

## 1. Verdict définitif

**VALIDÉ POUR PUBLICATION — référence technique statique locale de l’étude 06.**

| Réserve | Statut définitif | Décision |
| --- | --- | --- |
| F06-R01 / V06-006 | **CORRIGÉ — CLOSE** | Les rattachements résiduels désignent désormais des contrats, des prédicats ou des réemplois/transferts explicitement bornés. |
| F06-R02 / V06-009 | **CORRIGÉ — CLOSE** | Le contrat `spawn_task` restitue l’origine de l’autorité, la portée partielle de l’héritage et les effets locaux distincts, sans qualifier la continuité globale. |

Les neuf autres corrections restent closes conformément au verdict précédent. Il ne subsiste aucune correction indispensable issue des réserves F06-R01 et F06-R02. **La validation technique de TOOLS.md est clôturée.**

Ce verdict ne constitue ni une certification opérationnelle, ni une certification exhaustive de la couverture sémantique de toutes les investigations. Les conclusions globales dépendantes de DOUBLE_GRAPH demeurent bornées (§ 5).

## 2. Empreintes et portée du contrôle

Le fichier effectivement joint est `P4-FIX(3).zip`, nommé `P4-FIX(2).zip` dans le mandat. Son empreinte correspond exactement à celle attendue ; le suffixe de téléchargement ne change donc pas l’identité de la remise. Le contrôle CRC de l’archive n’a signalé aucune entrée corrompue.

| Objet vérifié | SHA-256 recalculé | Résultat |
| --- | --- | --- |
| Archive terminale | `1079bcfa84af727ca868937bbfcdc8e2c7b65502f3962ab868bc41d76596aecf` | Conforme |
| TOOLS.md | `33493f45b679c29c32da1980e119f520b5427adf0fb0a3722259c262a5d97b62` | Conforme |
| RECONCILIATION_CONSOLIDATED.csv | `f8672228192a7c5f704d6f9c1fbd6c5c3d308846abc9e831cf7d53f3d619699d` | Conforme |
| BILAN_P3.md | `198c569d8ba6e3873c8fc74e631ca3a4d107c862c0e857279567d35bd7fc4a42` | Conforme |
| BILAN_P4_FIX.md | `74df91357135d9025b5f1e1b3b3ca9b5bc399240c910fd7c5e32f5f839568311` | Conforme |

Les quatre sommes du manifeste interne concordent également. Référence différentielle : `P4-FIX(1).zip`, SHA-256 `b81d87158702765b2535e93e7aacc527621995c61f0ec784dbee82ea362ed975`. La fiche P3 originale a été relue dans `P3(1).zip`. Le critère de décision provient du § 7 de `VALIDATION_FINALE.md`. Les dispositions P2-A et P2-B et les preuves déjà recueillies ont été réutilisées sur les cas déterminants.

Les contrôles intégraux d'identités, de relations, d'ancres et de qualifications précédemment effectués par le pilote sont des acquis, non des mesures intégralement reproduites dans cette passe. Le présent contrôle a recalculé les empreintes, comparé le Markdown ligne à ligne, identifié les enregistrements portant la correction terminale dans le CSV, examiné les textes modifiés et confronté les exemples déterminants à leurs clauses cibles et à leurs appuis P2. L'examen des familles analogues n'est pas une nouvelle revalidation primaire de chacun des 127 transferts.

Révisions maintenues : ARTEX `becc47a58fa8859274a9fcd5cd9e599173f5445b`, Norma F `6f8b270a424f028cd4657b6a91dd92277b13163b`, Argos V2 `9e2749947dcf4990be6775c7dd42f98ceeeab348`, Argos V1 `e28b135aeecbfc5b948efdd1457e7e5f4816ee68`, publication 04 `1118c9e44150bc7c48783b6f883d2761e9d3eb4c`. Le passage primaire déterminant de `spawn_task` avait déjà été lu via le connecteur GitHub en P4-FINAL. Aucune nouvelle lecture primaire n'a été nécessaire : aucune contradiction substantielle nouvelle n'a été constatée dans les corrections ciblées. Les traitements locaux ont exclusivement concerné les livrables d'audit inertes.

## 3. F06-R01 — Rattachements sémantiques résiduels

**Statut : CORRIGÉ.**

### 3.1 Critère et population

Le défaut initial ne concernait pas la présence des ancres mais l'insuffisance de leur contenu : des consignes de conservation ou des rapprochements génériques ne permettaient pas de retrouver la proposition technique qui justifiait la disposition. Le critère exigeait un lien discriminant vers un contrat ou un prédicat pertinent, ou un transfert motivé sans promotion de couverture.

Le relevé des modifications confirme 26 entrées `ARBITRAGE` annotées `correction_terminale`, 73 entrées de connaissances correspondant aux ancres historiques réécrites, et 127 dispositions `TRANSFERT` concernées (89 H02 et 38 H04, hors la disposition `spawn_task` examinée au § 4). La section des arbitrages contient désormais des précisions par chemin, notamment dans le tableau pour les consommateurs partageant une ancre de présentation. Les clauses cibles existantes ne sont pas réécrites par cette opération.

### 3.2 Exemples déterminants — frontières historiques

Les numéros de ligne sont ceux de la remise terminale de `TOOLS.md`.

| Origine / localisation | Vérification de la correction et de son appui | Décision |
| --- | --- | --- |
| H02:A-BRIDGE — `contrat-frontiere-009`, L1401 | La consigne P2B-COMP-011 est remplacée par le point de raccordement de la décision de messagerie. `clause-266` (L3019, B3-C23) décrit la consommation locale de l'autorisation, l'appel du service et l'absence d'acquittement réussi sur erreur. `outil-ask-operator` est distingué ; livraison, reprise et droits restent en 04/09. P2A-12284 et P2B-COMP-011 sont conservés dans le registre. | Conforme |
| H02:A-COMMANDS — `contrat-frontiere-012`, L1416 | `clause-260` (L3057, B3-C11) porte la jointure usage/résultat et la séparation des agrégats ; `clause-271` (L3059, B3-C30) distingue la page et l'agrégat ; `clause-030` (L2866, T03-06) borne le compteur à la tentative avant délégation et à l'erreur de journal non bloquante. P2B-COMP-015 et P2A-12351 ne sont donc plus réduits à une consigne générale sur le compteur. Rétention et reprise : 10. | Conforme |
| H02:A-CONSTRAINTS — `contrat-frontiere-013`, L1421 | Les résultats indexés et effets partiels du lot sont localisés à `outil-set-constraints`, `clause-126` (L2829) et `clause-275` (L2847, B3-C35). Le type par défaut, le choix de destination et l'absence de signal d'erreur explicite propre au lot sont distingués ; aucune garantie d'enforcement n'est déduite. Concorde avec P2A-12327/P2B-COMP-017. | Conforme |
| H02:N-SCHEMA — `contrat-frontiere-049`, L1601 | `clause-229` (L2894, T05-07, Norma F) désigne les contrôles de validation ; `clause-026` et `clause-046` distinguent les defaults de l'hôte et l'appel direct de la chaîne de validation. P2A-12354/P2B-COMP-094 : interface locale en 06, qualification native en 03. | Conforme |
| H02:N-SESSION — `contrat-frontiere-050`, L1606 | `clause-257` (L2901, B3-C04) restitue la différence nil/vide explicite et les ajouts conditionnels. Le montage hôte est relié à `autorites-montage-norma`, le cycle et les options hors outils transférés à 04. P2A-12298/P2B-COMP-095. | Conforme |
| H04:CTR-08 — `contrat-frontiere-053`, L1621 | `clause-318` (L2912, B4-C066) identifie RunInfo ; `clause-140` (L2879) distingue la composition par rôle. `oracle-b3-a15` (L2697) atteste statiquement la composition et les appels directs de la fixture, sans assertion de traversée du hook. Le contrôle de continuité reste en 04/09. La distinction demandée par P2B-04-002 est explicite. | Conforme |
| H04:CTR-15 — `contrat-frontiere-054`, L1626 | `clause-258` (L2902, B3-C05), `clause-285` (L2905, B4-C019), `autorites-montage-norma` et `outil-spawn-task` distinguent les montages Chat/MainAgent, les contrôles raccordés et l'autorité locale de délégation. P2B-04-003 et ses limites ne sont pas promus en garantie transversale. | Conforme |

Les enregistrements historiques des exemples ont été inspectés dans le CSV, notamment H02:A-BRIDGE/A-COMMANDS/A-CONSTRAINTS, H02:N-SCHEMA/N-SESSION et H04:X-06-A-CTR-08-E01/X-06-A-CTR-15-E01. Le champ `constat` restitue les renvois corrigés ; les rapprochements sources et leurs limites restent lisibles. Ces exemples satisfont le critère de pertinence, et non le seul critère de résolution d'une ancre.

### 3.3 Arbitrages de périmètre et familles de consommateurs

La confrontation des textes corrigés avec les clauses désignées, et des cas déterminants avec les dispositions P2, conduit aux décisions suivantes. Les numéros ci-dessous sont les suffixes des identifiants `SCOPE:P2A-…`.

| Arbitrages actualisés | Proposition localisée / frontière | Décision |
| --- | --- | --- |
| 10960, 10977 | L1169 : activité et appariement par identité (`clause-a-13514`, `clause-a-13555`), sans attribuer au test de pagination du store une assertion de rendu. L1174 : composeur de mentions, vérification type/ID, refus et snapshot borné (`clause-a-13516` ; P2A-13516/13517). Le lookup, le tri et le stockage restent distincts. | Conforme |
| 10981, 10985, 10993, 11010, 11611 | L1179–1194 et L1334 : upsert et scope, erreur de la voie Checked, dénominateur/lecture séparée, provenance du fait et admissibilité de la preuve. `outil-add-company-scope`, `clause-327`, `clause-322`, `clause-235`, `outil-prove-goal`, `outil-add-task-scope`. La fixture de store ou de migration ne qualifie pas la séquence complète du handler ; la description HTTP ne prouve pas une mutation ni un agrégat. Les transferts 05/10 sont motivés. | Conforme |
| 11088, 11089 | L1199 et L1315 : le store des Side Questions et son test portent la persistance ; le refus de l'action et la non-mutation de l'état principal appartiennent à `clause-218`, P2B-O01, dans `agent/side_questions_test.go` L58–125. L'appui voisin est explicitement distingué du test DB ; pas de crédit L4 supplémentaire. | Conforme |
| 11437, 11489, 11528, 11637 | L1224, 1229, 1239, 1254 : les champs de raisonnement et leur projection ne sont pas le prédicat de preuve du rapport (`clause-a-13514`, `contrat-frontiere-144`, `clause-277`). La capture fournisseur et son oracle propre ne qualifient pas `CoreTool`. Les ressources du run (`clause-312`, `clause-231`) ne prouvent pas le confinement. Revue, persistance du constat et vérification sont séparées (`clause-122`, `clause-277`). Les cas P2A-11437 et 11528 concordent avec leurs limites de transfert. | Conforme |
| 11797, 11807, 11818, 11853, 11864, 11953 | L1259, 1284, 1338, 1347–1348, 1352 : page, onglet, saisie DSL, édition de scope, helper de société et assemblage de projections ont des rôles différents. Renvois vers `outil-list-assets`, `clause-279`, `clause-308`, `oracle-b4-a022`, `clause-327`, `outil-add-company-scope`, DTO et vue de couverture. P2A-11797 avait précisément borné ces chemins à la consommation et au transfert UI/05. Aucun crédit de mutation, de validation serveur ou de couverture n'est donné au consommateur. | Conforme |
| 11826, 11827, 11841, 11842 | L1289, 1344–1346 : les routes d'édition et de visibilité sont séparées des bindings résolus (`clause-a-13563`, `clause-a-13528`, `clause-021`), de l'oracle textuel de profil (`contrat-frontiere-114`) et des ajouts de session (`clause-257`). Cela répond à la limite P2A-11826 : une valeur affichée ou un réglage ne qualifie pas la capacité effective. | Conforme |
| 11808, 11865, 11935 | L1269, 1294, 1350 : flux broadcast, workspace auxiliaire et historique client renvoient à la perte de livraison possible (`clause-a-13540`), aux identités d'appel et à la fusion par seq (`clause-a-13514/13555/13557`), au cycle du hook et au refus propre à la Side Question. Le rendu ou rafraîchissement client n'est pas un oracle de livraison exhaustive, d'exécution ou de persistance. | Conforme |

La mutualisation d'ancres de présentation est admissible ici parce que les lignes propres aux chemins différencient désormais le contrat consommé, le prédicat voisin et la responsabilité transférée. Elle ne serait pas admissible pour attribuer à tous ces chemins la même qualification primaire. Ce n'est pas ce que fait la remise.

### 3.4 Traitement des familles analogues parmi les 73 ancres historiques

Le relevé différentiel des textes confirme la population : suffixes `contrat-frontiere-001–029, 031–032, 034–036, 038–054, 062, 065, 069, 078, 080, 082, 092, 119, 123, 127, 128, 136, 139, 142, 156, 168, 179, 220, 224, 234, 243, 256`.

Les dispositions analogues ne se limitent plus à annoncer une étude de destination. Elles explicitent les objets réemployés et leurs limites. Exemples complémentaires vérifiés :

- **Cycle, ressources, stockage :** `-062` L1666 distingue l'oracle de répertoire des conditions des ressources de run ; `-069` L1701 localise le patch de preset à `clause-265` sans lui attribuer le montage ; `-243` L2571 renvoie à la fermeture de l'index, au job actif et à la file restante (`clause-310`), pas à l'arrêt global. Les autres responsabilités de cycle, d'archivage et de compaction gardent leurs transferts.
- **Catalogue, SDK, extensions :** `-048` L1596 distingue le client stdio natif de l'adaptation hôte, `-128` L1996 sépare les constructeurs de l'union seed, `-142` L2066 relie seed/migration de navigateur à `clause-095`, sans conclure à l'activation d'une session. Les autres renvois de montage et de configuration gardent cette distinction.
- **Imports, trafic, preuves :** `-220` L2456 et `-224` L2476 localisent les effets sur les corps et les écritures SQL ainsi que les limites d'entrée HAR, sans leur attribuer une garantie globale de durabilité ; `-234` L2526 borne le rejeu à une projection, non à une observation indépendante ; `-256` L2636 renvoie aux contrats distincts de capacité, hypothèse, but et couverture. Les qualifications globales de graphe, provenance et données demeurent séparées.

Les listes de provenance et les appuis sources restent disponibles. Le relevé du registre retrouve 128 transferts annotés (89 H02, 39 H04) en incluant le transfert de `spawn_task`, ce qui concorde avec les 127 objets de F06-R01 et l'objet supplémentaire de F06-R02. Les renvois nouveaux explicitent des réemplois à leur portée ; ils ne changent pas en eux-mêmes les qualifications.

**Observation non bloquante de métadonnée :** pour H02:N-SCHEMA et H02:N-SESSION, le champ CSV `destination` contient encore « 06 — autorité voisine à sa portée ». Cette valeur préexistait à la remise terminale, comme confirmé par comparaison avec P4-FIX(1). Le champ `limite`, les sources P2, le `constat` corrigé et les clauses L1601/1606 identifient explicitement 03 et 04 respectivement. L'autorité est donc non ambiguë dans le contrat canonique et la disposition contextualisée. Une normalisation ultérieure du champ isolé serait facultative ; elle n'est pas un motif de réouverture de la réserve.

**Conclusion R01 :** les exemples ayant motivé la réserve satisfont désormais le critère initial. Le traitement des familles analogues distingue le contrat local, les appuis voisins et les transferts motivés. Aucune promotion de couverture n'est nécessaire pour accepter ces localisations. F06-R01 et la partie restante de V06-006 sont closes. Les dix dispositions précédemment acceptées sans crédit local supplémentaire ne sont pas réexaminées.

## 4. F06-R02 — Autorité et héritage local de spawn_task

**Statut : CORRIGÉ.**

### 4.1 Confrontation différentielle

P3, `outil-spawn-task` L878–889 (effets L883), distinguait explicitement l'autorité de la configuration héritée et sa portée. P4-FIX(1), L890, avait réduit cette information à une mention générale de la garde et des règles héritées, accompagnée du refus sur erreur de lecture. La version terminale, L885–896, restaure les distinctions suivantes :

| Critère initial | Restitution terminale | Résultat |
| --- | --- | --- |
| Identités distinctes | L890 distingue parent déclaratif, références de contenu et tâche appelante identifiée par le contexte. | Conforme |
| Origine de l'autorité et portée | La fiche attribue la configuration héritée au contexte appelant, en borne explicitement la copie à la partie de contrôle établie dans P3 et exclut le reste de cette copie. La sélection du profil par le parent n'est pas assimilée à cette autorité. | Conforme |
| Condition de refus | L'erreur de lecture de la configuration refuse la création ; le montage conditionnel n'est pas présenté comme inconditionnel. | Conforme |
| Préconditions et effets locaux | L888–890 conservent validation des références, sociétés, profil, repli et bornes déjà décrites ; création persistée, tentative de lien post-commit en best effort, puis demande de lancement restent distinctes. Un échec du lien ne révoque pas la création. | Conforme |
| Résultat et limites | L'ID acquitté n'établit ni seed effectif, ni admission aval, ni exécution enfant. La création HTTP et les comptes restent une voie distincte. | Conforme |
| Assertion et frontière | L894 borne B3-A05 aux schémas, références et liens de fixture, sans crédit de continuité d'autorisation, d'exécution enfant ou de panne post-commit. L890 renvoie explicitement le cycle à 04/09. | Conforme |

### 4.2 Appuis déterminants

- P2A-10178 : contrat local arbitré et borné, validation préalable, séparation création/lancement, lien parental best effort, fixture limitée ; pas de garantie d'exécution enfant.
- P2A-13436 : relecture primaire du handler, préconditions, autorité contextuelle, création/lien/lancement et limites locales.
- P2B-CAT-54, B2-M54 : identité fixe et portée défensive ; l'invocation dépend du contexte effectif.
- B3-A05, `server/spawn_task_company_test.go` : fixture centrée sur références et écritures ; pas de qualification de l'autorisation effective ou des agents aval.
- Passage primaire déjà contrôlé en P4-FINAL : [server/orchestration.go L267–382](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/orchestration.go#L267-L382), blob `72e22968ed7e67b1c1f8d16a12e933e506d18c32`. L273–276 et L303–338 séparent les références et la sélection du profil ; L341–365 établissent l'autorité et la portée conditionnelle de la configuration ; L368–374 distinguent la création et le lien. Le texte restauré concorde avec cette lecture sans la convertir en garantie de sécurité globale.

Le registre `K:outil:spawn_task` restitue la fiche corrigée ; `H04:X-06-A-CTR-02-E01` sépare l'autorité locale de l'admission/cycle (04) et de la continuité des contrôles (09). L896 fournit désormais un renvoi primaire ciblé en plus des appuis P2 existants. La correction est autonome dans TOOLS.md et ne dépend pas de la récupération de l'ancien texte JSON.

**Conclusion R02 :** la condition perdue au cours de la fusion est rétablie, ainsi que sa limite et son contexte d'autorité. Le critère initial de résolution est satisfait. F06-R02 et la partie restante de V06-009 sont closes. Il ne s'agit pas d'une qualification dynamique de la délégation, ni d'une démonstration de la continuité des contrôles sur le cycle enfant.

## 5. Contrôle différentiel de non-régression et publication

La comparaison directe de `TOOLS.md` entre les deux remises P4-FIX donne 3 103 lignes dans chaque version, dont **119 lignes physiques modifiées** : 3 dans `spawn_task` (L890/894/896), 42 dans la section d'arbitrage (dont des séparations de paragraphes), 74 dans l'index des frontières historiques (73 clauses et leur introduction). Aucune autre ligne n'est modifiée. Les autres fiches, oracles, clauses de référence et sections de couverture restent donc textuellement identiques. La comparaison de la fiche `spawn_task` avec P3 ne révèle pas de nouvelle perte déterminante au regard du critère de R02.

Le relevé des marqueurs de correction terminale du registre confirme 228 lignes annotées : 26 arbitrages, 74 connaissances (73 ancres historiques et la fiche métier), 128 transferts (127 historiques et la disposition de la fiche). La portée des nouveaux renvois a été confrontée aux clauses pertinentes sur les familles ciblées ; l'existence de la relation n'a pas été traitée comme preuve d'un nouveau comportement.

Les contrôles structurels du pilote restent acquis : 239 056 identités préexistantes, 191 relations ajoutées, 239 247 identités finales, 777 ancres conservées, aucune modification des entrées SOURCE ou des qualifications L1–L5. Ils n'ont pas fait l'objet d'une nouvelle campagne mécanique exhaustive. Les crédits L4 antérieurs demeurent bornés aux assertions statiques et à leurs fixtures ; le scénario neutralisé E:00736 reste NE. **L5 reste NE.**

### Conditions de publication

**Aucune correction technique supplémentaire n'est requise au titre de F06-R01/R02.** La version de TOOLS.md attachée à l'empreinte du § 2 peut être publiée comme référence canonique de l'étude 06, avec les registres et bilans correspondants conservés pour traçabilité selon la gouvernance du dépôt.

DOUBLE_GRAPH ne conditionne pas cette validation des contrats locaux. Les conclusions globales qui dépendent de 05 — modèle et lignée du graphe, identités, provenance, cohérence et dénominateurs communs — doivent rester qualifiées à leur portée actuelle ou être réconciliées avant toute publication comme conclusions globales. Les autorités de 04 et 09 restent distinctes du contrat local de l'outil. Les pistes de conception ne constituent pas des décisions d'architecture Argos validées.

Les limites sémantiques légitimes du § 6 de `VALIDATION_FINALE.md` restent documentées : la présente validation ne démontre pas la conservation exhaustive de toutes les clauses Markdown sans identifiant, des 415 rattachements antérieurement localisés ou des 1 087 unités sémantiques. Elle clôt les deux défauts déterminants dans leur périmètre convenu, sur la base de l'examen des propositions modifiées et de la confrontation ciblée des preuves ; elle ne suppose pas que toute réserve hypothétique ait disparu. Aucun test, programme, script ou image du corpus externe n'a été exécuté, aucun corpus primaire téléchargé ni cloné, aucune entrée modifiée et aucun dépôt, commit ou push réalisé.

**Décision terminale : VALIDÉ POUR PUBLICATION. Étude 06 techniquement clôturée à la portée statique locale déclarée.**
