# Argos V2 — Étude 03 — VALIDATION_C4

**Date :** 11 décembre 2026\
**Mission :** validation indépendante des trois références C3, avant publication\
**Verdict : CORRECTIONS MAJEURES NÉCESSAIRES AVANT PUBLICATION**

## 1. Conclusion exécutive

C3 fournit une consolidation substantielle et cohérente, organisée selon trois frontières utiles : le SDK natif F, son intégration dans ARTEX (AX), et la filiation C/F/O/P. Les avancées de C2-F sur la délégation, la fermeture, le drainage, MCP, la mémoire et NOA sont effectivement restituées sur le fond. Les cinq fiches anciennement partielles ne sont pas simplement effacées : les documents exposent les limites qui justifiaient leurs qualifications. Les points sensibles Reactive, lastView, Responses/Side Questions, rollback fichiers après commit et comptabilité SQL sont globalement correctement arbitrés.

La réduction du corpus n'est cependant pas intégralement une suppression de redondances. En particulier, le document d'intégration transforme plusieurs contrats exécutables et tableaux d'options exactes en descriptions génériques. La perte affecte les autorités, les valeurs par défaut, les conditions d'activation, le comportement en erreur et les effets partiels. Ces informations seront nécessaires à un agent IA chargé de comparer les architectures ou d'établir des exigences sans retourner aux audits historiques.

Je ne recommande donc pas de publier la remise actuelle comme référence définitive. Les corrections doivent être ciblées : ni retour aux investigations P1, ni réécriture générale des documents. La présente validation ne prétend pas démontrer une non-perte exhaustive de toutes les clauses atomiques et de tous les oracles. Le verdict défavorable repose sur des contre-exemples concrets, dont plusieurs ont été vérifiés directement au pin AX ou F.

## 2. Contrôle préalable d'intégrité et périmètre

### 2.1 Archives

| Contrôle | Résultat |
|---|---|
| `C3_PREPARATION/SHA256SUMS` | 115/115 entrées concordantes ; le manifeste lui-même constitue le 116e fichier de l'inventaire. |
| `out/SHA256SUMS` | 4/4 entrées concordantes : les trois références et BILAN_C3.md. |
| Manifestes de remise C1, C2-A-FIX, C2-F | Respectivement 3/3, 2/2 et 2/2 entrées concordantes. |
| Manifestes historiques C2 et C1/work | Les fichiers présents concordent. Les entrées absentes correspondent aux gels et à l'outillage expressément exclus dans MANIFEST_C3.md : six entrées absentes dans le manifeste C2, six dans celui de C1/work. Ce n'est pas une divergence de contenu du corpus C3. |
| C1.1 | 7 entrées concordantes. |

Aucune divergence d'empreinte constatée sur les pièces remises et couvertes par les manifestes actuels. Ces contrôles établissent l'intégrité par rapport aux manifestes reçus, et non une signature indépendante de leur auteur.

### 2.2 Pins autorisés

Les alias suivants désignent exclusivement les révisions de MANIFEST_C3.md. Dans le rapport, les références `F chemin:Lx–Ly` et `AX chemin:Lx–Ly` désignent des fichiers de ces commits, et jamais une branche courante.

| Alias | Dépôt | Commit |
|---|---|---|
| AR | JN13012/argos | `e0b1b54a2a7181180320c496a9ea9fea838ef38e` |
| AX | JN13012/ARTEX | `becc47a58fa8859274a9fcd5cd9e599173f5445b` |
| F | BaaRai/Norma | `6f8b270a424f028cd4657b6a91dd92277b13163b` |
| O | Autumn-27/Norma | `d79faab3c2ae4dd27484f7f9934449edd3196bf5` |
| C | BaaRai/Norma | `70d12d96de11030137b968e7637385fb09529109` |
| P | BaaRai/Norma | `ab72477cc131c52c93dc843f4513c8e280a821c8` |

Les dépôts locaux annoncés dans le manifeste de préparation n'étaient pas contenus dans les deux ZIP. J'ai donc utilisé l'accès en lecture GitHub avec les SHA explicites pour les réouvertures primaires ciblées. Les comparaisons de filiation non rouvertes reposent sur les preuves épinglées conservées dans le corpus ; je ne les présente pas comme une nouvelle inspection des arbres Git.

### 2.3 Méthode et contrôles réalisés

- Lecture des trois références et du BILAN_C3 ; comparaison par domaine avec le Browser canonique, le rapport et les connaissances Codex, les rapports et arbitrages C2-A-FIX et C2-B, puis le rapport C2-F et sa cartographie de 47 contrats.
- Rapprochement des sept approfondissements prioritaires, des précisions transversales et des réserves avec les sections natives correspondantes ; analyse de la conservation des corrections historiques et de leurs limites.
- Recherche des contradictions et pertes au niveau des conditions, des options, des propriétaires d'état, des valeurs et des dispositions d'erreur, plutôt que comptage de mots ou de références.
- Réouvertures primaires ciblées, particulièrement compositions AX, Guard, NOA, opérateur, retry/health, metering, restauration et délégation F. Les preuves effectivement relues sont distinguées ci-dessous des preuves héritées.
- Contrôle structurel des références Markdown des trois documents : références nommées définies, ancres locales vérifiées, présence des 39 NX distinctes. Les liens ne sont pas tous résolus à distance et les futurs chemins de publication ne sont pas disponibles.

Aucun build, test dynamique, exécution de script du corpus, commit, push ni modification des documents sources. Aucun registre exhaustif nouveau. Les numéros de ligne des passages C3 sont ceux des fichiers reçus, avant correction.

## 3. Validation par domaine

Le terme « acquis » signifie concordance documentaire substantielle dans le périmètre examiné. Il ne signifie ni certification dynamique ni validation individuelle de chaque assertion historique.

