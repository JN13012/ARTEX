# Argos V2 — Étude 03 — P4-FINAL

## Validation différentielle indépendante définitive

Date : 10 décembre 2026. Mandat V0–V5. Snapshot audité : SHA-256 `647eb55f3a71eea0357b93980fd2745f18a4c9c267359ef075588c0fd8c4b23e`. Aucune modification du corpus, aucune publication, aucune décision d’architecture.

**Verdict : FAVORABLE SOUS AJUSTEMENTS MINEURS.**

Les 27 corrections distinctes et l’erratum sont effectivement appliqués. 25 entrées sont VALIDEE et 3 VALIDEE_AVEC_RESERVE. Aucun défaut technique bloquant, aucune régression nouvelle établie sur les 32 blocs modifiés. Trois actions mineures distinctes sont enregistrées : attribution P4-A, attribution du critère X07 et préparation éditoriale du statut/liens. Le rendu du diagramme Mermaid n’a pas été exécuté. Le verdict porte sur la validation différentielle statique, non sur une certification exhaustive ni L5. Seul le pilote autorise P5.
## V0 — Intégrité et périmètre

Archive `norma(3).zip` : 44 fichiers réguliers, CRC valide. SHA-256 archive : `09053efcee357548f85a3cfb46dfe8835c3d67c9d465b1e5fdc9bb83f510ff37`. Les 22 entrées définitives sont présentes et identifiées par SHA-256 (10 empreintes du mandat, 12 P1/P2 confirmées par les tables d’intégrité des rapports P4-A et P4-B eux-mêmes épinglés). Les 22 autres fichiers réguliers ne font pas partie de la sélection, notamment des versions intermédiaires et une copie de couverture strictement identique. Aucune divergence d’intégrité ; V0 franchi.

| Phase | Fichier sélectionné dans l’archive | SHA-256 vérifié |
|---|---|---|
| P1 | `NORMA_SDK_A (1).md` | `5b42a2dad417a628355f5b1084c21b806745e48948e5679eb55f0e7d9a6bafc6` |
| P1 | `COVERAGE_A (1).csv` | `b115441ea5e87a54f87cf58cc21ea99117f27d9959bfab70600c5d48b69b278a` |
| P1 | `KNOWLEDGE_A (1).md` | `9c0b4a808f005fec72ef1b9ed398f51ff8d23064b2debd1a8355fb24f25030b6` |
| P1 | `NORMA_SDK_B.md` | `e74b3175e09cb57fb0898d530c1c4ad5cdcd0cfae793707418be3520c9f9a8e1` |
| P1 | `COVERAGE_B.csv` | `e93b162f917182962ac1775497aa768acb354ea442f308294f808c2e2ab45f8a` |
| P1 | `KNOWLEDGE_B.md` | `c10ef4d34aae465a83af7d7a6b548785e426ae885da78f97e728f976a17b4d11` |
| P2 | `CROSS_REVIEW_A (2).md` | `1cb39cb828a37c863b8cfe558728127a9f51f5a15613b4c477bbca4682a17c88` |
| P2 | `RECONCILIATION_A (3).csv` | `eac339a04be2a2dde1c2065add0d8798fc83f1297dfc0169286a669a3a6ee034` |
| P2 | `AUDIT_CROISE_B (1).md` | `065eddd4c81b7140c01ac5a4d144865b9b483fbf47fe77abcf73c7737d065419` |
| P2 | `COVERAGE_CROSS_B (1).csv` | `3e3dc460f952aa895ae6df84f48d3aacf616c53102dcaf755c097a5d53a3fd65` |
| P2 | `KNOWLEDGE_CROSS_B (1).md` | `8bab38092dc7d3c747b338806f59a9eb451901cef6cdbdfcfe91df4b665b3be5` |
| P2 | `RECONCILIATION_B.csv` | `46212d2e7a6650d00371831033c06f5d37f610205ad656465c30bbf10535d5df` |
| P3 | `NORMA_SDK (1).md` | `48a71d096b7ede3938442d3b83bac2a49aa597a1fdf72c253d0017492e4d73e4` |
| P3 | `COVERAGE_CONSOLIDATED (1).csv` | `4fb1a319d8a72fbb37cccf12d1131b6225bfb64ba76468b3872141be2f8ef2aa` |
| P3 | `RECONCILIATION_CONSOLIDATED (1).csv` | `c5af93f4b32a69eab37fdb41c557ec4426bb7f58e59672152d8ece37630d895e` |
| P4-A | `VALIDATION_P4_A (2).md` | `960496716da5635f712667389b36fcd3a8cb0d1b361ae4fa99365359532bf1ae` |
| P4-A | `QA_P4_A (2).csv` | `e7447000cd61bfc9aa6c58560f46d4fe8624cb60bb807e1a99ce7a6ecd3c9ee1` |
| P4-B | `VALIDATION_P4_B (1).md` | `c44cfe0b58894e3e468aabe11138dd2601fbc01173460390c2699c9825b92c14` |
| P4-B | `QA_P4_B (1).csv` | `5326038e242e272db00c938073f58ccbd0b16737ed9289a43896ba18fcc29862` |
| P4-FIX | `NORMA_SDK1.md` | `647eb55f3a71eea0357b93980fd2745f18a4c9c267359ef075588c0fd8c4b23e` |
| P4-FIX | `RECONCILIATION_CONSOLIDATED1.csv` | `02385d23627e5d6b149e557dc96894cf04b03b9220c3ddc1c76ec9bcd7a46009` |
| P4-FIX | `QA_CONSOLIDATED.csv` | `6a256e5ced2e16bf1bbae6ceaad8f9fbba2c6af5c33023b39b0f064ee99a3d3b` |

Révisions strictement maintenues :

| Corpus | Dépôt/révision | Usage P4-FINAL |
|---|---|---|
| AR | JN13012/argos `e0b1b54a2a7181180320c496a9ea9fea838ef38e` | provenance historique, références préservées |
| AX | JN13012/ARTEX `becc47a58fa8859274a9fcd5cd9e599173f5445b` | relectures statiques ciblées |
| F | BaaRai/Norma `6f8b270a424f028cd4657b6a91dd92277b13163b` | relectures statiques ciblées |
| O/U | Autumn-27/Norma `d79faab3c2ae4dd27484f7f9934449edd3196bf5` | relectures statiques ciblées O |
| C | ancêtre commun `70d12d96de11030137b968e7637385fb09529109` | comparateur historique conservé |
| P | BaaRai/Norma `ab72477cc131c52c93dc843f4513c8e280a821c8` | comparateur historique conservé |

