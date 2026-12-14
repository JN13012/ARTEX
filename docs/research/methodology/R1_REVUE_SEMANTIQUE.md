> **REMISE TERMINALE — R1 achevé dans son périmètre documentaire statique, soumis au pilote pour R2.** Sept canoniques lus intégralement, diagnostic gelé, contre-vérifications ciblées et analyse méthodologique terminées. Aucune réinvestigation substantielle recommandée ; retouches ciblées de 01, 02, 03 et 04, reconsolidation documentaire de 06. Les archives hors Git et les consignes individuelles historiques non indexées restent non contrôlées ; aucune réserve ne bloque la remise R1. Les prérequis recommandés pour 05 et les demandes conditionnelles R3 figurent aux §8–10.
>
> Le bloc §1–5 ci-dessous est préservé **à l'identique** dans son état au gel, y compris son en-tête de phase et les formulations chronologiques intermédiaires. Le verdict terminal et les résultats post-gel figurent aux §6–10 ; ils prévalent sur toute mention d'étape encore à faire dans ce bloc historique.

# Argos V2 — R1 — Revue sémantique indépendante

**Statut : diagnostic intrinsèque complet et gelé — R1.4/R1.5 à terminer.**  
**Date :** 14 décembre 2026  
**Révision unique :** `94e4b2b99959bcb7583eec1f9198de6f4da8f61d` (`JN13012/argos`).  
**Mandat :** `R0_CADRAGE.md` (D01–D13) et `R1_MANDAT_BROWSER.md`.  
**Indépendance :** aucune revue préalable du pilote recherchée ; aucune archive de recherche, aucun registre de preuves et aucune source primaire externe consultés pour compléter le diagnostic. Aucun changement dans le dépôt.  
**Remise :** rapport Markdown unique. Les sections 1–5 constituent le diagnostic intrinsèque complet gelé avant R1.4. Les résultats post-gel sont consignés séparément.

## 1. Synthèse exécutive

### 1.1 Verdict borné

Les documents entièrement examinés montrent une base de connaissances substantielle, généralement bien au-delà d'une cartographie de symboles. Ils décrivent des contrats, leurs autorités, conditions, identités, unités, effets partiels et limites de qualification. En particulier, les trois documents Norma et AGENT_ARCHITECTURE permettent de restituer plusieurs mécanismes génériques au niveau conceptuel M4 sans devoir retourner aux implémentations.

La qualité observée dans les sept canoniques ne justifie **aucune réinvestigation substantielle des cinq études**. Ce jugement est documentaire, non une nouvelle certification de l'exactitude des sources ou de la couverture historique. 02 atteint sa finalité de cartographie ; 06 atteint une profondeur substantielle, mais nécessite une reconsolidation éditoriale et sémantique conservatrice en raison de la dispersion des clauses techniques et de leur mélange avec les registres historiques. Aucun manque systémique de connaissance n'est démontré.

| Étude | Verdict intrinsèque sur les acquis lus | Disposition principale proposée |
|---|---|---|
| 01 ARCHITECTURE | Bonne carte macro, M3 sur les autorités et interactions structurantes ; annexes de traçabilité volumineuses. | Retouche ciblée |
| 02 COMPONENTS | Carte AX/NX complète en lecture, M3 sur les responsabilités structurantes, M4 localisé ; index et transferts à actualiser. | Retouche ciblée |
| 03 NORMA_SDK | Profondeur M4 sur plusieurs familles propriétaires ; limites explicites. | Retouche ciblée |
| 03 NORMA_SDK_INTEGRATION | Bonne description des frontières natives/hôtes et de leurs divergences ; certaines connaissances métier sont détaillées à plusieurs endroits. | Retouche ciblée, avec arbitrage de propriété |
| 03 NORMA_SDK_DIFF | Bonne séparation des révisions, comportements et oracles ; valeur autonome. | Conserver |
| 04 AGENT_ARCHITECTURE | Contrats de cycle de vie riches, M4 sur les autorités, états et erreurs ; synthèse et traçabilité à mieux séparer. | Retouche ciblée |
| 06 TOOLS | 66 fiches et clauses substantielles ; M4 sur plusieurs contrats, mais connaissances uniques dispersées parmi répétitions et historiques. | Reconsolidation documentaire |

**Priorité avant DOUBLE_GRAPH :** arbitrer R2 sur les frontières de 05, les identités des deux graphes, la provenance, l'admissibilité de la preuve, le Coverage Ledger, les digests et l'héritage. Le minimum est une carte de responsabilités et de renvois précis, non la migration complète D13 ni une nouvelle qualification dynamique. Les contre-vérifications post-gel doivent résoudre ou expliciter les doutes critiques avant décision du pilote.

### 1.2 Principaux acquis et critiques

- **Acquis A : profondeur sémantique.** Les contrats ne se réduisent pas à une description nominale. Les divergences entre données persistées, caches, projections et opérations en cours sont souvent expliquées, ainsi que les limites d'un acquittement.
- **Acquis B : prudence épistémique.** Les auteurs distinguent généralement preuve statique, oracle lu, résultat non exécuté, scénario conditionnel et garantie non démontrée. Cette prudence est utile à une future conception indépendante.
- **Critique C : coût de navigation.** Il existe des renvois épinglés et de bons index locaux, mais certains contrats sont répartis entre plusieurs niveaux de documentation sans chemin unique de consultation. Des références historiques entières ou des annexes de registre restent au voisinage du texte canonique.
- **Critique D : propriété des connaissances.** 03-INTEGRATION et 04 couvrent des interactions communes nécessaires ; des détails de domaine (preuve, digest, ledger) figurent aussi dans 02 et 06. Il faut distinguer contrat propriétaire, contrat d'interface et résumé contextuel, sans supprimer une information unique.
- **Critique E : accès à la chaîne de preuve.** Le texte est consultable sur GitHub ; les registres de certaines études sont indiqués hors Git. Le lecteur Browser ne dispose pas actuellement d'un accès démontré à ces archives. D13 répond à cette contrainte si la migration préserve toutes les qualifications et références.

## 2. Corpus épinglé, méthode et attestation de lecture

### 2.1 Révision, fichiers et accès

Tous les sept chemins actuels se trouvent directement sous `docs/research/references/artex/`, non dans la future arborescence D13. Leur accessibilité au commit demandé a été vérifiée par lecture distante GitHub. Les SHA ci-dessous sont les **identifiants de blobs Git retournés par l'intégration**, pas des SHA-256 recalculés des fichiers. Les nombres de lignes proviennent du découpage textuel par saut de ligne (dernière ligne vide éventuelle comprise). Le sondage de métadonnées et le relevé des titres ne valent pas lecture sémantique.

| Code | Canonique à la révision demandée | Blob Git | Caractères | Lignes | État |
|---|---|---|---:|---:|---|
| A | [ARCHITECTURE.md][A] | `27d35810fa9c34ee4ca8fb12a615e53d956d4989` | 148621 | 1529 | Complet |
| C | [COMPONENTS.md][C] | `6c22fbe4d3f1c184a40ad8739a7417a790c5c3da` | 322931 | 3254 | Complet |
| N | [NORMA_SDK.md][N] | `95459189c4390ad76d79c5c00ebd0cc45a577252` | 109821 | 564 | Complet |
| I | [NORMA_SDK_INTEGRATION.md][I] | `ccbd1ebd44601f2e83f91ed44b3bf4f9d08c4459` | 97891 | 498 | Complet |
| D | [NORMA_SDK_DIFF.md][D] | `bfbc7b9ff74b86fec92528ee45064fae99f8e21a` | 21701 | 128 | Complet |
| G | [AGENT_ARCHITECTURE.md][G] | `8eebba67e02f2be113c5d2d344955bae91bcdf55` | 145622 | 707 | Complet |
| T | [TOOLS.md][T] | `9781abe39fb4f6903ae3f99340016b8c56181773` | 527084 | 3104 | Complet |

Les valeurs de volume sont des longueurs de chaînes textuelles retournées, non des octets, mots, tokens ni mesures de qualité. Les lignes Markdown sont très inégales en longueur : ne pas utiliser leur pourcentage comme score de maîtrise.

### 2.2 Plages effectivement lues

| Code | Plages lues du corps et des références | Reste à lire |
|---|---|---|
| A | 1–74 ; 75–204 ; 205–388 ; 389–570 ; 571–764 ; 765–1013 ; 1014–1182 ; 1183–1350 ; 1351–1529 | Aucun |
| C | Checkpoint 1–876 et 2244–2260 ; reprise 877–1015 ; 1016–1175 ; 1176–1340 ; 1341–1510 ; 1511–1680 ; 1681–1850 ; 1851–2020 ; 2021–2243 ; 2261–2450 ; 2451–2600 ; 2601–2900 ; 2901–3254 | Aucun |
| N | 1–90 ; 91–155 ; 156–271 ; 272–373 ; 374–486 ; 487–564 | Aucun |
| I | 1–94 ; 95–195 ; 196–305 ; 306–421 ; 422–498 | Aucun |
| D | 1–45 ; 46–128 | Aucun |
| G | 1–82 ; 83–164 ; 165–276 ; 277–346 ; 347–439 ; 440–552 ; 553–707 | Aucun |
| T | Checkpoint 1–170 (troncature compensée par 60–110), 1044–1158 ; reprise 171–285 ; 286–414 ; 415–545 ; 546–675 ; 676–805 ; 806–925 ; 926–1043 ; 1159–1300 ; 1301–1440 ; 1441–1600 ; 1601–1760 ; 1761–1920 ; 1921–2080 ; 2081–2240 ; 2241–2400 ; 2401–2560 ; 2561–2710 ; 2711–2810 (troncature compensée par 2711–2739, 2740–2770 et 2770–2810) ; 2811–2865 ; 2866–2920 ; 2921–2975 ; 2976–3030 ; 3031–3068 ; 3069–3104 | Aucun |

Les plages cumulées couvrent les sept fichiers sans intervalle manquant ; la dernière ligne vide éventuelle n'a pas de contenu sémantique. Les deux blobs C/T ont été reconfirmés au même pin. Certaines restitutions ont remplacé sans perte les préfixes répétitifs d'URL par AX@pin ou F@pin : chemins, ancres, identifiants et texte conservés. Les restitutions tronquées ont été compensées. Les 101 ancres AX et 39 NX de C, ainsi que les 66 ancres outil de T, ont été dénombrées séparément par extraction lexicale ; ce n'est pas un crédit sémantique. Aucun des cinq documents précédemment terminés n'a fait l'objet d'une nouvelle revue générale. Avant le gel, aucune cible primaire ni archive de preuve n'a été ouverte.

Documents de contexte : [`AGENTS.md`][RULES], [`docs/research/README.md`][RESEARCH], [`docs/research/references/artex/README.md`][INDEX] consultés au même commit, pour les règles et le périmètre. Les synthèses, décisions de conception, consignes détaillées supplémentaires et documents historiques ne sont pas ouverts avant le gel global. Les pins ARTEX, Norma F/C/O/P et historiques Argos restent ceux cités par les canoniques ; aucune substitution de révision.

### 2.3 Convention de jugement

R0 D03 : M1 identification ; M2 compréhension ; M3 maîtrise des responsabilités, interactions et limites ; M4 reconstruction conceptuelle des contrats significatifs ; M5 amélioration argumentée ; M6 extension justifiée. Une plage est utilisée lorsqu'une famille comprend des éléments d'inventaire et des contrats plus profonds. Les attendus sont adaptés au rôle des études 01/02 (carte, M3), 03/04/06 (contrats propriétaires significatifs, M4), et aux parties périphériques (M1–M2). Un transfert explicite n'est pas une lacune si sa frontière est intelligible et l'étude propriétaire prévue. M5/M6 ne sont pas décernés pour une simple liste de questions ni pour une hypothèse non qualifiée.

L1–L5 historiques restent inchangés. Aucun score de couverture de code, aucune moyenne de maîtrise et aucune mesure de tokens ne sont déduits de la présente lecture. Les appréciations M concernent le **contenu transmis**, sous réserve de sa fidélité aux pins. Elles n'attestent ni l'exécution, ni l'absence de défaut, ni la capacité à recréer un produit entier.

Dans la suite : **O** = observation du texte, **I** = inférence documentaire, **R** = recommandation, **ND** = non déterminable. Les emplacements `A`, `C`, `N`, `I`, `D`, `G`, `T` renvoient aux fichiers épinglés de §2.1 ; lorsqu'un titre ou une plage est fourni, il désigne ce texte et non une nouvelle preuve primaire.

## 3. Diagnostic intrinsèque figé — sept documents, avant preuve

### 3.1 ARCHITECTURE (01)

| Famille / emplacement | Attendu | Observable | Appréciation et limite |
|---|---|---|---|
| Cadre, topologie, inventaires — A §1–3, L7–204 | M1–M3 | M1–M3 | O : distingue processus, modules et ressources ; inventaire approprié. Ne confond pas dépendance logique et isolement. |
| Dépendances et assemblage — A §4–6, L205–428 | M3 | M3 | O : graphe d'import, injection et frontières natives/hôtes ; une arête d'import n'établit pas l'activation d'une capacité. Versions déclaratives. |
| Démarrage, orchestration, rôles — A §7, L429–503 | M3 | M3 | O : carte du démarrage, autorités Manager/Engine et deux boucles de traitement. Les prédicats exacts de cycle de vie sont légitimement délégués à 04. |
| Persistance et restitution — A §8, L504–683 | M3 | M3, localement M4 | O : propriétaires SQL, stockage trafic, blobs, projections, journaux et archives différenciés. Cohérence inter-stores limitée, pas de transaction distribuée implicite. |
| Contexte et interactions — A §9–10, L684–764 | M3 | M3 | O : distingue digests métier, NOA, compaction classique, mémoire et questions latérales. Les mécanismes de fidélité relèvent des études spécialisées. |
| Configuration et sécurité — A §11–12, L765–942 | M3 | M3 | O : paramètres et conditions contextualisés. Garanties réelles d'isolement et de révocation transférées ; ne pas assimiler un mode déclaré à son effectivité. |
| Corrections, synthèse — A §13–14, L943–1013 | Synthèse | Utile, partiellement redondante | O : rectifications motivées et questions ouvertes. I : préserver l'historique mais rapprocher le lecteur de la version actuelle des contrats. |
| Annexes A/B/C et références — A L1014–1529 | Traçabilité / M1–2 | M1–2 + appui | O : acquis historiques, registres détaillés, notices et références épinglées. I : registre B relève principalement de la traçabilité D06 ; les avertissements de portée et les conclusions techniques ne doivent pas disparaître. |

**Appréciation.** Ce document remplit son rôle de carte générale. La profondeur attendue n'est pas la même que celle de 03 ou 04. Reprendre ses composants spécialisés dans un catalogue M4 complet serait une redondance. Les annexes sont un bon matériau de migration D13, non un motif de réinvestigation.

**Retouches candidates :** un index orienté responsabilités/autorités, des renvois ciblés vers les études propriétaires, clarification du vocabulaire des originaux/projections dans la mémoire, et externalisation des détails de rapprochement historique après inventaire de non-perte. Références de contrôle : [A §8–10][A-STORES], [A §13–14][A-END], [A annexes][A-ANN].

### 3.2 COMPONENTS (02)