| Domaine | Résultat C4 |
|---|---|
| Assemblage natif, Session et boucle | Acquis sur les propriétaires et le cycle ; compléter les valeurs implicites de configuration. |
| Ordonnancement, annulation et settlement | Acquis sur les safe/non-safe, drainage, adoption et distinction des causes finales. Le montage hôte exact du settlement doit être restauré. |
| Dispatch, hooks, schémas, outils différés | Acquis sur les couches natives et leurs limites ; contrat d'autorité hôte trop synthétique. |
| Fichiers, tâches, processus, PTY | Acquis sur les ressources et la non-garantie de fermeture ; précision requise sur la rétention. |
| MCP natif et MCP hôte | Bonne séparation des propriétaires ; activation par skill et contrôles de transport hôtes insuffisamment détaillés. |
| Mémoire, skills, Plan et Todo | Bonne séparation entre note, index, rappel, planning local et objets métier. Les options AX et les conditions du catalogue hôte doivent être explicites. |
| Délégation et coordinateur | Acquis : deux voies, garde non universelle, partage conditionnel, pas de join des effets ; préciser le mode vide. |
| Fournisseurs F | Acquis sur représentation, usage, SSE, défauts de relance et limites d'oracles ; corriger le périmètre des douze tentatives. |
| Routage, retry, failover AX | Perte significative de valeurs et conditions ; correction majeure. |
| Compaction classique | Acquis sur la nature de la projection et ses limites ; ne pas assimiler la taille estimée à la taille wire. |
| NOA natif | Acquis sur pression, protections, cadence, Reactive, création de blocs, archives et rejeu ; compléter les attributs de l'outil Compress. |
| NOA hôte, transcripts, archives | Bonne séparation des artefacts, rollback conditionnel bien restitué ; compléter le contrat d'activation AX. |
| Objets métier et supervision | Effets partiels mentionnés, mais plusieurs contrats nommés ne sont plus suffisamment exploitables. |
| Comptabilité | Agrégats fondamentaux et garde de metering préservés ; préciser la tarification. |
| Filiation C/F/O/P | Substantiellement cohérente avec les rapports antérieurs ; preuve de relecture primaire comparative limitée dans C4. |
| Continuité NX et études suivantes | Continuité structurale et principales responsabilités conservées ; les obligations détaillées doivent profiter des corrections d'intégration. |

## 4. Corrections nécessaires

### 4.1 Compositions de sessions AX — majeure

**Document :** NORMA_SDK_INTEGRATION.md, « Dépendance et compositions », L12–21.

**Problème.** Les cinq lignes du tableau ne suffisent plus à reconstruire les options effectives. La description « composition dédiée » ou « paramètres fournis par l'hôte » ne conserve pas les valeurs ni les différences d'autorité. Le mode de permission transmis, les options absentes et les identités concrètes sont notamment perdus.

**Connaissance et preuve.** Browser NORMA_SDK1.md §13.1 (L827–837), complété par lecture primaire AX `agent/worker.go:L650–790`, `agent/planner.go:L630–737`, `agent/mainagent.go:L120–217`, `agent/chat.go:L135–279`, `agent/goals.go:L150–267` :

| Rôle | Options/conditions à restituer explicitement |
|---|---|
| Worker | ModeBypass ; outils spécifiques et WebFetch ; DeferredTools, DynamicBoundary, options WebSearch, BashEnv du proxy ; MaxTurns issu de turnCap, MaxDuration borné par budget/deadline ; settlement worker avec Bash exclu des schémas de clôture et variante si durée clampée ; TodoStore neuf ; Compaction, ToolOutputDir, SpillHooks, MaxTokens, enveloppe des sorties ; WorkerSessionID ; enableNoa ; Close différé et Resume conditionnel. |
| Planner | ModeBypass ; outils et WebFetch, DeferredTools/DynamicBoundary, options WebSearch et BashEnv ; MaxTurns configuré, MaxDuration déduite de deadline, settlement planner sans exclusion nominale et variante task ; todoFor(exploration) ; Compaction/SpillHooks/MaxTokens ; `exp%d-planner` ; nouvelle Session par réveil sans Resume sur cette voie. |
| MainAgent | ModeBypass ; base MainAgentTools sans DefaultTools ni WebFetch dans cette voie ; AugmentTools et options deferred/dynamic ; WebSearch configurable, mais pas de BashEnv ni MaxDuration explicitement fournis ; MaxTurns, MaxTokens, TodoStore neuf, settlement mainagent, Compaction, SpillHooks ; `exp%d-main` ou `exp%d-main-s%d` ; reprise du segment et Close. |
| ChatAgent | ModeBypass ; distinguer Auto et profils spécifiques au niveau de la base, de l'augmentation/résolution et du BashEnv ; booléen par appel qui peut désactiver la recherche ; MaxTurns et MaxDuration par run, TodoStore neuf, Compaction, settlement agentKey, SpillHooks, MaxTokens ; sessionID validé (max 64), répertoire propre, identité NOA `chat-` + sessionID ; Resume conditionnel et Close. |
| Goal Decomposer | ModeBypass, Tools explicitement composés, DisableBackgroundTasks vrai, MaxTurns 8, MaxTokens ; pas de store/hook/compactor de run explicitement fournis ; Close ; essai correctif borné sur le même objet. |

Cette matrice résume les champs réouverts, elle n'est pas une spécification exhaustive des handlers. Ne pas en déduire qu'un rôle dispose d'un outil seulement parce que son option existe. Détailler également les champs volontairement absents, la différence nil/vide de Tools et les extensions natives non montées (dont TokenBudget et AskUser lorsqu'ils ne le sont pas). Le ModeBypass n'implique pas que les gardes hôtes soient désactivées.

**Correction attendue.** Restaurer une matrice d'options par rôle, avec valeurs, provenance, conditions, frontières de reprise, identité et ressources. Décrire le rôle des masques de settlement sans les transformer en révocation d'autorité. Reprendre les clauses exactes de Browser et les distinguer de la simple valeur par défaut F.

### 4.2 Guard, activation et enveloppe des sorties — majeure

**Document :** NORMA_SDK_INTEGRATION.md, « Catalogue, contrôles et effets hôtes », tableau L34–38.

**Problème.** Les chemins complet et ciblé sont mentionnés, mais les rôles associés, les branches distinctes de politique et le prédicat d'activation ne sont plus suffisamment précis. La valeur de configuration de l'enveloppe des sorties a disparu, contrairement à P4FIX-008.

**Preuve.** Browser §13.4 L872–874 ; AX `guard/guard.go:L46–69, L134–186, L192–213` (lecture directe) ; AX `agent/untrusted_boundary.go:L13–24` (lecture directe).

**Connaissance correcte.** Distinguer New, NewWithInterceptor et NewTargetOnly. Les chemins Worker/Chat et Planner/Main ne raccordent pas la même garde (respectivement complète et ciblée dans les compositions étudiées). NewTargetOnly ne dispose que du callback préalable ; les règles utilisateur/Judge ne suivent pas la même branche que dans la garde complète ; les refus intrinsèques et le contrôle de persistance ont leurs propres conditions. L'activation du gate de cible exige exactement `ok && g.gate != nil && scope.Enabled != nil && scope.Enabled()`. L'enveloppe est activée par défaut, y compris si la variable est vide ; le code normalise trim/minuscules et reconnaît les quatre valeurs de désactivation documentées de `ARTEX_UNTRUSTED_BOUNDARY` (`0`, `false`, `off`, `no`). Ce réglage n'est pas une preuve de sécurité de l'environnement.

**Correction attendue.** Restaurer la matrice rôle/guard/callback, le prédicat et le contrat de configuration exact. Ne pas présenter une décision SDK ni le marquage textuel comme une frontière suffisante d'exécution ou de confidentialité.