Méthode : confrontation de chaque obligation originale dans QA_P4_A/B, des passages P3/P4-FIX et des sections voisines ; contrôle de localisation exacte des 72 extraits ; comparaison ligne et mot des 32 blocs ; relecture ciblée de sources primaires via consultation distante GitHub avec révision explicite, sans copie locale des dépôts ni exécution. Les preuves historiques demeurent créditées à P1/P2/P4 ; les confirmations explicites du pilote pour les arbitrages 2, 4 et 5 sont distinguées des nouvelles lectures. Une source référencée dans le registre n’est pas assimilée à une source relue en P4-FINAL. Les empreintes SHA-256 attestent l’identité des fichiers, non leur vérité technique.
## V1 — Validation individuelle

Les 17 corrections A et 11 corrections B représentent 28 identifiants historiques, dédupliqués pour A002/B001 en 27 obligations distinctes ; l’erratum pilote constitue la 28e entrée consolidée. Les 10 majeures et 17 mineures ont été évaluées ; les trois réserves concernent uniquement des ajustements non bloquants ou le rendu. Le CSV compagnon conserve les obligations originales, ancrages, preuves et analyses indépendantes. Les extraits du consolidateur ont été retrouvés à leurs plages exactes : 72/72. Le résultat ne dépend pas de son champ statut.

| Correction | Historique | Sévérité | Disposition | Passage corrigé |
|---|---|---|---|---|
| P4FIX-001 | P4A-QA-001 | majeure | VALIDEE | §8.5 L495–497 |
| P4FIX-002 | P4A-QA-002; P4B-001 | majeure | VALIDEE | §14.5 L1060–1060 ; §14.5 L1056–1056 |
| P4FIX-003 | P4A-QA-003 | mineure | VALIDEE | §15.3 L1205–1207 |
| P4FIX-004 | P4A-QA-004 | majeure | VALIDEE | §6.4 L380–382 |
| P4FIX-005 | P4A-QA-005 | mineure | VALIDEE | §14.3 L1030–1032 |
| P4FIX-006 | P4A-QA-006 | mineure | VALIDEE | §14.1 L981–981 |
| P4FIX-007 | P4A-QA-007 | mineure | VALIDEE_AVEC_RESERVE | §6.4 L380–382 |
| P4FIX-008 | P4A-QA-008 | mineure | VALIDEE | §13.1 L835–837 |
| P4FIX-009 | P4A-QA-009 | majeure | VALIDEE | §13.5 L892–894 |
| P4FIX-010 | P4A-QA-010 | mineure | VALIDEE | §6.4 L380–382 |
| P4FIX-011 | P4A-QA-011 | majeure | VALIDEE | §10.1 L564–566 ; §13.2 L843–843 |
| P4FIX-012 | P4A-QA-012 | majeure | VALIDEE | §13.4 L882–884 |
| P4FIX-013 | P4A-QA-013 | majeure | VALIDEE | §13.6 L902–904 |
| P4FIX-014 | P4A-QA-014 | majeure | VALIDEE | §13.4 L876–878 |
| P4FIX-015 | P4A-QA-015 | majeure | VALIDEE | §13.4 L872–874 |
| P4FIX-016 | P4A-QA-016 | mineure | VALIDEE | §8.5 L495–497 |
| P4FIX-017 | P4A-QA-017 | mineure | VALIDEE | §5.5 L319–321 ; §13.8 L937–937 |
| P4FIX-018 | P4B-002 | majeure | VALIDEE | §14.5 L1056–1056 ; §14.5 L1050–1050 |
| P4FIX-019 | P4B-003 | mineure | VALIDEE_AVEC_RESERVE | §8.4 L491–491 |
| P4FIX-020 | P4B-004 | mineure | VALIDEE | §11.4 L777–777 |
| P4FIX-021 | P4B-005 | mineure | VALIDEE | §15.2 L1183–1183 |
| P4FIX-022 | P4B-006 | mineure | VALIDEE | §10.9 L701–701 ; §10.9 L701–701 |
| P4FIX-023 | P4B-007 | mineure | VALIDEE | §13.1 L828–828 |
| P4FIX-024 | P4B-008 | mineure | VALIDEE | §5.5 L323–323 |
| P4FIX-025 | P4B-009 | mineure | VALIDEE | §6.6 L394–394 ; §6.6 L396–396 |
| P4FIX-026 | P4B-010 | mineure | VALIDEE | §7.5 L445–445 ; §7.5 L447–447 |
| P4FIX-027 | P4B-011 | mineure | VALIDEE_AVEC_RESERVE | §11.4 L761–762 ; §11.4 L768–770 |
| P4FIX-ERRATUM-001 | PILOTE-QA-001 | erratum | VALIDEE | §8.5 L495–495 |

### Justifications individuelles

#### P4FIX-001 — Retries HTTP et Chat vide

Les clauses A001 sont toutes présentes en L497 : Wait avant la boucle, HTTP 200, six statuts exacts, erreur réseau sous contexte actif, défaut trois relances/négatif zéro, délai fixe ou exponentiel, arrêt de la relance au retour du corps. Le code confirme ces branches. La boucle Chat (§8.3 L485) a deux relances vides par défaut et chaque tentative repasse par doStream ; les deux premiers résultats doivent être vides et éligibles. 4×3 est une possibilité au niveau des tentatives SDK, pas une borne sur le trafic inférieur, les retries hôtes ou la facture.

**Contrôle différentiel :** La distinction usage finalement exposé, retry vide et retry établissement est préservée ; L485 et L1030 sont compatibles. Le wrapper RateLimited relève aussi de 016, sans fusion de dispositions.

**Ancrages :** P3 §8.5 L491–491 ; P4-FIX §8.5 L495–497. **Origine :** P4A-QA-001. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-002 — Attribution SQL et agrégats

Le défaut de sujet historique L1037 est supprimé L1060 : UsageByProfile, non TaskLLMSpend, fusionne les agrégats par nom. L1056 maintient task_id, les quatre workers, SUM(input+output), COUNT(*), absence de filtre status et absence d’archives. Le SELECT primaire et la fusion byName le confirment. Les tarifs courants, UsageDaily et JudgeUsageStats restent distincts. A002 et B001 sont une seule correction sémantique.

**Contrôle différentiel :** La phrase sur usage nul est vérifiée séparément en 018 ; pas de confusion entre ligne, tour SDK, appel physique ou coût historique.

**Ancrages :** P3 §14.5 L1037–1037 ; §14.5 L1033–1033 ; P4-FIX §14.5 L1060–1060 ; §14.5 L1056–1056. **Origine :** P4A-QA-002; P4B-001. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-003 — Limites des fixtures Anthropic

L1207 sépare le test disabled sans bloc opaque de la fixture opaque, laquelle contrôle le round-trip JSON compacté et, séparément, la disparition de redacted_thinking avec tool_use préservé en mode disabled. Le premier test ne prouve pas cette suppression ; le second fournit cette assertion, non une validation cryptographique ni une compatibilité serveur. La précision additionnelle est couverte par la confirmation primaire explicite du pilote (V2.4).