| Famille / emplacement | Attendu | Observable | Appréciation et limite |
|---|---|---|---|
| AB-01 mandat et composition, L1–103 | M1–M3 | M1–M3 | O : définitions contrat/oracle/interprétation, inventaire et graphe hôte–SDK. Les niveaux de profondeur historiques D1–D3 ne sont pas équivalents à M1–M6. |
| AB-02 socle, runtime et distribution, L104–250 | M1–M3 | M1–M3 | O : fiches par propriétaire, distinction configuration, build, état et disponibilité ; sécurité et distribution transférées. |
| AB-03 engagements, admission, Engine, budget, activité, L251–489 | M3 | M3 | O : rôle de la file durable, de la file conversationnelle, de l'outbox et du SSE ; diagramme DGM-02 intelligible. Les contrats M4 de G enrichissent sans invalider ce rôle de carte. |
| AB-04 persistance, catalogue, graphes, ledger, L490–739 | M3 | M3, localement M4 | O : distingue identité d'actif, affiliation, provenance et couverture ; synthèse des frontières transactionnelles. Propriété M4 de 05 à établir. |
| AB-05 constats, preuves, rapports, L740–876 | M3 | M3–M4 | O : définition de l'identité de snapshot, des empreintes de corps, de la version de preuve et de la fraîcheur. DGM-05 représente correctement leurs autorités distinctes selon le texte. |
| AB-06.01 rôles, sessions, administration, L877–958 | M3 | M3 | O : identités, rôle, configuration persistée et montage par session distingués ; I/G nécessaires pour les conditions détaillées de cycle. |
| AB-06.02 outils, catalogue, MCP, L959–1008 | M3 | M3 | O : métadonnée, callable, visibilité, projection lexicale et activation distinctes ; AX-PROJECTION donne seuil, borne et repli. T approfondit les interfaces ; 07/09 portent gouvernance/autorité. |
| AB-06.03 conversations, contexte, fournisseurs, L1009–1091 | M3 | M3 | O : sélection, reprises de transport et de run, limites de contexte et responsabilités de la question latérale ; N/I/G portent les divergences détaillées. |
| AB-06.04 observabilité, L1092–1128 | M3 | M3 | O : AX-LLM-TRACE distingue rapprochement exact, ambigu et indisponible ; unité d'appel, capture, attribution et fin inconnue ne sont pas un seul compteur. 10 devra préserver ces clauses. |
| AB-07.01 confiance, règles, approbations, L1129–1195 | M3 | M3 | O : déclaration de contrainte, autorisation, décision et effet distincts ; limites de preuve d'une garde locale ; 09 légitime. |
| AB-07.02 notifications et messagerie, L1196–1263 | M3 | M3 | O : états de livraison, consommation d'approbation avant décision, curseur et remises séparés ; concurrence et livraison réelle non démontrées. |
| AB-07.03 réseau, capture, stockage, L1264–1338 | M3 | M2–M4 | O : AX-TRAFFIC/AX-FTS/HAR distinguent capture, index et observation ; M4 local sur le contrat pending/done (E02b). Politique réseau complète et durabilité transférées 09/10. |
| AB-07.04 traitements et transports facultatifs, L1339–1404 | M2–M3 | M2–M3 | O : responsabilités séparées, bornes et erreurs locales ; ne pas étendre le crédit à un transport réel. |
| AB-08.01 console Web, L1405–1468 | M2–M3 | M2–M3 | O : parcours et consommateurs, modes de build/mock, projections et identité de fusion ; absence d'oracle d'expérience utilisateur globale légitime. |
| AB-08.02 présentation, navigateur, extension, L1469–1525 | M2–M3 | M2–M3 | O : représentation compressée/brute et validateur de cache, bail et processus, capture et affichage ; distinguer état visible et réel. |
| AB-09.01 session, boucle, événements, L1526–1585 | M3 | M3 | O : cartographie des contrats de session et événements ; N propriétaire de l'ordre et des cas de terminaison. |
| AB-09.02 dispatch, schéma, politiques, sorties, L1586–1657 | M3 | M3 | O : validation, mutation de hook, garde et effet sont séparés ; N/T précisent l'interface et les effets locaux. |
| AB-09.03 primitives locales/facultatives, L1658–1800 | M1–M3 | M1–M3 | O : primitives, options, état et capacités différées ; détail lexical de mémoire et limites d'activation, aucun déploiement présumé. |
| AB-09.04 fournisseurs et trames, L1801–1852 | M3 | M3 | O : normalisation d'événements et différences de protocoles ; complément N/D/I. |
| AB-10.01 compaction et archivage, L1853–1902 | M3 | M3–M4 | O : historique et projection, état durable et effets d'archive distincts ; diagramme utile. |
| AB-10.02 projection, reconstruction et adaptation, L1903–2004 | M3 | M3–M4 | O : distinctions live/replay, Save cache avant disque, restauration et limites de l'oracle local ; N demeure propriétaire des détails. |
| AB-11.01 évaluation et artefacts auxiliaires, L2005–2047 | M1–M3 | M2–M3 | O : absence de recette/artefacts référencés, unité de score et limites des oracles ; le nom mean_gate_score_of_6 et le maximum déclaré de cinq invitent à distinguer métrique nominale et calcul effectif. 11 doit résoudre ce point, pas une reprise de 02. |
| AB-11.02 exemples/distribution Norma, L2048–2086 | M1–M3 | M1–M3 | O : exemples illustratifs, exigences Go déclarées à deux endroits ; pas de crédit d'installation ou de compatibilité effective. |
| AB-12, Q-01–21, index, références, L2087–3254 | Synthèse / traçabilité | M2–M3 orientation | O : questions et limites liées aux responsabilités, 140 ancres AX/NX ; références épinglées et compléments. Les destinations déjà publiées doivent pointer vers la réponse précise et son résidu, non un chapitre entier. |

**Appréciation complète — retouche ciblée.** C remplit le rôle de cartographie M3, sans devoir devenir la duplication M4 des études spécialisées. Les 101 AX et 39 NX sont des unités d'orientation, pas une preuve de complétude sémantique. Il faut conserver les fiches et les détails uniques (trace ambiguë, livraison, FTS pending/done, calculs de score, variantes de représentation), puis créer des liens de résolution pour Q-01–21. Les transferts 07–11 restent légitimes. Pour 05, C est la carte des autorités et non le modèle métier exhaustif. Les connaissances M4 locales ne sont pas à réduire à un simple lien historique avant vérification de leur présence chez le propriétaire.

**Point de vigilance :** AB-01 expose plusieurs populations de lecture A/B et historiques. Elles ont des unités distinctes et ne valent pas score M. D13 devrait conserver ces données dans la traçabilité et maintenir dans le canonique une brève explication des périmètres et limites. Pas de lacune systémique justifiant R3 en 02 ; préciser seulement les questions encore réellement ouvertes auprès de leurs propriétaires.

### 3.3 NORMA_SDK (03 — natif)

| Famille / emplacement | Attendu | Observable | Appréciation et limite |
|---|---|---|---|
| Architecture et Session, N L5–90 | M4 | M4 | O : construction, options, état de tour, adoption du terminal, historique, fermeture et annulation. Distinction essentielle entre présence d'une option et montage effectif. |
| Dispatch, hooks, schémas et résultats, N L91–113 | M4 | M4 conceptuel | O : visibilité, décision, validation et résultat ne se substituent pas les uns aux autres. Décrit des effets et frontières de contrôles, non une garantie de sécurité globale. |
| Primitives locales et ressources de processus, N L114–155 | M3–M4 | M3–M4 | O : modalités de durée, résultats, rétention et ressources ; portée par plateforme et instance. Les usages opérationnels ne sont pas reconstruits ici. |
| MCP et corrélation, N L156–196 | M4 | M4 | O : échanges, identités, vie du client, traitement des erreurs et limites de fermeture. Les transports hôtes restent en I. |
| Mémoire, skills, Plan/Todo, N L197–225 | M3–M4 | M3–M4 | O : écritures Markdown, métadonnées et index, identité/visibilité ; options natives distinctes de la gouvernance hôte. |
| Compaction classique, N L226–243 | M4 | M4 | O : estimations, bornes, conservation du contexte, branches d'échec. Ne revendique pas de fidélité totale de la synthèse. |
| CLI, exemples et distribution, N L244–271 | M1–M2 | M2–M3 | O : rôles illustratifs et limites de représentativité ; la présence d'un exemple ne prouve pas le montage ARTEX. |
| Délégation native et coordination locale, N L272–305 | M3–M4 | M3–M4 | O : frontières d'identité, de conversation et de ressources ; ne pas confondre avec coordination métier de G. Analyse limitée aux contrats génériques autorisés. |
| Fournisseurs, formats, usages et retries, N L306–373 | M4 | M4 | O : différences de sémantique des événements, fin, usage et couches de reprise. Bon support à une comparaison de compatibilité. |
| NOA : projection, identités, compression et seuils, N L374–486 | M4 | M4 | O : données, transitions, conditions, unités et archives ; projection distincte des données d'origine. Limites de cohérence et estimations conservées. |
| Transcript, registre, archives et rejeu, N L487–564 | M4 | M4 | O : plusieurs écritures, adoption et récupération, distinction live/replay et critères des fixtures. Fort exemple de contrat reconstructible sans exécution. |

**Appréciation.** La précision du document répond à D05/D07. L'explication est suffisamment approfondie pour permettre une conception conceptuelle équivalente des mécanismes échantillonnés. Les limites des tests, de la causalité du transcript, des écritures de fichiers et de la fidélité NOA sont de véritables connaissances, pas des réserves administratives à éliminer. Le gain potentiel se situe dans la navigation : une carte d'entrée par mécanisme et une distinction plus immédiatement accessible entre API publique, données, invariants et limites. Pas de demande d'investigation générale.

### 3.4 NORMA_SDK_INTEGRATION (03 — hôte)

| Famille / emplacement | Attendu | Observable | Appréciation et limite |
|---|---|---|---|
| Dépendance et cinq compositions, I L6–39 | M4 | M4 | O : identité et continuité par rôle, paramètres, montage conditionnel ; distingue les listes d'outils nil et non nil vides et leur point d'observation. |
| Catalogue, contrôles et effets, I L40–66 | M4 | M4 | O : augmentation, filtrage, résolution, projection et autorité indépendants. Les qualifications de sécurité restent locales. |
| Objets métier et supervision, I L67–94 | M3–M4 interface | M4 | O : provenance et erreurs partielles de lots, écritures multi-stores, demande opérateur. I : une partie du détail du domaine appartient à 05/06 ; conserver ici la conséquence sur le montage. |
| Skills, MCP et ressources, I L95–125 | M4 | M4 | O : état de composition, connexion, visibilité, cleanup et transport ; autorité indépendante du schéma publié. |
| Retester, I L126–195 (dont références) | M3–M4 interface | M4 | O : admission, verdict préparé, scellement et statut final distincts. L'écriture et le verdict ne certifient pas la vérité du constat. |
| Providers, routeur, Pool, retries, usage, I L196–305 | M4 | M4 | O : différentes frontières d'engagement, identité, comptabilisation, cache et persistance. Une tentative logique n'est pas un échange physique. |
| Side Questions et compatibilité terminale, I L306–358 | M4 | M4 | O : ED-002 localisé et conditionnel, capture et Answer, générations et snapshots. Les oracles simulés ne tranchent pas la compatibilité effective. |
| Cycle hôte et budgets, I L359–389 | M3–M4 interface | M4 | O : runtime, claim, fin et notification, réserve et coût. Redouble certains contrats de G ; l'angle SDK demeure utile. |
| NOA hôte, continuité et restauration, I L390–421 | M4 | M4 | O : montage, échec et repli, autorités indépendantes, paquet et état NOA, écart statique post-commit. |
| Correspondances NX et transferts, I L422–498 | M3 / traçabilité | M3 | O : rattache les 39 responsabilités et donne les suites 04–12. La table est une bonne carte d'intégration ; les liens historiques doivent rester qualifiés. |

**Appréciation.** I apporte une valeur propre que ni N ni G ne peuvent remplacer seuls : une capacité native n'existe dans le produit que selon sa composition, son point d'appel et ses ressources. Les trois documents Norma sont complémentaires. La limite principale de I n'est pas une profondeur insuffisante, mais le risque d'en faire une deuxième référence de cycle de vie et de données métier. D08 impose de conserver les contrats de montage et de renvoyer les détails dont l'autorité est ailleurs, seulement après comparaison clause par clause.

### 3.5 NORMA_SDK_DIFF (03 — différentiel)

| Famille / emplacement | Attendu | Observable | Appréciation et limite |
|---|---|---|---|
| Filiation et pins, D L5–28 | M3–M4 | M3–M4 | O : distingue C/F/O/P, arbres et changements de chemins ; absence de tag amont résolu distincte de la substitution déclarée. |
| Représentation et reprise, D L29–38 | M4 | M4 | O : différences de conservation de certains blocs et métadonnées, portée par révision. |
| NOA et variantes de compaction, D L39–52 | M4 | M4 | O : différences de comportement et de représentation, sans prétendre une équivalence universelle. |
| Ressources, permissions et confidentialité, D L53–64 | M3–M4 | M3–M4 | O : différences d'états, préconditions et portée plateforme ; pas de garantie effective déduite d'un diff. |
| Watchdog O, D L65–70 | M3–M4 | M3–M4 | O : responsabilité locale propre à la variante, unité de mémoire et limites de portée. |
| Synchronisation P, D L71–76 | M4 | M4 | O : distinction du contexte partagé et des appels qui ont déjà capturé leur référence ; limite d'un test de timeout pour la concurrence. |
| Oracles et liens, D L77–128 | M3–M4 / appui | M3–M4 | O : différences de fixtures, assertions et code traitées séparément. |

**Appréciation.** Ce document est une référence différentielle et non une troisième description exhaustive de la même API. Son volume textuel plus faible ne traduit pas une insuffisance. La reconstruction attendue est celle du changement et de sa conséquence, non du SDK complet. Le conserver séparément répond à D10. Certaines références larges peuvent faire l'objet d'une précision après le gel global, sans remodeler le document.

### 3.6 AGENT_ARCHITECTURE (04)

| Famille / emplacement | Attendu | Observable | Appréciation et limite |
|---|---|---|---|
| Autorités, démarrage, montages — G §1, L17–82 | M4 | M3–M4 | O : handle, runtime, durabilité, démarrage et arrêt distincts ; carte de composition, renvoi utile à 03. |
| Goals, admission et signaux — G §2.1–2.4, L83–164 | M4 | M4 | O : création vs lancement, qualification de preuve, états de fin, compensation et identité de tentative. Modèle des graphes transféré à 05. |
| Claims et règlement — G §2.5–2.6, L165–197 | M4 | M4 | O : automate, générations, propriétaires, prédicats SQL, limites d'effet tardif ; autorités terminales non homogènes. |
| Rôles, bindings et auxiliaires — G §3.1–3.3, L198–~246 | M4 | M4 | O : compositions, contrôles, rôle consultatif, compaction métier et frontières de ressources. Les données de digests relèvent de 05/08. |
| Supervision et réponses latérales — G §3.4–3.5, jusqu'à L276 | M4 | M4 | O : réponse, pause, identité, annulation et version durable distinctes. ED-002 renvoyé vers I. Confidentialité globale transférée. |
| Fournisseurs et caches — G §4.1–4.3, L277–~312 | M4 | M4 | O : précédence, disponibilité, révisions et caches, compatibilité d'appels. L'interface protocolaire appartient à 03. |
| Budget et échéances — G §4.4–4.5, jusqu'à L346 | M4 | M4 | O : unités, marge, reste, admission, absence de réservation atomique, D-025 et portée des oracles. |
| Cycle de vie et archives — G §5.1–5.2, L347–~385 | M4 | M4 | O : cas d'arrêt, compensation, reprise et écart multi-store post-commit. La qualification de restauration appartient à 10/11. |
| Scheduler, Outbox — G §5.3–5.4 | M4 | M4 | O : clés, checkpoints, files, ordre et garanties bornées. Distinction livraison, notification, stockage. |
| Reporter/Retester — G §5.5–5.6, jusqu'à L439 | M4 | M4 | O : version de preuve, état de vérification, publication, verdict et métriques différenciés. |
| Garanties, oracles, couverture, enseignements — G §6.1–6.4, L440–~515 | M3–M5 | M3–M4, axes M5 | O : tableaux de portée et limites très utiles ; les propositions de comparaison restent des questions, pas des alternatives validées. Couverture et accès au registre sont administratifs. |
| Continuité V2/V1/C et références — G §6.5–6.7, jusqu'à L707 | Synthèse / traçabilité | Utile | O : préservation d'acquis et références historiques. Un lien de non-perte déclaré ne constitue pas une relecture historique indépendante de R1. |