### 4.3 Routage LLM, reprise et health — majeure

**Document :** NORMA_SDK_INTEGRATION.md, « TaskLLMRuntime, Pool et reprises », L133–152 ; « Fournisseurs », L117.

**Problème.** La hiérarchie des reprises subsiste, mais des valeurs par défaut, les conditions de sélection du failover et les distinctions de comptabilisation ont été réduites à des catégories qualitatives. Elles sont nécessaires pour comparer les bornes, les délais et le nombre d'appels logiques/physiques.

**Preuve.** Browser NORMA_SDK1.md §14.3–14.4, L1023–1044 ; Codex rapport fournisseur/routage ; AX `server/llmretry.go:L28–98`, `agent/provider.go:L105–127`, `server/task_llm.go:L346–636`, `llmpool/health.go:L22–201`, `llmpool/pool.go:L74–225` (réouvertures directes, partiellement ciblées sur les fonctions pertinentes).

**Connaissance à restaurer.**

- Les valeurs des couches connect/empty/stream sont résolues par champ entre profil, politique globale et défaut ; zéro signifie défaut et négatif peut désactiver une couche selon son contrat. Le SDK relance trois fois l'établissement par défaut et deux fois la réponse vide Chat éligible. La reprise safe-window hôte est de deux relances, attente exponentielle depuis 500 ms, plafond 4 s ; elle concerne également Complete atomique, avec ses conditions. La reprise d'intent est une autre couche (valeurs historiques : deux relances, délai 3 s), à restituer avec la preuve `engine.go` épinglée avant insertion.
- Pour le circuit breaker, le seuil soft par défaut est trois, un seuil négatif désactive le soft-trip, les cooldowns par défaut sont 1/5/30 minutes ; erreur déterministe hard et échec transient ne suivent pas le même seuil. Un cooldown positif override la progression. Succès, erreur non éligible en Complete et erreur non éligible en Stream n'ont pas tous la même disposition de l'état. Un stream déjà engagé ne déclenche pas la même transition de reprise.
- Préserver la différence entre le premier événement livré par Pool et la barrière `streamEventCommitsOutput` du routeur de tâche. Documenter les événements effectivement engageants et le traitement des événements mis en attente. L'escalade après échecs consécutifs de profil n'est pas un retry HTTP et ne s'applique pas sans les conditions de chaîne, de contexte et de non-engagement correspondantes. Restituer également la classification des statuts et exclusions d'après la fonction épinglée, pas une liste par analogie.
- Les usages de chaque tentative sont normalisés avant agrégation : Add pour start, MergeEcho pour l'écho delta de la tentative, puis seulement son incrément rejoint le total logique. Les appels physiques enregistrés par le recorder ne doivent pas être facturés une seconde fois à partir du total logique.
- Le compteur global Empty.Attempts du moteur et le réglage de profil du SDK n'ont pas le même domaine. Ne pas fusionner le nudge de l'intent, la relance de requête vide, le breaker et la réexécution de l'intent.

**Correction attendue.** Réintroduire un tableau par couche et un tableau des transitions health/routage, incluant la politique des zéros/négatifs, les défauts, la frontière de commitment et la portée des usages. Les valeurs héritées non rouvertes dans C4 sont à confronter à leurs preuves primaires déjà épinglées lors de la correction. Ne pas multiplier les plafonds comme s'ils constituaient une borne universelle de tous les effets d'un run.

### 4.4 Contrats d'écriture métier — majeure

**Document :** NORMA_SDK_INTEGRATION.md, « Objets métier et supervision », L50–52.

**Problème.** Le texte conserve le concept d'effet partiel mais ne permet plus d'identifier le contrat concret de `record_fact` ni de décider ce qu'il est légitime de considérer comme acquis après erreur. Les autres objets (hypothèses, preuves, couverture, briefing) sont regroupés sans leurs conditions métier essentielles.

**Preuve documentaire.** Browser NORMA_SDK1.md §13.6 et L904, correction P4FIX-013 ; AX `agent/tools.go:L2070–2145` cité dans le corpus. Les termes précis du handler n'ont pas été réouverts directement dans C4.

**Connaissance correcte.** Dans l'écriture par lot de faits, distinguer l'échec de décodage avant les écritures et les erreurs par élément, conserver les identifiants réussis et les erreurs indexées du lot. `IsError` ne rend pas les écritures déjà réussies inexistantes. Aucun rollback général ne découle de cet indicateur. Une reprise doit se raisonner sur les éléments confirmés et non sur la seule classe d'erreur du lot. Les vues de supervision ont leurs propres filtres, limites, conditions de rattachement et garanties de cohérence ; ne pas les transformer en snapshot atomique.

**Correction attendue.** Nommer chaque contrat métier significatif, ses entrées, la frontière d'écriture, les états renvoyés et le comportement en erreur. Rétablir notamment le contrat partiel de record_fact, les critères d'éligibilité des transitions d'hypothèse, les bornes et la sélection du briefing (limites Browser 48 000 runes globales et 8 000 par source, à reprendre dans leur contexte exact). Conserver le niveau de détail utile, sans reproduire la totalité des schémas d'administration.

### 4.5 Contrôle opérateur — majeure

**Document :** NORMA_SDK_INTEGRATION.md, L54.

**Problème.** La publication avant pause et la distinction AskUserQuestion sont correctes, mais le prédicat d'admissibilité et la raison du contexte détaché ont disparu.

**Preuve directe.** AX `server/ask_operator.go:L49–91`, et P4FIX-012.

**Connaissance correcte.** Question non vide après trim ; `RunInfo.TaskID` et `RunInfo.IntentID` tous deux non nuls ; tâche résoluble ; pièce jointe optionnelle préparée et contrôlée avant publication. L'activité est émise avant le contrôle `pause_handoff`, exécuté avec `context.Background()` pour permettre l'enregistrement de la pause même si le contexte du run est annulé. Une erreur de contrôle produit explicitement un résultat d'erreur signalant que la question a été livrée mais que la pause a échoué. La reprise appartient à l'hôte et non à un callback synchrone du SDK.

**Correction attendue.** Restituer cet enchaînement conditionnel et le cas d'état partiel ; conserver le contrôle de provenance de la pièce jointe et les limites d'autorité. Ne pas assimiler publication, pause et réception d'une réponse.

### 4.6 Activation skills/MCP et transport HTTP/SSE — majeure

**Document :** NORMA_SDK_INTEGRATION.md, « Skills, MCP et ressources associées », L60–70.

**Problème.** « Peut relier des serveurs à une skill visible » ne décrit plus les conditions de disponibilité. Les invariants d'origine du transport sont conservés, mais les paramètres et cas d'activation du contrôle d'adresse ne sont plus autonomes.