**Contrôle différentiel :** P4A-QA-003 et les deux liens F sont conservés ; la phrase déplacée L1209 sur les preuves autonomes n’est pas perdue. Pas d’exécution des fixtures.

**Ancrages :** P3 §15.3 L1182–1182 ; P4-FIX §15.3 L1205–1207. **Origine :** P4A-QA-003. **Preuve :** DIFFERENTIEL + CONFIRMATION PILOTE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-004 — PTY : rétention et frontière notification

L382 restaure la rétention logique de 256 KiB et le canal Notification.Summary vers message user hors framing tool_result. Le code primaire retient le suffixe de sessRingCap, initialise l’émulateur sur ce suffixe et applique les bornes seulement si >0 et !drain. Les zéros deviennent 200/8192 côté shell_read ; valeurs positives libres, négatives non limitantes, drain sans récupération du préfixe perdu. La notification est constatée dans les waiters F/O ; la projection user est étayée par D-082 et les passages P1/P4, non par une nouvelle lecture de toute la chaîne.

**Contrôle différentiel :** Le texte dit bien limites par défaut, pas plafonds absolus ; aucune preuve de conservation intégrale, exploitation ou isolation. §5.5 et §6.4 restent distincts.

**Ancrages :** P3 §6.4 L378–378 ; P4-FIX §6.4 L380–382. **Origine :** P4A-QA-004. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-005 — Tampon pré-engagement et Pool

L1032 reprend les deux observations. pending est une slice appendue avant engagement, remise à nil par tentative puis vidée ; aucun plafond explicite sur ce chemin. Members retourne p.members directement alors que le commentaire repose sur l’immuabilité. Le passage ne transforme pas ces constats en mesure de mémoire ou race.

**Contrôle différentiel :** L1030 préserve la séparation Pool/TaskLLMRuntime et l’absence de borne universelle des tentatives.

**Ancrages :** P3 §14.3 L1009–1009 ; P4-FIX §14.3 L1030–1032. **Origine :** P4A-QA-005. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-006 — ValidateUserAgent

L981 contient trim, vide valide, limite en octets, prédicat strict r < 0x20 ou r == 0x7f et absence d’appel direct par le constructeur sur la voie étudiée. La confirmation primaire du pilote V2.2 couvre précisément le prédicat ; les autres clauses concordent avec P4A-QA-006 et sa référence épinglée.

**Contrôle différentiel :** Ne pas lire « caractères de contrôle » comme toute catégorie Unicode ; le prédicat explicite prévaut. La non-généralisation est conservée.

**Ancrages :** P3 §14.1 L960–960 ; P4-FIX §14.1 L981–981. **Origine :** P4A-QA-006. **Preuve :** DIFFERENTIEL + CONFIRMATION PILOTE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-007 — Lectures concurrentes PTY

L382 restitue la question statique de verrouillage. Le Send lit s.total avant écriture ; dispatch et la branche done du monitor lisent s.total hors mutex alors que append protège sa mise à jour. HORS-P3-P4A-001 conserve l’origine P1 et le rattachement D-082/RB-0018.

**Contrôle différentiel :** Aucun résultat race detector ; l’application technique est complète. Le champ arbitrages du registre attribue à tort la proposition à B : ajustement P4FINAL-ED-001.

**Ancrages :** P3 §6.4 L378–378 ; P4-FIX §6.4 L380–382. **Origine :** P4A-QA-007. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE_AVEC_RESERVE.
Réserve : Attribution mineure dans QA_CONSOLIDATED.csv, pas dans le contrat technique.

#### P4FIX-008 — Frontière untrusted : défaut hôte

Le helper AX retourne false uniquement pour trim/lower 0, false, off, no ; sinon true, dont absence et vide. L837 le dit sans assimiler opt-in SDK à défaut hôte. Worker, Planner, MainAgent et Chat sont les quatre compositions retenues par P1/P4 ; Goal Decomposer distinct (§13.1 L833).

**Contrôle différentiel :** Les appels des quatre rôles sont au crédit documentaire P1/P4 ; pas activation observée ni garantie d’autorisation.

**Ancrages :** P3 §13.1 L826–826 ; P4-FIX §13.1 L835–837. **Origine :** P4A-QA-008. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-009 — MCP : indépendance adresse/origine

L894 ne confond plus les deux contrôles. blockInternalDial retourne tôt lorsque allowLocalTargets est vrai, alors que les deux constructeurs installent CheckRedirect=redirectPolicy(base), et readSSEEndpoint impose sameOrigin indépendamment et rejette userinfo. originKey utilise schéma/hôte normalisés et port effectif ; arrêt len(via)>=10. Le transport direct et le callback de dial sont confirmés. Classification détaillée et fixtures locales restent au crédit P1/P4-FIX ; la portée est celle du transport configuré, pas des voies directes.

**Contrôle différentiel :** Le contrôle d’origine demeure après opt-out adresse ; §13.5 L892 garde la non-équivalence MCP natif, consommateur direct, transport et garde ; aucune garantie distante ni droit de périmètre.

**Ancrages :** P3 §13.5 L875–875 ; P4-FIX §13.5 L892–894. **Origine :** P4A-QA-009. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-010 — PTY : nettoyage et notification de statut

L382 restitue Open/List, absence de sweep autonome, conditions >5 min après sortie et >30 min sans sortie pour non-sorti. Le prédicat de reap a été rouvert. Dispatch conserve TaskCompleted en F et O malgré état vivant ; texte traduit/corrigé sans changement de statut. Monitor one-shot, TaskRunning au motif, branche done TaskCompleted, arrêt possible sur contexte racine.

**Contrôle différentiel :** HORS-P3-P4A-002 et réserve Read/List read-only mais nettoyage sont préservés. Ni silence ni TaskCompleted ne certifient l’arrêt physique.

**Ancrages :** P3 §6.4 L378–378 ; P4-FIX §6.4 L380–382. **Origine :** P4A-QA-010. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-011 — NOA Enable et wrapper AX

L566 sépare copie locale o (valeur par défaut 200000 conditionnée, héritage OnWarn) et Options agentcore, que newSession doit précéder. Le primaire F confirme Compactor, append Compress, append BuildSystemPrompt, recalcul DynamicBoundary et EnableWithSession via c.sess. Pas de garde d’idempotence. L843 préserve effacement Compaction uniquement dans le wrapper hôte, non dans Enable. Priorité du compactor explicite et risque Tools nil/non-nil restent étayés P1/P4, avec limite Query/provider non exécuté.

**Contrôle différentiel :** Le contrat d’erreur concerne la mutation des Options, pas l’absence universelle d’effets de newSession. Le montage et la reprise hôte restent distincts ; aucune automaticité de reconstruction ajoutée.