**Appréciation.** C'est une référence de cycle de vie et d'autorité, pas uniquement une description des rôles LLM. Les erreurs, états concurrents et conditions de transition rendent intelligibles des divergences qu'une architecture nominale aurait masquées. Les scénarios conditionnels sont généralement correctement séparés des incidents constatés. Les pistes M5 restent proportionnées : le document ne prétend pas avoir évalué les alternatives ni leur coût.

Deux sujets appellent une retouche de restitution, pas une nouvelle campagne : le regroupement des prédicats d'échéance autour de D-025 (éviter une phrase générale interprétée comme règle universelle) et la navigation depuis les rôles vers leurs propriétaires de contrats SDK/domaine. Le déplacement des annexes administratives doit préserver les résultats historiques et les avertissements qui conditionnent leur interprétation.

### 3.7 TOOLS (06)

| Famille / emplacement | Attendu | Observable | Appréciation et limite |
|---|---|---|---|
| États d'un outil et sens probatoire — T L1–26 | M3–M4 | M3–M4 | O : distinguer déclaration, disponibilité, exposition, invocation, autorisation, réussite et preuve ; très bonne entrée conceptuelle, utile à tout le corpus. |
| Distribution, versions, licences — T L27–140 | M1–M3 | M1–M3 | O : inventaire séparant exécutables, bibliothèques et ressources ; versions déclarées et qualification effective distinctes. Quelques répétitions de tableaux ; conserver les identités et sources. |
| Catalogue et composition — T L141–149 | M4 | M3–M4 sur la synthèse | O : différence clé, nom, instance, schéma, binding et autorité. Les fiches détaillées restent à lire. |
| Effets métier et délégations — T L150–170 | M4 | M4 local | O : canaux d'erreur, écritures partielles, identités et acquittements. La profondeur réelle par interface reste à évaluer dans les fiches. |
| Fiches actifs, sociétés, scope, ingestion — T L171–293 | M4 interface | M3–M4 | O : upsert, erreurs d'item et effets annexes, lecture par sélecteur, imports distincts. Succès de ligne ne prouve ni provenance annexe ni complétude. |
| Fiches graphe, faits, buts et couverture — T L294–516 | M4 interface | M4 local | O : fenêtres et identités, formes de record_fact, corroboration et états, écritures de prove_goal séparées, effet partiel ledger ; l'indicateur verified de capacité n'est pas une validation universelle. 05 propriétaire du modèle. |
| Fiches constats, retests, Traffic — T L517–661 | M4 interface | M4 local | O : ID autonome et ID de nœud, versions, preview et corps, marqueurs et totaux, rapport puis vérification, retest préparé puis scellé ; ne pas assimiler les états homonymes. |
| Fiches supervision, délégation, traces — T L662–923 | M4 interface | M3–M4 | O : attente de règlement, demande et consommation, lecture de traces bornée, returned_step_ids non nécessairement rendus, statut de bail et réservation distincts ; métadonnée read/write non normative. G/09 propriétaires du cycle et de l'autorité. |
| Fiches administration, connaissances, ressources — T L924–1043 | M2–M4 | M3–M4 | O : création/mise à jour, masque, valeurs par défaut, état de santé mémorisé, discovery distincte, gestion de skill et effets partiels ; qualité du pack en 07. |
| Norma et cycle de vie — T L1044–1059 | M3–M4 interface | M3–M4 | O : synthèse des autorités, conditions de montage et ressources ; renvoi à 03. |
| Ingestion — T L1060–1076 | M4 | M4 local | O : états de décodage, préfixes partiels, compteurs, provenance et écritures ; pas de preuve d'absence à partir d'une projection vide. |
| MCP, personnalisés, skills — T L1077–1098 | M4 interface | M3–M4 local | O : contrat par transport et étapes distinctes de santé, découverte, montage, retour et cleanup. |
| Navigateur/capture/traffic — T L1099–1109 | M4 interface | M3–M4 local | O : distingue identités d'import, représentations, index et preuves ; les garanties globales sont transférées. |
| Enseignements, niveaux, frontières — T L1110–1158 | M3–M5 / traçabilité | M3, axes M5 | O : propositions d'ingénierie explicites et coûts à évaluer ; compteurs historiques correctement distingués dans ce passage. |
| Arbitrages locaux — L1159–1355 | M3 interface / traçabilité | M3 | O : dispositions de périmètre et relations UI/handlers, distinction projection périmée ou vide et absence réelle ; valeur de navigation mais dispersion. |
| Contrats historiques 02/04 — L1356–2645 | M3–M4 / appui | M2–M4 | O : 257 blocs de frontière numérotés mêlent résumés, origines, dispositions et prédicats d'oracles. Certains ajoutent une branche ou condition unique, d'autres répètent une fiche ; préserver les fixtures et limites dans la preuve et les connaissances uniques chez le propriétaire. |
| Branches complémentaires — L2646–2666 | M4 interface | M3–M4 | O : fermeture et attentes, rôles, transport/effets, génération de capture, budget et FTS, identité MCP et cleanup. Ces éléments ne sont pas de simples métadonnées. |
| Oracles statiques — L2667–2739 | Appui L4, M3–M4 | M3–M4 | O : 63 fiches avec au moins un lien annoncé, conditions précises, tests refus/montage ≠ effet métier. Le tableau est précieux, mais la population ne mesure pas une réussite ou une complétude. |
| Clauses distribution et catalogue — L2740–2806 | M1–M4 | M2–M4 | O : différences de packaging, version et contrôle de build, seed/reset/refresh, filtres et usage. Reprises quasi verbatim et phrases de réconciliation à séparer. |
| Clauses métier et Norma — L2807–2923 | M4 interface | M3–M4 | O : ordre des écritures, modes d'erreur, valeurs de défaut, exceptions d'assemblage, attribution et clôture ; renvoyer N/I/G sans perdre les nuances du consommateur. |
| Clauses ingestion — L2924–2978 | M4 | M4 local | O : seuil avant fan-out, préfixes, source dégradée, identité et effets de stockage, scope et cardinalité. |
| Clauses MCP/custom et navigateur/capture — L2979–3074 | M3–M4 | M3–M4 | O : première page, projection de résultat, propriétés de transport, CRUD, cache, montage, cycle des ressources et représentations ; 07/09/10 propriétaires des garanties générales. |
| Comparaison V2 et limites — L3075–3104 | M3–M5 | M3, pistes M5 | O : questions de conception sans décision prématurée ; quelques clauses uniques (fallback prompt, qualité de rapport, diffusion non bloquante) en fin de référence. |

**Appréciation complète — reconsolidation documentaire, non réinvestigation.** Les 66 fiches (65 clés fixes et un helper historique) ont été lues, puis les arbitrages, contrats de frontière, oracles et clauses. Les connaissances propriétaires significatives sont souvent M4, avec des limites correctement qualifiées et un bon modèle d'entrée. Le texte permet de reconstruire les interfaces, pas l'intégralité de tous leurs effets ni la sécurité d'un déploiement. L'exhaustivité du catalogue dynamique n'est ni revendiquée ni démontrée par ces 66 fiches. Le dénominateur déclaré des oracles ne doit pas servir de score M.

La difficulté n'est pas seulement le volume (527 084 caractères) : la même distinction technique est exposée dans une fiche, un contrat historique puis une clause complémentaire, parfois avec des fragments quasi identiques de rapprochement A/B. Exemple : record_fact, ancres `outil-record-fact`, `clause-037`, `clause-125`, `clause-276` ; l'oracle de forme et celui de lot ne prouvent pas la même chose. À l'inverse, `clause-134` (reset différent du seed), `clause-127` (IDs retenus vs détails rendus), `clause-310` (done ≠ index écrit), `clause-a-13518` (qualité indisponible vs ligne absente, rapport périmé) et les limites d'oracles de la table L2667–2739 doivent rester techniquement accessibles. Une simple suppression des annexes ferait perdre des comportements. Réorganiser chaque fiche autour de contrat, états/erreurs, effets, limites et liens ; synthétiser les répétitions réellement équivalentes ; conserver les identités et preuves historiques dans la traçabilité, avec renvois locaux. Ne déplacer aucune clause sans disposition de non-perte. Le statut éditorial de l'en-tête (P4-FIX soumise à validation vs index publié) reste à vérifier post-gel.

### 3.8 Synthèse selon les dimensions R1.2

| Dimension | Résultat intrinsèque global | Suite |
|---|---|---|
| Pertinence | Forte pour les sept ; C remplit la cartographie et T le contrat local, mais l'appui administratif masque parfois la connaissance. | Identifier le rôle de chaque section, non la longueur. |
| Profondeur | M3 attendu des cartes généralement atteint ; M4 observable sur plusieurs familles propriétaires 03/04/06. | Préserver les détails significatifs de C/T et les lier aux propriétaires. |
| Précision | Conditions, autorités et erreurs généralement précises ; terminologie et périmètre peuvent dépendre de plusieurs documents. | Unifier les définitions et ancrer les exceptions. |
| Complétude interne | Bonne sur les épreuves §4 ; pas de démonstration globale par échantillonnage. | Les questions transférées et les conditions réellement indéterminées restent distinctes des lacunes documentaires. |
| Interactions | Frontières hôte/SDK, persistance/projection et contexte/état métier bien explicitées. | Matrice de propriété §5, particulièrement avant 05. |
| Abstraction/fidélité | Détails significatifs conservés ; certains passages demandent une familiarité avec les noms du code. | Ajouter synthèses conceptuelles et glossaire, sans effacer valeurs et prédicats. |
| Reconstruction | Plusieurs mécanismes génériques reconstructibles conceptuellement. | Ne pas en déduire une qualification dynamique ou une architecture offensive. |
| Analyse critique | Contre-exemples statiques et limites d'oracles nombreux et utiles. Pistes d'alternatives présentes, résultats comparatifs non établis. | Maintenir M5/M6 comme propositions à argumenter, non objectifs de volume. |
| Organisation | La séparation A/C/N/I/D/G/T est raisonnable ; intersections légitimes et recouvrements à disposer. | D13 et règles propriétaires ; ne pas fusionner mécaniquement. |
| Redondance/efficience | Certaines répétitions apportent le point de vue du consommateur ; d'autres sont candidates à une synthèse avec renvoi. | Comparer les clauses et les conditions avant suppression. |
| Traçabilité | Pins, ancres, références et identifiants nombreux. Une partie du registre nécessite un accès local non établi. | R1.4 post-gel, puis inventaire D13. |

## 4. Épreuves de reconstruction conceptuelle

Les épreuves suivantes sont réalisées exclusivement à partir des textes lus. Elles portent sur des mécanismes d'ingénierie génériques, de durabilité et d'intégrité des données. Elles ne constituent ni un design produit Argos, ni une procédure d'exploitation, ni une implémentation de capacités offensives. Les critères de qualification proposés sont des questions à vérifier dans un futur cadre autorisé, non des tests exécutés. Une épreuve réussie signifie que le texte permet de déterminer les responsabilités et comportements significatifs de son périmètre, pas que l'implémentation est certifiée exacte.

### E01 — Étude 01 : conservation et autorités multi-stores

**Sélection :** mécanisme transversal représentatif de la carte macro, cible M3. Source principale [A §8–10][A-STORES], sans emprunt à une source primaire.

**Restitution.** L'état métier durable, les échanges capturés, les fichiers et les projections ne forment pas un magasin unique. Les références aux corps de preuve doivent être distinguées du contenu lui-même. Une archive de tâche sélectionne des populations explicites, distinctes d'une sauvegarde d'installation. Le stade de préparation, le snapshot SQL, le paquet, sa copie distante et la mise à jour de l'état métier ont des autorités et des temporalités différentes. Une opération réussie sur l'un de ces supports ne prouve pas la cohérence des autres.

**Invariant conceptuel :** pour expliquer la durabilité d'un objet, préciser son propriétaire, son identité, la frontière de commit et les supports nécessaires à sa lecture. Une erreur postérieure à un commit n'en inverse pas nécessairement les effets.

**Manques/effet :** les prédicats détaillés de rollback, les populations exactes et les cas de concurrence ne sont pas tous attendus dans la carte 01. Le lecteur doit aller vers I/G et, pour la garantie d'exploitation, 10. Les garanties de reprise multi-stores ne sont pas établies.

**Critères de qualification :** vérifier qu'une trace, un état durable, un fichier et un manifeste ne sont pas confondus dans un cas de restauration partielle ; distinguer un paquet valide d'une restauration complète. Résultat : **M3 atteint** pour la carte, M4 non revendiqué ici.

### E02 — Étude 02 : identité de preuve et fraîcheur du rapport

**Sélection :** mécanisme de gestion d'artefacts et de cohérence versionnée, suffisamment significatif pour tester l'utilité d'une fiche de composants. Cible M3, localement M4. Source [C AB-05.02][C-EVIDENCE].

**Restitution.** Le texte distingue un snapshot de métadonnées normalisées, les corps conservés dont le hash et la longueur sont contrôlés, les liaisons au constat et la version de son ensemble de preuves. Une liaison nouvelle fait évoluer cette version selon les conditions décrites ; une répétition sans ajout ne le fait pas. Un rapport possède sa propre version de référence. Un rapport non vide peut devenir périmé sans modification de son contenu. La fraîcheur et le statut de vérification sont des dimensions distinctes. Le stockage de corps peut intervenir avant la transaction qui enregistre les liaisons, avec une limite de cohérence entre les magasins.

**Cas conceptuel :** un document associé à la version n peut rester identique après un changement de ses pièces d'appui, alors que la version courante devient n+1. Son texte ne certifie plus qu'il reflète le jeu courant de preuves. Le hash du contenu ne démontre ni sa provenance ni sa véracité.

**Manques/effet :** la fiche ne vise pas la reconstruction exhaustive des chemins de rapport, des auteurs de mutation et de la rétention. [G §5.5][G-LIFECYCLE] précise les contrats de publication et de vérification ; 05/10 devront approfondir les propriétaires du modèle de données et de conservation. Aucune absence globale n'est conclue.

**Critères de qualification :** version obsolète, ajout répété, échec entre matérialisation et liaison, modification des preuves sans réécriture du rapport, disponibilité du corps et provenance. Résultat : **M3 atteint, profondeur M4 locale** sur l'identité/version ; le verdict global de 02 repose également sur la matrice complète §3.2.

### E03-N — Étude 03 : NOA, état courant, journal et reconstruction

**Sélection :** mécanisme natif différenciant, révélateur de fidélité et de persistance ; cible M4. Source [N L374–564][N-NOA].

**Restitution.** La fenêtre de contexte est une représentation dérivée. L'historique, les blocs projetés, leurs références, le registre d'état et le contenu d'archive n'ont pas la même fonction. Le document décrit les estimations de pression, la condition de sélection d'une réduction et les frontières entre archivage, adoption de la vue et sauvegarde. Il précise également que la reconstruction depuis l'historique ne possède pas exactement le même comportement d'erreur qu'une opération en direct. Des archives préparées peuvent survivre à un refus d'adoption et un succès local n'établit pas à lui seul la synchronisation durable de tous les supports.