**Preuve documentaire.** Browser §13.5 L890–894 ; P4FIX-009 et P4FIX-024/025/026 ; références AX d'assemblage et `mcphttp` présentes dans C3. La totalité de ces handlers n'a pas été réouverte pendant C4.

**Connaissance à restaurer.** Distinguer les serveurs visibles globalement de ceux rattachés à une skill visible, le gate lié à l'invocation, l'UnlockSet initial et les effets de réamorçage depuis les appels historiques. Une invocation historique ne prouve pas une activation réussie ni une autorisation courante. L'assemblage et les clients détenus ont leurs propres opérations de cleanup. Décrire les paramètres de transport et la garde indépendante d'origine : connexion sur l'adresse effectivement contrôlée, origine définie par schéma/hôte/port effectif, contrôle des redirections et de l'endpoint legacy, limites de redirection et configuration de proxy, comportement du contrôle local selon sa politique. Ne pas présenter la connexion à une adresse publique comme authentification du serveur ou confinement général. Le délai de 120 s et la négociation des trois versions sont déjà conservés ; la fixture ne prouve pas trois offres distinctes.

**Correction attendue.** Restaurer la matrice d'activation et la configuration exacte à partir des preuves épinglées P4FIX-009, avec les cas qui modifient une garde sans modifier l'autre. Préserver la distinction stdio natif/HTTP-SSE hôte et les appels programmatiques qui ne passent pas par la même frontière d'autorité.

### 4.7 Activation NOA dans AX — majeure

**Document :** NORMA_SDK_INTEGRATION.md L21, L115 et « NOA, transcript, archives et magasins métier ».

**Problème.** L'exposé « sur erreur il conserve la configuration classique » est exact pour Compaction, mais insuffisant pour l'ensemble des options. La mutation préalable OnWarn et la résolution de fenêtre ne sont plus explicites dans le montage hôte.

**Preuve directe.** AX `agent/noa.go:L35–65`, P4FIX-011.

**Connaissance correcte.** Callback nil ou faux : retour immédiat. Si OnWarn est nil, l'option est affectée avant l'appel à l'adaptateur. La fenêtre est `defaultWindowK*1000` ou Compaction.ContextWindow si Compaction existe et que ce champ est positif. ArchiveBaseDir est `filepath.Join(archiveRoot,"noa")`, avec SessionID, OnWarn et ModelContextLimit explicitement fournis. En cas d'échec, warning éventuel puis retour : Compaction n'est pas effacée, Provider n'est pas enveloppé par cette voie, mais OnWarn peut déjà avoir changé. En succès seulement : Compaction=nil et remplacement du Provider par noaBudgetProvider.

**Correction attendue.** Documenter l'ordre, les valeurs et les effets partiels de cette composition. La configuration classique conservée n'implique pas que toutes les options sont inchangées. Ne pas fusionner le wrapper AX de budget et l'adaptateur natif F.

### 4.8 Retester, contrat de requalification — majeure

**Document :** NORMA_SDK_INTEGRATION.md, L74.

**Problème.** « Verdict de la classe attendue » laisse indéterminé le prédicat d'une mutation métier. La référence est pourtant destinée à des agents appelés à raisonner sur les transitions.

**Preuve documentaire.** C2-B §3.8, P3-0078/0079, Browser et références `ax-retest`/`ax-conversations` de C3. Pas de nouvelle lecture primaire de cette transition en C4.

**Connaissance correcte.** La classe de verdict à laquelle s'applique la requalification est `fixed`, sous la condition de statut final `completed` et d'état admissible du finding. Une clôture sans verdict, un arrêt/échec de conversation et une divergence de verdict répété ont des dispositions différentes. Un verdict n'est pas à lui seul un reçu de changement de statut humain ni un oracle de vérité.

**Correction attendue.** Nommer les valeurs exactes et les états de finding admissibles à partir du handler épinglé, préserver les cas d'idempotence et de refus de divergence. Conserver les bornes textuelles déjà exactes dans C3.

### 4.9 Comptabilité et calcul de coût — mineure

**Document :** NORMA_SDK_INTEGRATION.md, « Stop, capture et coût », L159–167, et « Budget et comptabilité de ressources ».

**Problème.** La garde `recordUsage` et les grands périmètres SQL sont corrects ; la sélection des tarifs et le traitement des sous-catégories de tokens ne sont pas assez déterministes pour reproduire une estimation.

**Preuve.** AX `llmrec/llmrec.go:L337–368` directement relu ; Browser §14.6 autour de L1056 et P4FIX-002/018 pour les requêtes et prix (preuve documentaire).

**Connaissance correcte.** `recordUsage` saute exclusivement lorsque modèle vide ET les quatre compteurs nuls. Sinon le sink est appelé s'il est présent avant le retour `pg==nil`, puis insert best-effort si PG existe. TaskLLMSpend porte son propre périmètre actif et ses quatre rôles sans filtre générique de statut ; UsageByProfile et Daily agrègent actif/archives ; Judge conserve son périmètre propre. Pour le coût, préciser la première occurrence de prix en cas de doublon, l'absence de prix exploitable, la composante d'entrée fraîche bornée par zéro après retrait des sous-catégories cache et l'application des quatre tarifs par million de tokens. Les coûts recalculés à partir d'une grille actuelle ne constituent pas une facture historique.

**Correction attendue.** Ajouter une formule et la règle de sélection du tarif, avec les clés exactes de regroupement et les filtres SQL utiles. Ne pas changer les conclusions actuelles de non-équivalence entre agrégats.

### 4.10 Validation UserAgent et session de test — mineure

**Document :** NORMA_SDK_INTEGRATION.md L117.

**Problème.** « caractères de contrôle » est plus large que le prédicat réellement vérifié ; session simplifiée ne dit pas quelles primitives y sont absentes.

**Preuve documentaire.** P4FIX-006, Browser autour de L981 ; composition de test dans les références fournisseur de C3. La portion précise de ValidateUserAgent n'a pas été réouverte dans C4.

**Connaissance correcte.** Après trim, borne 256 octets et refus des runes `< 0x20` ou `== 0x7f`. Ne pas substituer une classification Unicode générale. Le test de connexion utilise un provider direct, une session à liste Tools non nil vide, sans tâches de fond, un tour, délai 30 s, plafond MaxTokens 8192, distincte du chemin recorder/routage de tâche (valeurs Browser à réintégrer avec leur source).

**Correction attendue.** Restituer les conditions exactes, distinguer validation administrative et transport, ainsi que l'absence de preuve du chemin de production par ce test.

### 4.11 Relances F : périmètre des douze tentatives et callback de débit — mineure

**Document :** NORMA_SDK.md, « Limitation, établissement HTTP et usage », L322–328.

**Problème.** « douze requêtes physiques » excède la portée de la borne SDK. Le callback RateLimited OnWait a aussi été omis.