**Ancrages :** P3 §10.1 L558–558 ; §13.2 L832–832 ; P4-FIX §10.1 L564–566 ; §13.2 L843–843. **Origine :** P4A-QA-011. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-012 — Cycle opérateur

L884 restaure question non vide, RunInfo tâche/intent, existence tâche, préparation facultative de pièce jointe, émission d’activité avant applyIntentControl sur context.Background et erreur explicite si pause échoue. Le code de la voie étudiée confirme cet ordre. Le cycle de réponse/reprise hôte §14.8 est distinct du même appel SDK.

**Contrôle différentiel :** Les réserves sur chemins/identité, provenance et concurrence du paragraphe L882 restent intactes. L’émission ne prouve pas succès de pause ni réception humaine.

**Ancrages :** P3 §13.4 L867–867 ; P4-FIX §13.4 L882–884. **Origine :** P4A-QA-012. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-013 — Effets partiels record_fact

L904 restitue decode préalable, boucle par item, erreurs indexées, ids des succès, IsError si erreurs et absence de rollback. Le handler primaire écrit les items individuellement et produit un résultat de lot avec retry_instruction limité aux échecs. La fixture RawInput ne démontre pas un lot mixte.

**Contrôle différentiel :** Pas d’idempotence ou de transaction commune déduite ; L902, §15.3 et §13.6 concordent.

**Ancrages :** P3 §13.6 L883–883 ; P4-FIX §13.6 L902–904. **Origine :** P4A-QA-013. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-014 — Conditions d’isolation

L878 formule correctement le cas selfTest == nil, puis le blocage exactement Linux ET p.Enabled ET non-dérogation lorsque la sonde échoue, sinon degraded avec motif. Le primaire EnforceIsolation confirme les deux retours et le prédicat. La description bornée de la sonde Unix, signalement UI et défaut de la dérogation restent appuyés par E-414/416 et P1/P4.

**Contrôle différentiel :** Les réserves sur erreurs de parcours, DB et absence de garantie de confinement général subsistent ; distinction plateforme et identité OS L876 inchangée.

**Ancrages :** P3 §13.4 L863–863 ; P4-FIX §13.4 L876–878. **Origine :** P4A-QA-014. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-015 — Raccordements Guard

L874 rétablit NewWithInterceptor Pre/Post, NewTargetOnly Pre, New sans interceptor non équivalent à autorisation, condition gateScope (scope, gate, callback), règles full et persistance séparée, trois passages, heartbeat et Post non-error, ring mutex 2000 et allow pré-effet. Le code confirme ces distinctions ; le mapping Worker/Chat et Planner/Main est maintenu au crédit P1/P4.

**Contrôle différentiel :** Aucun élargissement de la garde aux appels directs ; les conditions sur interceptor et activation restent déterminantes. Un allow ne prouve pas l’approbation cible ni le succès de l’effet.

**Ancrages :** P3 §13.4 L861–861 ; P4-FIX §13.4 L872–874. **Origine :** P4A-QA-015. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-016 — RateLimited custom

L497 restaure Stream et Complete, retour inchangé si deux limites non positives, réservations seconde/minute, capacité et recharge, délai maximal, OnWait après acquisition, annulation sans remboursement. Le code du limiter et du wrapper le confirme. HORS-P3-P4A-003 distinct de A001.

**Contrôle différentiel :** Partage rédactionnel avec 001 accepté ; aucune assimilation à budget de tokens ou quota global.

**Ancrages :** P3 §8.5 L491–491 ; P4-FIX §8.5 L495–497. **Origine :** P4A-QA-016. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-017 — SpillHooks et partage

L321 reprend absence de maker versus échec sans fallback, dir vide, wrapper conditionné par sharer et dir, détection textuelle, partage avant inner.Post, erreur journalisée sans annulation, Pre/Post/Stop seulement. Le code primaire confirme ces raccordements. L937 renvoie à §5.5.

**Contrôle différentiel :** Marqueur non cryptographique ; fixture maker simulée, aucune identité/provenance authentifiée ni autorisation implicite.

**Ancrages :** P3 §5.5 L319–319 ; §13.8 L916–916 ; P4-FIX §5.5 L319–321 ; §13.8 L937–937. **Origine :** P4A-QA-017. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-018 — Recorder zéro usage et R-106

L1050 donne la conjonction exacte modèle vide et quatre compteurs nuls ; sinon sink (si présent) avant PG best effort. L1056 précise qu’un modèle renseigné à usage nul peut produire une ligne et compter. Le code recordUsage et le COUNT(*) primaire concordent. P3-0968/R-106 conserve le texte historique mais le champ disposition_corrective_P4_FIX le remplace explicitement comme norme, avec condition de persistance et filtre SQL.

**Contrôle différentiel :** Pas d’écrasement de l’identifiant ni de l’ancienne valeur ; aucune équivalence avec tours SDK ou HTTP, cache non ajouté deux fois, réserves sinks et facturation préservées.

**Ancrages :** P3 §14.5 L1033–1033 ; §14.5 L1027–1027 ; P4-FIX §14.5 L1056–1056 ; §14.5 L1050–1050. **Origine :** P4B-002. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-019 — Renvoi Responses / Side Questions

L491 renvoie désormais §14.6 et §15.2, X07 : les deux destinations existent et contiennent le contrat. La correction B003 est appliquée. Une imprécision antérieure, « leur StopTracker », subsiste dans le même paragraphe ; Answer et capture contrôlent SEMessageStop, pas ce tracker. Le reste du document décrit exactement le mécanisme.

**Contrôle différentiel :** Constat mineur P4FINAL-ED-002, non introduit par P4-FIX ; ne modifie pas X07 ni la correction du renvoi.

**Ancrages :** P3 §8.4 L487–487 ; P4-FIX §8.4 L491–491. **Origine :** P4B-003. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE_AVEC_RESERVE.
Réserve : Attribution du contrôle à préciser avant publication.

#### P4FIX-020 — Renvoi NOA / archives hôtes

L777 remplace le futur par §13.2 et §14.10, qui existent et distinguent activation, archive/restauration et rétention. Les réserves Materialize, stabilité de l’historique, stockage et non-automaticité restent inchangées.

**Contrôle différentiel :** Pas d’assimilation au mécanisme natif ni d’engagement de portabilité ou cohérence inter-stores.

**Ancrages :** P3 §11.4 L768–768 ; P4-FIX §11.4 L777–777. **Origine :** P4B-004. **Preuve :** DIFFERENTIEL DOCUMENTAIRE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-021 — Ancrages X07 service/capture

L1183 couvre désormais le test !complete et la branche Complete (service L22–58) ainsi que capture L150–185. Les branches Responses F/O produisent SEMessageDelta sur completed/incomplete ; service et capture exigent SEMessageStop pour leurs voies streaming. Les liens étendus sont probants et X07 conserve flux non transformé, voie Complete distincte et Finish distinct.