**Invariant conceptuel :** la projection ne doit pas être présentée comme une copie exhaustive du wire ou de l'historique. Une référence vers un contenu archivé ne garantit pas que ce contenu est complet, authentique ou encore accessible. La durabilité d'une vue, l'intégrité de ses références et sa fidélité sont trois propriétés distinctes.

**Manques/effet :** la fidélité réelle des résumés, la stabilité sous concurrence et les conditions de panne matérielle ne peuvent être conclues statiquement. Le document transmet des contrats, pas la preuve d'une équivalence comportementale en production. L'assemblage hôte et sa sélection d'identités dépendent de I.

**Critères de qualification :** distinguer état mémoire et état relu ; vérifier la cohérence d'une référence après un échec d'écriture ; distinguer reprise de journal et matérialisation ; analyser la fidélité d'un contenu projeté à partir d'artefacts autorisés. Résultat : **M4 conceptuel atteint sur l'échantillon**. Les hypothèses de meilleure fidélité ou de gain de coût relèvent de qualifications ultérieures.

### E03-I — Étude 03 : contrat terminal d'un consumer de flux (ED-002)

**Sélection :** interaction complexe native/hôte ; cible M4. Source principale [I L306–358][I-SIDE] ; contrat natif explicite [N L306–373][N-PROVIDERS], confirmation documentaire de portée [G §3.5][G-ROLES].

**Restitution.** Le producteur émet des événements normalisés dont le terminal varie selon le protocole. Le service latéral hôte retient un signal explicite de fin de message pour reconnaître une réponse complète et pour certaines captures. Le document énonce que Responses F non transformé peut se terminer par un événement delta terminal sans émettre ce signal. Il est donc possible que la terminaison normale du producteur ne satisfasse pas le prédicat du consumer. Le résultat peut être classé interrompu et certaines données intermédiaires ne pas être sauvegardées. La voie Complete suit un autre contrat. Capture de requête, publication de snapshot et fin durable sont séparées.

**Invariant conceptuel :** les producteurs et consommateurs doivent partager la même sémantique terminale, ou une traduction explicitement définie. Une fixture qui fournit d'emblée le signal attendu ne qualifie pas la compatibilité avec un producteur qui l'omet.

**Manques/effet :** pas de preuve dynamique ni de confirmation primaire R1 avant le gel. Le texte qualifie la condition (flux non transformé), et ne permet pas de généraliser à toutes les compositions ou toutes les versions. La présence d'un autre wrapper ou d'une normalisation ultérieure ne doit pas être inventée.

**Critères de qualification :** un flux de fixture représentatif de chacun des deux contrats terminaux ; vérifier indépendamment complétude, persistance de la réponse, finalité de la capture et issue du service ; ne pas se contenter d'une assertion déjà alimentée par le bon terminal. Résultat : **M4 atteint** pour le diagnostic conceptuel d'interface. Ce n'est pas une nouvelle découverte d'incident.

### E03-D — Étude 03 : différence F/P de synchronisation d'une référence de contexte

**Sélection :** tester l'utilité spécifique du différentiel plutôt que demander une seconde reconstruction native. Source [D L71–76][D-SYNC]. Cible M4 différentiel.

**Restitution.** P introduit une protection de l'accès à une référence partagée de contexte. Le contrat porte sur la lecture cohérente de la référence et sa réutilisation pour les opérations associées. Il ne rend pas rétroactivement identiques les contextes déjà capturés par d'autres appels. Le test conservé sur le timeout ne démontre pas à lui seul la disparition d'une course sur la référence. Un changement du code et l'oracle qui serait nécessaire pour en qualifier les effets ne sont pas équivalents.

**Invariant conceptuel :** associer chaque comportement à une révision ; distinguer protection de l'accès partagé et modification d'une opération déjà engagée ; ne pas attribuer automatiquement le comportement de P à F.

**Manques/effet :** le texte ne démontre pas une supériorité globale de P ni l'absence de courses. Une preuve dynamique de concurrence serait distincte du différentiel statique.

**Critères de qualification :** oracle discriminant les références observées avant et après le changement, séparé du seul respect d'un timeout. Résultat : **M4 différentiel atteint**. Le document D est donc utile comme référence indépendante.

### E04 — Étude 04 : comptabilité de ressources, admission et fin

**Sélection :** contrat d'ingénierie générique de gestion de ressources concurrentes ; cible M4. Source [G §4.4–4.5][G-BUDGET].

**Restitution.** Le ledger maintient deux unités de consommation et une réserve de restitution. Il distingue plafond limité/illimité, estimation, reste, admission, attribution par callback et consommation persistée. L'admission et l'enregistrement de dépenses sont protégés localement, mais cette protection ne constitue pas une réservation des coûts des travaux futurs. Deux admissions peuvent donc se fonder sur un état qui n'intègre pas encore le coût des appels en vol. Le dépassement d'une prévision n'est pas un dépassement démontré d'une facture. La restauration de la consommation à partir du SQL n'est pas une restauration de tous les compteurs volatils. Le règlement ferme certaines admissions, attend des opérations enregistrées puis demande une fin selon ses propres contextes. Une issue locale n'atteste pas nécessairement la cessation physique.

**Invariant conceptuel :** différencier une limite d'admission, une réservation, une mesure de coût, un état durable et une garantie de terminaison. Le lecteur est en mesure d'identifier les conditions du contrat dans le texte sans présumer une propriété plus forte.

**Manques/effet :** le coût physique et les effets précis de l'ordonnancement ne sont pas démontrés. Le document définit suffisamment les comparateurs et leurs unités pour étudier un mécanisme générique équivalent, mais ne valide pas la qualité de l'estimation.

**Critères de qualification :** cas à la frontière de la réserve, dépenses simultanées, données d'usage manquantes, reprise d'un cumul, fin durable distincte de l'annulation et d'un effet tardif. Résultat : **M4 atteint**. La confrontation avec I confirme documentairement que les tours du SDK, les lignes d'usage et les appels physiques ne sont pas des populations interchangeables.

### E06 — Étude 06 : ingestion d'un artefact incomplet et valeur probatoire

**Sélection :** traitement d'un artefact inerte et gestion d'intégrité, à la frontière de 05 ; cible M4. Source [T sens probatoire][T-INTRO], [T ingestion][T-INGEST].

**Restitution.** Le document distingue la déclaration du format, le décodage, la validation des données, leur projection, les écritures de domaine et leur provenance. Un artefact peut contenir un préfixe valide suivi d'une troncature. Certains importeurs conservent le préfixe, et des compteurs de décodage, de projection et de persistance peuvent diverger. La provenance du parseur n'est pas nécessairement celle du fait durable. Une erreur après une écriture réussie peut rendre une opération partielle plutôt qu'annuler toutes les écritures. Une absence dans la projection ne suffit pas pour conclure à l'absence du phénomène étudié.

**Invariant conceptuel :** résultat incomplet, résultat négatif étayé et donnée absente sont des états distincts ; l'admissibilité de la preuve dépend d'une provenance et d'une portée indépendantes du succès du parseur.

**Manques/effet :** la synthèse T est suffisamment riche pour ce cas générique. La reprise intégrale confirme et précise les branches dans les fiches et clauses 056–072, 235 et 247. Les effets métier globaux restent en partie délégués à 05 et la qualification expérimentale à 11 ; les résultats locaux ne qualifient pas ces frontières.

**Critères de qualification :** document vide, document valide avec zéro résultat, document tronqué, échec d'écriture après décodage, divergence entre compteurs et provenance, réimport séquentiel distinct du réimport concurrent. Résultat : **M4 local** confirmé intrinsèquement par les fiches et clauses ; pas de validation globale des sources de 06.

### E02b — Étude 02 : index dérivé, file et garantie de visibilité

**Sélection :** complément à E02, teste la maîtrise d'une projection asynchrone et non la seule carte des composants. C AB-07.03, AX-FTS / AX-TRAFFIC (L1264–1338), T `clause-310`, `oracle-b4-a053`. Attendu M3 cartographique, M4 local.

**Restitution.** La persistance d'un échange et son index plein texte sont deux observables. Le chemin différé enregistre pending avec la ligne, puis met en file après commit ; d'autres chemins indexent directement. La reprise des pending, le rapprochement de l'identité de ligne et l'arrêt du worker appartiennent à l'autorité de l'index. Le compteur done peut progresser après une tentative en échec. La barrière porte sur les entrées déjà mises en file, avec attente bornée, non sur la réussite universelle de chaque écriture. Une recherche peut donc être vide alors que la ligne existe ; un acquittement de barrière ne prouve pas sa disponibilité dans l'index.

**Invariants et erreurs :** distinguer contenu source, projection, demande de traitement, fin de tentative, succès indexé et absence réelle. Suppression avant indexation, panne d'écriture ou arrêt avec pending sont des issues distinctes. Les assertions décrites portent sur visibilité de fixture, absence d'index orphelin et reprise de pending, pas sur tous les ordonnancements.

**Vérification conceptuelle :** comparer une ligne persistée sans entrée indexée, une fin de tentative en erreur, un redémarrage avec pending et une recherche après indexation réussie ; observer séparément le store, la file, l'index et le résultat. Résultat **M4 local** sur le contrat, sans garantie de convergence, de latence ou de durabilité en panne. C seul porte les distinctions essentielles ; T précise la limite de restitution et l'oracle ; 10 doit porter la politique de réconciliation.

### E06b — Étude 06 : résultat de lot et effets partiels

**Sélection :** confronte trois contrats homonymes de mutations locales, particulièrement utiles aux écritures métier de 05. T `outil-record-fact`, `outil-insert-assets`, `outil-set-constraints`, `clause-033/035/036/125/126/275` et `oracle-b4-a014`. Attendu M4.

**Restitution.** Le contrat d'entrée est distinct du schéma publié et du contrat de retour. Pour les faits, une enveloppe invalide bloque avant mutation ; une entrée valide structurellement peut ensuite échouer individuellement. La réponse de lot conserve les positions, identifiants valides et zéros, avec erreurs et IsError en cas d'échec partiel. Les écritures déjà réussies subsistent. Les actifs et contraintes ont des enveloppes et indicateurs différents ; un retour JSON normal peut comporter des erreurs d'items, et un effet auxiliaire peut échouer après l'upsert. Le retour Go, l'indicateur outil, le contenu métier, l'état durable et le callback ne sont pas interchangeables.

**Invariants et limites :** aucune transaction globale ne peut être présumée à partir d'une réponse structurée ; aucune reprise uniforme ne découle d'un indicateur générique. Un callback n'atteste pas l'achèvement d'un consommateur. L'oracle de lot mixte ne valide pas toutes les pannes de store ou la lignée globale.

**Vérification conceptuelle :** comparer enveloppe structurellement invalide, lot mixte, mutation principale suivie d'un échec annexe et réponse sans erreur Go mais contenant des erreurs métier ; confronter les observations de résultat et les états persistés séparément. Résultat **M4 local atteint** ; les fiches et clauses suffisent à restituer les différences significatives, à condition de les consulter conjointement. Le contrat global des données relève de 05. Cette épreuve n'est ni un algorithme d'automatisation ni une recette d'exploitation.

### E06c — Étude 06 : catalogue, disponibilité et autorité

**Sélection :** test d'autonomie d'un mécanisme de composition générique. T `clause-018–023`, `clause-025–028`, `clause-045`, `clause-133–136`, `clause-257` ; C AX-PROJECTION, N construction de session, I composition hôte. Attendu M4.

**Restitution.** Ligne de catalogue, constructeur, instance de base, résolution, projection de schéma, registre final et autorisation d'appel sont des états distincts. Une migration ou un reset change les métadonnées sans démontrer le montage d'une session. Un échec du store peut conserver la base, et un objet connu absent de la base peut être injecté dans un contexte où son handler échoue. La projection lexicale sélectionne des objets reçus, et non une autorisation ; le SDK peut ajouter des capacités conditionnelles plus tard. Le compteur de tentative précède certains handlers et n'atteste pas un effet. Une garde indépendante reste nécessaire.

**Critères :** comparer une ligne non liée, une erreur de lecture, un ajout postérieur, un résultat de handler refusé et un compteur de tentative ; observer le registre final et l'autorité effective indépendamment. Résultat **M4 conceptuel local** ; T permet cette reconstruction en rapprochant plusieurs sections, N et I précisent les frontières SDK/hôte. Le contrat global de sécurité de 09 ne peut pas être déduit de ces états.

## 5. Analyse transversale — propriété, cohérence et efficience

### 5.1 Cartographie de propriété candidate (D08)

Cette cartographie constitue une recommandation pour R2/R4, non une nouvelle décision de conception ni une autorisation de déplacer des contenus. Elle tient compte des sept documents lus ; elle reste une proposition soumise à R2. La règle est : le propriétaire conserve le contrat normatif ; le consommateur conserve les hypothèses, effets d'interaction et renvoi précis indispensables à sa propre compréhension.

| Connaissance | Propriétaire de référence proposé | Résumés / interactions à conserver ailleurs |
|---|---|---|
| Topologie, dépendances, environnement, grandes autorités | 01 A | 02 fiches, 03/04/06 préconditions spécifiques. |
| Inventaire des responsabilités et questions transversales | 02 C | Études propriétaires : identifiants AX/NX et réponses aux Q, pas la totalité du catalogue. |
| Session, dispatch et options natives ; formes de protocole ; compaction et registre NOA natifs | 03 N | I : montage et conditions hôtes ; G/T : conséquences locales ; 08 : fidélité métier. |
| Composition effective SDK/hôte ; adaptation de protocole ; interface de compatibilité | 03 I | G : autorités de cycle ; T : callable et effets locaux ; 09 : sécurité effective. |
| Différences comportementales C/F/O/P | 03 D | N/I : préciser F comme pin ; renvoi lorsqu'une différence affecte l'interprétation. |
| Admission, runtime, états, identité de tentative, coordination, échéance et règlement | 04 G | C : carte ; I : conséquences des options SDK et du retour de session ; T : contrat d'interface. |
| Données et relations de graphe, identité métier, provenance et couverture | 05 DOUBLE_GRAPH à produire | C : carte et Q-17 ; G : conditions d'admission et transitions ; I/T : entrées, sorties et effets de handler. |
| Contrat local d'un outil, catalogue, import, résultat, traitement des erreurs | 06 T | I : composition avec le SDK ; G : temporalité et autorité ; 05 : sémantique métier des données produites. |
| Référentiels et gouvernance des skills | 07 prévu | N : primitive ; I/T : montage, ressources, interfaces. |
| Fidélité de mémoire, leçons, synthèses et rétention | 08 prévu | N : NOA natif ; I : montage et identité ; G : cycle de vie des digests ; 05 : schéma et membres. |
| Autorisation indépendante, isolation et révocation | 09 prévu | 01/02 : carte ; 03/04/06 : contrôle réellement traversé et limite. |
| Observabilité, corrélation inter-stores, durabilité, archives | 10 prévu | A : topologie ; N : journal natif ; I/G/T : frontières locales. |
| Qualification dynamique et comparaison | 11, 12 et éventuel ARTEX_DIFF selon index réel | Conserver les assertions lues et les limites dans les propriétaires, sans prétendre une qualification déjà faite. |

### 5.2 Constats précis de recouvrement et de cohérence