**Preuve documentaire.** P4FIX-001 et P4FIX-016, NORMA_SDK1.md sections transport et RateLimited, références `llm-retry` et `llm-limit` de C3. Pas de réouverture de ces fonctions durant C4.

**Connaissance correcte.** Le cas conditionnel est au plus trois invocations de Chat Completions avec quatre tentatives d'établissement POST chacune aux valeurs par défaut, soit douze tentatives SDK. Ce n'est pas un plafond garanti du nombre d'échanges physiques du transport, d'intermédiaires ou de l'ensemble du run. OnWait de RateLimited est appelé après acquisition dans le chemin considéré.

**Correction attendue.** Corriger le substantif, conserver toutes les conditions existantes et préciser le moment du callback. Ne pas effacer l'information utile 4×3.

### 4.12 Valeurs implicites et autorités natives — mineure

**Document :** NORMA_SDK.md L23–35, L263–276 et L419–425.

**Problème.** Trois précisions natives sont utiles pour une composition sûre et ne doivent pas rester implicites : mode de session vide, non-héritage du mode de délégation et métadonnées du CoreTool Compress.

**Preuve.** K6 et C2-B P3-0004 pour le défaut Session ; C2-F F01, F31/F47 ; F `subagent/subagent.go:L58–144` et `noaadapter/tool_compress.go:L35–92` relus directement.

**Connaissance correcte.** NewSession applique ModeDefault en l'absence de mode ; la voie subagent ne lit pas le mode parent pour compléter un mode vide de Definition. `Compress` se déclare non-readonly et non-concurrent ; sa décision de permission propre est Allow. Ce dernier point n'efface pas les autres contrôles du dispatch. Le rapport C3 restitue déjà la garde de profondeur limitée à Agent, les ressources conditionnelles et la sémantique RawInput.

**Correction attendue.** Rendre ces trois clauses explicites auprès des contrats concernés, sans assimiler défaut, héritage et autorité.

### 4.13 PTY : rétention et limites d'oracle — mineure

**Document :** NORMA_SDK.md, « PTY et rétention », L133–138.

**Problème.** Les durées de rétention sont données, mais leur condition exacte mérite d'être explicitée : terminal sorti ou encore en exécution, point de départ en absence de sortie. L'absence de verrou partagé dans certaines lectures n'établit pas à elle seule une race reproduite.

**Preuve documentaire.** P4FIX-004/007/010 et validation P4-FINAL, Browser section terminaux ; références PTY C3.

**Correction attendue.** Restituer le prédicat exact de reap : sorti depuis plus de cinq minutes, ou terminal encore actif sans sortie depuis plus de trente minutes (initialisation du compte depuis l'ouverture en l'absence de sortie). Rappeler la distinction rétention/attente et la limite positive non bornée par le défaut de lecture, selon les preuves épinglées. Conserver le périmètre précis des lectures hors verrou et la réserve L3/L4. Cette correction est documentaire ; aucune race n'a été exécutée dans C4.

## 5. Contrats prioritaires C2-F et approfondissements transversaux

### 5.1 Sept approfondissements prioritaires

| Contrat | Examen de la restitution | Conclusion |
|---|---|---|
| F01 — Sous-agents | NORMA_SDK « Délégation native » : voie outil/programmatique, garde Agent seule, filtrage, contexte dérivé, transfert de ressources conditionnel, retour aplati, pas de Session/Close propre. | Acquis ; expliciter mode vide (4.12). La garde de profondeur ne protège pas la voie programmatique de façon universelle. |
| F02 — Coordinateur | Deux interfaces, limite positive ou 4, résultats indexés après retour, admission bloquante même si contexte annulé, absence de join d'effets. | Acquis, réserve R1 maintenue. |
| F03 — Streaming et drainage | Ordre d'enregistrement, dépassement possible d'un safe en cours, adoption distincte de l'émission, annulation et résultats tardifs. | Acquis ; ne pas inférer annulation effective d'un effet. |
| F04 — Fermeture des ressources | Différence statut/Wait, propriétaire du gestionnaire, fermeture de Session et voies CLI qui ne suivent pas agentcore.Run, nettoyage non attesté. | Acquis sous R3, préciser PTY 4.13. |
| F05 — MCP stdio | Corrélation pending, branches d'erreur/annulation/fin de lecture, scanner, fermeture, responsabilité du pair. | Acquis natif, R4 conservée ; distinguer la correction MCP hôte 4.6. |
| F06 — Archives/reconstruction NOA | Bloc, archive et état distincts, compensation live vs rejeu, écritures possibles avant rejet, reconstruction, portée de l'idempotence. | Acquis sous R5, pas de promesse de durabilité transactionnelle. |
| F07 — Mémoire/index | Note écrite avant index, erreur partielle, rappel lexical et index pouvant refléter des révisions différentes, périmètre mono-instance. | Acquis sous R6 ; pas d'atomicité ajoutée. |

### 5.2 Autres contrats de CONTRACTS_F.csv

Le parcours de la cartographie a été regroupé en familles afin de contrôler les mécanismes et non de compter la présence d'identifiants. Les 40 autres contrats figurent ci-dessous par groupe (en plus des F01–F07 ci-dessus). Cette table indique la destination examinée et les écarts significatifs ; elle ne constitue pas un registre d'équivalence clause par clause.

| Contrats | Destination C3 et conclusion |
|---|---|
| F08–F10, F23 | Construction, boucle, états d'exécution, événements, settlement : portée de la session et des causes conservée ; défaut implicite à compléter. |
| F11–F14 | Registre/dispatch, permissions/hooks, visibilité, spill : couches natives conservées, corrections Guard/catalogue hôte distinctes. |
| F15–F16 | Primitives locales et recherche : effets locaux et différences de plateformes présents, pas de validation dynamique de confinement. |
| F17–F19 | Processus/tâches/terminaux : état terminal non équivalent à fermeture effective ; précision 4.13. |
| F20, F22, F44–F45 | Skills, mémoire, Plan/Todo et interactions : responsabilités distinctes ; approfondir le montage AX indépendamment. |
| F21, F24 | Outils réseau/MCP : séparation des appels et des effets réseau ; réserve transport. |
| F25–F30 | Représentations LLM, fournisseurs, flux, transport, reprise et usage : substance conservée ; corrections 4.3 et 4.11 aux frontières appropriées. |
| F31, F47 | Entrée de compression, réparation, panneau et RawInput : clauses significatives présentes, métadonnées d'autorité à ajouter. |
| F32–F33 | Compaction intégrée : projection/résumé et limites d'oracles présentes. |
| F34–F38 | NOA : état, intégrité des tours, pression, pipeline, identités et reconstruction : invariants de projection et références bien séparés. |
| F39 | Activation et Reactive : prédicat exact conservé, montage hôte à préciser. |
| F40, F46 | Ledger/transcript/archives et reconstruction : provenance, écriture et rejeu distincts. |
| F41–F43 | CLI, exemples et distribution : compositions et réserve de fonctionnement installé présentes ; pas de build ni d'exécution d'exemple dans C4. |