**Contrôle différentiel :** Les fixtures ne démontrent aucun échec exécuté. §14.6 L1068 explicite la condition ; voir ajustement mineur d’attribution §8.4 (019).

**Ancrages :** P3 §15.2 L1160–1160 ; P4-FIX §15.2 L1183–1183. **Origine :** P4B-005. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-022 — Ancrages et prédicat Reactive

L701 étend F L37–81 et O L37–75. Les deux blobs exacts sont rouverts : shrank=(before==0||after<before), fits=(floor==0||after<=floor), retour false sur !shrank||!fits, true sinon. L697, L701 et X06 L1180 concordent ; F learn distinct de O.

**Contrôle différentiel :** Aucun changement du prédicat, du retour historique brut, de la réserve View mutante ou de la qualification X06.

**Ancrages :** P3 §10.9 L693–693 ; §10.9 L693–693 ; P4-FIX §10.9 L701–701 ; §10.9 L701–701. **Origine :** P4B-006. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-023 — Settlement et masquage de schéma

L828 remplace « Bash désactivé » par schéma masqué (DisabledTools), sans révocation du registre ni garantie de refus au dispatch. Les destinations §4.4 et §5 distinguent projection, permission, garde et effet ; P4B-007 documente la portée de la fixture de visibilité.

**Contrôle différentiel :** Ne pas promouvoir la fixture de masquage en test de refus ou d’isolation.

**Ancrages :** P3 §13.1 L819–819 ; P4-FIX §13.1 L828–828. **Origine :** P4B-007. **Preuve :** DIFFERENTIEL DOCUMENTAIRE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-024 — Renvoi catalogue et gardes

L323 supprime le futur obsolète et renvoie §13.3–13.5 et §13.8. Les sections présentes distinguent catalogue/activation/dispatch, et les limites de confinement sont explicites. Le bloc de preuves §5 n’est pas amputé.

**Contrôle différentiel :** Aucune activation effective déduite de la surface SDK.

**Ancrages :** P3 §5.5 L321–321 ; P4-FIX §5.5 L323–323. **Origine :** P4B-008. **Preuve :** DIFFERENTIEL DOCUMENTAIRE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-025 — Renvois MCP hôte/natif

L394 et L396 renvoient aux contrats §13.5 et §13.4–13.5. Les références et limites R-061/062/108, transport, adaptation et consommateur direct sont préservées. La correction technique MCP spécifique est contrôlée en 009.

**Contrôle différentiel :** Pas de généralisation du stdio à HTTP/SSE ni d’héritage automatique des gardes.

**Ancrages :** P3 §6.6 L390–390 ; §6.6 L392–392 ; P4-FIX §6.6 L394–394 ; §6.6 L396–396. **Origine :** P4B-009. **Preuve :** DIFFERENTIEL DOCUMENTAIRE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-026 — Renvois délégation et skills

L445 et L447 remplacent les renvois temporels obsolètes par §13.5–13.6 et §13.8 ; les limites hôte/natif sont maintenues. Les contrats AgentTool/RunParallel précédents et les transferts §17.2 ne changent pas.

**Contrôle différentiel :** Pas de promotion de guidance en politique d’autorisation ni de délégation en moteur métier.

**Ancrages :** P3 §7.5 L441–441 ; §7.5 L443–443 ; P4-FIX §7.5 L445–445 ; §7.5 L447–447. **Origine :** P4B-010. **Preuve :** DIFFERENTIEL DOCUMENTAIRE + PREUVES HERITEES. **Disposition :** VALIDEE.

#### P4FIX-027 — Boucle du diagramme de reconstruction

Le graphe L759–770 vérifie N avant première itération ; Oui mène au traitement, K et U reviennent à N, Non mène au remplacement/Save. Zéro candidat rejoint directement Save. Le primaire core RebuildStateFromLog retourne après la boucle ; le texte L773/777 maintient skip sans plage et distinction wrapper/Save. Le diagramme est une abstraction, non un oracle de toutes les branches.

**Contrôle différentiel :** Contrôle statique de la topologie uniquement ; pas de rendu Mermaid. La divergence live/replay et les effets partiels d’archives L775 sont inchangés.

**Ancrages :** P3 §11.4 L753–753 ; §11.4 L759–761 ; P4-FIX §11.4 L761–762 ; §11.4 L768–770. **Origine :** P4B-011. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE_AVEC_RESERVE.
Réserve : Rendu Mermaid non vérifié, réserve explicite conservée.

#### P4FIX-ERRATUM-001 — Erratum pilote : variantes retry

L495 rattache O à P3-0199 et F à P3-0200. Les deux blobs ont été rouverts : O renseigne srv.Client(), F ne renseigne pas HTTPClient dans la fixture directe doStream. Les deux lignes du registre historique et les annotations correctives correspondent. Le rapport B initial demeure intact.

**Contrôle différentiel :** Anomalie statique de la fixture F ; aucun PASS/FAIL ni exécution.

**Ancrages :** P3 §8.5 L491–491 ; P4-FIX §8.5 L495–495. **Origine :** PILOTE-QA-001. **Preuve :** DIFFERENTIEL + PRIMAIRE CIBLE + PREUVES HERITEES. **Disposition :** VALIDEE.

## V2 — Arbitrages du consolidateur

| Arbitrage | Vérification | Conclusion |
|---|---|---|
| PTY (004) | F shell_tools.go L292–299 et shell_session.go L137–149 : zéro choisit le défaut, >0 impose la dimension, drain court-circuite les deux bornes ; rétention distincte | Correct |
| ValidateUserAgent (006) | P4-FIX L981 et confirmation pilote V2.2 : r < 0x20 ou r == 0x7f ; pas l’ensemble des contrôles Unicode | Correct, preuve pilote ciblée |
| MCP (009) | AX ssrf.go L56–61 vs client.go L133–150, L184/210, L283–315 ; opt-out ne concerne que le callback d’adresse, origine conservée | Correct |
| Anthropic (003) | Confirmation pilote V2.4 et P4-FIX L1207 : fixture opaque supplémentaire teste le mode disabled et round-trip ; pas crypto | Correct, preuve pilote ciblée |
| NOA Enable (011) | F noaadapter/noa.go L30–72 : o est passé par valeur, newSession avant mutation opts ; wrapper hôte distinct | Correct, relecture primaire et confirmation pilote |

Les contrats majeurs SQL, retries, Enable, opérateur, record_fact, isolation et Guard sont détaillés en V1. La conjonction de skip Recorder est exacte et R-106 est corrigé normativement sans réécriture historique. Les contrôles primaires ciblés couvrent les conditions déterminantes, pas chaque branche secondaire des fixtures ou de l’intégration hôte. La portée de l’audit est volontairement limitée à P4-FINAL.
## V3 — Contrôle des 32 blocs et non-régression