| ID | Nature / emplacement | Constat documentaire | Disposition candidate |
|---|---|---|---|
| R1-S01 | Redondance de restitution — A §13, annexe B ; G §6.3, §6.5–6.7 | Les rectifications, populations de rapprochement, origines et dispositions historiques occupent des sections à proximité du corps technique. Leur valeur de non-perte est réelle, mais leur fonction n'est pas toujours celle d'une référence d'ingénierie de premier niveau. | D06/D13 : séparer progressivement registre et comparaison historique ; conserver une synthèse des limitations et les références. Ne pas supprimer avant inventaire. |
| R1-S02 | Fragmentation — N, I et G §1.3 | Les cinq compositions et la différence entre socle natif conditionnel et liste effectivement reçue sont nécessaires à plusieurs points de vue. A et T résument également les rôles. Une liste intermédiaire nil ne suffit pas à caractériser le catalogue final. | I propriétaire des compositions ; N propriétaire de la sémantique de construction ; G/T gardent le contrat local. Ajouter des ancres précises, préciser les unités d'observation. |
| R1-S03 | Recouvrement pertinent — I L196–305 et G §4.1–4.4 | Le routage, la comptabilité et les frontières d'engagement sont détaillés dans les deux documents. Le lien avec le cycle de vie et le lien avec le protocole constituent deux responsabilités distinctes. | Conserver chaque conséquence locale, stabiliser une référence propriétaire par sous-contrat et éviter deux descriptions complètes non synchronisées. |
| R1-S04 | Clarification — I L359–389 ; C AX-DEADLINE ; G §4.5 | I indique la continuité de la deadline pendant la pause ; C/G décrivent le crédit de pause durable et une divergence possible du cache Engine. Les deux affirmations peuvent être compatibles à des niveaux d'autorité différents, mais une lecture isolée de I risque de généraliser la première. | Reformuler I en distinguant SQL, handle, cache et coordinateur ; pointer vers D-025. Pas de contradiction primaire confirmée. |
| R1-S05 | Terminologie — A §9 ; N L374–564 ; I L390–421 | Les descriptions de compaction et d'archives doivent rendre explicite ce que signifie « original » : historique logique, bloc source d'une projection, octets conservés ou wire. N et I font déjà des distinctions utiles. | Glossaire commun et qualification locale dans A ; ne pas promettre une restitution de l'original brut lorsqu'il s'agit d'une représentation réduite. |
| R1-S06 | Cohérence confirmée dans le texte — I ED-002, N fournisseurs, G §3.5 | G et I décrivent une incompatibilité conditionnelle de terminal pour un consumer latéral ; G renvoie à I. Il s'agit d'un bon modèle de réutilisation d'une connaissance propriétaire. | Conserver la condition et le renvoi ; ne pas attribuer une preuve d'exécution ou un incident à la présence du contrat. |
| R1-S07 | Frontière 05 — C AB-04.03, I L67–94 et L390–421, G §2/3/5, T L150–170 et L1060–1076 | Trois représentations (graphe d'exploration, projection d'actifs, ledger) et plusieurs autorités de preuve sont déjà distinguées ; des clauses de cycle de vie et d'interface nécessitent de les référencer. | 05 devra résoudre les identités, cardinalités, lignées, provenance, agrégats et relations, en conservant le rôle de G et T. C'est un transfert attendu, pas une défaillance de 01/03/04. |
| R1-S08 | Recouvrement — I L126–195 ; G §5.5–5.6 ; C AB-05 ; T L150–170 | Les états du rapport, des preuves et du retest sont explicites, mais des termes homonymes peuvent provenir de contrats distincts. | Ne pas fusionner la vérification par rapport et le verdict de retest dans une définition unique. Conserver les transitions et qualifications par autorité. |
| R1-S09 | Navigation — G §6.3 ; I L422–498 ; T en-tête | Les références épinglées au corpus et les identifiants de provenance permettent de retrouver les sources, mais certaines chaînes mènent à un registre hors Git ou à une version historique entière. | Distinguer lien de provenance historique, pointeur actuel et preuve précise ; ne pas remplacer un pin historique par HEAD. |
| R1-S10 | Statut éditorial à vérifier — T L3 et index courant | Le document porte le statut de remise P4-FIX soumise à validation, alors que l'index décrit la publication de 06. | R1.4 vérifier le couple index/document au pin et sa signification ; retouche d'en-tête éventuelle, sans toucher aux résultats techniques. |

| R1-S11 | Fragmentation/redondance — T L1356–2645, L2740–3104 | Les blocs historiques et clauses répètent souvent les mêmes formulations A/B, mais contiennent aussi des prédicats distinctifs (reset, erreurs, témoins). | Reconsolider 06 sans supprimer les acquis ; rattacher chaque clause unique à son propriétaire et garder les oracles/provenances adressables. |
| R1-S12 | Navigation et transfert — C Q-01–21, index L2295–2440 | Les questions ouvertes sont une carte utile ; une question dont le propriétaire est publié peut rester formulée comme ouverte alors qu'une partie est déjà résolue. | Ajouter statut résolu/partiel/transféré et ancre du contrat, sans transformer l'index en nouveau registre de couverture. |
| R1-S13 | Distinction de statut — T `clause-251`, `clause-120/121`, `clause-220/277`, C AB-05 | verified d'une capacité, preuve de but, état de rapport et verdict retest n'ont pas la même autorité. | Glossaire de 05 des identités et statuts ; garder les conditions locales en T/G, pas de booléen universel de preuve. |
| R1-S14 | Contrat unique dispersé — C AX-FTS, T `clause-310`, `contrat-frontiere-222/223` | La fin de tentative d'indexation ne signifie pas la présence indexée. Les usages de recherche ne doivent pas interpréter une projection vide comme une absence certaine. | Préserver et référencer la clause dans 10 ; pas de nouvelle investigation de 06 pour ce seul transfert. |
| R1-S15 | Hypothèses et limite dynamique — C AB-11, T `clause-128`, `clause-115` | Artefact de benchmark absent ou déclaration de build ne prouve ni produit installé ni qualité expérimentale ; nom d'une métrique et calcul sont distincts. | Question ciblée de 11, non lacune systémique de 02/06. |

Aucune contradiction technique confirmée contre les sources primaires n'est annoncée. Une incohérence entre deux descriptions canoniques peut résulter de leurs périmètres, d'un qualificatif omis ou d'une version distincte. L'autorité primaire n'est pas consultée avant le gel global.

### 5.3 Efficience : exemples concrets de consultation

Il n'est pas justifié de définir une cible arbitraire de lignes. Les caractères de §2.1 indiquent que les documents ont des granularités différentes ; ils ne renseignent pas sur leur coût réel en tokens, leur pertinence ou le nombre d'allers-retours nécessaires dans un workflow d'agent.

**Exemple A — Compatibilité de fin de réponse.** Le chemin utile est I ED-002 → N contrat du producteur → G §3.5 pour le contexte de cycle. Un lecteur qui part de la seule carte 01 ne doit pas relire toutes les sections d'intégration et d'orchestration. Ajouter un point d'entrée explicite « contrats terminaux / consommateurs » dans I et un renvoi ciblé dans G préserve les trois responsabilités sans les dupliquer.

**Exemple B — Pourquoi un rapport devient périmé.** C AB-05.02 définit identités et versions ; G §5.5 décrit l'interaction de publication et de vérification ; T donne le contrat local du handler, ses identités et ses effets partiels dans les fiches et clauses. Une consultation orientée « identité → version → publication → statut » évite de parcourir tout le catalogue et les annexes. Une future référence 05 pourra porter le modèle métier si son périmètre est approuvé ; les trois textes conservent les détails utiles à leur rôle.

**Exemple C — Pourquoi une reprise ne restaure pas l'intégralité du contexte.** N décrit la sémantique du journal et du registre ; I décrit le choix d'identité hôte ; G décrit la reprise du travail et ses états durables. Un unique mot « reprise » ou un unique renvoi de fichier ne suffit pas. Un index de lecture par objectif et représentation rend les trois niveaux immédiatement accessibles.

**Conclusion d'efficience :** les gains les plus sûrs sont la sélection de sections autonomes, des ancres précises, un index par responsabilités et la séparation des registres. Le gain en coût d'inférence ou en temps de consultation n'a pas été mesuré. R6 pourrait comparer quelques tâches documentaires identiques avant/après migration, à références constantes, avec nombre de consultations, informations exactes retrouvées et pertes éventuelles. Il ne s'agit pas de benchmarks des corpus externes.

## 6. Contre-vérifications post-gel — résultats

### 6.1 Gel et portée

Le gel R1.1–R1.3 a été établi après achèvement de C et T, avant toute ouverture d'une source primaire. Le bloc exact commençant par `# Argos V2 — R1 — Revue sémantique indépendante` et se terminant immédiatement avant `## 6. Contre-vérifications` (UTF-8, saut de ligne LF, séparateurs finaux inclus) mesure **72 212 octets**, 422 lignes, SHA-256 :

`a86ab51d51d4275fac8c8c131ac1512ef507287783e411e32d7ffca9320e1a59`

L'empreinte a été calculée sur le texte figé puis contrôlée à la remise. Le bandeau de remise terminale et les sections suivantes n'en font pas partie. Les mentions de lecture encore à venir dans deux lignes rédigées pendant la première passe de T (§3.7, L141–170) décrivent la chronologie de rédaction : les lignes d'évaluation des fiches qui suivent et §2.2 établissent leur achèvement. Elles sont conservées dans le gel, sans incidence sur l'attestation terminale. Les observations post-gel n'ajoutent pas de crédit M à un mécanisme qui n'était pas intelligible dans les canoniques.

**Méthode :** sélection des questions V01–V08 préannoncées au checkpoint ; V09 (FTS) motive l'épreuve E02b ajoutée lors de la reprise ; V10 (renvoi incohérent) motive un contrôle de précision de la source. Ouverture via GitHub distant, à la révision indiquée, des passages nécessaires uniquement. Les contrôles portent selon le cas sur l'existence (E), le pin (P), l'ancre/les lignes ou le symbole (A), et la pertinence sémantique locale (S). Un E/P/A positif n'implique pas S, un S positif ne valide pas toute la chaîne d'appel ni un comportement dynamique. Pas de recherche des conclusions du pilote ; le registre de couverture prescrit par le mandat n'est consulté qu'après gel, pour la méthode et les transferts déclarés. Aucun registre détaillé ni archive originale n'est ouvert. Aucun crédit historique L n'est recalculé.

### 6.2 Contrôles primaires motivés

| ID | Contrat et référence documentaire | Résultat des lectures épinglées | Disposition et limite |
|---|---|---|---|
| V01 | Substitution déclarée — A §5–6, C AB-01.03, I assemblage | **E/P/A/S confirmés pour le manifeste.** [ARTEX go.mod L1–16][AX-MOD-START] déclare Go 1.26.11 et Autumn-27/norma v0.4.11 ; [L75–83][AX-MOD-END] contient le remplacement vers BaaRai/Norma v0.4.12. [Norma F go.mod L1–11][F-MOD] est accessible au pin déclaré, avec module historique et Go 1.26.3. | Conserver la distinction déclaration/résolution/binaire. Ce contrôle ne vérifie ni le proxy Go ni un build ni la résolution du tag. Pas de R3 pour cette limite intrinsèque. |
| V02 | ED-002 — I L306–310, G §3.5, E03-I | **E/P/A/S confirmés sur producteur et consumer.** [F Responses L140–247][F-RESP] transforme completed/incomplete en SEMessageDelta et termine à EOF ; [Answer L22–58][AX-SIDE] ne marque complet qu'à SEMessageStop, sinon erreur d'interruption à fin de flux sans erreur ; voie Complete distincte. | Compatibilité conditionnelle confirmée, non un incident attesté. Conserver la condition « flux non transformé ». Le présent contrôle ne revalide pas toutes les voies de capture, flush et persistance, ni les fixtures invoquées dans I. R3-C02 non nécessaire pour le contrat terminal local. |
| V03 | Échéance, crédit de pause, D-025 — C AX-DEADLINE, I L359–389, G §4.5 | **E/P/A/S confirmés sur les autorités et l'oracle ciblés.** [taskDeadline et cache][AX-DEADLINE] privilégient la map Engine ; la réinitialisation de revival et le stamp initial ont leurs branches propres. [TestPauseShiftsTaskDeadlineOnResume][AX-PAUSE-TEST] contrôle les écritures SQL, le crédit de l'intervalle, l'effacement de paused_at et le miroir du handle, sans assertion du cache ni du coordinateur. | La phrase générale de I sur la continuité d'échéance doit être qualifiée ; C et G distinguent les autorités. Aucune contradiction globale de comportement établie : cette fixture n'exerce pas la convergence Engine. R3-C01 retirée pour R1 ; conserver D-025 comme question 10/11 et son scénario conditionnel. |
| V04 | Compensation de restauration — I L390–421, G §5.2, C AX-ARCHIVE | **E/P/A/S confirmés.** [RestoreTaskArchiveWithLLMRecords][AX-RESTORE-DB-ENTRY] délègue à restoreTaskArchive ; [fin de restauration SQL][AX-RESTORE-DB-COMMIT] retourne le résultat du commit. [Wrapper de restauration][AX-RESTORE] importe le trafic, installe les fichiers, joint l'erreur de Close au retour SQL, puis positionne databaseRestored seulement en absence d'erreur. Le defer de rollback fichiers reste conditionné à ce marqueur. | Une erreur de fermeture après succès du commit ouvre un chemin de compensation différent de l'état SQL déjà durable. Ce n'est pas une panne reproduite ni une fréquence mesurée. R3-C04 retirée pour R1 ; conserver le cas et transférer la qualification inter-stores à 10. |
| V05 | Différentiel F/P — D L71–76, E03-D | **E/P/A/S confirmés.** [Comparaison F…P][F-P-COMPARE] : P en avance d'un commit, trois fichiers modifiés (query.go, streaming.go, tools.go), aucun test modifié. [Accesseurs P][P-CTX] et [finish P][P-FINISH] : accès synchronisé, capture locale de la référence pendant l'itération ; [finish F][F-FINISH] lit directement le champ pour Err et Done. [Appels F][F-TOOLCTX] et [P][P-TOOLCTX] confirment la différence de lecture du contexte. [Oracle F][F-SETTLE-TEST] vérifie ReasonTimeout, présence du marqueur et deux appels ; pas une assertion discriminante de l'absence de race. | Conserver D comme référence autonome des variantes ; le correctif P ne doit pas être attribué à F. La comparaison de métadonnées et les passages relus suffisent pour cette question, non pour valider la sécurité concurrente. Pas de R3. |
| V06 | Interfaces de faits et capacités — C AB-04, T fiches et clauses, I objets métier, E06b | **E/P/A/S confirmés sur deux handlers.** [record_fact][AX-RECORD-FACT] : rejet de décodage avant mutation, indices alignés, zéros aux échecs, erreurs indexées, réussites conservées, IsError pour lot partiel ; retour historique distinct. [record_capability][AX-CAPABILITY] : validation d'identités de nœuds de type fait/constat, état held conditionnant le marqueur verified, présence de références de trafic dans ce prédicat local, écriture et liens séparés. Pas de revalidation des corps de trafic dans ce handler. | Les indicateurs ne sont ni preuve métier universelle ni autorisation. Le modèle global, l'éligibilité des preuves, les liens d'origine, les dénominateurs et l'héritage demeurent le travail de 05. Aucun audit des chemins hors de ces handlers. Voir §6.4 et R3-C03. |
| V09 | Fin d'indexation vs index écrit — C AX-FTS, T clause-310, E02b | **E/P/A/S confirmés.** [File FTS][AX-FTS] : wait prend un objectif de queued et peut se terminer sur fermeture, délai ou done ; run incrémente done après index(j), qui logue et retourne en cas d'erreur. La transaction d'insertion/suppression pending et la jointure d'identité restent des frontières distinctes ; close ne vide pas tout le backlog. | Conserver le contrat et le lien en 10. Une recherche vide ou un done atteint ne démontrent ni index complet ni absence du fait. Aucun test de panne exécuté. |
| V10 | Qualité de la référence `shell` — T clause-024 L3077, clause-090 L2998 | **E/P/A positifs, S négatif pour la clause-024.** Le premier terme [T clause-024][T-SHELL-BAD] annonce « Shell déclaratif » mais son lien A06-D022 pointe sur [agent/tools_creds.go L63–86][AX-WRONG-LINK], symbole listTaskCredentials, sans appui au contrat shell. Le deuxième terme [T clause-090][T-SHELL-GOOD] et [server/customtool.go L361–443][AX-CUSTOM] établissent une distinction locale : shell exclu de customTools, autres types montés selon leur branche. | Défaut de provenance confirmé et corrigeable éditorialement. Référencer le passage exact de customTools pour ce prédicat et conserver A06-D022 comme origine historique à rapprocher (ne pas écraser son identité). Le commentaire mentionnant ToolResolve ne suffit pas à valider tout ce montage ; ne pas étendre le crédit. Si le lien historique ne peut être restauré, demander uniquement sa ligne d'origine (R3-C05). |