### 5.3 Précisions transversales et qualité des preuves

Les treize compléments N01–N13 de NORMA_SDK_DEEP_F.md (§ « Compléments par domaine ») ont été rapprochés des passages suivants. L'examen porte sur les propositions centrales et leurs conditions ; ce n'est pas une équivalence formelle de chaque sous-assertion.

| Complément | Passage C3 natif et disposition |
|---|---|
| N01 | L23–45, L368–373 : nil/vide, priorité du compactor, effets de Prompt avant consommation et Reset ; défaut de permission à préciser (§4.12). |
| N02 | L46–75 : compteurs distincts, plafond 64 000, continuations, TokenBudget, deadline du handler vs contexte parent et settlement ; montage AX à préciser. |
| N03 | L90–112, L209–215 : registre et validation de schéma distincts de la garde de handler, Todo et Ask ; ne pas ériger une contrainte descriptive en garantie d'exécution. |
| N04 | L96–112 : callbacks, ordre de décision et hooks, provenance et traitement par bloc ; Extra est séparé du résultat textuel. |
| N05 | L113–138 : effets de fichiers, édition groupée, Grep et rétention des résultats ; correction de précision PTY (§4.13). |
| N06 | L139–145 : statut de transport, lecture partielle et représentation WebFetch ; diagnostic WebSearch et contrat d'outil distincts. |
| N07 | L189–215 : mémoire/index, liste de skills et registre effectif, déclarations MCP et cadence Todo ; conditions d'activation AX à compléter (§4.6). |
| N08 | L308–363 : EOF, SSE sans LF final, terminaux de fournisseurs distincts ; qualification du cumul des tentatives (§4.11). |
| N09 | L308–319, L419–425 : assemblage non indexé de deltas d'arguments entrelacés, portée RawInput après normalisation et contrôles de flux. |
| N10 | L216–233 : échecs du résumeur, adoption proactive et réactive, limites de résumé et de mesure. |
| N11 | L374–387, L477–528 : identité à suffixe d'occurrence, refs, blocs, prune par cardinalité et filiation d'état ; pas d'identité universelle. |
| N12 | L388–403, L427–437 : pipeline de pression et étiquetage de l'usage antérieur, mutations View et prédicat Reactive. |
| N13 | L479–528 : Load hors mutex d'append, non-validation ParentUUID, Resume et restauration NOA distincts. |

Ces dispositions sont cohérentes avec les sept fiches prioritaires et les familles précédentes. Les écarts signalés et les limites de réouverture primaire ne permettent pas de certifier la non-perte intégrale de toutes les propositions de N01–N13.

Vigilances positives : le test MaterializeIsIdempotent repart de la même entrée originale, et ne prouve pas l'égalité de la composition itérée ; les comparaisons Text()/renderView ne garantissent pas la fidélité des signatures, des champs de raisonnement ni IsError ; le témoin d'overflow qui peut être sauté et la lecture tokensBefore ne prouvent pas directement providerTokens ; un oracle de schéma ne reproduit pas tout le dispatch réel. Ces différences sont explicitées dans la référence native et cohérentes avec C2-F « Relecture des assertions et corrections ».

## 6. Arbitrages obligatoires, cinq anciennes fiches partielles

### K41 — Représentation Stream/Complete

NORMA_SDK « Accumulation, signatures et différences Stream/Complete » et « Portée des assertions fournisseur » (L308–363) : les chemins ne sont pas fusionnés et les assertions de fidélité restent bornées aux champs et fixtures observés. Pas de contradiction matérielle constatée dans le rapprochement documentaire. Ne pas promouvoir les champs non contrôlés au niveau d'un oracle de round-trip complet.

### K48 — Reactive

NORMA_SDK L427–437 restitue exactement la conjonction :

La décision exige deux prédicats. Le premier est satisfait si la mesure avant compaction est nulle ou si la mesure après compaction lui est strictement inférieure. Le second est satisfait si le seuil `floor` est nul ou si la mesure après compaction est inférieure ou égale à ce seuil.

Source primaire rouverte : F `noaadapter/compactor.go:L53–81`. Les deux prédicats sont séparés ; before nul ne neutralise pas le contrôle du floor. Le retour est l'historique brut et le booléen, et en cas d'échec le floor d'urgence est effacé et le mécanisme désarmé. Correct. Estimation et véritable fenêtre wire restent distinctes.

### K78 et K149 — Délégation et ressources

NORMA_SDK L262–295 et C2-F F01/F02/F04 : la voie Agent contient la garde et la voie Run programmatique n'applique pas cette garde de la même manière ; provider, registre/objets, hooks, sorties et contexte peuvent être partagés, sans isolation générale. Un retour terminal aplati n'est ni un reçu de fermeture ni une preuve de révocation. F `subagent/subagent.go:L58–144` a été rouvert. La qualification des ressources dépend du montage ; la seule précision de mode vide reste à compléter (4.12). Ne pas conclure à l'isolation du worker sur la foi du texte descriptif de l'outil.

### K88 — Différences NOA et archives

NORMA_SDK_DIFF « Archives et messages lisibles », L47–52, conserve la différence entre métadonnées d'archives, label, contenu restitué et représentation lisible. NORMA_SDK L477–528 sépare archives, registre d'état et vue. Aucun conflit significatif trouvé au niveau documentaire avec les analyses C/F/O/P. Le passage comparatif n'a pas fait l'objet d'une nouvelle lecture complète des arbres O/C/P.

### R20 — Provenance de lastView

NORMA_SDK L419–425 : correct, et assez précis pour conserver la limite. `checkDeadRange`, `tokensBefore`, `applyCompression` ne constituent pas une section critique unique. Le dernier utilise `lastView`, et un View concurrent permis par l'hôte peut modifier la provenance entre les étapes. Aucun identifiant de vue ne lie les arguments à la projection d'origine. Les références peuvent donc être résolues sur une autre vue sous certaines conditions ; l'impact réel dépend de ces vues. Il ne s'agit pas d'une course mémoire dynamique démontrée ni d'une preuve de concurrence effective dans AX.

Preuve directe : F `noaadapter/tool_compress.go:L49–92` ; `noaadapter/session.go:L381–440` pour le verrou de applyCompression et de checkDeadRange. Preuve documentaire complémentaire : C2-B R20, F session.go L176–178, L231–233, L458–461 pour View et tokensBefore. Le périmètre de la réouverture primaire C4 ne couvre pas toutes ces dernières lignes.

## 7. Autres points sensibles et corrections historiques

### 7.1 Responses / Side Questions (ED-002)