P3 : 1 315 lignes ; P4-FIX : 1 342 lignes ; 1 292 lignes originales inchangées (98,25 %). Les 17 chapitres et 84 sous-sections ont exactement les mêmes intitulés. 13 diagrammes Mermaid, 12 identiques ; le seul diagramme modifié est celui de reconstruction NOA. Les plages ci-dessous sont celles de la comparaison ligne à ligne, à distinguer des extraits de QA qui peuvent inclure du contexte. Une insertion n’a pas de lignes supprimées dans P3.

| Bloc | P3 | P4-FIX | Correction(s) | Contrôle indépendant |
|---:|---|---|---|---|
| 01 | L3–3 | L3–3 L3 | Statut | Statut exact à ce stade ; action éditoriale ED-003 à P5. |
| 02 | L321–321 | L321–323 §5.5 | 017, 024 | Ajout spill ; futur remplacé ; preuves et réserves maintenues. |
| 03 | après L379 | L382–383 §6.4 | 004, 007, 010 | Ajouts PTY ; texte initial intact, canal/état/non-confinement distincts. |
| 04 | L390–390 | L394–394 §6.6 | 025 | Renvoi transport hôte ; conditions MCP natives intactes. |
| 05 | L392–392 | L396–396 §6.6 | 025 | Renvoi preuves ; R-061/062/108 et limites conservés. |
| 06 | L441–441 | L445–445 §7.5 | 026 | Renvoi délégation ; non-équivalence hôte/natif maintenue. |
| 07 | L443–443 | L447–447 §7.5 | 026 | Renvoi skills et délégation ; réserves intactes. |
| 08 | L487–487 | L491–491 §8.4 | 019 | Renvoi corrigé ; attribution StopTracker antérieure à préciser (ED-002). |
| 09 | L491–491 | L495–497 §8.5 | 001, 016, erratum | Ajouts retries/limiter, identifiants variantes ; SSE/usage inchangés. |
| 10 | après L558 | L565–566 §10.1 | 011 | Ajout Enable natif ; frontière NOA et Archiver conservée. |
| 11 | L693–693 | L701–701 §10.9 | 022 | Deux plages étendues, prédicat strictement inchangé. |
| 12 | L753–753 | L761–762 §11.4 | 027 | Entrée par N avant premier candidat. |
| 13 | L759–759 | L768–768 §11.4 | 027 | Branche skip retourne à N. |
| 14 | L761–761 | L770–770 §11.4 | 027 | Branche Non sort vers remplacement/Save ; U retourne également à N. |
| 15 | L768–768 | L777–777 §11.4 | 020 | Renvoi actualisé, rétention et portabilité conservées. |
| 16 | L819–819 | L828–828 §13.1 | 023 | Bash schéma masqué, non révocation/dispatch. |
| 17 | après L827 | L837–838 §13.1 | 008 | Défaut hôte, opt-in natif et Goal Decomposer distinct. |
| 18 | L832–832 | L843–843 §13.2 | 011 | Effacement Compaction hôte conditionné au succès. |
| 19 | après L862 | L874–875 §13.4 | 015 | Guard Pre/Post, conditions, audit ; voies directes non couvertes. |
| 20 | après L863 | L877–878 §13.4 | 014 | Prédicat isolation ; réserve plateforme/DB/sonde conservée. |
| 21 | après L867 | L883–884 §13.4 | 012 | Cycle opérateur et effet partiel, pièces jointes inchangées. |
| 22 | après L876 | L894–895 §13.5 | 009 | Frontière MCP adresse/origine ; isolation/autorisation non déduites. |
| 23 | après L883 | L903–904 §13.6 | 013 | Lot record_fact, effets partiels ; pas de rollback ou idempotence globale. |
| 24 | L916–916 | L937–937 §13.8 | 017 | Renvoi NX-OUTPUT vers ordre et limites §5.5. |
| 25 | L960–960 | L981–981 §14.1 | 006 | Prédicat C0/DEL explicite, constructeur distinct. |
| 26 | après L1010 | L1032–1033 §14.3 | 005 | pending non borné explicitement, slice Pool ; constat statique. |
| 27 | L1027–1027 | L1050–1050 §14.5 | 018 | Conjonction exacte du skip Recorder ; sink avant PG. |
| 28 | L1033–1033 | L1056–1056 §14.5 | 002, 018 | SQL actif et usage nul ; tarifs/périmètres inchangés. |
| 29 | L1037–1037 | L1060–1060 §14.5 | 002 | Sujet UsageByProfile corrigé ; limites historiques maintenues. |
| 30 | L1160–1160 | L1183–1183 §15.2 | 021 | Plages X07 étendues, condition flux non transformé intacte. |
| 31 | L1182–1182 | L1205–1209 §15.3 | 003 | Limites des fixtures ajoutées ; texte sur preuves autonomes retrouvé L1209. |
| 32 | L1315–1315 | L1342–1342 §17.4 | Statut | Historique C4 maintenu ; statut P4-FIX ajouté, L5 NE ; ED-003 à P5. |

### Contrats sensibles et continuité

- **Reactive F/O** : L697 et L701 maintiennent `(before == 0 || after < before) && (floor == 0 || after <= floor)` ; relecture des deux blobs et des retours booléens. X06 L1180 ne supprime pas le floor non nul et ne transforme pas View en opération pure.
- **R-106** : P3-0968 porte la disposition normative actualisée dans le champ correctif. L’ancien « pas appels sans usage » reste historique, explicitement supplanté. Les autres 34 colonnes ne sont pas altérées.
- **Trois constats directs** : HORS-P3-P4A-001 → 007 (concurrence PTY), 002 → 010 (reap et statut), 003 → 016 (RateLimited). Leurs identités et origine P1 restent explicites, sans création d’identifiant P2 ni crédit de couverture. Les liens inverses sont présents.
- **Variantes retry** : P3-0199 O, `srv.Client()` fourni, blob `215c4c38d0287b71d0da6023f3cab621551a6413` ; P3-0200 F, `HTTPClient` nil, blob `2ecac333b40e082654a93b18fae82f9f1695ead1`. P4-B reste intègre. Pas de résultat de test.
- **Diagramme NOA** : N est atteint avant la première itération ; les deux branches de traitement reviennent à N ; Non sort vers remplacement/Save, y compris avec zéro candidat. Le texte explicite le skip sans plage et le décalage live/replay, notamment les écritures partielles d’archives non compensées. Diagramme schématique ; rendu non testé.
- **X07** : preuve étendue conforme ; le contrôle de terminaison est SEMessageStop dans le consommateur et la capture. L’imprécision StopTracker préexiste à P4-FIX ; action ED-002.

Aucun cas de suppression de connaissance significative, promotion L5, confusion nouvellement introduite entre primitive/hôte ou contradiction technique bloquante n’a été identifié dans les blocs contrôlés. Les limites des fixtures et oracles restent statiques. Ce constat est borné au diff et à ses interactions, pas une réévaluation exhaustive du SDK.
## V4 — Continuité documentaire et couverture