**Bilan technique post-gel :** les contrôles V01–06 et V09 confirment les distinctions structurantes échantillonnées ; V10 révèle un renvoi primaire inadéquat, non une contradiction démontrée du contrat local. D-025 reste une ambiguïté de formulation à corriger et une limite statique de convergence explicitement ouverte. Il n'existe pas, sur ces vérifications, de contradiction technique systémique invalidant une étude. Ni le nombre de liens contrôlés ni les confirmations ne démontrent l'exactitude de toutes les propositions.

### 6.3 V07/V08 — navigation, archives et références historiques

| Contrôle | Constat d'accès et pertinence | Action |
|---|---|---|
| V07a — T L3 et [index ARTEX][INDEX] | **Contradiction éditoriale confirmée au même pin** : T annonce une remise soumise à validation différentielle ; index §Index, [roadmap M1.1][ROADMAP] et [AUDIT_COVERAGE §4][COVERAGE] indiquent 06 validée pour publication à sa portée statique locale. L'index dit que la version Git ne diffère de l'original validé que par deux destinations de liens ; cette dernière affirmation reste déclarative. | Actualiser l'en-tête et le pointeur du registre dans la future version ; ne pas transformer le statut de publication en garantie technique globale. |
| V07b — [G `val-04-026`][G-ARCHIVE] L493–499 | Ancre et contenu confirmés : `ETUDE_04_FINAL.zip` hors Git, `RECONCILIATION_CONSOLIDATED.csv`, SHA-256 déclaré du CSV `9c0050619dc7a5acce1f89e65a5733bd3767d06854137d0340dd2a661c0968ea`. Recherche par `source_fichier`/`id_origine`, relation source/cible, filtre TRANSFERT/destination ; pas d'URL distante. | Navigation documentée, accès réel à la pièce non établi, hash non recalculé. D13 doit rendre la chaîne exploitable aux agents autorisés. |
| V07c — [index `archives-etude-06`][T-ARCHIVE] | Ancre réelle et chemin déclaré `/home/cyber/work/argos-research/06_TOOLS/terminale/P4-FIX.zip`, SHA-256 déclaré `1079bcfa84af727ca868937bbfcdc8e2c7b65502f3962ab868bc41d76596aecf`. Pièces nommées : `P4-FIX/RECONCILIATION_CONSOLIDATED.csv`, registre preuves/assertions, `P4-FIX/BILAN_P3.md`, validations `06_TOOLS/validations/`. SHA-256 T original déclaré `33493f45b679c29c32da1980e119f520b5427adf0fb0a3722259c262a5d97b62` ; Git déclaré `befa6fae69eaed02ea4076f2770bb35d9f232e44c79c2d8dfa789ba4ae47ba26`. | Coordonnées documentaires accessibles ; aucun de ces SHA-256 d'archive ou de fichier n'est recalculé dans R1. Le blob Git de T (§2.1) n'est pas le SHA-256 du fichier. Ne pas présumer un accès au chemin machine. |
| V08a — I vers C historique [Q13–15][C-HIST] | La cible au pin `e0b1b54a...` L2211–2236 est accessible ; Q13–15 concernent bien SDK, mémoire et protocole. Blob C identique à la référence actuelle, selon l'identifiant retourné. | Lien pertinent ; préserver le pin historique et ajouter un pointeur de navigation courant seulement si utile. |
| V08b — G vers I historique [ED-002][I-HIST] | `9e274994...` L306–310 accessible, même blob I qu'au pin R1 ; producteur/consumer et limite du flux non transformé présents. | Lien historique précis, bon modèle de réemploi interétudes. |
| V08c — T vers G publié [G historique][G-HIST] | `1118c9e4...`, L1–15 accessibles, même blob G qu'au pin R1. Le rôle documentaire de G et la réserve L5 sont explicites. | Lien de fichier valide ; lorsque T discute un contrat particulier, préférer une ancre de section en supplément. |

Contrôle lexical supplémentaire des **ancres explicites**, sur les textes intégraux déjà lus :