NORMA_SDK_INTEGRATION.md L168–206 distingue l'absence conditionnelle du terminal attendu dans la voie Responses F, la demande initiale, le StopTracker, le déclenchement du service et la capture du résultat. Correct au niveau du rapprochement avec C2-B R16/R23 et la validation historique. Il ne faut pas transformer l'incompatibilité conditionnelle en incompatibilité générale de Responses, ni en propriété de Complete par analogie. Preuve historique épinglée conservée ; pas de nouvelle réouverture intégrale du couple fournisseur et service dans C4.

### 7.2 Rollback de fichiers après commit PostgreSQL

NORMA_SDK_INTEGRATION.md « NOA, transcript, archives et magasins métier », autour de L258 : correct. AX `server/task_archives.go:L393–428` rouvert : defer rollback lorsque `databaseRestored` est faux ; retour de RestoreTaskArchiveWithLLMRecords suivi de Close et `errors.Join` avant changement du flag. Une erreur de Close après succès de la transaction peut donc conduire au rollback fichiers alors que la base est déjà restaurée. L'existence du commit DB interne est documentée par C2-B R15, AX `db/task_archives_restore.go:L295–306` ; ce dernier passage n'a pas été rouvert par C4. La possibilité est conditionnelle, aucune occurrence réelle ni garantie de compensation totale n'est démontrée.

### 7.3 Agrégats SQL et recordUsage

Les différences actif/archives, rôles, statuts et gardes sont conservées sur le fond ; préciser le calcul de coût (4.9). La preuve directe `recordUsage` confirme notamment que le sink peut recevoir l'usage sans PostgreSQL. Ni l'insert ni le sink ne prouvent la facturation d'un fournisseur. Les agrégats ne sont pas interchangeables et la qualification de l'archivage comptable doit garder son périmètre.

### 7.4 P4-FIX, erratum et ED-001–003

| Groupe historique | Conclusion C4 |
|---|---|
| P4FIX-001, 016 | Quantification SDK et callback de débit à préciser (4.11). |
| P4FIX-002, 018 | Périmètres SQL et garde conservés ; coût à compléter (4.9). |
| P4FIX-003, 019, 021 | Portées des représentations/oracles et ED-002 conservées substantiellement ; pas de certification de conversion complète. |
| P4FIX-004, 005, 007, 010 | PTY, taille et composition Membership, portée du verrou : acquis sur le fond ; conditions de rétention et limites à préciser (4.13). |
| P4FIX-006, 008, 009 | Restitution insuffisamment exacte des valeurs/conditions (4.2, 4.6, 4.10). |
| P4FIX-011, 012, 013 | Activation NOA, ask_operator et record_fact : détails significatifs perdus (4.4, 4.5, 4.7). |
| P4FIX-014, 015, 017 | Distinctions isolation, Guard, SpillHooks présentes ; contrat Guard à compléter (4.2). SpillHooks ne prouve pas provenance ni succès du partage. |
| P4FIX-020, 022, 027 | Archives et reconstruction NOA, Reactive, portée des oracles conservées. |
| P4FIX-023, 024, 025, 026 | Distinction masque/autorité, catalogues et deux MCP, délégation : préciser montage hôte et mode (4.1, 4.6, 4.12). |

L'erratum PILOTE-QA-001 doit rester rattaché aux variantes de retry_config et à leurs assertions distinctes ; le corpus C3 ne prétend pas que ces témoins ont été exécutés. Le rapprochement documentaire ne révèle pas de contradiction sur la correction d'erratum ; je n'ai pas réouvert chaque variante de test.

ED-001 : attribution historique à P4-A conservée dans BILAN_C3, pas de reclassement silencieux des dispositions. ED-002 : condition d'incompatibilité restituée comme indiqué ci-dessus. ED-003 : les références historiques et le principe de réparation après changement de chemin restent exposés ; le contrôle des liens locaux au sein du trio réussit. La validité des liens une fois les artefacts retirés du corpus actif doit être contrôlée par le pilote sur la destination réelle. C4 ne peut pas constater une publication non effectuée.

## 8. Filiation et autonomie des références

NORMA_SDK_DIFF.md rattache correctement la référence native à F, distingue les variantes C/O/P, et ne fait pas du nombre de modifications une preuve de différence fonctionnelle. Les principales distinctions héritées sont conservées : état/projection NOA, variations de raisonnement et de représentation, changement de garde mémoire O sous Linux, P synchronisation de la référence de contexte, et qualification distincte des fixtures. Le cas du témoin 503 de P reste un constat statique, pas un échec exécuté. Les révisions et liens explicitement nommés sont cohérents avec MANIFEST_C3.

Les trois documents ont une répartition intelligible et des renvois internes utiles. Les liens de preuve pointent vers des sources primaires épinglées, plutôt que d'imposer par principe la lecture des artefacts intermédiaires. Le problème d'autonomie est surtout **sémantique** : l'agent devrait pouvoir déterminer le comportement à partir du texte, puis consulter une preuve pour vérifier, et non avoir besoin de relire toute l'investigation pour retrouver une option, un défaut ou un prédicat absent.

Je n'ai pas constaté de contradiction globale entre les trois références quant à la filiation ou aux autorités. Le point 4.11 est une erreur de portée, et les points 4.1–4.8 constituent des insuffisances de restitution. La correction doit préserver l'organisation en trois références, et non faire de la référence native une description de tout le code hôte.

## 9. Continuité Argos

NORMA_SDK_INTEGRATION.md « Continuité des 39 responsabilités NX », L261–306, comporte les 39 identifiants distincts et les responsabilités correspondantes. Q-13/14/15 sont maintenues au niveau de questions et de choix à instruire, sans décision d'architecture cible imposée par C3. Les références ne remplacent ni ARCHITECTURE ni COMPONENTS. Les réserves et transferts figurent L307 et suivantes.