Contrôle par comparaison exacte des champs historiques, hash de couverture et compteurs ciblés ; sans réaudit sémantique des 1 147 lignes.

| Population | Résultat | Mode de contrôle |
|---|---:|---|
| Entrées consolidées historiques | 1 147 | 34 champs identiques pour chaque identifiant |
| Constats directs supplémentaires | 3 | 3 identifiants HORS-P3 distincts, total 1 150 |
| Identifiants sources P2 | 1 655 | 1 016 A + 639 B distincts dans leur registre respectif, préservés |
| Responsabilités NX | 39 | nature RESPONSABILITE_NX |
| Obligations K/BQ | 195 | 112 K + 83 BQ |
| Propositions H | 57 | nature HISTORIQUE_H |
| Garanties G | 15 | nature INVARIANT_G |
| Écarts X | 7 | nature ECART_X |
| Critères Python | 9 | nature CRITERE_PYTHON |
| Oracles | 225 | nature ORACLE_FICHIER |
| Preuves fichier | 252 | nature PREUVE_FICHIER |
| Entrées de couverture | 1 358 | empreinte P3 et nombre exact |
| Unités natives distinctes | 268 | unite_id unique SDK |
| Occurrences versionnées | 455 | 232 F + 223 O |
| Unités de tests natifs | 129 | unite_id SDK L4 C |
| Commits différentiels | 34 | 22 F + 11 O + 1 P |
| Sources Go AX dépistées lexicalement | 338 | lexical_P1_A C, 273 + 65 |
| Importateurs directs | 65 | import_direct_P1_A OUI |
| Union P1 ARTEX | 199 C + 10 P | union_L3 |
| Cumul P2 ARTEX | 204 C + 5 P | union_post_P2_L3 |
| Qualification dynamique L5 | NE | 1 358/1 358 union_L5 NE |
| Relations corrections ↔ entrées | 74 | ensembles aller/retour identiques |
| Références historiques primaires | 9/9 | paragraphe §17.3 identique à P3 |

Les cinq P résiduels sont `LICENSE`, `db/task_archives.go`, `db/task_archives_restore.go`, `go.sum`, `server/symlink_confinement_test.go`. La qualification P2 de `db/task_context.go` reste distincte des dix P historiques. Les réserves de provenance (tag v0.4.11, build et proxy Go non établis), transitivité/SBOM, licences et limites de dépendances sont inchangées. Le tableau des études 04–12 (§17.2) reste intact ; aucune étude 01/02 rouverte. Les neuf liens historiques primaires (README, LICENSE, agentcore, provider, transcript, memory, skill, hook F et architecture auteur AX) sont conservés à l’identique, sans prétendre revérifier leur disponibilité réseau individuellement. La couverture garde son empreinte exacte `4fb1a319d8a72fbb37cccf12d1131b6225bfb64ba76468b3872141be2f8ef2aa`.
## V5 — Ajustements de publication

Les ajustements ci-dessous sont non bloquants techniquement. Aucun n’a été appliqué au corpus. Le CSV distingue leur disposition NON_APPLIQUEE (nouvelle action éditoriale, pas échec d’une correction historique) de celle des 28 corrections auditée(s).

### P4FINAL-ED-001 — Attribution du constat PTY

**Passage :** QA_CONSOLIDATED.csv, P4FIX-007, colonne arbitrages.

**Constat :** Le champ indique « proposition P4-B », alors que ids_QA_historiques, QA_P4_A et HORS-P3-P4A-001 établissent P4-A. Constat pilote confirmé.

**Action proposée :** Remplacer « Application de la proposition P4-B » par « Application de la proposition P4-A » dans ce seul champ ; conserver les identifiants et le reste du texte.

### P4FINAL-ED-002 — Attribution du critère de terminaison X07

**Passage :** NORMA_SDK1.md §8.4 L491 : « relève de leur StopTracker et critère de terminaison » ; déjà présent P3 L487.

**Constat :** Le service Answer possède son booléen complete alimenté par SEMessageStop, capture a un critère analogue, tandis que le StopTracker agent suit le stop reason via sink pour d’autres contrats. Les §14.6 L1068 et §15.2 L1181 sont exacts. La correction du renvoi est complète ; la formulation résiduelle est une attribution imprécise antérieure, pas une régression.

**Action proposée :** Remplacer la dernière phrase de §8.4 par : « L’incompatibilité conditionnelle avec les Side Questions hôtes relève de l’exigence d’un SEMessageStop explicite dans le service streaming et la capture intermédiaire, pour un flux Responses non transformé ; distinguer ce contrat du StopTracker et du fonctionnement natif (§14.6 et §15.2, X07). »

### P4FINAL-ED-003 — Statut documentaire et renvois aux preuves

**Passage :** NORMA_SDK1.md L3, §17.4 L1327 et L1342 ; §17.2 L1320 ; liens locaux L29 et références au registre QA L1342.

**Constat :** La mention non publiée est exacte pour P4-FINAL. Lors de P5 seulement, le statut et les temps de rédaction doivent refléter la validation et l’autorisation. Les liens relatifs présupposent la co-localisation des registres ; la destination finale n’est pas imposée par le mandat. Le compteur 1 147 reste historique, les 3 constats directs sont séparés.

**Action proposée :** À P5, après autorisation : mettre à jour le bandeau et le titre §17.4 pour distinguer historique C4 et validation finale ; remplacer les mentions d’attente P4/P5 par le statut effectif ; préciser 1 147 entrées historiques + 3 constats directs hors P3. Maintenir les liens vers registres définitifs (co-localisation ou chemins relatifs réellement vérifiés), les réserves L5 NE et la réserve Mermaid. Ne pas publier les registres provisoires par erreur.

Aucun autre renvoi obsolète significatif n’a été identifié dans les blocs contrôlés. Les expressions « à qualifier » relatives aux dépendances, aux stores ou aux études spécialisées ne sont pas des renvois de rédaction obsolètes : elles préservent les réserves. Les liens aux registres externes ne peuvent être déclarés cassés sans connaître la disposition de publication ; vérifier leur résolution à P5.

## Réserves et journal des preuves

- Contrôle statique et différentiel uniquement, aucun résultat d’exécution, aucune installation, aucun clone, aucun téléchargement local de dépôt, aucune modification source, aucun commit/push.
- Les sources primaires ont été consultées à la révision imposée via accès distant GitHub. Les observations ci-dessous sont les receipts de lecture P4-FINAL (chemin, blob et ancrage), pas une nouvelle couverture L2/L3/L4. Les détails d’oracles et sous-contrats non rouverts sont explicitement laissés au crédit des études précédentes.
- Les trois confirmations pilote V2 ont été utilisées au périmètre demandé ; pas d’extension à toutes les conditions connexes.
- Rendu Mermaid non vérifié ; topologie et cohérence textuelle vérifiées. L5 NE, qualification des dépendances et transferts maintenus.
- L’archive contient des versions multiples ; sélection par empreinte, pas par suffixe. Les destinations Git de publication n’ont pas été décidées.