| Document | Ancres localisées au pin R1 (ligne d'ancre) |
|---|---|
| C | `ab-05-02` 795 ; `ax-fts` 1307 ; `ax-deadline` 371 ; `q-17` 2247 ; `index-responsabilites` 2294 |
| I | `side-questions` 305 ; `autorites` 39 |
| G | `side` 261 ; `reporter` 415 ; `budget` 312 ; `echeance` 332 ; `admission` 115 ; `supervision` 239 ; `continuite-components` 552 ; `val-04-026` 493 |
| T | `outil-record-fact` 452 ; `outil-record-capability` 426 ; `outil-prove-goal` 413 ; `outil-record-coverage` 439 ; `outil-add-task-scope` 190 ; `outil-bind-finding-traffic` 519 ; `outil-get-finding-traffic` 545 ; `outil-expand-digest` 335 ; `clause-146` 2946 ; `clause-308` 2972 ; `clause-322` 2975 ; `clause-a-13514` 3066 ; `clause-a-13527` 3069 ; `clause-276` 2970 ; `clause-147` 2947 ; `clause-024` 3077 ; `clause-090` 2998 ; `catalogue` 140 ; `ingestion` 1059 ; `autorites-montage-norma` 1052 |

Ces 35 ancres (5 + 2 + 8 + 20) constituent un échantillon de navigation, pas une analyse de tous les liens ou un test du rendu GitHub. Le résultat lexical localise l'ancre ; le sens est évalué par la lecture intrinsèque et, pour les questions V01–V10, par les passages contrôlés. Les identifiants historiques non résolus ne sont pas déclarés cassés sans vérification. La future migration devra notamment tester les fragments générés à partir des titres, les chemins relatifs et les liens aux annexes. Une cible future non clôturée n'est pas une preuve présente.

### 6.4 Frontière 05 — contrôle de la continuité sans ouvrir une nouvelle étude

Le document [AUDIT_COVERAGE, REC-05-06][REC-05-06] précise après gel six familles déjà identifiées dans le diagnostic intrinsèque S07/S13. Ce n'est pas une nouvelle connaissance attribuée aux canoniques ; c'est un index de coordination prescrit par le mandat. Les ancrages T cités à §6.3 sont présents. L'architecture Argos [§4 L169–187][ARGOS-GRAPH] distingue déjà checkpoint technique, état métier PostgreSQL, Asset Graph, Exploration Graph et Coverage Ledger. Elle impose aussi une séparation entre inventaire et autorisation. Ces termes sont des décisions/intentions Argos, non la preuve qu'ARTEX possède des invariants identiques.

| Famille REC-05-06 | Propriétaire de l'acquis local | Question à transmettre à 05, sans réaudit R1 |
|---|---|---|
| Actifs, scope, backlog | C AB-04 et T outil-add-task-scope, clauses 146/308 | Identités naturelles et techniques, cardinalités, périmètres et effet des différentes voies d'association ; inventaire ≠ autorisation. |
| Lignée directe et héritée | C AX-GRAPH-EXP, T clauses 146/322/a-13514 | Qui possède la relation, quelle origine est conservée, quelles populations sont jointes ou filtrées ; distinction sélection, héritage, mutation. |
| Faits, capacités, buts, hypothèses | C AX-FACTS/AX-GOALS, I objets métier, G §2, T fiches et clause 276 | Éligibilité de la preuve par type, identité et état ; transitions, provenance et conséquences de lien ou écriture partielle. V06 borne deux contrats locaux. |
| Findings et Traffic | C AB-05.02, T bind/get-finding-traffic, G Reporter/Retester | ID de nœud, ID autonome, capture, liaison, version, statut et autorité de preuve. Conserver fraîcheur et verdict comme distinctions. |
| Coverage Ledger | C AX-LEDGER, T record_coverage et clause 322 | Unité de couverture, portée, dénominateur, héritage, résultat local et critères de complétude ; pas d'agrégation sans définition commune. |
| Digests et migration de provenance | C AX-GRAPH-DIGEST, G §3.3, T expand_digest/clause 147, I persistance | Identités des membres, transitions et limites de fidélité ; relecture et effets de synthèse, provenance non reconstruite par une migration. |

**Disposition :** aucun manque critique n'impose de rouvrir 01–04/06 avant 05. Le cadrage 05 doit explicitement reprendre les six familles et les acquisitions locales, mais P1 reste indépendant : ne pas borner ses recherches à cet index, ni utiliser les transferts comme preuve d'exhaustivité. P2 rapprochera les lignes de transfert des index hors Git puis leurs preuves d'origine, comme le prévoit la méthode. La clôture de 05 doit réconcilier REC-05-06 ; l'absence de son achèvement aujourd'hui est un transfert attendu, pas un échec R1.

## 7. Évaluation de la méthodologie P0–P5

### 7.1 Référentiels effectivement consultés après gel

| Pièce, révision R1 | Lecture et portée |
|---|---|
| [README de recherche][RESEARCH], L1–79 | Méthode distante depuis le 11 décembre 2026 ; six étapes et règles P2/P5 sur index cumulatifs. |
| [AUDIT_COVERAGE][COVERAGE], §1–6 | Principes d'indépendance, niveaux L, populations rapportées, statuts, matrice et réserves, REC-05-06, maintenance. Lecture de passages pertinents, pas de réaudit des chiffres historiques. Les restitutions volumineuses sont utilisées seulement pour les passages effectivement visibles. |
| [QUESTIONS_DE_CONCEPTION][DESIGN-QUESTIONS], L1–50 | Questions de conception ouvertes, acquis de 03/04/06 et renvoi REC-05-06. |
| [Architecture Argos][ARGOS-ARCH], §4 L169–187, §8 L327–361 | Séparation des autorités métier et métriques, critères de vérité terrain, distinction qualification et décision. |
| [Roadmap][ROADMAP], §M1.1/M2 (L45–65) | Statut et livrable M1.1, ordre 05 et 11–ARTEX_DIFF–12, critères de validation du dossier. |
| [AGENTS.md][RULES], [DEVELOPMENT.md][DEV] L1–100 | Contraintes de contribution et développement, principes de proportionnalité, lecture distante et qualification. |
| [Arbre Git au commit R1][ARGOS-TREE] | Inventaire de chemins par API GitHub, résultat non tronqué ; les consignes P0–P5 individuelles, mandats et index CSV hors Git ne sont pas identifiés comme fichiers versionnés dans les chemins méthodologiques repérés. Aucun contenu de ces pièces n'est présumé. |

La méthode P0–P5 applicable est donc effectivement accessible sous sa forme normative synthétique. Le README donne l'ordre : cadrage, deux investigations indépendantes, deux audits croisés, consolidation, validation indépendante ciblée, publication. Il donne en outre explicitement le moment de consultation des index cumulatifs (P2, après les investigations indépendantes) et de leur actualisation (P5, à partir des remises validées). `AUDIT_COVERAGE` interdit d'en faire un filtre d'investigation et précise que tous les niveaux L n'ont pas à être complets pour clôturer une étude. Les étapes supplémentaires doivent répondre à une insuffisance significative. Les documents ne permettent pas de constater que chaque session historique a respecté ces règles. Le contenu exact des consignes individuelles anciennes, non retrouvées dans les index consultés, est ND ; aucune recherche dans les anciennes sessions du pilote n'a été effectuée.

### 7.2 Analyse et ajustements proportionnés

| Phase | Fonction documentée de la méthode | Ajustement proposé (R0) | Critère utile / limite |
|---|---|---|---|
| P0 — cadrage | Définir périmètre, pins, questions et règles de preuve. | Ajouter une carte légère des familles, leur profondeur attendue et le propriétaire prévu ; sélectionner les contrats devant être reconstructibles. | Un périmètre compréhensible et des transferts motivés, sans registre M par fichier. |
| P1 — investigations indépendantes | Établir des contrats et preuves complémentaires. | Attendre d'abord une restitution du mécanisme, puis les références et qualifications ; réserver les relevés exhaustifs aux populations nécessaires. | Les invariants et effets d'erreur sont expliqués, pas seulement les identifiants ou symboles. |
| P2 — audit croisé | Confronter les constats et arbitrer les écarts. | Distinguer désaccord technique, différence de périmètre, ambiguïté de restitution et double comptage. Tester quelques contrats à partir de la seule documentation. | Une divergence doit avoir ses termes et une disposition ; éviter d'agrandir indéfiniment le périmètre. |
| P3 — consolidation | Fusionner les acquis et préparer la référence canonique. | Organiser autour des autorités, données, invariants et interactions ; conserver les preuves dans la traçabilité, avec liens proches et identifiants stables. | La consolidation ne doit pas perdre les branches d'erreur, valeurs significatives, réserves et raisons des choix. |
| P4 — validation indépendante | Contrôler les corrections, la cohérence et les preuves. | Introduire une épreuve de reconstruction avant vérification primaire, puis des contrôles ciblés et une validation différentielle de non-perte. | Un SHA valide et un registre cohérent ne démontrent pas à eux seuls M4. L4 n'est pas une exécution. |
| P5 — publication | Mettre à jour index et références, publier la remise autorisée. | Appliquer D13, contrôler les liens et autorisations de redistribution, conserver historique et empreintes d'origine. | Publication documentaire distincte de qualification L5 ; pas de corpus source importé. |

**Conformité déjà présente.** Les principes de D01/D04/D08/D11 sont largement compatibles avec le README et le registre : finalité de compréhension, L1–L5 indépendants, limites au périmètre, pas de restriction des investigations par l'index. Le §6.2 du registre n'impose ni remplissage de toutes les cases ni journal manuel supplémentaire. Cette règle doit rester explicite dans les mandats. La distinction faits, interprétations, résultats rapportés, garanties non démontrées est déjà formulée. L'architecture Argos §8 privilégie des mesures indépendantes et une vérité terrain distincte du modèle ; D12 ajoute l'épreuve documentaire sans confondre cette dernière avec un test dynamique du corpus externe.

**Écart concret D06/D08/D10/D13.** L'organisation publiée est encore plate, les index RESEARCH_FILES/RESEARCH_TRANSFERS sont annoncés hors Git ; A, G et surtout T mélangent références propriétaires et administration de la consolidation. La méthode actuelle ne pose pas explicitement un modèle de lecture « contrat propriétaire → preuve → source » avec obligation de préserver chaque connaissance unique avant déplacement. Il s'agit d'une insuffisance de restitution et d'accès, pas d'une preuve de mauvaise investigation. L'option B validée traite cette dette sans imposer de nouveaux CSV, un dossier par type de pièce ou une duplication de chaque preuve.

**Écart D03/D05/D07/D09/D12.** Le README prescrit déjà une consolidation des conditions, exceptions, invariants et limites ; ce qui manque explicitement à son critère de validation est une appréciation sémantique proportionnée au rôle de la famille et une reconstruction depuis le canonique avant la consultation primaire. Ajouter cette exigence, non un score agrégé ni une grille à remplir pour chaque fonction. Les forces et contre-exemples des canoniques sont souvent précis ; les pistes d'amélioration/extension doivent rester argumentées, avec coûts, compromis, hypothèses et critères discriminants, sans anticiper une décision Argos. Ne pas imposer M5/M6 à chaque composant périphérique.

**Préserver l'indépendance des deux investigations et des audits croisés.** P1 doit disposer de son cadrage, pins, objectifs et contexte autorisé, sans conclusion de l'autre auditeur ; P2 compare les restitutions et leurs preuves après production. Ne pas utiliser les transferts précédents comme liste fermée de sujets, ni réattribuer des crédits parce qu'un nouveau texte cite un ancien identifiant. Le rapprochement documentaire peut corriger un crédit ou une qualification si les preuves le justifient, avec conservation du périmètre et de l'origine. Un conflit non résolu doit être explicite, non moyenné.

### 7.3 Critères de passage recommandés, sans ajouter de phases

- **P0 → P1 :** question de recherche, pin, périmètre, familles et profondeur attendue, frontières, règles d'accès et preuve attendue ; critères d'arrêt. Ne pas prescrire une liste exhaustive de symboles ni forcer des découvertes déjà attendues.
- **P1 → P2 :** connaissances et contrats lisibles, cas non nominaux, sources épinglées et portée ; réserves par famille, distinctions L ; produire indépendamment deux remises. Ne pas exiger une quantité de lignes ou une couverture de 100 % sans nécessité du périmètre.
- **P2 → P3 :** vérifier contradictions significatives, compléter si nécessaire, distinguer formulations différentes et connaissances réellement distinctes ; confronter les index et transferts aux preuves d'origine, disposer les questions de frontière ; arrêter lorsque les questions propriétaires sont suffisamment traitées.
- **P3 → P4 :** un document propriétaire techniquement autonome, limites et liens proches, traçabilité distincte ; tester la navigation et la non-perte des conditions, branches et unités ; conserver les propositions de conception en tant que telles.
- **P4 → P5 :** validation indépendante comprenant au moins une épreuve de reconstruction adaptée à la responsabilité et un échantillon motivé de contrôle primaire ; écart significatif → correctif ciblé et contrôle différentiel. L5 reste NE pour la campagne externe, y compris si un oracle est lu intégralement.
- **P5 :** publier la référence validée et les pièces admissibles, actualiser les index et transferts, vérifier liens et empreintes des modifications, conserver les originaux et leurs qualifications. Ne pas attendre une qualification globale d'une autre étude pour publier un contrat local correctement borné, sauf dépendance réellement bloquante.

Ce sont des ajouts aux critères d'acceptation des étapes existantes, pas une nouvelle campagne d'audit ni une multiplication des sessions. Un checkpoint est justifié par une limite réelle de lecture ou un écart significatif ; ce n'est pas une phase obligatoire. Les corrections purement éditoriales et la migration d'index relèvent d'une non-régression adaptée à leur portée.

### 7.4 Efficacité, coût et limites historiques

Aucune mesure de tokens, durée ou performance comparative des campagnes antérieures n'a été réalisée. Leur indépendance effective, leurs consignes complètes et le nombre d'itérations justifiées ne peuvent être établis sans traces de travail. Ne pas déduire d'un grand registre ou d'un document volumineux une consommation inutile. Les observations de §5.3 établissent uniquement une difficulté de parcours ; un essai documentaire contrôlé avant/après pourrait mesurer les consultations et la fidélité des réponses lors de R6, sans exécuter ARTEX ou Norma. Une mesure n'est pas requise pour autoriser une retouche de lien évidente.

## 8. Dispositions proposées, priorités et non-perte

### 8.1 Verdict par document et étude après contre-vérifications

| Document / étude | Disposition principale | Bénéfice attendu et action | Dépendance / priorité | Risque de non-perte et condition de réouverture |
|---|---|---|---|---|
| A / 01 | **Retouche ciblée** | Clarifier autorités et terminologie ; introduire des points d'entrée vers spécialistes ; séparer progressivement annexes de registre de la carte. | Navigation 05 au cadrage ; migration détaillée ultérieure après inventaire D13. Pas de R3 technique démontrée. | Élevé si annexe B supprimée sans reprise des IDs, rectifications et qualifications. Réouvrir seulement si une question macro non résolue est découverte. |
| C / 02 | **Retouche ciblée** | Conserver les 140 fiches et l'index ; actualiser Q-01–21 et les renvois propriétaires, distinguer connaissance générale et précision spécialisée. Les observations FTS, rapport et preuve sont uniques à préserver. | Carte vers 05 avant P0 ; autres renvois au fil des études propriétaires. Pas de complément général. | Élevé si fiches supprimées parce qu'une spécialisation existe. Réouvrir seulement sur contradiction concrète ou responsabilité structurante absente du corpus. |
| N / 03 | **Retouche ciblée** | Carte d'accès aux mécanismes, terminologie des représentations et renvois ; garder les contrats natifs dans le même propriétaire. | Après 05 sauf renvoi requis ; pas de R3 générale. | Élevé si branches d'erreur, valeurs significatives, frontières de contexte ou portée des oracles résumées excessivement. Réouvrir si contradiction sur F. |
| I / 03 | **Retouche ciblée** (avec arbitrage de propriété) | Clarifier l'articulation G/T ; distinguer échéance SQL et cache dans D-025, conserver ED-002 et les montages. | Frontières de données utiles avant 05 ; retouche D-025 non bloquante pour 05. R3-C01/02/04 non déclenchées. | Élevé si détail d'interaction perdu au motif que contrat natif/métier existe ailleurs. Réouvrir sur montage nouvellement démontré incompatible au pin. |
| D / 03 | **Conserver** | Maintenir le différentiel autonome ; V05 confirme sa valeur spécifique. Éventuel ajustement de navigation lors de D13. | Ultérieure ; pas de R3. | Très élevé si C/F/O/P fusionnés sans pin ou si un changement de fixture devient un changement de code. Réouvrir si révision comparative ou contradiction nouvelle explicitement motivée. |
| G / 04 | **Retouche ciblée** | Navigation par états et autorités ; préciser portée des contrats partagés ; séparer historiques et administration, garder l'analyse des limites. | Transferts 05 à cadrer ; retouches et D13 ultérieures. | Élevé si cas de fin, d'erreur, de concurrence ou prédicats locaux perdus. Réouvrir seulement pour une divergence significative de cycle de vie non résolue ailleurs. |
| T / 06 | **Reconsolidation documentaire** | Recentrer les 66 fiches sur contrat, états/erreurs, effets, limites, preuves ; regrouper les clauses complémentaires réellement distinctes, supprimer seulement répétitions prouvées. Corriger le statut éditorial et le renvoi clause-024. | Renvois 05 et statut de publication avant cadrage si retouche aisée ; reconsolidation complète après P0/au calendrier du pilote. R3-C03/C05 seulement conditionnelles, selon §9.1. | Très élevé : clauses uniques, exceptions, oracles et IDs historiques mélangés à des répétitions. Validation sémantique avant/après obligatoire. Réouvrir seulement si la non-perte ou une contradiction ne peut être résolue via pièces existantes. |

**Étude 03 prise ensemble : retouche ciblée, maintenir N/I/D distincts.** N est le propriétaire de la sémantique native F, I des raccordements et interactions hôtes, D de la filiation et des écarts. Le volume de D plus faible ne signifie pas profondeur moindre : il porte un différentiel, pas une répétition du SDK. V02/V05 établissent l'utilité de cette répartition ; aucune fusion ni réinvestigation générale.

**Verdict agrégé des cinq études :** 01, 02, 03 et 04 — retouche ciblée ; 06 — reconsolidation documentaire. Aucun verdict « réinvestigation substantielle », « complément d'investigation ciblé obligatoire » ou « non déterminable » à l'échelle d'un document. Les réserves dynamiques et d'accès restent localisées. Les verdicts portent sur l'exploitabilité du corpus et non sur sa validité opérationnelle universelle.

### 8.2 Ordonnancement proposé

1. **R2 avant DOUBLE_GRAPH :** valider le diagnostic, arbitrer les propriétaires des six familles §6.4 et définir un minimum de navigation vers les contrats locaux déjà étudiés. Conserver les statuts existants ; si correction du statut T est faite, préciser sa portée locale. Le pilote reste décideur. Aucune migration complète ni nouvelle investigation des études clôturées n'est requise pour cadrer 05.
2. **05 P0/P1 :** intégrer les questions propriétaires sans prescrire les conclusions ; ne pas contraindre les investigations indépendantes par les index. **P2 de 05 :** rapprocher RESEARCH_FILES et RESEARCH_TRANSFERS, avec pièces d'origine ; qualifier REC-05-06 avant clôture. C03 précise le cas d'accès manquant.
3. **R3 conditionnelle :** demander seulement les pièces ciblées de §9.1 si le rapprochement ou la correction ne peut être effectué à partir des sources/coordonnées disponibles. Inventaire de migration distinct.
4. **R4–R6 au calendrier du pilote :** retouches, reconsolidation conservatrice de T et migration D13 ; vérifier non-perte, navigation, références historiques, droits et intégrité. La restructuration n'autorise pas de retrancher un contrat de 06 au motif que 05 va l'étudier : préserver le comportement local et la limite jusqu'à reprise propriétaire vérifiée.

### 8.3 Recommandations de restitution concrètes

Pour T, conserver la courte introduction « états d'un outil » comme grille conceptuelle, puis les familles de fiches et les sections transversales réellement utiles (distribution, composition, ingestion, MCP/ressources, navigateur/capture). Reclasser chaque contrat historique de L1356–2645 et clause de L2740–3104 : (i) répétition réellement équivalente, (ii) condition/exception unique à intégrer dans le contrat propriétaire, (iii) connaissance relevant d'une autre étude avec renvoi et maintien du point de vue local, (iv) origine et preuve à conserver dans traceability. Le tableau d'oracles reste consultable par identifiant ; le canonique garde les conditions et limites qui déterminent le sens des assertions. Ne pas externaliser les 257 blocs ou les 66 fiches en masse sans comparaison de leurs apports. La correction V10 doit préserver la trace de l'ancienne référence, et être validée par appui primaire exact.

Pour C, conserver la carte AX/NX et les relations ; ajouter un chemin de lecture par question avec état de la réponse (local, spécialisé, restant), sans recopier les chapitres des études. Pour A, conserver la carte macro et les repères historiques nécessaires ; faire pointer les passages consolidés vers les propriétaires. Pour N/I/G, prioriser les ancres de lecture relatives à une représentation, une autorité, un montage ou une transition. Les détails d'implémentation qui changent le contrat (identité, unité, borne, atomicité, exception) restent dans les canoniques. Les recommandations d'innovation sont des propositions séparées des décisions Argos.

## 9. Questions R3 et inventaire D13

### 9.1 Disposition terminale des besoins techniques

La politique D11 est appliquée : lecture du corpus canonique, consultation des références de méthode et des coordonnées des registres, contre-vérification primaire limitée quand les archives ne sont pas accessibles. Une demande R3 n'est pas un ordre de relancer une étude. Les quatre candidats du checkpoint sont disposés ci-dessous sans changer leurs acquis historiques. Les réserves impossibles à lever par simple lecture statique ne justifient pas un contournement des règles d'accès.

| Question et emplacement | Disposition / pièce ciblée si nécessaire | Critère de résolution | Priorité et conséquence |
|---|---|---|---|
| R3-C01 — échéance et crédit de pause, I L359–389, G §4.5, C AX-DEADLINE | **Non déclenchée.** V03 confirme cache et portée de l'oracle. Le détail global relève de 10/11. | Distinguer SQL, handle, cache, coordinateur et fixture. | Retouche de formulation de I, non bloquante 05. Ne pas rouvrir 04. |
| R3-C02 — ED-002, I L306–358, N L306–373, G §3.5 | **Non déclenchée.** V02 confirme le contrat terminal local du flux non transformé. Si la capture intermédiaire devient une question autonome de 10/11, ne rechercher que l'unité ED-002 relative au consumer/capture et son oracle associé. | Distinguer la fin du fournisseur, le critère du consumer et les frontières de capture. | Non bloquante 05. Aucun crédit dynamique, pas de réaudit 03. |
| R3-C03 — continuité graphe/ledger/provenance, C AB-04/05, Q-17 ; G/T/I ; REC-05-06 | **Conditionnelle, pas de manque de connaissance démontré à R1.** Si l'accès P2 aux transferts manque : demander uniquement l'extrait `destination=05` de RESEARCH_TRANSFERS et les lignes liées de RESEARCH_FILES / registres consolidés 02/03/04/06 (pour 04, type=TRANSFERT), avec les coordonnées de preuves et réserves correspondant aux six familles REC-05-06. | Chaque famille a propriétaire, clause locale préservée, limite, destination et appui accessible ; les dispositions contradictoires sont tracées. | Haute pour la confrontation P2 et la clôture 05, pas une barrière à P0/P1 indépendant. Si aucune ligne n'est disponible, signaler la réserve d'accès et poursuivre avec les canoniques, sans prétendre avoir rapproché les registres. |
| R3-C04 — restauration et compensation, I L390–421, G §5.2, C AX-ARCHIVE | **Non déclenchée.** V04 confirme le commit et la possibilité conditionnelle de divergence post-fermeture. | Distinguer commit, close, compensation et reprise du trafic. | Étude 10 ; pas un prérequis 05. Ne pas rouvrir 04. |
| R3-C05 — provenance du renvoi A06-D022, T clause-024 L3077 | **Conditionnelle, correction documentaire prioritaire.** Le mauvais passage est établi V10 ; pour conserver la généalogie de l'identifiant, si non résolu à partir de la remise locale, demander uniquement la ligne A06-D022 du `RECONCILIATION_CONSOLIDATED.csv` de 06, sa relation de provenance et la preuve/ancre d'origine. Ne pas demander toutes les preuves du catalogue. | Rattacher la clause shell à un appui primaire pertinent sans altérer la disposition historique. Si A06-D022 concerne credentials, conserver cet identifiant avec sa portée réelle et établir un lien correct séparé. | Moyenne, au plus tard reconsolidation 06 ; ne bloque pas 05. Une référence inadéquate n'est pas une preuve de comportement faux. |

**Aucun mandat R3 d'investigation substantielle n'est recommandé ni déclenché.** Les deux demandes conditionnelles concernent la continuité d'accès et une provenance historique ; leurs critères et conséquences sont bornés. Les questions de 05, 07–12 et d'ARTEX_DIFF restent des travaux prévus, non des réinvestigations de 01–04/06. Les éventuels défauts de qualification L5 ne peuvent être levés par R1 ; les oracles dynamiques restent des critères de recherche futurs, pas une invitation à exécuter le corpus.

### 9.2 Inventaire distinct pour D13 (obligatoire avant migration)

D13 fixe déjà l'option B : **un seul dépôt Argos, un dossier autonome par étude**. Ne pas proposer une deuxième architecture. Les documents sont actuellement à la racine du corpus ARTEX ; la cible est `docs/research/references/artex/<étude>/`, avec `traceability/` si des pièces réelles le justifient. Les index cumulatifs restent à la racine du corpus ; les synthèses transversales restent dans `docs/research/synthesis/`.

L'inventaire doit répondre à deux questions différentes : que faut-il conserver pour la non-perte, et que peut-on effectivement versionner/publier ? Une pièce définitive peut rester locale pour des raisons de confidentialité, de droits ou de taille. Le rapport R1 ne confère aucune autorisation de publication.

| Catégorie | Inventaire à produire | Condition de migration |
|---|---|---|
| Canoniques | Chemin actuel, cible D13, SHA-256 avant/après, blob/commit, ancres et références croisées. | Toutes les connaissances et limites maintenues ; distinguer réécriture de simple déplacement. |
| Registres définitifs | Noms exacts, populations, identifiants, schéma, empreintes, version, relations vers preuves et assertions. | Conserver identifiants d'origine, dispositions et qualifications ; pas de recalcul non nécessaire. |
| Preuves et assertions inertes | Nature, provenance, pin, ancre, dépendances, contenu sensible éventuel et droits. | Texte nécessaire et autorisé seulement ; aucune copie de corpus externe ou de données sensibles. |
| Investigations et validations | Rapports définitifs, corrections, manifestes, conditions d'oracles et décisions. | Préserver le chemin de non-perte ; archiver les checkpoints historiques localement. |
| Archives originales | Emplacement réel, taille, empreinte, accès autorisé, pièces contenues. | Ne pas modifier les originaux ; référencer seulement les pièces admissibles et nécessaires. |
| Index et transferts | RESEARCH_FILES, RESEARCH_TRANSFERS, README et pointeurs de synthèse selon les chemins réels. | Contrôler que chaque destination et ancre reste résoluble, y compris les pins historiques. |

**Observations d'accès confirmées après gel (V07) :** G §6.3 indique un `ETUDE_04_FINAL.zip` hors Git et un registre `RECONCILIATION_CONSOLIDATED.csv` ; T en-tête renvoie à l'index de ses archives. L'index décrit la remise terminale de 06 et des pièces conservées hors dépôt. Les chemins, l’empreinte déclarée et le mode de consultation sont localisés en §6.3. Les archives restent hors du dépôt ; leur remise, leur intégrité et leur contenu n’ont pas été contrôlés. Les empreintes annoncées n’ont pas été recalculées. L’arbre Git courant ne matérialise pas encore D13.

**Contrôle de non-perte proposé pour R6 :** comparer le sens des contrats et les références sur des exemples sélectionnés avant/après, rechercher les identifiants déplacés, vérifier les ancres internes et externes, documenter les modifications de hash et les divergences explicitement approuvées. Le contrôle n'exige pas un nouveau registre par phrase. Garder les références historiques épinglées ; seules les liaisons destinées au canonique courant doivent pointer vers son nouvel emplacement.

## 10. Limites, questions à arbitrer par le pilote et conclusion

### 10.1 Attestation des exigences du mandat R1

| Exigence | État terminal | Justification / réserve |
|---|---|---|
| R0 et mandat pris en compte ; indépendance du jugement | **Satisfaite** | D01–D13 appliquées aux familles et dispositions ; aucune recherche des anciennes conclusions du pilote. Le diagnostic a été établi avant accès aux sources primaires et au registre de couverture post-gel. |
| Révision unique Argos et révisions externes attestées | **Satisfaite** | §2.1, §6 ; sept blobs au pin exact, autres pins seulement pour références historiques et contrôles annoncés. Aucun basculement vers HEAD. |
| R1.1 — lecture du corps, annexes et références | **Satisfaite** | 7/7 complets ; plages cumulées et récupération des troncatures §2.2. Aucun segment canonique résiduel. |
| R1.1 — inventaire sémantique proportionné | **Satisfaite** | Familles et emplacements §3.1–3.7 ; fonctions d'inventaire, synthèse, administration et traçabilité distinguées. |
| R1.2 — application D01–D12, niveaux M attendus/observables, limites, critique | **Satisfaite** | Matrices §3, appréciations et synthèse §3.8, constats transversaux §5. Pas de score moyen, pas de recalcul L. Les jugements portent sur le texte lu, pas tous les comportements réels. |
| R1.3 — épreuves couvrant les cinq études et trois documents Norma | **Satisfaite** | §4 : E01, E02/E02b, E03-N/I/D, E04, E06/E06b/E06c. Reconstruction conceptuelle autorisée ; échantillon sans prétention d'exhaustivité. |
| R1.3 — gel avant preuve, préservation du checkpoint | **Satisfaite** | Bloc §1–5 préservé au gel, empreinte §6.1 ; constats post-gel séparés. Les acquis des cinq documents terminés ont été conservés, sans reprise générale. |
| R1.4 — contrôles ciblés d'existence, pin, localisation, pertinence et cohérence | **Satisfaite dans le périmètre ciblé** | V01–V10, ancres sélectionnées et liens historiques §6. Défaut primaire de renvoi V10 et incohérence d'en-tête V07a identifiés. Pas de validation exhaustive de toutes les références. |
| R1.4 — accès registres et archives, demandes de pièces R3 | **Satisfaite avec réserve d'accès** | Coordonnées et règles de consultation confirmées, mais archives hors Git non accessibles par le chemin documentaire distant ; contenus et SHA-256 non contrôlés. C03/C05 conditionnelles, pièces minimales identifiées. |
| R1.5 — méthode P0–P5 réellement documentée | **Satisfaite sur le référentiel accessible** | §7 ; README normatif, AUDIT_COVERAGE, conception, roadmap, consignes de contribution et développement consultés. Consignes détaillées historiques individuelles non localisées dans l'arbre et index consultés ; leur contenu, efficacité, coût et indépendance d'exécution restent ND. |
| R1.5 — organisation D06–D10/D13, option B et non-perte | **Satisfaite** | §5, §7–9 ; propriétaires, séparation et migration validée comme contrainte, risques et critères proposés sans déplacement. |
| Verdict par document et étude, bénéfices, dépendances, priorités et conditions de réouverture | **Satisfaite** | §1, §3 et verdict terminal §8 ; 4 études retouche ciblée, 1 reconsolidation documentaire. Aucun manque systémique justifiant réinvestigation. |
| Préparation de DOUBLE_GRAPH sans conduire l'étude | **Satisfaite** | §6.4 et §8.2 ; REC-05-06 et P2 à préserver ; aucun examen exhaustif des sources du graphe, aucune conclusion propriétaire de 05. |
| Rapport unique, français, distinguant faits, inférences, recommandations, limites | **Satisfaite** | Présent `R1_REVUE_SEMANTIQUE.md`, dix sections. Les propositions d'auditeur ne sont pas des décisions Argos. |
| Lecture seule, aucune modification du dépôt, aucun téléchargement/clonage/exécution externe | **Satisfaite** | Consultation GitHub distante uniquement pour les corpus ; aucune écriture de dépôt, compilation, exécution de programme/test externe, benchmark, publication ou migration. Le seul livrable remis est ce rapport. |

### 10.2 Limites résiduelles et statut

- **B01 — Lecture : levée.** Sept fichiers entièrement lus ; les deux segments résiduels du checkpoint sont terminés.
- **B02 — Gel et contrôle : levée.** Diagnostic gelé et V01–V10 exécutés sur leur périmètre précis. Les autres liens ne sont pas automatiquement certifiés ; V10 révèle la nécessité d'un contrôle de non-perte des renvois lors de la reconsolidation.
- **B03 — Méthodologie : levée pour le référentiel applicable.** Consignes individuelles et traces historiques non localisées dans les documents accessibles ; non-déterminabilité explicite des comportements des sessions et du coût. Aucun besoin de reconstituer ces traces pour arrêter la méthode future ; si le pilote souhaite auditer son application passée, demander un échantillon ciblé de mandats/remises de phase, pas les conversations intégrales.
- **B04 — Archives : réserve maintenue.** Les chemins, manifestes annoncés, identifiants et modalités sont documentés. Aucune intégrité ni exhaustivité d'archive hors Git n'est attestée ; absence d'accès démontré n'est ni perte ni fausseté. Nécessite inventaire D13 et rapprochement ciblé au besoin.
- **B05 — Qualification statique : limite intrinsèque maintenue.** Aucune reproduction d'incident, mesure de performance, exécution de test, validation de confinement ou garantie de production. Les cas conditionnels et oracles statiques gardent leur portée.

**Réserve bloquante pour R1 : aucune.** Les limites B03–B05 sont déclarées, circonscrites et compatibles avec le mandat qui distingue explicitement la lecture des canoniques des preuves historiques indisponibles et de la qualification dynamique. Elles ne constituent pas une certification de l'exactitude complète du corpus. Les contrôles d'intégrité et de non-perte des archives seront exigibles lors de leur migration, pas réputés réalisés ici.

### 10.3 Questions à arbitrer en R2

1. Valider les dispositions par étude : retouches ciblées 01/02/03/04 ; reconsolidation de 06, sans réouverture générale des sources.
2. Confirmer les propriétaires : N natif, I montage, D différentiel, G cycle de vie, T interface locale, 05 modèle métier et relations. Préserver les interactions à leurs points d'usage.
3. Autoriser le cadrage de DOUBLE_GRAPH avec les six familles REC-05-06 et leurs limites, sans exiger la migration complète D13. Confirmer l'accès aux extraits des index pour P2, ou la réserve C03 si cet accès manque.
4. Fixer la priorité de la correction d'en-tête de T, du renvoi erroné clause-024 et de la clarification D-025, puis le calendrier de reconsolidation ; les preuves locales déjà qualifiées restent acquises. C05 seulement si la provenance historique demeure introuvable.
5. Confirmer la mise à jour des critères P0–P5 (§7.3) et le périmètre d'inventaire/migration D13, en conservant les originaux, la confidentialité et les droits. Ne versionner que les pièces admissibles nécessaires ; pas de nouveau format imposé sans besoin.

### 10.4 Conclusion terminale

Le jugement indépendant, arrêté avant consultation primaire et conforté par les contrôles ciblés, ne démontre aucun défaut systémique de connaissance justifiant de reprendre une des cinq études depuis le début. Les sept références sont riches et proportionnées dans leur rôle, avec une profondeur conceptuelle M4 localisée sur plusieurs mécanismes spécialisés. La principale dette est l'organisation de la connaissance : accès aux preuves, attribution des propriétaires, liens précis, répétitions et préservation de conditions techniques dispersées. TOOLS est le cas où une véritable reconsolidation documentaire apporte plus qu'une simple retouche : elle doit conserver les connaissances uniques et toutes les qualifications utiles, et ne constitue pas un nouvel audit des sources.

**R1 est achevé et le rapport est terminal pour le mandat confié.** Aucune demande R3 obligatoire ni réinvestigation substantielle n'est établie ; deux demandes de pièces restent conditionnelles, à l'initiative du pilote. La prochaine décision appartient à R2. Le cadrage de 05 ne nécessite ni une réouverture des cinq études ni l'achèvement de D13 ; la réconciliation REC-05-06 et l'accès aux preuves nécessaires doivent toutefois être traités à leur étape. Aucun fichier du dépôt, aucune archive ni branche n'a été modifié. Aucune décision produit ni autorisation de publication n'est prise par ce rapport.

---

### Références de navigation — corpus documentaire, révision R1

Les liens ci-dessous identifient les textes de référence et les emplacements utilisés par le diagnostic. Seules les cibles explicitement indiquées comme contrôlées en §6 ont reçu un contrôle primaire ou de navigation R1 ; aucune validation exhaustive de tous les liens n'est revendiquée.

[A]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/ARCHITECTURE.md
[C]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/COMPONENTS.md
[N]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/NORMA_SDK.md
[I]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/NORMA_SDK_INTEGRATION.md
[D]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/NORMA_SDK_DIFF.md
[G]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/AGENT_ARCHITECTURE.md
[T]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/TOOLS.md
[RULES]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/AGENTS.md
[RESEARCH]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/README.md
[INDEX]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/README.md
[A-STORES]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/ARCHITECTURE.md#L504-L764
[A-END]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/ARCHITECTURE.md#L943-L1013
[A-ANN]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/ARCHITECTURE.md#L1014-L1243
[C-EVIDENCE]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/COMPONENTS.md#ab-05-02
[N-NOA]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/NORMA_SDK.md#L374-L564
[N-PROVIDERS]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/NORMA_SDK.md#L306-L373
[I-SIDE]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/NORMA_SDK_INTEGRATION.md#side-questions
[D-SYNC]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/NORMA_SDK_DIFF.md#L71-L76
[G-ROLES]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/AGENT_ARCHITECTURE.md#side
[G-LIFECYCLE]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/AGENT_ARCHITECTURE.md#reporter
[G-BUDGET]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/AGENT_ARCHITECTURE.md#budget
[T-INTRO]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/TOOLS.md#sens-probatoire
[T-INGEST]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/TOOLS.md#ingestion
[AX-MOD]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.mod
[F-RESP]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/openai_responses.go#L140-L247
[AX-SIDE]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/sidequestion/service.go#L22-L58
[AX-DEADLINE]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine_timeout.go#L85-L159
[AX-PAUSE-TEST]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_pause_deadline_test.go#L14-L77
[AX-RESTORE]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L362-L436

[AX-MOD-START]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.mod#L1-L16
[AX-MOD-END]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.mod#L75-L83
[F-MOD]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/go.mod#L1-L11
[AX-RESTORE-DB-ENTRY]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L143-L176
[AX-RESTORE-DB-COMMIT]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L294-L307
[F-P-COMPARE]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...ab72477cc131c52c93dc843f4513c8e280a821c8
[P-CTX]: https://github.com/BaaRai/Norma/blob/ab72477cc131c52c93dc843f4513c8e280a821c8/harness/query.go#L282-L294
[P-FINISH]: https://github.com/BaaRai/Norma/blob/ab72477cc131c52c93dc843f4513c8e280a821c8/harness/streaming.go#L161-L185
[F-FINISH]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/streaming.go#L155-L190
[P-TOOLCTX]: https://github.com/BaaRai/Norma/blob/ab72477cc131c52c93dc843f4513c8e280a821c8/harness/tools.go#L94-L111
[F-TOOLCTX]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/tools.go#L88-L114
[F-SETTLE-TEST]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/timeout_settle_test.go#L38-L74
[AX-RECORD-FACT]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2093-L2143
[AX-CAPABILITY]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L72-L172
[AX-FTS]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/fts_queue.go#L43-L168
[AX-WRONG-LINK]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_creds.go#L63-L86
[AX-CUSTOM]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/customtool.go#L361-L443
[T-SHELL-BAD]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/TOOLS.md#clause-024
[T-SHELL-GOOD]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/TOOLS.md#clause-090
[G-ARCHIVE]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/AGENT_ARCHITECTURE.md#val-04-026
[T-ARCHIVE]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/references/artex/README.md#archives-etude-06
[C-HIST]: https://github.com/JN13012/argos/blob/e0b1b54a2a7181180320c496a9ea9fea838ef38e/docs/research/references/artex/COMPONENTS.md#L2211-L2236
[I-HIST]: https://github.com/JN13012/argos/blob/9e2749947dcf4990be6775c7dd42f98ceeeab348/docs/research/references/artex/NORMA_SDK_INTEGRATION.md#L306-L310
[G-HIST]: https://github.com/JN13012/argos/blob/1118c9e44150bc7c48783b6f883d2761e9d3eb4c/docs/research/references/artex/AGENT_ARCHITECTURE.md#L1-L15
[COVERAGE]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/synthesis/AUDIT_COVERAGE.md
[REC-05-06]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/synthesis/AUDIT_COVERAGE.md#rec-05-06
[DESIGN-QUESTIONS]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/research/synthesis/QUESTIONS_DE_CONCEPTION.md
[ARGOS-ARCH]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/ARCHITECTURE.md
[ARGOS-GRAPH]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/ARCHITECTURE.md#L169-L187
[ROADMAP]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/ROADMAP.md#L45-L65
[DEV]: https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/docs/DEVELOPMENT.md#L1-L100
[ARGOS-TREE]: https://api.github.com/repos/JN13012/argos/git/trees/94e4b2b99959bcb7583eec1f9198de6f4da8f61d?recursive=1