Les transferts se comprennent notamment ainsi (la numérotation reprend le corpus, sans nouveau choix d'architecture) :

| Étude | Information ou qualification à conserver |
|---|---|
| 04 — AGENT_ARCHITECTURE | Délégation, autorité, composition, annulation, contraintes et estimation de contexte. |
| 05 — DOUBLE_GRAPH | Autorités des graphes et de la couverture, brief/digests, éligibilité et relecture après synthèse. |
| 06 — TOOLS | Registre, dispatch, visibilité, MCP, conditions et cycle de vie. |
| 07 — KNOWLEDGE_AND_SKILLS | Provenance, visibilité, invocation, index et conditions de disponibilité. |
| 08 — MEMORY_AND_LESSONS | NOA, réconciliation des états, note/index, archives et reconstruction. |
| 09 — EXECUTION_AND_TRUST | Autorités, isolation, confinement, contrôles hôtes, effets et annulation. |
| 10 — OBSERVABILITY_LIFECYCLE | Transcripts, états, métriques, provenance, fermetures, reprise et pannes. |
| 11 — BENCHMARKS | Mesures indépendantes, fournisseurs, plateformes, oracles et limites. |
| 12 — RECOMMENDATIONS | Comparaison des contrats nécessaires dans les frameworks Python aux versions épinglées ; arbitrage des compromis et risques sur preuves. |

Ce contrôle confirme la présence et la continuité d'ensemble, mais ne se substitue pas à une nouvelle validation des 39 contrats NX sur les études 01/02, expressément hors mandat. L'étude AR n'a pas été réouverte. La restitution des détails de composition, de routage et des effets hôtes proposée dans les corrections conditionne la qualité de certains transferts.

## 10. Réserves de qualification et limites propres à C4

Les niveaux L3/L4 sont des qualifications distinctes ; aucune fixture inspectée ne doit devenir une preuve d'exécution en production. L5 demeure NE. Les réserves R1–R10 de C2-F se retrouvent par domaine dans C3 : isolation et révocation, entrelacements et drainage, nettoyage OS, effets distants MCP, intégrité des archives, concurrence note/index, autorité des hôtes, transport et coût, qualification du contexte, installation et plateformes. Le rapport ne les résout pas par hypothèse.

Limites explicites de la présente validation :

- Les 47 contrats C2-F et les rapprochements C2-A/C2-B ont été examinés par familles et sur leurs points sensibles. Je n'ai pas reproduit une comparaison exhaustive de chaque ligne de connaissance, chaque preuve et chaque oracle de l'ensemble du corpus. La non-perte totale n'est donc pas démontrée.
- Les réouvertures primaires sont ciblées sur F et AX ; les différences O/C/P et plusieurs corrections historiques reposent sur les preuves documentaires des audits antérieurs. Les corrections fondées sur ces preuves sont marquées comme telles.
- La présence des NX et des transferts ne constitue pas une relecture des études 01 et 02 ; elles demeurent clôturées. Aucun arbitrage définitif d'architecture Argos n'est formulé.
- Les graphes de dépendances réellement construits, tests dynamiques, comportement de fournisseurs réels, droits effectifs sur un environnement et liens après déplacement ne sont pas établis. Ce sont des limites du mandat et non des défauts à combler par une affirmation gratuite.
- La priorité donnée aux omissions techniquement significatives, en particulier dans l'intégration AX, est un choix de méthode C4. Les regroupements par familles ne constituent pas des attestations individuelles d'exhaustivité.

## 11. Traçabilité des principales réouvertures directes

Cette table permet au pilote de reproduire les constats sans nouveau registre exhaustif. Les blobs ci-dessous ont été retournés par l'accès GitHub au commit explicitement indiqué au §2.2. Les plages désignent les portions demandées ; certaines ont été filtrées sur les champs et prédicats pertinents à l'analyse.

| Corpus / fichier | Plage | SHA du blob |
|---|---|---|
| F `subagent/subagent.go` | 58–144 | `79efba49c2e37a615efdac263821b0614e77e25a` |
| F `noaadapter/compactor.go` | 37–81 | `f40395d2a0f198a30ad62513216133de44f1b1e3` |
| F `noaadapter/tool_compress.go` | 35–92 | `7353a926d5d178537c4a21e9f195541e78033ac1` |
| F `noaadapter/session.go` | 381–440 | `e18df467b2583dcfb3cdeb1a64e5f97388549610` |
| AX `agent/worker.go` | 650–790 | `6645ea0eff0b1a7c8922fab85e7ba14ae78fb99e` |
| AX `agent/planner.go` | 630–737 | `810ab2cc00bf763c6293e3c401019d951eb7ab53` |
| AX `agent/mainagent.go` | 120–217 | `429ccd0347011aac8b81e3303638bbe6b8782425` |
| AX `agent/chat.go` | 135–279 | `82bc4b6bab9c642e825d0481abeb360afe1b51e0` |
| AX `agent/goals.go` | 150–267 | `004f6ac8145734866109ad3489350a4c6bbb429b` |
| AX `agent/untrusted_boundary.go` | 1–24 | `41e5df620531fdb9e1d9e220be595e65b71f427e` |
| AX `guard/guard.go` | 35–220 | `cd56729b7152332fa7022a590bc780834e2466b6` |
| AX `server/ask_operator.go` | 32–96 | `e9d4b5ab4f6e7c3dabc2fc6f30192482a75922bb` |
| AX `agent/noa.go` | 35–65 | `83621b9ed30214ea682e41a5daaa4b3c4f2bf7ac` |
| AX `server/llmretry.go` | 1–210 | `4855efd1577d724aacc747301965a99955a59873` |
| AX `agent/provider.go` | 1–300 | `e5e3d4abdb129a0d3295aed356622fedc7190e00` |
| AX `server/task_llm.go` | 208–636 | `5c2cd2bc45a78c8d43452a70ddafbedec45f4281` |
| AX `llmpool/health.go` | 1–210 | `58e21e105e2803c01cca7d6b4407aeb47e201dee` |
| AX `llmpool/pool.go` | 1–230 | `25d709b411ba094816b930791934e9e1821e4e32` |
| AX `llmrec/llmrec.go` | 337–368 | `23f2abd6ef407efd5f43a6dc5850f89da51fb160` |
| AX `server/task_archives.go` | 393–428 | `daca52f9ab35f36a9707af3e040961f02d2cfe3b` |

Les références Browser et Codex mentionnées dans le rapport renvoient aux lots `Browser/canonical`, `Codex_C1/out`, `C2_A_FIX/out`, `C2_B/out` et `C2_F/out` identifiés dans MANIFEST_C3. Les références historiques ne sont pas des preuves nouvelles ni des résultats de tests C4.

## 12. Verdict final et conditions de publication

**CORRECTIONS MAJEURES NÉCESSAIRES AVANT PUBLICATION.**

Aucune anomalie d'intégrité bloquante n'a été identifiée dans les remises. La structure documentaire, les contrats natifs approfondis et les arbitrages centraux sont suffisamment solides pour justifier une correction différentielle, plutôt qu'une reprise de C3. Cependant, les pertes concrètes des §4.1–4.8 empêchent une publication comme référence autonome définitive ; les cinq corrections mineures §4.9–4.13 devront également être appliquées ou explicitement arbitrées par le pilote.

Conditions recommandées : restaurer les matrices et clauses opérationnelles précises, vérifier les passages corrigés contre les preuves primaires épinglées, contrôler qu'aucune précision actuelle ni réserve n'est retirée lors de la correction, puis vérifier les trois références dans leurs chemins de publication. Les zones de non-perte non démontrées dans le présent audit ne doivent pas être requalifiées silencieusement en validées exhaustivement. La validation définitive appartient au pilote.