### Sources primaires rouvertes (preuves ciblées)
- F llm/retry.go doStream/isRetryableStatus/expBackoff/backoffSleep — blob f6f01db172bf4723909914e03b04234a9f9d0a8f — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/retry.go
- F llm/provider.go L89–106, L133–153 — blob 62a27a94c873400efbefe27c6e34260ac321f9cb — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/provider.go
- F llm/ratelimit.go newRateLimiter, Wait, reserve, RateLimited, Stream/Complete — blob 49124de46f4d9abe6ed389b1738971c64678ac1b — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/ratelimit.go
- F llm/openai.go L297–311, L321–327, L386–393, L414–439 — blob 9470854df171d619d971ff8a3667f678ff4d4e8f — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/openai.go
- AX db/llm_usage.go L37–53, L131–197, L214–221, L303–319 — blob 06a233630b0ff4760cc8fcce9379cf98984c5d80 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/llm_usage.go
- F tool/shell_session.go L24–34, L87–96, L113–149, L165–172, L247–280, L367–418 — blob f6bab20dfd19d0edf6972a2185c4124961b11604 — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/shell_session.go
- F tool/shell_tools.go L180–250, L251–303 — blob 85bdf93c369c0f7d36ec6cae56b7cf5eecd87bbc — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/shell_tools.go
- O tool/shell_session.go L365–418 — blob bab0ee5d93ae5eab9cbaa9c83f0281f9c7bd0bb7 — https://github.com/Autumn-27/Norma/blob/d79faab3c2ae4dd27484f7f9934449edd3196bf5/tool/shell_session.go
- AX server/task_llm.go L440–443, L477–536 — blob 5c2cd2bc45a78c8d43452a70ddafbedec45f4281 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_llm.go
- AX llmpool/pool.go L46–72 — blob 25d709b411ba094816b930791934e9e1821e4e32 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmpool/pool.go
- AX agent/untrusted_boundary.go L8–24 — blob 41e5df620531fdb9e1d9e220be595e65b71f427e — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/untrusted_boundary.go
- AX mcphttp/ssrf.go L20–25, L36–41, L54–61, L77–89 — blob c8a9976a5f08ecc9b9c00f382ef19c16b7116c2c — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/ssrf.go
- AX mcphttp/client.go L102–150, L184, L210, L283–315 — blob b1447b92a67455678da74e5d76e73845c3a1c3ea — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/mcphttp/client.go
- F noaadapter/noa.go L30–72 — blob 22400c525c7c9ed397dc3c767e1bd8e530d2dd75 — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/noaadapter/noa.go
- AX server/ask_operator.go L32–92, L160–169, L250–299 — blob e9d4b5ab4f6e7c3dabc2fc6f30192482a75922bb — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/ask_operator.go
- AX agent/tools.go L2095–2145 — blob ac1215f188dd92c65cefa763812f308e446e76b7 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go
- AX server/isolation.go L66–85 — blob ab5fd43dbb19c964675d06261850b4e2d153ffab — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/isolation.go
- AX guard/guard.go L45–70, L84–93, L129–168, L226–251, L327–334, L366–374 — blob cd56729b7152332fa7022a590bc780834e2466b6 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/guard/guard.go
- AX agent/spill.go L48–60, L73–116 — blob 2336c0148bcb62fb8c9185d8919e8efd82c9474b — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/spill.go
- AX llmrec/llmrec.go L341–357 — blob 23f2abd6ef407efd5f43a6dc5850f89da51fb160 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/llmrec.go
- AX sidequestion/service.go L22–58, Answer — blob a45779c6df0ff3972b89ba61c23bc14c7f5ab834 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/sidequestion/service.go
- AX sidequestion/capture.go L120–127, L150–185 — blob da03eebcab2181b007cdf0ebcdae9285c164eaf2 — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/sidequestion/capture.go
- F llm/openai_responses.go L228–244 — blob 6e965d9990f5c2113026215fe6e54da2d6b14095 — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/openai_responses.go
- O llm/openai_responses.go L228–244 — blob 6e965d9990f5c2113026215fe6e54da2d6b14095 — https://github.com/Autumn-27/Norma/blob/d79faab3c2ae4dd27484f7f9934449edd3196bf5/llm/openai_responses.go
- AX agent/providerstop.go IsRefusalStop, WithStopTracker, LastStopReason — blob 54b7ac4c6bbe9685287890dc8d69d17f1b05ebca — https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/providerstop.go
- F noaadapter/compactor.go L37–81 — blob f40395d2a0f198a30ad62513216133de44f1b1e3 — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/noaadapter/compactor.go
- O noaadapter/compactor.go L37–75 — blob 5a7ac07f520beefdae919255c67ee4f54af4eedb — https://github.com/Autumn-27/Norma/blob/d79faab3c2ae4dd27484f7f9934449edd3196bf5/noaadapter/compactor.go
- F noa/rebuild.go L45–94 — blob c46b28c7997cf0a6995e5ae89518e119743cc859 — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/noa/rebuild.go
- F llm/retry_config_test.go L65–82 — blob 2ecac333b40e082654a93b18fae82f9f1695ead1 — https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/retry_config_test.go
- O llm/retry_config_test.go L65–82 — blob 215c4c38d0287b71d0da6023f3cab621551a6413 — https://github.com/Autumn-27/Norma/blob/d79faab3c2ae4dd27484f7f9934449edd3196bf5/llm/retry_config_test.go

## Verdict final

**FAVORABLE SOUS AJUSTEMENTS MINEURS.**

- 27/27 corrections distinctes appliquées, 1/1 erratum appliqué ; 10/10 corrections majeures sans défaut résiduel bloquant.
- 5/5 arbitrages significatifs acceptés au périmètre statique prévu.
- 32/32 blocs contrôlés, aucune régression nouvelle établie.
- 22/22 empreintes sélectionnées conformes ; continuité documentaire et couverture conservées.
- 3 actions mineures à traiter lors de P5, dont l’attribution déjà relevée par le pilote et une précision de X07.

La validation P4-FINAL est clôturée au périmètre du mandat. L’aptitude technique à la publication est favorable sous ces ajustements ; **P5 n’est ni commencé ni autorisé par le présent rapport**.

Registre compagnon : `QA_P4_FINAL.csv`, 31 entrées (28 dispositions P4 + 3 actions de publication). SHA-256 : `72bf1e1fea36e37c61970d204d2a6607dcc4fa1857bc8f22234f3cd17896c92f`.
