# ARTEX — DOUBLE_GRAPH & Coverage

Cette référence décrit comment ARTEX représente les actifs et les travaux dans deux graphes métier, consigne la couverture et conserve les preuves et leur provenance jusqu’à l’archivage et à la reprise.

**Étude 05 · Clôture documentaire statique · 18 décembre 2026.** L5 reste NE.

**Révisions.** ARTEX `becc47a58fa8859274a9fcd5cd9e599173f5445b`, Norma F `6f8b270a424f028cd4657b6a91dd92277b13163b`, Argos documentaire `64fc7fdf54e9a2c6b7eec73d2e068ce96f44e05d`.

## 1. Objet

Le problème traité est la représentation d'un engagement dans le temps : disposer d'un inventaire réutilisable des objets connus, conserver les décisions et observations relatives à un travail, coordonner plusieurs agents, mesurer ce qui a été documenté, relier les conclusions aux justificatifs et garantir que ces données restent interprétables après évolution, pause, reprise et archivage. Les deux graphes ne sont ni deux moteurs d'exécution ni deux graphes de workflow. Ils représentent des objets métier distincts ; les agents en sont les consommateurs et producteurs, sous les contraintes de l'hôte.

- [Autorités et frontières](#21-autorités-et-frontières-dg-01) · [Actifs et périmètre](#3-asset-graph) · [Exploration, lignée et faits](#4-exploration-graph)
- [Coverage Ledger](#5-coverage-ledger) · [Constats et preuves](#61-finding-triage-rapport-et-retest-dg-07) · [Sessions](#64-sessions-et-raccordement-norma-dg-10)
- [Digests et projections](#71-briefs-overview-dto-et-consommateurs-dg-08) · [Archivage et restauration](#74-archivage-restauration-collisions-et-remapping) · [Portée des garanties](#81-garanties-établies-statiquement-et-limites-de-leur-portée-dg-11)

Les sections par mécanisme renvoient aux contrats détaillés et aux assertions lues dans les tests. En cas d’écart, les précisions de portée étayées du canonique priment. Le registre conserve les formulations d’origine et leur provenance. [Conventions de preuve](#provenance-et-conventions-de-preuve)

## 2. Architecture générale

### 2.1 Autorités et frontières (DG-01)

[Contrats · Autorités par objet](#111-dg-01--architecture-et-autorités)

| Objet | Autorité persistante | Identité / portée | Ce qu'il ne garantit pas |
|---|---|---|---|
| Inventaire | PostgreSQL, AssetStore | Asset ID global et clé naturelle par type | Autorisation, fraîcheur ou preuve d'activité |
| Organisation / affiliation | CompanyStore et scope d'organisation | Société, règles, origine de l'affiliation | Exclusivité universelle des cibles |
| Engagement | Manager et tables de tâche | Task ID, exploration associée, contexte et état | Réussite du modèle ou de chaque effet externe |
| Graphe de raisonnement | ExplorationStore | Node ID global, exploration propriétaire, arêtes typées | Véracité d'un payload, DAG, permission |
| Association | assets.task_ids / task_asset_links | Couple tâche-actif, provenance | Appartenance au scope ou observation |
| Ancrage | exploration_anchors | Couple nœud-actif | Exécution ou couverture sémantique |
| Registre de couverture | Coverage Ledger | Tâche, surface, classe de risque ; historique | Absence de faiblesse, exhaustivité |
| Constat | findings + nœud finding | Finding ID distinct du Node ID | Preuve suffisante ni rapport à jour |
| Capture | Traffic (SQLite et corps) | ID d'échange et données capturées | Conservation indépendante des captures |
| Preuve conservée | Evidence + PostgreSQL | Snapshot SHA-256, blob SHA-256, binding ID | Authenticité causale ou vérité du constat |
| Exécution | Engine, rôles agents, guards | Claim, contexte de tâche et d'intent | Transaction globale de tous les effets |
| Conversation | Norma transcript / activités hôte | Session ID et identité d'appel | Reprise exacte du monde extérieur |

Le choix d'une base relationnelle commune permet des contraintes d'unicité, jointures et transactions locales ; les relations d'exploration sont explicites, la topologie des actifs largement calculée depuis les colonnes d'identité, de contenance et d'affiliation. Les vues frontend ne constituent pas une base graphe supplémentaire. L'inventaire est **global** et partagé, et non physiquement partitionné par organisation : la société est une attribution ; le scope et le rattachement de tâche sont d'autres dimensions. C'est une précision importante par rapport au texte préparatoire (§3 historique). Les accès à ces objets doivent rester distincts des autorisations de l'exécution.

```mermaid
erDiagram
    COMPANY ||--o{ COMPANY_SCOPE : declare
    COMPANY o|--o{ ASSET : affiliation
    TASK ||--|| EXPLORATION : possede
    TASK ||--o{ TASK_SCOPE : declare
    TASK ||--o{ TASK_RELATION : enfant
    TASK ||--o{ TASK_RELATION : source
    TASK ||--o{ TASK_ASSET_LINK : associe
    ASSET ||--o{ TASK_ASSET_LINK : associe
    EXPLORATION ||--o{ NODE : contient
    EXPLORATION ||--o{ EDGE : porte
    NODE ||--o{ EDGE : origine
    NODE ||--o{ EDGE : destination
    NODE ||--o{ ANCHOR : trace
    ASSET ||--o{ ANCHOR : reference
    EXPLORATION ||--o{ ACTIVITY : journal
    TASK o|--o{ FINDING : rattache
    NODE o|--o{ FINDING : represente
    FINDING ||--o{ BINDING : preuves
    SNAPSHOT ||--o{ BINDING : contenu
    TASK ||--o{ COVERAGE_ENTRY : declare
    TASK ||--o{ COVERAGE_HISTORY : historise
```

Diagramme conceptuel, pas DDL à copier : certains liens sont optionnels et certaines cardinalités métier ne sont pas garanties par une contrainte SQL (notamment la correspondance d'exploration des extrémités d'une arête). `task_ids` et `asset_ids` JSON/tableaux gardent une représentation de compatibilité. Un identifiant de nœud ne doit jamais être interprété comme un identifiant d'actif. Les ancres sont des relations plusieurs-à-plusieurs ; les arêtes causales n'ont pas la même sémantique.

### 2.2 Chemin d'une mutation et d'une lecture

```mermaid
flowchart LR
    O[Operateur / API] --> M[Manager / Engine]
    M --> T[ToolSet / services metier]
    N[Norma session et dispatch] --> T
    T --> S[Stores relationnels]
    T --> E[Evidence]
    E --> C[Capture Traffic]
    E --> S
    S --> P[Projections / DTO]
    P --> U[UI / briefs / rapport]
    P --> N
    M --> J[Activite persistante]
    N --> J
```

Le dispatch SDK ne remplace pas les validations de domaine. Le store générique peut offrir une primitive moins restrictive que la commande métier ; l'invariant doit être attribué au niveau qui l'impose réellement. Les lectures multi-requêtes (graphe, brief, ledger, rapport) n'ont pas automatiquement une vue transactionnelle commune ; la projection est parfois partielle, asynchrone ou datée. Les notifications ne sont pas les données faisant autorité. Les contrats d'admission, de garde réseau, d'isolement et de catalogue restent respectivement dans COMPONENTS/AGENT_ARCHITECTURE, 09 et 06.

Appuis structurants : `05-A-K0001`, `0002`, `0059`, `0060`, `0101`, `0198`, `0214`, `0247`, `0248` (préfixe 05-A-K implicite pour les nombres raccourcis dans les renvois narratifs).

## 3. Asset Graph

### 3.1 Identité naturelle, normalisation et upserts (DG-02)

[Contrats · Identité et affiliation des actifs](#112-dg-02--actifs-normalisation-et-affiliations) · [Assertions de tests](#122-dg-02--actifs-normalisation-et-affiliations)

Une ligne d'actif porte un discriminant de type, un ID durable, des colonnes spécialisées et des métadonnées. Le catalogue est enrichi par les opérateurs, agents et imports ; la topologie domaine/réseau/service est principalement une projection. Les index uniques partiels servent de contrat de convergence des écritures, pas d'algorithme de résolution universelle des entités. La même réalité peut avoir plusieurs représentations (service, endpoint, hôte, IP). La clé naturelle ne comprend pas la tâche ni la société.

| Type | Clé d'unicité | Fusion observée | Effets / limites |
|---|---|---|---|
| root_domain | domaine normalisé | ICP renseigné, affiliation, union task_ids, extra, last_seen | La primitive accepte la clé de domaine ; la dérivation eTLD+1 est faite dans d'autres chemins. |
| ip | IP textuelle validée | union domaines, ports uniques par numéro (préférence service renseigné), segment conservé, attribution | Segment /24 ou /48 ; validation ne constitue pas canonicalisation universelle des formes IPv6. |
| subdomain | domaine + type DNS (absence rabattue sur vide) | union valeurs DNS, nouvelles IP/segment si renseignés, attribution | Racine assurée en amont ; A/AAAA en majuscules déclenche les IP valides ; première IP valide sur la ligne ; le record_type n'est pas normalisé ici. |
| app | bundle_id non nul, sinon app_name | champs renseignés et attribution explicite prioritaire | Nom seul et bundle ultérieur peuvent donner deux lignes. |
| service HTTP | URL normalisée | champs scalaires renseignés, union technologies et auth, association | Crée/actualise hôtes et IP/port secondaires ; les paramètres de requête restent dans l'URL. |
| service autre | domaine/IP/port/service normalisé | union auth, association, attribution | Une IP ajoutée à l'identité peut créer une autre ligne ; port non nul et nom requis. |
| endpoint | URL normalisée + méthode en majuscules | paramètres uniques par (location, name), ordre textuel déterminant le gagnant, union association | Enregistre hôtes et éventuellement IP ; pas d'équivalence automatique avec un service HTTP. |

L'URL met schéma et hôte en minuscules, retire les identifiants d'authentification intégrés à l'autorité, supprime le slash d'une racine sans query lorsque la représentation le permet. Le repli sur parsing invalide retire au mieux le userinfo de l'autorité ; il n'est pas une validation complète. Les ports explicites, requêtes, fragments et chemins ne sont pas ramenés à une forme sémantique unique. Pour DNS, ne pas confondre validation d'une IP et identité du nom. Pour les ports, la préférence donnée au service renseigné n'établit pas la priorité temporelle entre deux valeurs renseignées. Les exemples de fusion concernent le modèle de données, pas des procédures d'exploration externe.

Le wrapper de mutation ouvre une transaction et prend le verrou commun des mutations de scope société ; les sous-upserts réutilisent cette transaction. Une erreur principale remonte et provoque un rollback. Les sous-effets sont qualifiés best effort dans le code : un refus Go ignoré peut laisser un enrichissement absent, alors qu'une erreur SQL peut mettre toute la transaction en état d'échec. Ne pas traiter ces deux cas comme équivalents. Les lots des handlers ne sont pas une transaction unique : le succès d'un item n'est pas annulé par le refus d'un suivant. L'enrichissement asynchrone et les écritures de provenance/auto-scope ajoutent des frontières séparées.

**Clés utilitaires et identité persistée.** Le fichier `db/nkey.go` regroupe des fonctions héritées de normalisation et de présentation : DomainKey met en minuscules, trim et retire un point final ; IPKey se limite au trim. RootDomain se fonde sur le suffixe public et retombe sur l’hôte si la résolution échoue, y compris pour une IP. TemplatePath construit des gabarits en remplaçant certains segments de haute cardinalité (numérique, UUID, hex ≥16, token alphanumérique ≥24) ; SplitURL décompose schéma, hôte, port par défaut, chemin échappé et clés de query. NormalizeParamName rabat casse et espaces, sans fusion de synonymes. Ce sont des helpers de représentation : ils ne modifient pas, par leur seule existence, l’identité SQL d’un endpoint, toujours URL normalisée + méthode. Le commentaire historique de clé contenant un ID parent n’est pas le DDL des upserts actuels. Un parseur d’URL et un champ DSL ne valent pas autorisation ni équivalence d’identité. Appui direct `05-D-K0001`, historique `K-A-STR-R3-002`, règle `A-RULE-R3-T01-E01`, complément `05-B-C-DG02-01`.

### 3.2 Affiliation, scope et association (DG-02/DG-04)

Une société porte des règles de domaines, IP/CIDR, ICP ou mots-clés. La résolution d'affiliation favorise le domaine racine correspondant, le réseau le plus spécifique puis l'ICP normalisé selon les chemins étudiés. Les égalités et concurrences de résolution doivent être interprétées avec l'ordre SQL propre à chaque requête. Le recalcul d'attribution efface/reconstruit les affiliations dérivées et préserve l'autorité explicite. Une règle de société ne suffit pas à prouver qu'un engagement l'a déclarée ou qu'une action est autorisée. Un changement de scope peut modifier le résultat d'une requête d'inventaire sans changer l'ID d'actif.

`assets.task_ids` est la représentation de compatibilité de l'association ; le trigger construit les lignes génériques `task_asset_links` pour les tâches vivantes, ne remplace pas une provenance enrichie existante et retire les liens absents du nouveau tableau. Les anciens IDs ne sont pas automatiquement nettoyés. L'écriture explicite de la provenance suit la mutation du tableau ; dans la voie manuelle, elle porte un résumé de l'opérateur. `source_node_id` devient nul si le nœud disparaît ; l'association peut survivre. La présence d'un actif dans l'inventaire, l'association à une tâche, son appartenance à une règle et son ancrage dans le raisonnement sont quatre prédicats différents.

La commande de registration manuelle de scopes valide l'ensemble des entrées avant transaction, verrouille les mutations de société, vérifie la tâche vivante puis traite chaque règle. Les domaines/IP peuvent créer des actifs associés et leur provenance ; CIDR/ICP/mot-clé restent des règles sans création systématique d'actif. La commande d'attachement d'actifs existants n'ajoute pas à elle seule une règle de scope. Détacher retire le rattachement, pas les ancres ni la règle : la couverture dérivée peut donc rester inchangée. Les compteurs de mutation sont des comptes de traitement, pas une preuve de cardinal stable sous concurrence.

**Provenances de scope et d'association : deux conflits différents.** `task_scope` est unique par tâche, kind, domaine, réseau, société et valeur, avec rabattement des NULL dans l’index. `source`, `reason`, `expanded` et la date ne sont pas dans cette clé. Le writer `upsertTaskScopeResult` utilise ON CONFLICT DO NOTHING ; l’origine de la première insertion persiste. Exemple conceptuel : une règle auto A existe sans racine déclarée ; une demande manuelle de la même clé peut être comptée « existante », sans promouvoir A en manual, même si un actif est matérialisé et sa provenance d'association devient manual. Cette ligne peut donc rester hors de S(T) tout en étant visible par `list_assets` (§5.1). `expanded` est un diagnostic d'ajout, non une instruction de remplacement ou une autorisation. C’est une conséquence statique du DDL et des writers lus, non un incident reproduit.

La voie HTTP distingue strictement les deux commandes : présence de scope et liste non vide d'IDs ensemble → refus 400 ; scope seul → registration ; IDs seuls → association. Le parseur de scope distingue kind explicite et texte inféré, valide strictement un candidat domaine/réseau (un CIDR invalide ne doit pas devenir un keyword), normalise ICP et borne le texte brut puis normalisé en runes. Un ajout de règles de société peut distinguer valides, dupliquées et invalides ; un remplacement de société ou la registration manuelle de tâche valident le lot avant suppression/transaction. La registration matérialise domaine/IP, pas CIDR/ICP/keyword. Pour attacher des IDs existants, normaliser/dédupliquer, exiger un résumé d’opérateur non vide, vérifier la tâche vivante et l’existence de tous les IDs ; dans une seule transaction, mettre à jour `task_ids` puis inscrire `manual` dans `task_asset_links`, même pour un lien préexistant. Le writer explicite remplace le résumé et met `source_node_id` à NULL. C’est un état de provenance courant, pas un journal append-only. Le compte existing est lu avant UPDATE, donc n’est pas un reçu exclusif sous concurrence. Détacher retire seulement `task_ids` et son miroir ; le global, la règle et les ancres restent. `IntentAssets` projette les ancres des intents (locaux et hérités terminaux), pas toutes les associations.

**Proposition ATROX :** distinguer identité de règle, événements de déclaration et provenance d’association ; définir explicitement le résultat d’une promotion auto → manual (ou un refus explicite), au lieu de confondre présence idempotente et acceptation de la nouvelle déclaration. Appuis : `05-B-P2-K-ASSET-02/03/04`, R02 ; `db/schema.sql` 759–791, `db/task_scope.go` 64–103 et 401–415 ; `db/task_assets.go` 133–374 ; `server/task_assets.go` 13–108. Oracles O02–O03 (§12.13).

### 3.3 Sélection, import et topologie

La lecture est disponible par IDs, filtres, DSL, société, tâche ou ensemble contextuel. Les branches par ID et expression n'ont pas toutes les mêmes paramètres de pagination. Le filtre DSL et le prédicat de scope doivent rester séparés pour que des opérateurs d'alternative ne suppriment pas les restrictions de population. Une erreur de sélection n'est pas un ensemble vide valide. Les importations ScopeSentry alimentent le catalogue et les affiliations via les autorités de scope ; elles n'attestent pas l'observation d'un fait de cette tâche. Les vues hiérarchiques des constats par actif filtrent les résultats de findings et peuvent ajouter des ancêtres de présentation ; elles ne sont pas l'inventaire exhaustif. Les hôtes de lecture Traffic et les hôtes admissibles à la suppression sont des populations distinctes (§7.4).

**Enrichissement différé.** La file enrich peut écarter un travail si elle est pleine ou si le couple type/ID est encore en cooldown. Les upserts secondaires lus ne transmettent pas de TaskID ; ils enrichissent donc l’inventaire courant sans constituer une activité owned par l’engagement. Une longueur de corps mesurée peut être bornée à 1 Mio. Les valeurs d’inventaire ne portent pas systématiquement une provenance par mesure ni une chronologie des valeurs contradictoires. Le champ `last_seen` et l’union des valeurs ne démontrent ni simultanéité ni attribution à un agent. Cette distinction préserve le besoin de B Q01 : une conception append-only des observations serait une proposition, pas une propriété d’ARTEX. Appui `05-B-C-DG02-04` ; `05-A-K0062`, `0103`.

Le catalogue peut être incomplet ou obsolète. La présence d’un actif dans le catalogue ne garantit pas sa joignabilité au moment de la lecture. Cette joignabilité s’évalue indépendamment de son rattachement, de sa provenance et de l’autorisation.

**Proposition ATROX :** choisir des identités canoniques typées et des associations normalisées, avec une stratégie explicite de migration des synonymes. Ne jamais utiliser un rattachement ou une projection d'inventaire comme autorisation. Formaliser les politiques de merge par champ (remplacement, ensemble, priorité temporelle, source), l'horodatage et les conflits de provenance avant de choisir le stockage définitif.

Appuis : `05-A-K0003–0008`, `0048–0050`, `0061–0063`, `0102–0105`, `0151–0159`, `0181–0185`, `0215–0218`, `0246`, `05-C-K0001–0002`.

**Requêtes : le contrat effectif prime sur le commentaire.** La bibliothèque globale utilise QueryByType et QueryDSLForCompany, qui ajoutent si demandés les filtres de type, appartenance et société. Dans une tâche, `list_assets` route ID/IDs vers GetByIDsInScope et DSL vers QueryDSLInScope ; ces chemins imposent le CTE `scopeTargetCTE` à l’extérieur du groupe logique DSL (paramètres liés, OR parenthésé). La vue de scope comprend T et ses sources directes vivantes et **n’applique pas** `declaredScopeFilter` malgré le mot declared dans le commentaire ; elle ne contient pas non plus l’union des ancres de fact. Le test IP/CIDR peut utiliser IP ou domaine littéral IP. Hors tâche (taskID ≤ 0), les deux helpers se replient vers la bibliothèque globale. Un ID hors population est omis, non une erreur individuelle ; la branche DSL est paginée (limit/offset et tri last_seen/id), la branche ID n’applique pas cette pagination. `count` mesure le résultat retourné, non le total du dénominateur. Une association manuelle ne suffit donc pas à garantir visibilité agentique. Les quatre vues ne sont pas interchangeables, et aucune ne prouve une autorisation réseau (§5.1). Cette précision corrige la généralisation historique de `05-B-C-DG01-01` sans invalider la distinction global/local. Appuis `05-B-P2-K-ASSET-01`, R01, O01 ; `agent/tools_insert.go` 599–652 ; `db/asset_dsl.go` 558–696 ; `db/task_assets_context.go` 12–90.

## 4. Exploration Graph

### 4.1 Modèle de données et lignée (DG-03)

[Contrats · Identités et lignée de l’exploration](#113-dg-03--exploration-et-lignée) · [Assertions de tests](#123-dg-03--exploration-et-lignée)

L'exploration porte un ID, une description, un but et un état ; les nœuds sont partitionnés logiquement par exploration. Le nœud stocke kind, payload JSON, priorité, état, origine, owner, motif de blocage/suppression, timestamps, version de contenu, stamp de refroidissement et, pour les intents, données de claim. Les états valides sont contraints par type, non par une machine de transitions globale.

| Kind | États persistants | Responsabilité |
|---|---|---|
| begin | open | Racine historique |
| goal | open, met, abandoned | Objectif structuré |
| intent | open, running, paused, done, blocked, exhausted, stopped, deleted | Direction de travail et lifecycle |
| fact | confirmed, dismissed, origin | Conclusion / racine / faits spécialisés |
| finding | confirmed, dismissed | Représentation du constat dans le graphe (triage distinct) |
| hint | active, consumed | Indication de coordination |
| digest | active, superseded | Vue dérivée de membres originaux |

Les relations `spawns`, `derived_from`, `yields`, `proves`, `covers` expriment la lignée, la production, l'appui ou la couverture d'un digest. La convention parent→enfant s'applique aux relations causales ; `covers` est une relation de projection. Le DDL impose l'existence des extrémités, la non-réflexivité, l'unicité du quadruplet exploration/source/relation/destination et les labels autorisés. Il n'impose pas une matrice de kind pour chaque arête, ni la même exploration pour les extrémités, ni l'absence de cycles. Certaines lignées référencent un parent de source directe. C'est la portée du writer spécialisé, pas la FK seule, qui détermine ce qui est admis.

À la création de tâche, une transaction crée exploration, fait origin, tâche, sources et options. Le fait origin décrit le mandat, sans constituer une preuve d'exécution. Pour les intents, l'admission valide résumé, hypothèse, lease de mutation, gates métier, capacités, parenté et interception d'actifs, puis crée le nœud ; sans parent explicite, l'origine est utilisée si disponible. Les parents admis sont des faits/findings locaux ou de source directe ; le contrôle de kind n'est pas une vérification sémantique complète de la connaissance. L'atomicité du nœud et de ses ancres est locale : AddNode écrit ensemble, valide spécialement les ancres de fact et verrouille les assets par key-share dans un ordre stable. Les liens de lignée ajoutés ensuite par les outils ne font pas partie de cette transaction. Les erreurs ignorées de Link créent une possibilité de nœuds sans filiation complète ; une arête historique n'est pas une attestation causale.

### 4.2 Intents, concurrence et Engine (DG-03/DG-04)

```mermaid
stateDiagram-v2
    [*] --> open
    open --> running: claim conditionnel
    running --> open: pause tache / expiration
    running --> paused: intervention ou handoff
    paused --> running: reprise avec nouveau token
    running --> done: resultat normal
    running --> blocked: erreur
    running --> exhausted: limites
    running --> stopped: arret
    blocked --> open: rerun
    exhausted --> open: rerun
    stopped --> open: rerun
    open --> deleted: suppression logique
    running --> deleted: arret prealable
    paused --> deleted: suppression logique
```

Ce diagramme synthétise les transitions usuelles, pas toutes les écritures génériques. La frontière `Frontier` lit les intents open, par priorité décroissante et ID croissant. Le claim atomique passe uniquement open→running et écrit propriétaire, jeton aléatoire et dernier heartbeat. Un claim paused est une voie indépendante du pool. Le renouvellement et le règlement exigent l'état running et le jeton courant. Le sweeper remet les claims expirés à open via une mise à jour conditionnelle en horloge DB ; une ligne héritée sans heartbeat est expirée. Un heartbeat rejeté annule le worker ; les erreurs transitoires sont réessayées. Après perte du token, la settlement ne peut plus écraser la nouvelle exécution. Le jeton est libéré au règlement ; les erreurs distinguent claim perdu et conflit d'état. Cela n'établit pas exactly-once des outils exécutés ni le fencing de tous les effets externes ou de toutes les écritures du graphe.

L'Engine s'appuie sur admission et compteur d'opérations en cours, annulation et barrières de pause/suppression/settlement. Le worker associe contexte tâche/intent, heartbeat et hooks ; la cause de terminaison oriente l'état : pause de tâche→open pour reprendre ; pause opérateur/handoff→paused ; erreur→blocked ; plafond de tours/durée→exhausted ; arrêt de tâche/worker→stopped ; arrêt de processus laisse le claim récupérable. Les reprises de transcript n'annulent pas les écritures déjà commises. Le planner est réveillé par événements coalescés ou heartbeat ; quiet-mode peut supprimer les réveils redondants lorsque le fingerprint des buts ouverts est stable et du travail en vol existe. Le heartbeat reste une autre voie de décision. La branche sans but ouvert n'appelle pas le planner et peut terminer lorsque open/running sont absents ; paused est une notion live pour le compactor mais pas pour ce prédicat. La décomposition, le lancement, la transition et la fin ne forment pas un seul commit.

**Compensation après admission refusée.** `DiscardOpenIntent` effectue une transaction conditionnelle : retire les activités liées au nœud local, supprime seulement l’intent encore open et exige exactement une ligne supprimée. Si l’état a changé ou si le nœud est absent, l’échec replie aussi le retrait préalable des activités. Le contrat explicite du caller exige que la garde d’exécution de tâche soit tenue. Les arêtes et ancres suivent leurs cascades. Ce chemin n’est ni une annulation générale des mutations précédentes ni un rollback des effets externes. Le signal de fin, l’occupation du handle, le statut SQL et le jeton du claim répondent à des autorités différentes. Appui `05-D-K0002`, historique M-R-CTR-04/05/09, B-L078.

### 4.3 Suppression, lignée exclusive et activité

Suppression logique et annulation physique ne sont pas synonymes. La première conserve nœud, sorties et lignée, stocke deleted et motif, retire les sessions latérales dans la transaction ; l'appelant doit avoir arrêté le worker. La seconde calcule un ensemble de descendants exclusivement supportés par l'intent annulé : partir de l'intent, parcourir les relations yields/derived_from, ajouter un descendant seulement si tous ses parents (y compris les relations covers) sont dans l'ensemble et s'il n'est pas protégé (goal ou fact origin). Répéter jusqu'au point fixe. Les nœuds partagés restent. L'activité des intents supprimés est agrégée pour conserver le metering irréversible, puis supprimée avec les sessions latérales ; les findings autonomes correspondants sont supprimés avant leurs nœuds. La transaction contrôle les nombres de suppressions, les FK retirent les arêtes. Les actifs globaux et Traffic ne sont pas supprimés par cette commande. La protection des nœuds partagés dépend du graphe lu ; la synchronisation avec les writers externes est un contrat d'appelant à respecter.

L'activité porte l'exploration, éventuellement le node ID, le worker, kind, identifiant d'appel, outil, contenu, métadonnées et compteurs. Elle ne contient pas forcément les corps Traffic ni toute la conversation Norma. Le serveur tente trois écritures à bref intervalle ; si l'échec persiste, il journalise, incrémente un compteur de drops, tente un outbox et publie une notice d'erreur sans ID durable. Le stream et le journal peuvent diverger. La provenance d'un fait doit s'appuyer sur le journal admissible, pas sur la seule présence d'un message d'UI. Les rapprochements tool-use/tool-result par identité d'appel restent des projections.

**Durabilité de l'activité et signal fact-only.** Le writer Engine retente jusqu’à trois fois (temporisations 25/50/75 ms dans le chemin lu). Après succès, il publie avec l’ID DB ; après échec, il tente l’outbox et publie une copie de notice IsError, sans identifiant durable acquis, tout en retournant la valeur originale. L’outbox peut elle-même échouer. Au chargement des tâches vivantes, la reprise appelle ResetRunningIntents puis FlushActivityOutbox ; ce n’est ni une reconstruction automatique de toutes les traces ni un reçu de la présence du résultat en base. Le manifeste ne contient pas cette file, distincte de `activity` (§7.4). La migration 0006 ne la rattache pas par FK, intentionnellement. Appuis `05-B-P2-K-OBS-01`, R07, `05-E-K0001`, `05-E-K0003`.

FactOnlyIntents est une projection locale au grain intent terminal (done/blocked/exhausted/stopped). Elle joint source et destination des arêtes `yields` dans la même exploration ; requiert au moins un fact et exclut tout `yields` de finding du même intent. Tri ID décroissant, limite par défaut 10. Un fact persisté sans arête après un échec de Link ne compte pas ; une autre relation vers un finding ne suffit pas pour l'exclure. Ce signal de revue n'est ni une preuve négative ni une entrée du Coverage Ledger. Appui `05-B-P2-K-OBS-03`, O06 ; `db/exploration.go` 1216–1266.

### 4.4 Héritage direct, organisations, tâche et backlog (DG-04)

[Contrats · Tâches, périmètres et héritage](#114-dg-04--tâches-scopes-et-backlog) · [Assertions de tests](#124-dg-04--tâches-scopes-et-backlog)

Les relations entre tâches sont des références ; elles ne copient ni le graphe ni les activités. Les sources directes vivantes sont résolues à chaque lecture, sans récursion. Les nodes et activités hérités portent `source_task_id` et `inherited` ; les writers restent liés à l'exploration locale. L'intent d'une source n'entre pas dans la frontier locale. Les helpers de traces héritées filtrent les états terminaux et les catégories d'activité ; les variantes paginées et listes n'ont pas toutes le même filtre. Un changement d'état de la source peut modifier la visibilité à la lecture. Ne pas conclure à une fuite à partir du seul helper générique si son appelant se limite à un type sûr. L'héritage d'une information ne donne pas une permission de la modifier, ni de clore un goal local avec une preuve héritée brute.

Les contrats des lecteurs spécialisés d'intents hérités prennent les états done, blocked, exhausted, stopped ; cela n'est pas le prédicat de toutes les requêtes. Le helper générique paginé utilisé pour certains facts ne comporte pas ce filtre. La résolution par ID commence par le store local. La relation task_relations est unique pour le couple source/tâche avec refus d’auto-référence ; ni cette contrainte ni le filtre de sources directes n’impliquent un DAG global. L’oracle BlackBoard attend qu’une dérivation depuis un fact hérité crée un intent local, mais qu’un record_fact visant directement un intent hérité soit refusé sans persistance du fait ; source directe visible, grand-parent absent. L’oracle HTTP distingue activité planner héritée masquée et worker terminal visible, puis vérifie la disparition du lien dans le DTO après suppression de la source. Ces cas éclairent les contrats de lecture sans qualifier toutes les routes. Appuis `05-B-C-DG04-02`, `05-A-K0225` et §12.12.

Les scopes d'une tâche sont typés (société, domaine racine, sous-domaine, IP/CIDR, ICP, mot-clé). L'origine manuelle/agent/auto est distincte du type. Un ajout agent calcule une expansion relativement aux règles non auto ; sans déclaration la valeur est false, en cas d'erreur de lecture elle est conservatrice. Le calcul est antérieur à l'upsert et n'est pas une réservation. Les sources directes influencent certaines vues de population, mais pas toute mutation locale ; les détails de dénominateurs et du backlog sont en §5. L'autorisation d'exécution est un contrat distinct (09).

**Création et métadonnées.** Le contrat de création étudié limite à huit sources directes et trente-deux sociétés. La transaction exige les sources distinctes et vivantes et crée exploration, fait racine fact/origin, tâche et relations ; le snapshot d’actifs déjà attribués aux sociétés ajoute des liens de provenance company. Il ne fige pas les futures populations de scope. La catégorie d’une tâche est une métadonnée : renommer valide l’unicité normalisée, supprimer la catégorie rend la référence NULL, affecter exige une tâche vivante et une catégorie existante (ou NULL). Le preset porte un patch par présence de champ : omission ≠ effacement explicite. Les colonnes non concernées conservent leur valeur. Ni catégorie ni preset ne vaut admission de tâche ; le code consommateur et l’autorité d’exécution sont chez 04. L’oracle de patches disjoints vérifie que description et goal survivent à deux mises à jour distinctes, pas que les conflits sur un même champ sont résolus. Appuis `05-B-C-DG04-03`, `05-D-K0004`, historiques M-R-CTR-02 et Q-RB-R-PRESET.

### 4.5 Faits, hypothèses, capacités et buts (DG-05)

[Contrats · Faits, hypothèses et buts](#115-dg-05--faits-capacités-hypothèses-et-buts) · [Assertions de tests](#125-dg-05--faits-capacités-hypothèses-et-buts)

**Observation, provenance et conclusion.** Un fact ordinaire porte résumé, détail optionnel, evidence, confiance, source déclarée, provenance déterminée par le serveur, éventuellement ID d'activité corroborante, origine du rédacteur et ancres. La forme publiée exige un lot de faits ; la compatibilité unitaire et le défaut historique d'intent sont acceptés par le parseur. La validation structurelle complète précède certaines écritures, mais les éléments valides du lot sont enregistrés séparément et un échec métier est rendu par index. La présence d'un résumé confirmé dans le graphe ne signifie pas que son contenu a été observé. Les alias d'IDs d'actifs testés doivent être cohérents lorsqu'ils coexistent ; l'ancre doit viser un actif existant.

La provenance d'une observation d'outil est recherchée dans une activité tool_result du même intent et de la même exploration contenant une ligne citée ; la citation opérateur est recherchée dans une activité réellement humaine de cet intent. Une déclaration non corroborée est rétrogradée vers inference/inferred et marquée unverified. Une réponse de cible peut être liée à une activité mais reste une source non autoritative pour clore un but. L'activité la plus récente qui correspond est privilégiée. L'admissibilité n'est pas une preuve de vérité de la conclusion : la correspondance textuelle ne démontre ni causalité ni implication sémantique.

Le contrat de corroboration retient des lignes distinctes substantives d’au moins douze runes, au plus vingt citations candidates. La forme publiée et la forme acceptée (notamment noms sensibles à la casse, compatibilité raw, intent hérité au sommet du lot) doivent être évaluées séparément. La présence d’un lien à une activité ne transforme pas une provenance non autoritative en preuve recevable. Appuis `05-B-C-DG05-01/02`, `05-A-K0211–0212`, `0226`.

**Hypothèse.** C'est un fact spécialisé, avec un statut métier open/closed dans le payload, non le state d'intent. La fermeture exige une raison ; certains motifs de clôture requièrent un artefact de découverte à structure complète. Une réouverture requiert un nouvel élément et une raison ; l'upsert par ID est local. Le contrôle de réutilisation d'une direction lors d'add_intent parcourt un ensemble borné de faits locaux (500), fait une comparaison d'identité ou de direction normalisée, et peut rouvrir l'hypothèse avant les autres validations. L'erreur de mise à jour y est ignorée ; la réouverture et l'admission ne sont pas atomiques. Ce mécanisme évite certaines répétitions, mais ne constitue pas une déduplication sémantique globale.

**Capacité.** C'est aussi un fact spécialisé : holder, verb, object, precondition, evidence, confidence, statut held/required/closed, verified, références d'appui et raison de fermeture. Les capacités décrivent un état ou un besoin métier, pas le système de permissions de l'agent. Le writer crée un nouveau nœud plutôt qu'un upsert par clé sémantique. Les IDs d'appui sont contrôlés par existence et kind fact/finding, y compris sources directes. Un held reçoit verified si au moins un ID accepté ou une référence Traffic déclarée est présent ; cette condition ne réapplique pas le prédicat de preuve d'un goal. Les références Traffic ne sont pas vérifiées par ce writer. Les états required/closed ne sont pas verified. Le mode strict, désactivé par défaut (shadow), peut refuser l'absence de gains ou la consommation par ID d'une capacité closed parmi les faits lus ; il ne valide pas tous les objets déclaratifs de gains/consumes, ni la disponibilité de la capacité au moment d'exécution. Les projections sont bornées et une erreur de lecture peut les rendre vides. **Conséquence importante :** `verified` sur une capacité n'a pas la même force que `activity_verified` sur un fact ou la validation courante d'un binding Traffic. Aucune de ces valeurs ne doit être transposée directement en contrôle d'accès.

**Buts.** La décomposition Goals exige des nœuds goal nouveaux persistés, à texte non vide ; une réponse libre du modèle n'est pas une décomposition durable. Le repli de l'hôte sans fournisseur est distinct d'une réponse invalide. Les commandes opérateur et les outils d'agent disposent d'autorités propres. L'édition du texte/classe ne réévalue pas automatiquement une preuve existante. Les états open, met, abandoned sont distincts du statut global de tâche.

**Hypothèse : version de contenu ≠ CAS.** Le handler local relit le nœud fact/subtype, exige un motif de clôture et, pour closed→open, les deux champs new_evidence et reopen_reason ; la garde de découverte peut refuser une clôture formulée comme épuisement de routes. La mutation reconstruit le payload entier, conserve les champs du modèle relu et appelle UpdateNodePayload. Ce writer incrémente content_version mais ne compare pas une version attendue ; le WHERE porte ID et exploration. Il ne vérifie pas RowsAffected. Deux mises à jour depuis la même version peuvent donc s’écraser, ou un nœud disparu peut donner zéro ligne sans erreur SQL. Le contrôle automatique des variantes lors d'un nouvel intent utilise une fenêtre locale (500 facts), passe si la lecture échoue, et peut ignorer l’erreur d’écriture de réouverture ; les deux voies ne possèdent donc pas les mêmes garanties. Ni la version ni la forme des champs ne certifie la validité du nouvel élément. **Proposition ATROX :** version attendue ou transitions atomiques ciblées, événements d'hypothèse historisés et résultat de mutation explicite ; revalidation des consommateurs distincte. Appuis `05-B-P2-K-OBS-02`, `05-E-K0002`, O09–O10 ; `agent/hypothesis.go` 64–221 ; `db/exploration.go` 2422–2426.

#### Matrice d'admissibilité et de conservation d'un but

| Source candidate | Admission par prove_goal | Réévaluation après invalidation de triage |
|---|---|---|
| Fait ordinaire local | observed + couple source/provenance reconnu + activité locale de kind attendu ; résumé opérateur contenu dans la citation vérifiée | SQL alternatif vérifie observed, source différente de target_response, provenance différente de unverified ; ne répète pas la vérification d'activité ni le contrôle des couples |
| Capacité locale | branche spécialisée : verified requis ; pas la vérification ordinaire du fact | Pas de prédicat spécialisé équivalent au flag verified dans la requête d'alternative |
| Finding local | triage admissible + binding réel correspondant à un hôte d'actif et échange encore présent dans la capture vérifiée | alternative finding : ligne autonome avec statut non invalidant ; ne réexécute pas la correspondance Traffic |
| Nœud hérité | refus de clôture directe du goal local | prédicat SQL d'alternative distinct ; la cohérence de toutes les arêtes reste à garantir côté writers |

La clôture outillée vérifie la preuve, ajoute une arête `proves`, puis change l'état à met ; ces écritures sont séparées et leurs erreurs ignorées dans la voie lue. La vérification n'est donc pas un commit conjoint et n'implique pas que l'API ait produit un état cohérent dans tous les cas d'échec. Ensuite, le tool teste la présence de buts (lecture bornée) et leur état met pour signaler la fin de tâche. `goal_met` vérifie également tous les buts lus ; sa condition ne coïncide pas avec `HasOpenGoal` : abandoned n'est pas met, mais n'est plus open. Une assertion de fin de découverte passe par une garde spécialisée. Ni l'absence de buts ouverts ni le verdict du modèle ne signifie que le ledger est complet.

Le writer de triage utilise une liste partagée de statuts invalidants : false_positive, duplicate, ignored. Risk accepted n'invalide pas ; fixed décrit une correction et ne retire pas rétroactivement la preuve historique. Si un finding invalidant avait prouvé un goal met, la transaction le rouvre seulement si aucune alternative n'est reconnue par le SQL, incrémente content_version et conserve les arêtes proves. **Le prédicat d'alternative est moins exigeant que l'admission initiale.** Un fact ancien avec observed et provenance vide peut notamment satisfaire les comparaisons négatives du SQL ; une autre ligne finding non invalidante suffit sans contrôle live Traffic. Il s'agit d'une différence statiquement établie, pas d'un scénario reproduit en environnement réel. La réouverture du nœud goal n'est pas à elle seule la réadmission d'une tâche terminale. Le test de réouverture utilise une fixture où les liens et états sont construits directement ; il ne valide pas l'admission initiale de chaque alternative. Voir `05-C-K0003–0006`, `05-C-A0001–0002`.

Le writer bas niveau et le writer notifiant n’ont pas les mêmes effets annexes : le premier modifie le statut, le miroir et la réouverture ; le second verrouille la ligne, évite l’événement en cas de non-changement et peut enregistrer une notification. Dans les passages relus, le payload du finding-node est modifié sans bump explicite de sa content_version, contrairement au goal rouvert. Une évolution inverse du triage vers un statut admissible ne rappelle pas symétriquement prove_goal. L’état reste open jusqu’à une nouvelle décision et son écriture spécifique. Un finding supprimé, une preuve détachée, un goal édité et une capacité désavouée ne passent pas tous par cette transaction (voir matrice §6.1). Le test de maintien de but avec deux findings A/B vérifie le passage à open lorsque la dernière alternative est invalidée ; il ne valide pas les exigences de preuve initiales. Le ledger, le résultat de jugement et l’absence de but open doivent rester indépendants. Appui `05-D-K0007`, `05-B-C-DG05-05`, `05-B-A-OA-06`, M-R-CTR-03, Q-RB-R-A-X-03/04.

**Proposition ATROX :** maintenir un objet d'attestation explicite versionné, avec propriétaire, preuve primaire, type, validité temporelle, vérificateur et raison d'invalidation. Employer un même service de recevabilité pour admission et réévaluation, avec transaction ou contrôle de version pour l'état et ses appuis ; séparer satisfaction d'un objectif, fin d'un run et complétude. Les hypothèses et capacités sont des états métier dont les changements doivent être historisés, pas des permissions d'outil. Ne pas reprendre les heuristiques textuelles comme garanties de sécurité.

Appuis : `05-A-K0009–0026`, `0051`, `0064–0074`, `0097`, `0160–0172`, `0201–0207`, `0211–0214`, `0219–0228`, `0235`, `0248` et compléments 05-C.

### 4.6 Changement de cible et frontière de l’engagement (DG-04/DG-09)

Le retarget relu est une mutation de données d’un engagement, pas une transaction distribuée de révocation. Sous verrou de ligne de tâche vivante, le store modifie le goal de la tâche/exploration et les payloads de goals ouverts dont le texte correspond, les contraintes textuelles, retire les anciennes règles root_domain/subdomain exactes et insère une règle manuelle nouvelle. Le compteur de scopes peut compter la tentative d’insertion même si le conflit SQL n’insère rien. Le writer direct de payload goal ne montre pas de bump de content_version. Le commit ne réécrit pas les observations, les anchors et les findings passés, qui doivent rester interprétables dans leur contexte historique.

Après le commit, le serveur actualise le handle et examine une fenêtre de 500 intents locaux open/running/paused. Une correspondance textuelle sélectionne les anciens travaux ; la voie tente de stopper les running, écrit stopped par le setter générique, puis amorce et notifie. Des erreurs de liste/kill sont ignorées ; le nombre d’intents stoppés compte les setters réussis. Une erreur postcommit ne retire pas les nouvelles données. La comparaison de texte n’est ni un contrôle de révocation d’autorisation ni la preuve que les effets déjà engagés sont interrompus. L’oracle direct vérifie un intent stale arrêté et un intent indépendant conservé, le goal, la contrainte et le changement de scope ; l’oracle HTTP ajoute les statuts attendus 401/400/404/200 de sa fixture. Aucun ne démontre la révocation physique des effets.

**Proposition ATROX :** distinguer révision de scope, réadmission de travail et génération d’autorisation ; une attestation conserve la version de scope d’origine. Définir les conséquences des mutations sur les objets en vol (réévaluer, terminer, suspendre, compenser) sans utiliser la seule réécriture textuelle comme décision de sécurité. Ce choix reste à arbitrer. Appui `05-D-K0003`, M-R-CTR-34, Q-R-RES-B03 et §12.12.

## 5. Coverage Ledger

La couverture du code mesure les parties du logiciel exercées par les tests. La couverture fonctionnelle recense les fonctionnalités validées sur un périmètre annoncé. La couverture des travaux décrit l’état des analyses documentées et constitue l’axe du Coverage Ledger. La qualité des constats dépend de l’exactitude des conclusions et de la solidité de leurs preuves. Un taux de 100 % sur un dénominateur déclaré ou une conclusion négative ne suffit pas à établir l’absence de faiblesse.

### 5.1 Quatre univers à distinguer (DG-06)

[Contrats · Populations et portée du registre](#116-dg-06--couverture-et-populations) · [Assertions de tests](#126-dg-06--couverture-et-populations)

Définissons T comme la tâche courante, H(T) comme T et ses sources directes vivantes, S(T) comme les actifs correspondant aux règles admissibles de T, F(T) comme les IDs d'actifs ancrés à des nodes kind=fact de son exploration. Un fact d'origine ou un fact spécialisé peut entrer dans cette dernière population ; la requête ne teste pas la véracité ni l'issue de l'activité.

| Mesure / vue | Population cible | Condition de décompte | Limite |
|---|---|---|---|
| TaskCoverage local | S(T) | S(T) ∩ F(T) | Fact anchor = proxy de contact, non exécution attestée |
| TaskCoverageWithSources | union de S(t) et F(t), pour t dans H(T) | intersection avec union F(t) | Ajoute les facts hérités même hors de la première branche de scope |
| Backlog contextuel | Même cible que la couverture avec sources | Différence avec union F(t) ; type et page optionnels | Compte/page séparés ; non-testé au sens de cette convention |
| list_assets contextuel | CTE de scope des tâches directes, sans union des facts | Sélection via IDs ou DSL ; correspondance réseau aussi sur domaine IP-littéral | Pas le même filtre declaredScopeFilter ; count de résultat ≠ total |
| Coverage graph | Projection topologique, actifs et connecteurs | Indicateurs in_scope/tested | Les sociétés/racines de liaison peuvent ne pas être des actifs cibles |
| Ledger | Clés locales (surface,risk_area) et classes de goals | Outcomes déclarés, preuves/raisons et gaps | Ni pourcentage d'actifs, ni taux de tests du code |
| TaskOutcome | Mesures de production de tâche et d'activité | Compteurs/temps/usage selon formule propre | Pas une qualification de la réussite ou de la couverture |

Le filtre declaredScopeFilter conserve les règles non auto ou les règles auto sous un domaine/réseau déclaré de la même tâche. Une société/ICP/mot-clé ne joue pas le rôle de racine pour ce filtre. Les règles de type mot-clé ne figurent pas dans toutes les jointures de couverture ; une règle enregistrée n'entraîne pas mécaniquement des cibles. Le backlog contextuel est construit avec le même CTE cible/tested que la couverture héritée ; cette cohérence locale ne permet pas de substituer la population de list_assets ou l'arbre des findings. Si le dénominateur est nul le pourcentage est absent, pas arbitrairement 0 ou 100 %. Les proportions sont des références indicatives. La désactivation de couverture modifie la disponibilité de certaines commandes et projections ; elle ne supprime pas automatiquement les données ni tous les chemins de lecture.

Le graphe de couverture utilise cette même population cible mais peut ajouter des parents société/racine réels ou synthétiques, qui ne s’ajoutent pas au dénominateur. Les arêtes de cette projection sont orientées enfant→parent ; un endpoint privilégie un service de même hôte et port, puis de même hôte avant d’autres représentations, suivant la priorité calculée. Les clés des nœuds de liaison ne sont pas toutes des IDs d’assets. L’oracle volumétrique vérifie unicité, compte d’actifs, présence de parents et extrémités d’arêtes ; il ne mesure pas de temps d’exécution. La fixture multi-source attend trois actifs, deux tested et un backlog, en excluant le grand-parent. Un taux peut changer sans nouveau travail local, et une classe du ledger évoluer sans changement de ce taux : publier grain, fenêtre, provenance et version de scope si l’on veut une comparaison. Appuis `05-B-C-DG06-01/04`, `05-B-A-OA-04/08`, `05-B-C-DG11-02`.

Pour éviter une fausse monotonie de la mesure : un actif correspondant seulement à une règle auto non déclarée peut appartenir au résultat de `list_assets` mais pas au dénominateur ; à l'inverse, un actif ancré à un fact hors scope peut appartenir à la cible contextuelle de couverture et ne pas ressortir via `list_assets`. Le premier cas est particulièrement visible si un ajout manuel en conflit laisse la source auto inchangée (§3.2). L’appartenance `task_ids` alimente encore une quatrième mesure, les comptes par type du rapport de tâche (§7.1), qui ne doivent être substitués ni à S(T) ni au ledger. La jointure contextuelle est un résultat vivant, pas une photographie historisée : un changement de société, de sources ou de scope peut modifier le taux à travail local constant. Appuis `05-B-P2-K-ASSET-01/04`, R01/R02 et `05-B-P2-K-VIEW-01`.

### 5.2 Registre déclaratif : cycle d'écriture et lecture

L'unité d'état courant est la clé unique `(task_id, surface, risk_area)` ; la classe est normalisée, la surface et les textes sont nettoyés et bornés. Les résultats admissibles sont reported, no_issue_found, ruled_out, not_applicable, needs_follow_up. `RecordCoverage` verrouille la ligne tâche avant le contrôle du nombre courant de clés, accepte une mise à jour à plafond atteint (2000 clés) et refuse une nouvelle clé au-delà. Il écrit l'historique et l'upsert courant dans la même transaction. Le worker et l'intent sont fournis par le contexte hôte dans le tool. La référence intent n'est pas une FK forte dans ce DDL ; l'intégrité de la chaîne de provenance dépend du writer.

Les plafonds du store sont exprimés en runes : surface 200, classe 64, preuve 500, motif 500. La normalisation rabat les espaces et contrôles sur une ligne et la classe en minuscules. Le plafond de 2 000 clés ne borne pas l’historique ; une réécriture de clé existante reste permise. Le contrôle de désactivation coverage est celui du ToolSet ; le writer SQL ne relit pas nécessairement ce flag dans la transaction. L’absence de clé historique ou l’impossibilité de construire une vue doit être rendue comme non évaluée, non comme absence certaine de travail. Appui `05-B-C-DG06-02/03` ; OA-07.

Le ledger accepte l'absence de justificatif pour un résultat négatif et l'absence de raison pour ruled_out/not_applicable : il expose ces lacunes plutôt que d'inventer une preuve. Les classes obligatoires proviennent des vulnclass distinctes des goals locaux, indépendamment de l'état de leurs résultats. Une classe obligatoire sans entrée est unexamined. Les gaps proviennent également des needs_follow_up, des no_issue_found sans evidence et des ruled_out/not_applicable sans reason. Les compteurs de findings par classe sont chargés séparément ; l'absence de finding n'établit jamais la couverture d'une classe. Le calcul de complétude est une classification de fin de run : budget, timeout (y compris done après deadline selon la formule), failed, paused ou running n'ont pas la même signification que done normal. Même done normal peut conserver des gaps. Il n'existe pas de commit conjoint de toutes les lectures utilisées pour construire le ledger.

Le tool record_coverage est retiré si coverage est désactivée et refuse encore dans son handler. Pour les déclarations soumises à la garde de découverte, l'artefact structuré est vérifié sur ses champs requis ; il peut créer un fact avant le commit du ledger. La structure complète n'atteste pas que l'activité décrite a eu lieu. Une erreur du writer après le fact peut laisser un fait sans entrée du ledger. Le planner reçoit une ligne compacte (compteurs, jusqu'à trois gaps en ronde normale) et une liste bornée au wrap-up (25 avec nombre restant) ; les contenus déclaratifs sont encadrés comme données. En ronde normale, l'absence de ligne courante ou une erreur de lecture peut masquer la projection ; à la clôture les gaps sont montrés sans interdire automatiquement prove_goal. La couverture n'est pas une preuve d'objectif.

**Proposition ATROX :** expliciter des univers et versions de population, distinguer exposition, observation, attestation et vérification, tracer la provenance de chaque déclaration et des révisions de scope. Distinguer une lacune de mesure d'une non-exécution avérée, séparer mesure du travail et qualité de conclusion. Prévoir une projection d'erreur/ND plutôt que transformer une impossibilité de lecture en zéro.

Appuis : `05-A-K0018`, `0020`, `0027–0031`, `0068`, `0074–0076`, `0080`, `0109`, `0113–0115`, `0120`, `0166–0167`, `0193`, `0199`, `0229–0230`, `0245`, `05-C-K0007`.

**Défaut de lecture du flag de mesure.** `coverageOn` utilise on par défaut en l’absence de store ; une erreur de lecture est journalisée et laisse la couverture activée, contrairement à un false effectivement lu. Les adaptateurs de rôle retirent les outils spécialisés dans le second cas et le chemin d’auto-scope concerné est désactivé ; RecordCoverage ne reproduit pas ce contrôle dans son propre writer. Une politique de mesure n'est pas une garde réseau. En cas d’artefact de découverte écrit avant le ledger, relire les deux objets : le fait peut subsister si le second commit échoue. Le store valide l’outcome mais ne rejette pas systématiquement une absence de raison/preuve qui deviendra un gap. Le plafond courant et la complétude restent des propriétés de la projection. Appui `05-B-P2-K-COVER-01`, O11–O12 ; `agent/coverage.go` 9–22, `agent/coverage_ledger.go` 23–69, `db/coverage_ledger.go` 149–187.

## 6. Preuves, sessions et persistance

### 6.1 Finding, triage, rapport et retest (DG-07)

[Contrats · Constats et provenance des preuves](#117-dg-07--constats-preuves-et-traffic) · [Assertions de tests](#127-dg-07--constats-preuves-et-traffic)

La création coordonnée d'un constat valide la correspondance task/exploration et l'intent local, écrit un nœud finding de priorité 9 et ses ancres, la relation yields si applicable, la ligne autonome `findings`, puis ses bindings dans une transaction. Les références d'actifs sont aussi conservées en JSON dans le finding. Une notification peut être enregistrée dans la transaction via un savepoint ; une défaillance de notification est isolée et ne garantit pas l'absence de notification perdue. Un finding sans Traffic peut exister et rester affiché. L'ID de ligne autonome, l'ID de nœud et l'ID de binding sont des espaces différents, avec des conversions explicites dans les DTO. Le triage consultatif et les empreintes de rapprochement proposent des candidats selon des champs et populations bornés (y compris sources directes et actifs communs) ; ils n'imposent pas une unicité de constat universelle. La déduplication consultative, la validation de qualité et le contrôle de version sont distincts.

Les FK de la ligne autonome vers tâche et nœud sont nullables et SET NULL en cas de disparition ; `node_id` n’est pas unique dans le DDL lu. La correspondance 1–1 usuelle est une propriété du producteur normal, non une contrainte globale. Les recherches qui supposent cette cardinalité doivent distinguer nœud absent, ligne autonome absente et erreur. L’index JSON d’asset_ids n’a pas la même intégrité que la table d’ancres. Appui `05-B-C-DG07-01`.

| Dimension | Écriture / autorité | Consommateur / invariant |
|---|---|---|
| Triage humain | statut de findings, miroir payload node ; writer notifiant et voie basse | Réouverture ciblée des goals, notification ; no-op notifiant sans événement |
| Vérification | `verification_status`, POE 0–4, note | Évaluateur et retest ; ne modifie pas triage/rapport/version de preuve dans le setter |
| Rapport | report Markdown et version de preuve utilisée | Reporter, export, UI ; stale si rapport non vide et versions différentes |
| Étape de rapport | report_state | Workflow de rapport ; ne constitue pas un verdict humain |
| Ensemble de preuves | evidence_version | Binding ajout, modification, retrait, réordonnancement |
| Retest | dossier propre et conversation | Verdict scellé, historique, effets conditionnels sur finding |

Le setter de triage transactionnel écrit ligne autonome et miroir du nœud, traite les goals invalidés, puis peut émettre l'événement. Les variantes bulk retournent un résultat par ID, les absents ne font pas échouer les autres, une erreur SQL annule le lot. Des setters génériques (nom, sévérité, classe, report_state simple) font une mise à jour de la ligne puis un miroir best effort ; le report_state bulk possède une autre frontière transactionnelle. Le passage B `05-B-P2-K-FIND-06` décrivant le verrou et la vérification de no-op pour report_state vaut pour `setFindingReportStateTx` appelé par `SetFindingReportStates`, non pour le setter simple. Le handler patchFinding appelle ce dernier séparément. Il ne faut pas attribuer à tous les patchs la garantie du writer de triage. La suppression de finding retire la ligne et son nœud associé en transaction ; les liaisons et arêtes sont soumises aux cascades du schéma. La suppression spécialisée ne rappelle pas la réouverture de goal dans le passage lu ; les routes et triggers non examinés ne sont pas qualifiés. Voir matrice ci-dessous. Le verdict machine accepte verified/unverified/blocked/not_assessed/false_positive, mais n'est pas synonyme de triage ni du proof gate.

**Mutations et invalidation : matrice de garanties.** Les axes de fraîcheur du rapport, de statut de vérification, d’admission ou maintien du but, et de triage ne sont pas interchangeables.

| Mutation / événement | Écritures et contrôles observés | Invalidation / réadmission |
|---|---|---|
| Patch HTTP multi-champs | Triage, report_state, sévérité, nom, classe sont traités dans cet ordre. Chaque validation/commit est local au champ ; nom/classe trim, relecture finale séparée. | Un refus 400 sur sévérité peut survenir après commit du triage ; erreur de réponse ≠ absence d’effet. |
| Triage invalidant | Writer bas niveau ou notifiant : ligne + miroir, réouverture conditionnelle dans la transaction. | Garde sur alternatives plus faible que prove_goal ; conserve preuves historiques, bump goal. |
| Triage redevenu admissible | Mutation du statut et miroir ; notification conditionnelle. | Pas de re-clôture symétrique observée ; nouvelle preuve/décision nécessaire pour le chemin outillé. |
| Nom, sévérité, classe, report_state simple | Ligne autonome puis miroir best effort ; voie batch report_state transactionnelle séparée. | Pas de réévaluation systématique du goal ni de la preuve dans ces setters. |
| Binding ajout / édition / retrait / ordre | Verrou evidence + version, incrément selon succès du writer ; réordonnancement permutation exacte. | Rapport non vide devient stale si versions diffèrent ; aucun appel de réouverture ou de reset machine observé dans EditFindingTraffic. |
| Suppression finding | Verrou evidence/finding, suppression autonome puis node ; FK cascades sur retests/bindings/arêtes. | Le passage DeleteFinding ne rappelle pas reopenGoalsProvedByNodeTx. Possibilité logique de goal met sans arête en l’absence d’autre garde ; non reproduite. |
| Édition de goal ou changement de scope | Mutation locale du goal ou retarget (§4.6). | Pas de revalidation universelle de la preuve préexistante. |
| Retest | Staging puis scellement du verdict sous verrous ; transitions conditionnelles propres. | Promotion de vérification et triage fixed selon le résultat scellé ; ne valide pas rétrospectivement tous les goals. |

Le writer de rapport compare la version attendue lorsque fournie ; sans version, il associe 0 si evidence_version=0, sinon −1 (rapport stale). L’évaluation puis l’écriture du statut machine sont distinctes du commit versionné du texte : une preuve peut évoluer entre les étapes. Il n’existe pas ici de reçu transactionnel commun couvrant texte, verdict, contexte et appuis. Les voies de suppression d’un lot par tâche et d’archive ont encore une autre frontière. Pour la conception d’ATROX, un service d’attestation versionnée avec invalidation explicite par type d’événement est une proposition ; la politique (historique, validité courante, relecture ou retrait) doit être décidée, et non déduite d’un seul compteur. Appuis `05-D-K0005`, `05-D-K0006`, `05-D-K0007`, `05-D-K0008`, M-R-CTR-24/25/36 et Q-RB-R-A-X-23/24.

Le suivi opérateur depuis un finding dans sa tâche d'origine est un intent ordinaire avec lignée et audit écrits ensemble ; le serveur tente ensuite l'admission, et une erreur déclenche une compensation best effort. Le retest, à l'inverse, crée un dossier et une conversation dédiée, avec snapshot initial du finding, des actifs et des contraintes, plus activité initiale, sous verrou de finding. L'index unique partiel des retests actifs et le verrou empêchent la création simultanée de plusieurs dossiers actifs. Un dossier déjà actif est renvoyé sans nouvelle exécution. Le contexte de garde est repris comme option, les pins ne sont pas copiés. Le résultat est écrit par l'identité de conversation et non par un ID de finding fourni arbitrairement. Le writer accepte un verdict reproduced/fixed/inconclusive, des textes non vides et bornés ; un rejeu identique est accepté, un autre verdict ne remplace pas celui déjà staged. Le passage pending→running est conditionnel.

```mermaid
stateDiagram-v2
    [*] --> pending: dossier et conversation
    pending --> running: start CAS
    running --> running: verdict staged
    pending --> failed: erreur de chargement
    running --> failed: erreur / absence verdict a la fin
    running --> stopped: interruption
    pending --> stopped: redemarrage
    running --> completed: scellement avec verdict
```

Le scellement verrouille finding puis dossier. Cancellation/échec prévaut sur un verdict staged ; completed sans verdict devient failed. Les replays terminaux n'écrasent pas une décision humaine ultérieure. Un completed reproduced/fixed peut promouvoir la vérification depuis unverified/not_assessed/blocked ; un verified conserve son POE et sa note. Seul fixed terminé modifie aussi le triage vers fixed via le writer notifiant dans la transaction. Un inconclusive/failed/stopped ne dégrade pas automatiquement la vérification. La synchronisation de leçons est un effet transactionnel du chemin lu, mais le mécanisme de capitalisation appartient à 07/08. La preuve du retest reste une déclaration de dossier ; sa sémantique indépendante n'est pas validée par la seule fixture. Les tests de concurrence, scellement et promotion bornent ces garanties à leurs scénarios. Après redémarrage, les pending/running sont arrêtés plutôt que considérés comme terminés avec succès.

**Déduplication et retrait d’un support de capitalisation.** L’empreinte consultative requiert classe, actif ou hôte et partie affectée ; l’absence d’une dimension rend la signature indéterminée. Les IDs d’actifs sont normalisés en ensemble, les chemins/paramètres réduits en représentation. Le pool local et sources directes peut s’étendre aux findings de tâches distinctes partageant un ID d’actif ; ordre et limite rendent ce pool borné, avec provenance externe. Les états écartés ne sont pas des candidats éligibles. Un match peut réutiliser un finding existant ; un échec de lecture peut laisser l'écriture ordinaire se poursuivre. Ce mécanisme de qualité ne constitue ni une contrainte unique SQL ni une résolution sémantique infaillible. Appui `05-B-P2-K-FIND-05`.

L'historique du retest et le support d’une leçon sont des identités distinctes : le commit de retest completed appelle la synchronisation des leçons ; seules certaines transitions promouvant la vérification changent le verdict machine, pas le niveau POE. Les migrations 0012/0013 font du support actif une unicité partielle par leçon/source, avec ID propre et withdrawn_at nullable. Le retrait date l’appui, la projection retire une leçon si plus aucun appui actif ne subsiste ; une reconfirmation peut écrire une nouvelle ligne active sans effacer l’ancienne. La requête de retrait des preuves de retest joint les dossiers à leur finding. L'éligibilité des leçons lues dépend aussi de société/catégorie. La disparition physique de retests au passage à froid ne démontre pas à elle seule une réconciliation intégrale de toutes les leçons. Le contenu, la politique de capitalisation et la rétention globale restent chez 07/08. Appuis `05-B-P2-K-META-01`, `FIND-02`, O14/O23 ; `db/lessons.go` 311–424 ; `db/finding_retests.go` 188–300.

### 6.2 Modèle Traffic, identité et preuve durable (DG-07/DG-09)

La capture est un support distinct (SQLite, métadonnées et corps inline/blob, compatibilité historique fichiers HTTP). Un ID d'échange désigne une capture ; le snapshot est une copie de métadonnées et références de corps ; le binding associe un snapshot à un finding avec rôle, note et ordre ; le fichier de corps est adressé par SHA-256. Le snapshot SHA-256 est calculé sur une sérialisation JSON normalisée, sans ID, date de création locale et annotations de rewrite ; source traffic ID, date de capture et métadonnées de contenu restent inclus. Les en-têtes sont nettoyés en UTF-8 et scellés dans la DB après calcul sur leur forme claire. Le flag de réécriture et ses IDs de règles ne font pas partie de l'identité ; la présence d'une empreinte ne qualifie ni l'origine ni la causalité du contenu.

```mermaid
sequenceDiagram
    participant W as Writer / API
    participant E as Evidence
    participant PG as PostgreSQL
    participant T as Traffic
    participant FS as Store blobs
    W->>E: record / bind
    E->>PG: transaction evidence et verrou tache/finding
    E->>T: lecture stable des references
    T-->>E: metadonnees et lecteurs
    E->>FS: staging, hash et taille, sync, rename
    E->>PG: snapshot et binding, versions, finding si creation
    alt commit reussi
        PG-->>W: resultat et identites
    else erreur de preparation ou SQL
        PG-->>W: rollback des objets SQL
        Note over FS: residus possibles, GC differe
    end
```

La lecture du lot de références tient le verrou écrivain Traffic ; les corps sont lus intégralement, avec contrôle d'annulation entre items. Les longueurs et hash attendus sont vérifiés par le store Evidence ; les fichiers temporaires sont synchronisés, fermés, renommés, puis le répertoire est synchronisé. Une copie préexistante est vérifiée et sa grâce rafraîchie. Les annotations de réécriture sont récupérées après libération du verrou de lecture Traffic ; elles constituent une provenance additionnelle, non une nouvelle capture. Un échec de copie ou de métadonnées SQL ne laisse pas un finding partiel dans la transaction de création ; des blobs orphelins peuvent subsister jusqu'à leur collecte. Le verrou evidence est transactionnel consultatif, **exclusif** (`pg_advisory_xact_lock`) et commun aux chemins coordonnés ; il ne rend pas les systèmes de fichiers et SQLite participants au commit PostgreSQL.

Le verrou de tâche commun avec l'archivage refuse les mutations d'evidence sur tâche supprimée ou archive dans un état autre que failed. Pour un binding existant, le verrou de finding vérifie éventuellement la version attendue ; le couple finding/snapshot est unique, la répétition ne crée pas de nouveau binding et ne fait avancer la version que si au moins un lien a été ajouté dans le lot. Les opérations d'édition/retrait/ordre utilisent la version attendue ; le réordonnancement doit fournir une permutation exacte des IDs. Une édition acceptée peut incrémenter même sans changement sémantique. Le rapport est marqué périmé par comparaison des versions ; un rapport sans version associée utilise le traitement historique explicite, pas une requalification automatique des preuves.

### 6.3 Admissibilité de la preuve et lecture des corps

La validation d'un finding pour un goal n'est pas le simple contrôle d'un hash de snapshot. Le store résout le finding par Node ID, exige au moins un binding et des assets porteurs d'hôtes, normalise les hôtes des domaines, IP, bound domains et URL. Les root domains acceptent leurs sous-domaines selon la correspondance suffixée avec séparation de label. Au moins un échange lié doit encore exister dans la capture vérifiée et correspondre à un hôte. L'absence de checker ou une erreur de lookup échoue fermé. Le contrôle ne relit pas nécessairement les octets du corps, ne démontre pas la correspondance sémantique au risque et n'impose pas une attestation cryptographique de la source. Une preuve conservée peut rester lisible après disparition de la capture, mais ne plus satisfaire cette voie de preuve de goal. Les prédicats de vérification machine et de maintien de goal sont encore différents (§4.5).

**Autre prédicat : évaluation du rapport.** La voie décrite par B demande une liaison de rôle proof ou verification, POE déclaré ≥3 et au moins une citation suffisamment longue (huit runes normalisées) retrouvée dans les corps de réponse, lecture bornée à 4 Mio par corps. Le store valide l’intervalle POE 0–4. Une insuffisance démontrée et une impossibilité d’évaluation (lecture défaillante, contenu non textuel ou tronqué) donnent respectivement des statuts unverified ou not_assessed selon le cas. La présence textuelle n’établit pas le sens du constat. Ce prédicat n’est pas celui de l’admission de but, qui exige une capture encore accessible et une correspondance d’hôte ; le maintien après triage suit un troisième prédicat. Appuis `05-B-C-DG07-05`, `05-B-A-OA-10`, `05-A-K0235`.

L'export recharge bindings, versions et rapport sous le verrou evidence et, si demandé, réalise des copies privées des blobs plutôt que des liens vers la capture. Il ne recharge pas tous les champs du finding dans une vue transactionnelle universelle. Pour ne pas maintenir un verrou global pendant un téléchargement lent, le chemin Binding résout les métadonnées sous verrou puis OpenBody vérifie longueur/hash et ouvre le fichier sans conserver ce verrou. La grâce de GC et les fichiers déjà ouverts limitent les courses ; une garantie absolue de disponibilité après résolution n'est pas déduite. La GC marque les snapshots non référencés, les supprime après 24 h et collecte les blobs sans référence assez anciens, ainsi que le staging. La restauration installe les corps sous verrou evidence pendant le callback de restauration des métadonnées, refuse un snapshot dont l'ID ne correspond plus, et ne doit pas réacquérir le même verrou dans le callback. Un effacement fichier reste un effet externe à SQL. Les sondes légères sur Traffic (recherche bornée de réponses) n'ont pas les mêmes garanties que la copie de preuve complète.

**Le raccordement réel du checker.** `server.evidenceStore()` construit le store avec PostgreSQL, le pointeur Traffic du Manager et le répertoire de preuves. La construction des agents de tâche l’injecte dans Worker, Planner et MainAgent. Le Planner construit le ToolSet et, si le recorder implémente TrafficCaptureChecker, lui transmet TrafficExists ; la méthode délègue à ExchangeExists dont la requête SQLite ne teste que l'ID d'échange. Un store absent ou une erreur est refusé pour l’admission du finding comme preuve. Les gardes HTTP/agent de contexte finding contrôlent la ligne visée, et la correspondance d’hôte complète le proof gate, mais ni l’une ni l’autre ne crée une appartenance exclusive de l’échange à une tâche. Un snapshot durable dont la capture live a disparu peut rester exportable et ne plus être admissible par ce chemin. Appuis `05-B-P2-K-FIND-01`, R03 ; `server/finding_traffic.go` 16–24 ; `server/task_llm.go` 797–840 ; `agent/planner.go` 584–594 ; `evidence/store.go` 202–210 ; `traffic/evidence.go` 32–47.

**Export et GC : portée exacte.** StageFindingsExport relit bindings, versions et rapport et copie si demandé les corps dans un staging privé sous la transaction utilisant le verrou evidence commun **exclusif**, non un verrou en mode partagé. La sélection des lignes et de certains champs de findings a lieu en amont ; le rendu n'est pas une image unique de toute la table. Le ZIP contient un document par finding (noms déconflictés), les manifestes des bindings et les corps assemblés avec en-têtes ainsi que les corps bruts. La copie privée n'est plus soumise à la GC de l'original. Les snapshots devenus sans lien sont datés, puis élagués après grâce de 24 h si toujours sans lien ; le sweep protège les empreintes référencées et les fichiers récents. Les opérations disque ne sont pas rollbackées avec SQL ; une erreur après effet fichier ne restaure pas magiquement les octets. L’invariant ne vaut que pour les chemins respectant le verrou commun. Appuis `05-B-P2-K-FIND-03`, `05-E-K0005`, O16/O22 ; `db/finding_traffic.go` 25–42, `evidence/store.go` 347–449, `server/finding_traffic_export.go` 18–92.

### 6.4 Sessions et raccordement Norma (DG-10)

[Contrats · Raccordement des sessions et des interfaces](#1110-dg-10--interfaces-runtime-et-composants) · [Assertions de tests](#1210-dg-10--interfaces-runtime-et-composants)

ARTEX monte les outils de domaine dans les ToolSets de ses rôles. Norma fournit l'identité de session, le dispatch du registre et des hooks, les résultats structurés, la boucle du modèle, la persistance du transcript et la compaction conversationnelle. Le manifeste ARTEX déclare la substitution du module Norma vers BaaRai v0.4.12 ; la référence F est le pin retenu. La résolution Git du tag annoté BaaRai/Norma `v0.4.12` (objet `3211ccc39b107c515c5e63757ccf71dad0b3d385`) confirme sa cible `6f8b270a424f028cd4657b6a91dd92277b13163b` (`05-E-K0004`). Aucun build n'a été exécuté pour qualifier le graphe de dépendances effectif. Les autres variantes de Norma n'apportent pas automatiquement leurs garanties au pin F.

L'Engine prépare le contexte, l'identité task/exploration/intent et les services de l'hôte ; le Planner construit un ToolSet local, les outils disponibles (filtre coverage notamment), le recorder de findings, le checker Traffic et les hooks. Il compose le contexte de situation, les objectifs, les contraintes, les triggers, les todos et le ledger avant de transmettre les options à Norma. La session SDK appelle les handlers ; une réponse de type erreur métier et une erreur de transport/dispatch ne sont pas la même chose. La classification read-only d'un outil n'est pas une preuve d'absence de tous les effets, ni une règle d'autorisation. Les schémas annoncés et compatibilités réelles du handler peuvent diverger. Le SDK ne crée pas les tables métier de DOUBLE_GRAPH et ne peut pas inférer les invariants d'une mutation simplement parce qu'il valide du JSON.

**Raccordement des événements au domaine.** L’adaptateur `captureRunSession` itère les événements de la session Norma. Pour un tool_use il conserve ID, nom, entrée et crée une activité hôte ; pour tool_result il reprend l’ID corrélant l’entrée et la sortie, le nom depuis un dictionnaire local, le texte et is_error. Il regroupe les deltas text/thinking, distingue les événements d’usage et le terminal cumulatif ; si le tampon de texte est identique au résultat final, le texte doublon est retiré. Le callback emit est optionnel, une partie des activités alimente aussi le traceur d’audit. L’autorité d’écriture, de persistence et de gestion de la file appartient à l’hôte. L’activité corrélée peut ensuite servir à la corroboration d’un fact local (§4.5). Un ID tool_use n’est ni une clé d’actif ni une attestation cryptographique ; l’existence d’un événement SDK ou d’un transcript ne suffit pas pour conclure à un commit métier. Le wrapper raw délègue sa validation au handler sans supprimer ses autres gardes. Les études SDK/04 conservent l’autorité sur dispatch, provider, session et politiques. Appuis `05-D-K0010`, `05-B-C-DG10-01`, `05-B-C-DG05-02`, historique table:05 et M-R-CTR-35.

Le transcript persiste les échanges modèle sous une identité de session stable ; l'activité de tâche est un journal/projection hôte. La reprise délègue à Norma la lecture et la réparation de l'historique selon les formats acceptés. Une erreur de lecture est propagée ; un transcript absent peut représenter un historique vide, distinct d'une corruption avérée. La reprise ne rejoue pas nécessairement les callbacks ni ne reconstitue un état d'autorisation, une opération externe ou une preuve. NOA et la compaction du transcript réduisent le contexte de conversation ; ils ne sont pas le compactor de graphe (§7.2). Les études 03/04 restent propriétaires de la boucle, du catalogue, des options et de la filiation des versions ; 05 décrit la liaison à l'état métier.

Appuis : `05-A-K0032–0037`, `0052–0058`, `0077–0079`, `0093–0096`, `0107–0108`, `0116–0119`, `0129–0130`, `0173–0178`, `0192`, `0195–0197`, `0231–0237`, `0247`, `05-C-K0008–0010`, `05-C-A0003`.

**Validation effective, wrappers et migration du catalogue.** Dans Norma F, execOne résout le tool ou rend une erreur corrélée à l’ID, puis consulte l’interface optionnelle AcceptsRawInput. Si false/absente, ValidateInput vérifie la forme déclarée avant l’appel ; si true, le handler reçoit l’entrée brute. Le schéma reste annoncé dans les deux cas. Viennent les contrôles de permission et hooks, l’appel avec contexte de tâche et délai, la normalisation erreur→résultat, le cap de sortie et PostToolUse ; le résultat conserve ToolUseID et IsError. Ce contrat raw n’est pas une exemption des permissions ni du validateur de domaine. La fixture ARTEX O13 transmet le tool à travers décorateurs de catalogue, mesure et protection de panic : l’argument mal formé doit atteindre le diagnostic métier, et l’entrée legacy non annoncée doit rester recevable. Résultat dynamique NE.

Deux écritures de compatibilité sont distinctes des 19 migrations SQL : le refresh one-time vise seulement la ligne système builtin `record_fact`, remplace des descriptions de versions connues et garde les descriptions non reconnues (personnalisation possible). Le marqueur est tenté après réussite de l’UPDATE ou ligne hors périmètre, pas après échec de lecture/décodage/écriture ; l’erreur de sauvegarde du marqueur est ignorée. La réparation structurelle à chaque démarrage (`seedFactInputSchema`) compare le JSON précédent et n’actualise que si le schéma change, pour préserver les modifications concurrentes. Le refresh one-time, lui, utilise IS DISTINCT FROM des valeurs cibles mais pas ce CAS de la valeur précédente : ne pas généraliser sa protection. Le parseur métier conserve les formes legacy autorisées indépendamment du texte publié. Appuis `05-B-P2-K-SDK-01/02`, R08, O08/O13 ; Norma F `harness/tools.go` 15–48 et 88–125 ; ARTEX `server/fact_input_schema.go` 20–130. Le raccordement hôte est confirmé ; l’exécution réelle reste NE.

## 7. Stockage et exploitation

### 7.1 Briefs, overview, DTO et consommateurs (DG-08)

[Contrats · Briefs, digests et projections](#118-dg-08--briefs-digests-et-projections) · [Assertions de tests](#128-dg-08--briefs-digests-et-projections)

TaskBrief est une vue de coordination locale, pas une source de vérité : buts non met (lecture 50), intents open/running/paused (lecture 100), lease statuses sous condition de garde et identité de tâche, hypothèses ouvertes et capacités détenues/requises, cinq derniers facts ordinaires et findings. Les facts spécialisés sont exclus de la liste récente mais restent présents dans leurs sections. Les résumés sont tronqués à 160 ; les différentes lectures peuvent échouer séparément et donner des sections vides. L'enveloppe de données encadre les résumés dérivés ; elle ne constitue pas une attestation de provenance. Le précontrôle de lease sur nouvel intent mutating est une heuristique de texte/hôtes, ignore les leases stale et peut admettre une demande d'attente explicite. Il ne réserve pas de lease pour le futur worker et n'est pas la garde runtime.

Graph overview assemble des fenêtres de nœuds, de lignée, de compteurs, de digests, de facts/hypothèses/capacités, de backlog et de l'état de coordination. Les consommateurs API/UI combinent plusieurs instantanés ; la pagination, les éléments hérités annotés, les connecteurs synthétiques et la contraction modifient la présentation sans réécrire l'autorité. Le broadcast fusionne historique et événements live par identités d'activité ; les activités non persistées sont des notices distinctes. Les onglets assets/findings ont des mutations et relectures propres ; les actions optimistes de présentation ne garantissent pas le commit. Les viewers de preuve utilisent binding ID et version de la dernière lecture et doivent gérer conflit/rechargement. Le report de tâche est une projection, pas une vérification indépendante. L'overview ne doit pas convertir une erreur de lecture d'un sous-système en certitude d'absence.

L’endpoint graphe utilise des fenêtres par exploration locale et source directe (2 000 nodes, 5 000 edges par fenêtre), filtre les intents hérités non terminaux et, dans la projection héritée lue, les arêtes sur extrémités visibles. La pagination du dashboard est une autre vue locale et son curseur ne traverse pas les sources. Les lectures séparées ne forment pas nécessairement un snapshot commun. Les listes plates de GraphOverview omettent les membres froids déjà couverts ; les anciens IDs de digest restent consultables même au-delà de la fenêtre des corps exposés. L’arbre global des findings a un plafond de 3 000 nœuds exposés, agrégés avant réduction par feuilles ; la sélection de sous-arbre utilise une vue sans ce plafond. Ces limites de présentation ne bornent pas l’inventaire stocké.

Le rendu de qualité partagé par report et export distingue un lookup indisponible (map nil, unknown) d’une ligne autonome manquante (not assessed avec indication d’absence). Quand la ligne existe, il expose identités, POE, verification_status et nombre de preuves, y compris zéro ; les justifications non renseignées n’engendrent pas une rubrique vide. Le prédicat de fraîcheur partagé porte rapport non vide et inégalité de versions ; il n’évalue pas l’autorité de la preuve. Appuis `05-B-C-DG08-01/05`, `05-B-C-DG10-02`, `05-D-K0011`.

**Contrats des lecteurs et erreurs non symétriques.** Le rapport de tâche lit jusqu’à 1 000 nodes finding locaux, les comptes d’actifs rattachés par type, puis le ledger conditionnellement au flag, et la qualité des findings autonomes par node ID. Dans `getReport`, les erreurs de liste, de comptes et de ledger sont ignorées ; une erreur de lookup de qualité produit explicitement HTTP 500 avec possibilité de retry, tandis qu’une ligne autonome manquante est rendue comme non assessed. Les quatre lectures n’ont pas de snapshot commun. Une section de couverture absente, un compte vide et un lookup indisponible ne signifient donc pas zéro lacune. Le rapport peut borner ses champs et sa liste de gaps ; le warning de fraîcheur précède le texte obsolète, une seule fois dans les deux rendus testés. Un rapport local n’est ni la vue de couverture avec sources ni le listing global. Appuis `05-B-P2-K-VIEW-01`, R10, O20/O21 ; `server/server.go` 4683–4723.

**Agrégats et identités de rendu.** Les groupes de findings paginent les groupes, non le total des lignes ; l’intérieur d’un groupe se pagine via son listing. Une vue live peut ajouter un état de présentation. L’arbre par actif charge les ancêtres nécessaires ; chaque finding ne compte qu’une fois pour un ancêtre atteint par plusieurs actifs, et le bucket sans actif capte les lignes non résolues dans la population filtrée. On ne peut pas additionner naïvement les totaux de parents et enfants. La couverture UI groupe les enfants par catégorie, privilégie ceux tested et plie au-delà d’une fenêtre de 20, extensible de 20. Une clé de pliage est synthétique, ni asset_id, ni digest du raisonnement. Les DTO de tâche/nœud sérialisent leurs longs IDs en chaînes et exposent inherited/source_task_id ; la vue exploration ajoute l’ID de finding autonome si disponible. Le panneau de preuve adresse cet ID (pas node ID), le contexte de tâche et la version de jeu de preuves pour l’ordre des bindings. Sans ligne autonome, un finding legacy du graphe n’est pas administrable comme finding global. La fusion des pages/événements d’activité par seq persistant remplace les doublons, ordonne les valeurs et évite le double compte d’usage ; elle ne reconstitue pas une activité jamais écrite. Appuis `05-B-P2-K-VIEW-02/03`, R09, O24.

### 7.2 Compaction de graphe, digest et reconstruction (DG-08)

Le compactor de graphe conserve les nœuds sources. Un digest actif est un nœud dérivé, avec corps produit par LLM, IDs de membres et d'ancres, génération et signature ; les arêtes `covers` constituent l'autorité d'appartenance, le payload sert de cache de restauration. Superseder un digest retire ses relations covers et change son état, sans effacer les faits et intents. L'expansion est une lecture de membres et peut retourner des données de source annotées ; elle n'invente pas les preuves absentes.

**Algorithme de refroidissement.** Construire une adjacency des nœuds/arêtes existants, hors covers ; seuls les facts et intents peuvent être repliés. Marquer chaud tout intent open/running/paused, ses ancêtres (par parcours itératif) et ses enfants directs. Laisser froid structurellement le reste des kinds repliables. À chaque vraie ronde planner, incrémenter round_no, inscrire le stamp lors du premier passage froid, le supprimer à la réactivation et conserver les stamps existants. Un nœud est éligible s'il reste froid au moins R=6 rondes. La propriété dépend de l'état relu, pas du temps mural. Le parcours tolère cycles, mais cela ne valide pas la causalité du graphe. Les goals/findings/hints/begin/digests ne sont pas des membres repliables.

**Partitionnement.** Appliquer union-find aux nœuds éligibles reliés par une arête ; dans un second passage, regrouper les seuls composants singletons initiaux ayant un parent réel commun, sans rebrasser les composants déjà de taille ≥2. Retenir les groupes de taille K≥2. Les parents externes deviennent ancres contextuelles, pas membres. Trier IDs et blocs de manière déterministe. La signature SHA-256 porte les IDs triés et content_version de chaque membre et ancre ; la signature n'est pas un hash du corps généré ni de toute la topologie. La stabilité dépend des mises à jour effectives des versions et de la construction ordonnée du bloc.

**Orchestration.** Le planner appelle OnPlannerRound pendant une ronde effective ; la maintenance est synchrone, la compression peut se dérouler en arrière-plan avec mutex par exploration dans l'instance du compactor, cooldown 60 s et durée bornée à 5 minutes. Le seuil minor est 20 éligibles non couverts, major 8 digests actifs. Minor compresse les éligibles non couverts et garde les autres digests ; major reconstruit les groupes à partir des sources, réutilise les signatures inchangées, retire les digests périmés puis produit les nouveaux. La génération est 1 pour un nouveau groupe, ou max des générations chevauchantes +1 dans la voie major. Le compactor appelle le provider séparément de la boucle agentcore, avec session ID stable par exploration pour attribution et routage. Le prompt conserve IDs, résumés, relations, confiance/source/origine et ancres ; l'instruction de fidélité ne certifie pas la qualité du corps. Le provider peut échouer ou rendre un corps vide.

**Concurrence.** Après génération, le code relit le graphe et retire de la liste de membres ceux devenus chauds ; sous K il abandonne. La génération du corps et les versions utilisées pour la signature proviennent cependant de l'instantané antérieur ; le recheck ne recalcule pas toute la synthèse, ni ne verrouille la totalité du graphe jusqu'au commit. Un nœud réactivé peut donc encore être évoqué dans le corps d'un groupe réduit (inférence). La lecture nodes/edges et la lecture versions ne forment pas une vue SQL unique. L'exclusivité d'un membre couvert par un seul digest actif est une intention de la voie major (retrait d'abord), pas un invariant SQL universel ; une erreur de supersession est journalisée et la création peut continuer. CoveredMembers départage une couverture double en choisissant le plus petit ID de digest actif. Le retrait des covers et le remplacement bloc par bloc créent une fenêtre où une zone peut être sans digest ; cette fenêtre est différente d’une perte de nœuds. Le consommateur masque un membre seulement si encore froid selon la projection. Une perte de digest est une perte de commodité de lecture, pas nécessairement de la donnée source ; la migration de provenance peut invalider les digests dérivés.

La compaction de graphe, le résumé de contexte Norma, la mémoire NOA et l'extraction de leçons sont quatre mécanismes distincts. La sémantique du digest est propriétaire de 05 ; le cycle de mémoire et d'archives conversationnelles demeure 08, l'exécution et la configuration des providers 03/04.

Le compactor est monté sur l’instance de Planner par tâche (`agentsForTask`), avec le runtime de routage du Planner comme fournisseur de synthèse. Son verrou en mémoire est par exploration **dans cette instance** ; il ne constitue pas un verrou de génération durable dans toute la base. La ronde actualise les estampilles avant la synthèse, qui peut continuer hors ronde, avec relecture d’éligibilité. Une génération contrôlée en base sous clé d’exploration, compare-and-swap de signature/membres et invalidation avant publication serait une option ATROX pour réduire les courses entre instances, au prix d’un coût supplémentaire de coordination et de conservation. Aucune concurrence inter-instance effective ni fidélité sémantique globale n’a été démontrée. Appui `05-B-P2-K-VIEW-04` ; `server/task_llm.go` 797–840.

### 7.3 Migrations, transactions et récupération (DG-09)

[Contrats · Persistance et récupération](#119-dg-09--persistance-concurrence-archive-et-restauration) · [Assertions de tests](#129-dg-09--persistance-concurrence-archive-et-restauration)

Les deux graphes et le ledger résident dans PostgreSQL ; les captures, blobs, transcripts et archives sont des supports distincts. Les 19 migrations numérotées ont été étudiées dans A et ne sont pas relues artificiellement ici. Le moteur valide l'ordre, les identités et checksums SHA-256 des migrations déjà appliquées, refuse les anomalies et coordonne les migrations avec les opérations d'archive. Le bootstrap idempotent et certaines réparations du schéma persistent aussi des évolutions ; le journal des 19 fichiers ne représente donc pas chaque changement de structure. La réparation de provenance des faits legacy et invalidation des digests est importante : elle ne reconstruit pas les preuves manquantes ni ne confère une nouvelle autorité à un historique non corroboré. Voir fiches `05-A-K0132–0150` et `0082`, `0089`, `0128` ; le commentaire historique « 0016 » dans le chemin de restauration ne doit pas remplacer l'identité du fichier observé `0017_legacy_fact_capture_provenance.sql`.

Le PostgreSQL commun réduit le besoin de supports spécialisés pour les graphes et le ledger. Il entraîne des coûts de migration, d’exploitation et de coordination, que cette étude n’a pas mesurés.

| Opération | Commit / synchronisation réellement observés | Résidus / risque à distinguer |
|---|---|---|
| Création tâche + racine | transaction SQL locale | décomposition, credentials et lancement ultérieurs |
| Upsert d'actif | verrou mutation de scope, transaction réutilisée | effets dérivés best effort, lots partiels |
| Nœud + ancres | transaction SQL | Link ultérieur peut manquer |
| Claim / settlement | CAS et token | autres effets non fenced, reprise ≠ exactly once |
| Ledger | état courant + historique sous verrou tâche | fact de découverte préalable séparé |
| Finding + binding | transaction evidence ; fichiers d'abord | blobs orphelins, notification isolée |
| Triage + réouverture | transaction du writer spécialisé | alternatives plus faibles ; réadmission distincte |
| Digest | insertion digest/relations ; supersession séparée | fenêtre sans digest, corps potentiellement obsolète |
| Archive/restauration | commits SQL, fichier/journal/Traffic à phases | compensations, reprise partielle, données hors manifeste |

Les verrous de table assets/anchors pris pour les suppressions coordonnées bloquent mutations et phantoms pendant le calcul d'exclusivité. Les verrous de tâches et de findings protègent des écritures spécifiques ; ils ne forment pas un verrou universel de tout le domaine. Les oracles lus ne démontrent pas l'absence de deadlocks pour toutes les compositions possibles.

**Activité différée.** Le flush de l’outbox relit les payloads dans l’ordre des IDs ; la réinsertion de chaque activité et la suppression de sa ligne de file ont un commit commun. Après erreur remédiable, la voie augmente le compteur et retire l’entrée au cinquième échec de réinsertion ; un payload indécodable est supprimé. L’oracle séquentiel de deux flush attend une seule activité et file vide ; la lecture de file ne montre pas de claim partagé des lignes entre instances. On ne peut pas extrapoler à exactly-once concurrent ni à une conservation sans perte. Les compteurs et activités archivés demeurent des projections d’usage, non des attestations d’actions. Appuis `05-B-C-DG09-02`, `05-B-A-OA-14`, `05-A-K0083` ; Q05 de B reste une question de coordination des appelants.

**Outbox : ordre, atomicité locale et reprise.** La file de secours est indexée `(exploration_id,id)` sans FK parent. Elle conserve même Detail omis dans le JSON courant d'activité. Le flush charge les items par ordre ID, décode, puis insère l’activité et retire l’item dans une transaction par ligne. Après erreur d’insertion, rollback de cette transaction, mise à jour de la tentative et poursuite ; cinquième échec ou payload indécodable peut supprimer l’item, avec journalisation dans la voie d'épuisement. Les erreurs de requête/commit/gestion de la file peuvent interrompre le flush. Une ligne non rejouée ne bloque pas nécessairement les suivantes. La sélection du lot ne prend pas de claim/lock par item dans la voie lue et le DELETE ne contrôle pas RowsAffected ; deux flushers concurrents ayant déjà lu le même item pourraient chacun insérer, sous réserve d’une autre garde non étudiée. L’atomicité par ligne protège la reprise après crash de cette transaction, pas une propriété exactly-once entre processus. Le seq client ne résout pas ce problème (une double insertion peut avoir deux IDs). Ce risque est une inférence, non un incident observé. Appuis `05-B-P2-K-OBS-01`, R07, `05-E-K0003` ; `db/activity_outbox.go` 36–118. La file durable devrait, dans une conception ATROX, porter une clé idempotente, une politique explicite de poison messages et une preuve de reprise ; le choix reste ouvert.

**Lecture convergente des 19 migrations (pas de nouveau crédit).** Les descriptions A `05-A-K0132–0150` et B `05-B-P2-MIG-0001–0019` sont rapprochées par identité de migration ; les différences de qualification restent dans le registre. Les migrations 0003 (index ICP), 0006 (file sans FK), 0007 (stade de rapport), 0008 (provenance rewrite hors identité du snapshot), 0012/0013 (retrait daté et unicité partielle du support actif) et 0017 (réparation provenance et invalidation digest) changent ou éclairent directement le modèle et ses projections. Le défaut historique false de rewrite est une valeur de compatibilité, pas une revue dynamique ; l'import d'anciens findings injecte report_state=none et normalise les versions. Les migrations 0001/0002/0004/0009/0010 concernent journaux LLM, usage, télémétrie sans texte et index de résultats : leurs populations ne sont ni l’activité complète ni le ledger. 0005/0011 portent des configurations de rewrite globales (versions et cascade de configuration), non le contenu d’un snapshot ; 0014 concerne les profils, 0015/0016/0018/0019 les ponts, sélection de tâche et décisions de transport : ces identités sont distinctes du graphe. Les gains EXPLAIN commentés restent non reproduits. Les limites de rétention, secrets, transport et exécution restent aux études adjacentes. Le réparateur du catalogue `record_fact` est encore un autre protocole (§6.4).

### 7.4 Archivage, restauration, collisions et remapping

Le job d'archive est durable, distinct du statut de tâche. QueueTaskArchive verrouille la tâche vivante, refuse une tâche déjà en file ou non paused/non terminale, vérifie les dépendants vivants (exception lorsque le dépendant est lui-même en cours d'archivage), conserve les identités et le timeout restant. Le worker réclame une entrée FIFO par SELECT FOR UPDATE SKIP LOCKED puis active le job. Les branches queued→archiving→ready/failed, restore_queued→restoring→fin de restauration (ou restore_failed) et delete_queued→deleting→delete_failed ou suppression ont des préconditions distinctes. Après interruption, l'archivage actif devient failed (retry explicite), la restauration et la suppression actives reviennent en file. Le writer de failure ne dégrade pas un job qui a déjà quitté son état actif.

La séquence hôte coordonne quiescence, snapshot PostgreSQL en lecture repeatable-read, scellement des fichiers et copies de preuves, journal de staging, retrait des données chaudes et mise à jour du job. Les fichiers, SQLite Traffic et PostgreSQL ne forment pas une transaction ACID unique. Le journal de staging décrit les mouvements et permet de les compenser ou reprendre ; les points de commit SQL gouvernent la récupération. L'interruption avant commit ne doit pas être interprétée comme archive prête ; après commit une tentative de restauration de fichiers vers le mauvais état serait elle-même dangereuse pour l'intégrité. Les tests statiques associés aux interruptions, panics et retries qualifient les scénarios explicitement simulés, pas toute panne distribuée. Un archivage distant ajoute les responsabilités de transfert, confirmation et nettoyage à ce protocole.

Le snapshot SQL énumère explicitement les tables, dont tasks/explorations, nodes/edges/anchors, contraintes/activité, relations, liens d'actifs, profils, scope, findings, bindings/snapshots, certains usages et sessions latérales, règles/intercepts et actifs concernés. Les LLM records volumineux peuvent être streamés dans une représentation v2 avec compte de lignes contrôlé. L'archive conserve les identités sources, métadonnées et agrégats. **Coverage Ledger et son historique, retests et certains états annexes n'apparaissent pas dans la liste de tables du snapshot lu.** Le ledger reste lié au stub de tâche dans la base lors du retrait chaud observé ; ne pas confondre cette continuité dans la même instance avec la portabilité du manifeste. CompleteTaskArchive supprime les findings de la tâche : la FK finding_retests.finding_id ON DELETE CASCADE retire leurs dossiers de retest, dont la table est absente du manifeste lu. La restauration réinsère les findings et leurs bindings, pas les dossiers ainsi retirés. Les obligations exactes de conservation de tous les stores adjacents restent à qualifier en 10. Les agrégats d'archive ne remplacent pas les tables originales.

Le commit d'archive revérifie identité/state et absence de dépendant vivant ; verrouille assets/anchors pour l'exclusivité, retire les données de l'exploration et les associations, ne supprime les actifs candidats exclusifs que selon les prédicats (autre tâche vivante/anchor, affiliation dans la voie archive). Conserve les stubs tâche/exploration, marque les timestamps deleted/archived et enregistre le job ready, compteurs, format et SHA. La suppression ordinaire de tâche calcule aussi l'union des rattachements et ancres ; les conditions diffèrent de l'archivage (ne pas confondre la protection de l'actif affilié dans la voie archive et toutes les suppressions). Les populations hôtes destinées à l'effacement Traffic sont plus étroites que les hôtes consultables avec sources. Les effets externes du callback de préparation ne deviennent pas transactionnels parce qu'il est appelé dans une transaction SQL.

**Matrice de portabilité (distincte de la persistance dans la même instance).**

| Objet | Snapshot et restauration | Retrait chaud / suppression finale |
|---|---|---|
| Ledger courant et historique | Absents de la liste de tables ; pas d’import du paquet | Conservés par le stub task_id lors de l’archive ; suppression physique de la tâche les cascade tous deux. |
| Outbox d’activité | Absente du manifeste ; activity seule est exportée | Sans FK exploration ; pas de purge explicite dans les mutations SQL lues, survivance possible même après suppression du parent ; reprise/portabilité non certifiées. |
| Retest | Pas de table finding_retests dans le paquet lu ; pas de remapping de son identité | Les dossiers suivent la FK cascade du finding supprimé au commit d’archive. La conversation est un objet distinct et son éventuelle survie ne recrée pas le dossier. |
| Findings, snapshot et binding | Tables explicitement listées ; IDs, rôles, versions et appartenance au finding restauré contrôlés | Retrait de lignes/bindings, rétention des blobs par store ; l’identité de capture source reste distincte. |
| Assets globaux | Snapshot de l’union associations, ancres, refs JSON ; rapprochement par clé vivante/remapping | Seuls candidats exclusifs satisfaisant le prédicat de commit retirés ; affiliation et autres tâches vivantes protègent dans la voie archive. |
| Usage et agrégats | LLM records éventuellement streamés (compte contrôlé), agrégats de tâches archivées | Les totaux historiques ne recréent pas toutes les lignes et ne sont pas des preuves d’exécution. |

Le marqueur database_restored se situe après les écritures SQL de restauration. `CompleteTaskArchiveRestore` retire le job seulement si le stub n’est plus supprimé/archivé ; `DeleteTaskArchiveStub` vérifie le statut Deleting et les dépendants archivés avant de supprimer la tâche et l’exploration, dans une transaction. Révoquer les pins et régler les demandes de cible dans ce protocole ne constitue pas une attestation de fin de tout effet externe. Les preuves archivées exigent leur format et références : les versions anciennes manquantes sont normalisées, les captures de preuve sous format inférieur à 3 sont refusées dans la voie lue. Un hash de paquet et un marqueur SQL ne certifient pas la récupération de chacun des stores. Appuis `05-D-K0009`, `05-B-C-DG07-04`, `05-B-C-DG09-03`, M-R-CTR-10/36. Cette discontinuité de portabilité doit être explicitée dans 10 et les scénarios de reprise, sans inférer une perte observée lors d’une exécution non réalisée.

**Restauration.** Vérifier format/manifeste, métadonnées, compte streaming, identités du job et des stubs. Les objets globaux existants ne sont pas recréés aveuglément : catégorie, société, profils absents sont remplacés par des valeurs nulles et warnings selon la voie lue. Pour chaque asset historique, normaliser les anciennes URL comme le live store ; rechercher la clé naturelle, réutiliser l'ID existant et rattacher la tâche ; si l'ancien ID est occupé par une autre entité, allouer une nouvelle valeur et conserver le mapping. Une collision d'insert est résolue par nouvelle recherche de clé naturelle ou refus. Le remapping porte notamment les asset_id dans exploration_anchors/task_asset_links et les listes asset_ids des payloads de nœuds et findings. Les identités de nœuds originales sont restaurées dans l'exploration stub en ordre FK ; un conflit inattendu doit faire échouer la restauration au lieu de détourner un ID. Les arêtes et relations héritées sont restaurées selon disponibilité ; les réparations legacy sont appliquées avant visibilité. Les bindings et snapshots sont restaurés avec leurs contrôles d'identité et versions ; les corps sont installés avec la protection Evidence. Le marqueur database_restored constitue un jalon de reprise, pas l'affirmation que tout support externe est déjà réconcilié. Les collisions de tous les identifiants de stores annexes et les références cachées dans les champs libres ne sont pas automatiquement résolues par le mapping explicite des assets.

**Proposition ATROX :** modéliser un manifeste de portabilité qui déclare chaque support et table inclus/exclus, l'identité canonique et le mapping des références. Prévoir un protocole de saga documenté avec points de non-retour et compensations idempotentes, ainsi qu'une validation de restauration qui distingue intégrité du package, réconciliation des entités et fidélité métier. Le stockage définitif (PostgreSQL ou autre) reste à décider.

Appuis : `05-A-K0038–0043`, `0055`, `0080–0089`, `0098–0100`, `0110–0112`, `0121–0128`, `0132–0150`, `0179–0180`, `0188–0197`, `0208–0210`, `0238–0248`.

**Protocole froid et reprise : précision sur les autorités.** La version actuelle du package de tâche est 3, formats 1–3 recevables ; le format de Traffic embarqué a ses propres versions 1–2. L'enfilage admet une tâche pausée ou terminale non queued ; une source avec dépendant déjà archive_queued/archiving peut être mise en file, mais le commit SQL refuse toujours un dépendant encore vivant. L’ordre de traitement est donc déterminant, la disponibilité affichée n’est pas un reçu de finalisation. Après interruption, archiving devient archive_failed pour retry manuel, restoring/deleting retournent en file. Le snapshot SQL repeatable-read sélectionne les objets au grain exact du manifeste ; les snapshots de preuve sont sélectionnés par l’existence d’un binding vers un finding de la tâche. Les IDs candidats exclusifs sont présélectionnés puis recalculés sous verrous au commit : une affiliation société nouvellement présente ou une association/ancre vers une autre tâche vivante protège l’actif. Le nettoyage des hôtes Traffic part en revanche d’une sélection de snapshot et de son propre staging. Les nettoyages postcommit peuvent échouer avec avertissement alors que le package reste valide. La suppression définitive ordinaire (`DeleteTaskCascadePrepared`) utilise l’union task_ids/ancres, exclut les autres tâches vivantes, et ne reprend pas le prédicat `company_id IS NULL` du passage à froid ; elle peut faire préparer une suppression externe réversible sous verrous, dont le caller doit compenser les effets si SQL échoue. La suppression du stub froid suit encore une autre transaction, recontrôle les dépendants et révoque pins/solde les demandes avant suppression physique. Il n'existe pas une seule définition globale de « supprimable ».

**Import des captures et collision.** Le lecteur Traffic valide son manifeste, puis les hashes des blobs listés, installe les fichiers absents sous verrou écrivain, et ouvre ensuite la transaction SQLite. INSERT OR IGNORE par ID : un échange préexistant est conservé sans comparer son contenu ni réinstaller ses corps/références. Pour un échange inséré, corps, références et index FTS éventuel sont écrits ensemble ; v2 ajoute la provenance rewrite minimale sans recréer la règle ni ses phases. L’import est donc idempotent par ID, pas une vérification d’équivalence des octets de toute ligne déjà présente. L’import a lieu avant la restauration PostgreSQL ; une panne ultérieure peut laisser échanges/blobs présents alors que les findings restent absents. Le journal d’installation des fichiers distingue rollback avant commit et nettoyage après commit. Le jalon database_restored permet au retry de ne pas réinsérer les objets déjà committés. Les restaurations de preuves vérifient l’identité du snapshot et corps/hash/longueur sous le protocole evidence ; leurs métadonnées et les captures live restent distinctes. Les collisions de références globales et les sources/sociétés/profils disparus peuvent modifier le contexte, sans recréation arbitraire. Le remapping des actifs vise exactement ancres, task_asset_links, payload de nodes.asset_ids et findings.asset_ids ; les autres clés historiques ne sont pas automatiquement qualifiées. Les agrégats froids permettent les lectures combinées hot/cold (usage, profils, skills, tools, findings) sans restaurer la tâche ; les anciens formats peuvent être représentés de façon dégradée. Ces agrégats ne sont ni le ledger ni une preuve de réussite.

**Complément de portabilité : activité différée.** `activity` figure dans le snapshot mais `activity_outbox` n’y figure pas. La migration 0006 n’a pas de FK vers exploration ; les voies SQL de passage à froid et suppression finale lues ne la purgent pas explicitement. Les entrées pending peuvent donc rester sur la base de départ, même après retrait des lignes d’activité, et la suppression du parent ne les cascade pas. La portabilité de ces entrées dans le seul package n’est pas acquise ; leur purge ou rejeu effectif sur toutes les voies reste ND. Ne pas les assimiler au ledger, qui survit par sa FK de tâche tant que le stub subsiste, puis suit sa cascade lors de la suppression physique. Les retests, à l’inverse, suivent la cascade du finding à la mise à froid et sont absents du manifeste, tandis que le finding restauré peut porter une qualification issue de leur ancien verdict. Une note de vérification ne suffit pas à recréer le dossier retest. Ces distinctions justifient un inventaire explicite de portabilité et de rétention ATROX, sans choix définitif de saga ou de support.

Appuis : `05-B-P2-K-ARCH-01–05`, `FIND-02/04`, R04/R05/R06, `05-E-K0001`, O15–O19. `db/task_archives.go` 244–425 et 589–694 ; `db/task_archives_restore.go` 18–142, 161–308 et 752–811 ; `db/tasks.go` 592–713 ; `traffic/archive.go` 161–258 ; `server/task_archives.go` 154–438. Les cas de restauration multi-supports restent des clauses statiques, pas un test de reprise exécuté.

## 8. Points forts et limites

### 8.1 Garanties établies statiquement et limites de leur portée (DG-11)

| Oracle de test | Ce qui est demandé par les assertions | Ce qui reste non démontré |
|---|---|---|
| claim stale / course heartbeat-takeover | un seul gagnant, écritures stale rejetées et ligne inchangée ; reprise token nouveau | absence de tout effet externe d'un worker stale |
| coldgraph | ancêtres chauds, debounce 6, regroupement des singletons, signature sensible aux versions | cohérence de toute recompaction concurrente ; stabilité sémantique du LLM |
| evidence atomic failures | échec référence/corps/disque/DB ne laisse ni ligne finding ni node | absence de tout blob résiduel, atomicité entre les trois supports |
| concurrent bind | répétitions ne produisent qu'un binding et une version ; preuve déjà liée reste lisible | tous les interleavings d'édition/GC/export |
| retest verification | promotion conditionnelle, fixed, absence de dégradation après inconclusive/échec | véracité du verdict ou sécurité opérationnelle |
| goal reopen | triage invalidant rouvre, conserve proves et version ; alternatives, rollback | parité avec proof gate initial, réadmission de tâche |
| capability ledger | held sans référence non vérifié et refusé comme preuve ; shadow/strict ; projection | validation de la référence Traffic ou vérité de la capacité |
| migration et archive | oracles de checksums, interruptions et remapping sur fixtures | portabilité universelle, scénario complet de catastrophe |

Les fixtures PostgreSQL peuvent être ignorées en l'absence de la configuration requise. L4 décrit une assertion lue, ses préconditions et son périmètre, pas un succès de test. L5 est non évalué. Les points forts sont l'identité naturelle et les relations explicites, la séparation entre observations, constats et preuves, la provenance, la reprise, l'historisation des couvertures négatives et la compaction non destructive. Les principaux compromis sont la multiplicité de représentations compatibles, les écritures best effort, la force hétérogène des prédicats de preuve, les fenêtres de projection et la coordination interstores. Ces limites ne sont pas des incidents reproduits.

### 8.2 Réconciliation REC-05-06 et COV-006

| Famille REC-05-06 | Correspondance métier dans 05 | Disposition / limite |
|---|---|---|
| Identités d'actifs, scopes et backlog | §3 ; §5.1. Clé naturelle, association, scope, anchors et backlog séparés | Contrats 06 P2A-10129, B2-M05, clause-146/308, B4-C051 conservés à portée locale ; pas d'autorisation inférée |
| Lignée locale/directe/héritée | §4.1, §4.4 ; provenance de rattachement §3.2 | clause-146/322/A-13514, P2A-13514 : propriété et read-only local qualifiés ; globalité des helpers partielle |
| Faits/capacités/buts/hypothèses | §4.5, §6.3 | P2A-10170/10168/10167, clause-276, B4-C003 : asymétries initial/alternative précisées ; refus local ≠ validité universelle |
| Findings et Traffic | §6.1–6.3 | P2A-10131/10138/13514/13527 : identités, liaison et version distinctes, preuve de goal non sémantique |
| Ledger et dénominateurs | §5 | P2A-10169, B2-M45, clause-322, B4-C071 : unités de mesure distinctes ; aucune fermeture globale sur absence de finding |
| Digests et migration provenance | §7.2–7.3 | P2A-10136, B2-M12, clause-147, P2B-UNITE-A-A06-K170 : source non destructivement conservée, projection non authoritative, réparation n'invente pas la preuve |

Les six familles ont un rapprochement technique A/B explicite. Les 38 connaissances B ont une disposition individuelle ; la qualification des preuves historiques reste bornée aux unités et aux passages effectivement lus. COV-006 portait historiquement P/P/P/NE/NE ; A/B et les lectures D apportent des assertions L4 ciblées et des connaissances L3 partielles, sans transformer la ligne globale en C. Les populations A restent ouvertes (118 production, 112 tests, 19 migrations sous-ensemble). B a une autre population de candidats ARTEX (213), d’unités de lecture et d’oracles. Elles ne s’additionnent pas et ne couvrent pas exhaustivement tous les consommateurs, tests et chemins de défaillance. Ne pas agréger les crédits des études par addition : les mêmes sources peuvent apparaître sous plusieurs responsabilités. Le registre conserve les IDs REC, COV, les dispositions/transferts historiques identifiés et les limites.

### 8.3 Frontières des études et corrections à soumettre

| Document / propriétaire | Continuité à conserver / correction proposée (non effectuée) |
|---|---|
| ARCHITECTURE 01 | Graphe d'actifs global et attribution organisationnelle, non cloisonnement présumé ; remplacer le statut « suspendue jusqu'à R7 » seulement après validation 05 ; liens historiques de sections conservés. |
| COMPONENTS 02 | AX-GRAPH-EXP, AX-GRAPH-ASSETS, AX-FACTS, AX-GOALS, AX-LEDGER, AX-GRAPH-DIGEST, AX-EVIDENCE, AX-VERIFY, AX-RETEST, AX-TASK-OUTCOME ; Q-05/Q-17 : ajouter renvois vers les matrices de preuve et populations après décision ; ne pas requalifier toute la famille. |
| NORMA_SDK, INTEGRATION, DIFF 03 | Conserver la substitution déclarée F, les réserves de build et de replay ; distinguer la compaction du graphe des composants NOA et transcript. Pas d'extension de crédit SDK. |
| AGENT_ARCHITECTURE 04 | Rôles, admission, liveness et settlement restent propriétaires de 04 ; renvois sur claim, invalidation de but, retest et frontières de commit ; conserver les transferts 05 sans doubler les crédits. |
| TOOLS 06 | Ne pas rouvrir les fiches locales validées. Réconcilier la sémantique des objets (REC-05-06) et préciser que le flag de capacité ne vaut pas validation sémantique. Maintenir les ancres de clauses. |
| KNOWLEDGE_AND_SKILLS 07 | Référentiels versionnés et leçons distincts d'un fact local ; synchronisation des enseignements après triage/retest comme frontière, pas réouverture de 07. |
| MEMORY_AND_LESSONS 08 | Digests de graphe, compaction de transcript, NOA et leçons : quatre autorités distinctes ; production/réactivation des digests comprise dans 05, mémoire spécialisée en 08. |
| EXECUTION_AND_TRUST 09 | Affiliation/scope/association et capacité déclarée ne donnent pas droit d'agir ; approfondir guards, exécution et isolation dans 09. |
| OBSERVABILITY_LIFECYCLE 10 | Portabilité effective du ledger, retests, compensation, GC et effets interstores : approfondir la conservation et le lifecycle de tous les supports ; ne pas supprimer ces réserves. |
| BENCHMARKS 11 / RECOMMENDATIONS 12 | Couverture métier distincte de couverture du code et validité des findings ; propositions ATROX à arbitrer en synthèse, L5 reste NE. |
| AUDIT_COVERAGE / registres | Les dispositions et qualifications publiées figurent dans [AUDIT_COVERAGE](../../../synthesis/AUDIT_COVERAGE.md#rec-05-06). |

### 8.4 Dispositions individuelles et continuité des connaissances historiques

Le rapprochement de RESEARCH_TRANSFERS retient les 311 lignes dont le code de destination 05 est confirmé : deux Q de 02, une table de 03, 89 dispositions et 218 émissions de 04, une destination 06. Les 307 lignes propriétaires 04 ont été retrouvées dans le registre partitionné ; les origines PROVENANCE des dix A-CTR, de A-RULE-R3-T01-E01 et B-L078 ont aussi été retrouvées. La relation entre émission X-05 et ligne d’origine n’est pas une preuve d’une nouvelle connaissance. Les nouvelles lignes D du registre conservent l’identifiant d’origine, le repère propriétaire, les qualifications, les dispositions, le contrat 05 associé et ses limites. Les fichiers d’origine sont rapprochés par chemin et appuis de portée disponible ; l’unité de rapprochement n’est pas la totalité du fichier ni chaque assertion du propriétaire.

| Origine / identifiants | Contribution à conserver dans le canonique | Portée et disposition |
|---|---|---|
| COMPONENTS Q-05, AX-EVIDENCE / AX-VERIFY / AX-RETEST | §6 : ID de finding/node/binding, axes de qualité, versions et mutations, critères de preuve distincts | Précisions des writers, pas certification des preuves. |
| COMPONENTS Q-17, AX-GRAPH-EXP / AX-GRAPH-ASSETS / AX-FACTS / AX-GOALS / AX-LEDGER / AX-GRAPH-DIGEST / AX-TASK-OUTCOME | §3–5 et §7 : clés, provenance, contrôle de lignée, pluralité des populations, digests réversibles | Propriété de 05 à la portée des mécanismes ; connaissance/leçons 07/08 séparées. |
| NORMA_SDK_INTEGRATION table:05 | §6.4 et §7.2 : autorités hôte/SDK, capture d’événements, brief, digests, liveness | Les contrats SDK natifs gardent leur pin et leur propriétaire 03 ; pas de conclusion de build. |
| AGENT_ARCHITECTURE M-R-CTR-02/03/04/05 | §4 : création et délégation, buts et écritures séparées, admission/compensation, précontrôle lease | L’admission du handle et le bail SQL ne sont pas la preuve métier. |
| M-R-CTR-07/09/10 | §4.2/§7 : cadence Planner, contrôle de fin, pause/rerun et barrières d’archive | Pas de rollback des effets, ni quiescence distribuée. |
| M-R-CTR-24/25/36 | §6/§7.4 : triage consultatif, Reporter, retest, blobs et portabilité | Report/verdict/retest ont des états et oracles distincts. |
| M-R-CTR-28/34/35 | §4.5–4.6/§6.4/§7 : compactor, scope retarget, forme et provenance des facts | Autorités et limites de commit explicites, pas de réouverture des rôles/provider. |
| A-RULE-R3-T01-E01, K-A-STR-R3-002 | §3.1 : helpers et clés naturelles SQL non identiques | Règle de reclassement L1 préservée ; nouvelle lecture primaire ciblée. |
| B-L078, K-B-07, Q-RB-R-B-L078 | §4.2 : claim, renouvellement, fencing et effets externes | Oracles de ligne, pas fermeture du dénominateur des écrivains. |
| Q-R-RES et Q-RB-R-A-X | §4.5–4.6/§6 : deux commits du goal, no open ≠ tous met, prévalidation/delegation, version du Reporter, prédicats du Retester | Réserves conservées avec la qualification ND de leurs propriétés globales. |
| TOOLS DEST:05, REC-05-06 | §8.2 et contrats 06 locaux | Les clauses validées gardent leur portée ; les nouveaux liens ne constituent pas une requalification générale. |

La classification D donne **256 rapprochements au grain du contenu propriétaire et 55 dispositions de frontière**. Un rapprochement de fichier/contrat conserve le contenu identifié et son statut d’origine, mais ne garantit pas la vérification sémantique de toutes les preuves historiques sous-jacentes. Les frontières (autorisation, provider, budget, identity, transport, leçons) restent dans les études compétentes. Elles ne sont ni des omissions silencieuses ni une promotion des unités. Les 14 oracles D ciblés éclairent des limites précises ; les déclarations périphériques restent L2 P. Les degrés L3/L4 antérieurs ne sont pas écrasés.

**Rapprochement B.** Les 38 connaissances et 14 assertions B sont conservées et reliées à A/C/D. Les principaux écarts de portée concernent les lecteurs d’intents hérités, les fenêtres de projection, les critères d’admission/maintien des preuves, les frontières du retarget et de la sauvegarde, et la distinction test séquentiel/garantie concurrente. Le registre conserve aussi B Q01–Q06 et T01–T08 : chronologie des observations d’actifs, revalidation continue de preuve, univers attendu surface/classe, fidélité des digests après modification, concurrence du flush, droits de lecture ; reprises/synchronisation, exécution Norma, capture/transport, autorisation, mémoire conversationnelle, conservation interstores, métriques de campagne et origine documentaire. Les questions demeurent ND à leur portée globale. Les réponses d’architecture proposées dans ce document sont explicitement conditionnelles, pas des décisions ATROX.

Aucune contradiction majeure entre les deux représentations principales n’a été identifiée dans les connaissances rapprochées. Ce constat est borné aux énoncés traités, et non à toute combinaison de sources. Les assertions B restent conservées avec leurs propres fixtures et appuis ; les oracles sur le même fichier ne sont pas automatiquement dédupliqués. Les reports originaux restent récupérables par fragments textuels du registre pour audit historique, mais les informations déterminantes de conception sont articulées dans le corps ci-dessus.

**Comparaison terminale des dispositions historiques.** Les 311 origines de D et les 311 origines de P2-B correspondent exactement, sans résidu d’identifiant. Les relations E portent la disposition D, l’ID P2-B et les qualifications originales ; les deux voies restent distinctes. Au grain de l'identifiant :

| Qualification D | Qualification P2-B | Nombre | Portée retenue |
|---|---|---:|---|
| Rapproché | Rapproché par responsabilité | 4 | Convergence de la question/contrat de 02, 03 ou 06 ; pas revalidation de tous les appuis. |
| Rapproché | Fichier recoupé | 61 | Même identité de fichier ; dispositions et preuves de chaque voie restent à leur grain. |
| Rapproché | Origine résolue seule | 191 | Rapprochement D local conservé ; aucune confirmation primaire supplémentaire déduite de B. |
| Frontière | Origine résolue seule | 55 | Limite et responsabilité adjacente conservées. |

Les 246 origines seulement résolues par B ne sont pas 246 contradictions ni 246 preuves nouvelles. Le grain fichier/contrat/réserve diffère : les 256 rapprochements D et 55 frontières D restent qualifiés, pas promus en assertions C. Q-05 (preuves), Q-17 (graphes et capitalisation), table:05 et DEST:05 sont traités aux §3–7 et §8.2 avec les apports de P2-B : séparation des populations, provenance de scope, versions et projection, raw-input et capture, portabilité/retest/outbox. Les références historiques à une ancienne révision ou à un ancien chemin sont conservées comme origine documentaire, sans consultation hors des pins ; les passages des canoniques au pin Argos prévalent pour la lecture actuelle. Les 19 migrations restent réconciliées une fois au grain migration. Les jointures conservent les qualifications natives. Les mises à jour de COV-006 et REC-05-06 sont bornées aux dispositions et lectures effectivement établies.

Les 26 approfondissements, 19 descriptions de migration, 10 rapprochements et 24 oracles P2-B ont un rattachement de consolidation aux mécanismes de ce canonique ou à ses précisions d’oracles. Les divergences de portée sur list_assets, report_state, verrou evidence et migration du catalogue sont rectifiées dans le corps ; les formulations natives demeurent auditables. Les nouvelles conséquences sur outbox, CAS de payload et résolution de tag sont distinguées d’une validation dynamique. La conservation intégrale du texte des remises et du candidat antérieur via fragments du registre est une sauvegarde documentaire, pas une duplication du canonique à lire.

<a id="9-maturité-et-implications-pour-argos-v2"></a>

## 9. Maturité et implications pour Argos V2 / ATROX

Les mécanismes différenciants sont suffisamment précis pour orienter une conception indépendante de la représentation des données : un inventaire partagé, une exploration propriétaire, des commandes de mutation, des attestations et des vues de coordination. Les gains potentiels ne nécessitent pas la reproduction d'une base graphe dédiée ni d'une architecture agentique identique. Un checkpoint de framework ne remplace pas un graphe métier, un transcript ne remplace pas la preuve et un résumé ne remplace pas la source. La cible LangGraph/architecture ATROX reste provisoire ; le choix des stores, objets, versions et services de preuve est ouvert.

Pour Argos V2, les usages à servir incluent la consultation d’un inventaire fourni ou validé par l’opérateur, l’historique des analyses documentaires, la traçabilité et la vérification des preuves. Les arbitrages transversaux restent à consolider dans l’[étude 12 — RECOMMENDATIONS](../12_RECOMMENDATIONS/RECOMMENDATIONS.md).

**Propositions à arbitrer**, non décisions : (1) identités et relations typées à autorité unique ; (2) modèle de provenance par source, validité et version, séparé du texte généré ; (3) services transactionnels de mutation et d'admissibilité, avec idempotence/fencing étendu aux effets persistants appropriés ; (4) projections explicites de population et de fraîcheur ; (5) graphe de synthèse réversible avec invalidation par version et relecture autorisée ; (6) saga de conservation interstores avec contrat de portabilité et oracles de récupération. Priorité aux usages documentaires, défensifs et de revue supervisée de résultats existants. Les contrôles d'accès, confidentialité, intégrité et autorisation doivent être indépendants du contenu LLM. Cette étude ne prescrit pas d'automatisation offensive, ni de sélection automatique de cibles.

Maîtrise évaluée de façon ciblée : M4 sur la modélisation et les mécanismes locaux, M5 sur certains raisonnements de population, preuve/version et digest. Pas de certification M4 globale par famille : confrontation P1-B/P2-B effectuée au grain des connaissances, 311 dispositions historiques comparées individuellement à leur grain, mais validation indépendante, exhaustivité de certains chemins et recovery global non démontrés. La validation indépendante P4 n’a pas été menée. Le passage à la préparation de publication P5 a été décidé par le pilote pour cette étude, avec cette limite.

## 10. Sources vérifiables

### Provenance et conventions de preuve

Les remises cumulatives A, P1-B et P2-B sont intégrées dans le canonique consolidé pour ATROX. Les transferts historiques disposent de dispositions individuelles au grain du fichier, de la provenance, du contrat, de la réserve ou de la frontière. Le pilote a autorisé l’intégration dans les limites de la [traçabilité de l’étude](traceability/README.md). Les conclusions portent sur les mécanismes observés statiquement. L’architecture ATROX reste soumise à validation et l’exécution d’ARTEX reste à qualifier.

Les identifiants `05-A-K…`, `05-C-K…`, `05-B-C-…`, `05-D-K…`, `05-B-P2-K…` et `05-E-K…` renvoient aux connaissances du registre joint. Les relations APPUI donnent les passages épinglés. Les identifiants B d’origine et leurs qualifications sont conservés sans renumérotation.

Les relations E relient les apports P2-B au corps consolidé. Les précisions de portée du canonique priment sur les formulations natives trop générales, conservées dans le registre. Les relations RAPPROCHEMENT relient des contrats compatibles ou des compléments d’analyse, sans augmenter le nombre d’appuis primaires.

Un **fait** est un constat statique borné. Une **inférence** est une conséquence logique ou un risque à valider. Une **proposition** est un choix à arbitrer pour ATROX. ND signifie « non déterminé ». Les identifiants `…-A…` désignent des assertions dont la portée dépend de la fixture. Leur résultat d’exécution reste non évalué.

### Sources primaires et références associées

Les liens ci-dessous conservent les repères historiques et complètent les passages du registre joint. Toutes les sources primaires sont épinglées ; les numéros de ligne et blobs de chaque preuve sont dans [`RECONCILIATION_CONSOLIDATED.csv`](traceability/registers/RECONCILIATION_CONSOLIDATED.csv). Les études historiques ne constituent pas un appui primaire de substitution.

- [Architecture ARTEX][arch] et [README][readme]
- [Schéma SQL][schema], [AssetStore][assets], [ExplorationStore][exploration], [Scope et graphes][scope], [héritage][inherit], [contexte des actifs][context]
- [Coverage Ledger][coverage], [tests][coverage-tests], [finding assets][finding-assets], [finding Traffic][ft], [Evidence][evidence]
- [Session][session], [compactor][compactor], [coldgraph][coldgraph], [brief][brief], [Norma agentcore][norma]
- [Archive SQL][archive], [restauration][restore], [orchestration archive][archive-server]
- [COMPONENTS](../02_COMPONENTS/COMPONENTS.md), [NORMA_SDK](../03_NORMA_SDK/NORMA_SDK.md), [NORMA_SDK_INTEGRATION](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md), [NORMA_SDK_DIFF](../03_NORMA_SDK/NORMA_SDK_DIFF.md), [AGENT_ARCHITECTURE](../04_AGENT_ARCHITECTURE/AGENT_ARCHITECTURE.md), [TOOLS](../06_TOOLS/TOOLS.md), [AUDIT_COVERAGE](../../../synthesis/AUDIT_COVERAGE.md#rec-05-06).


- [EXECUTION_AND_TRUST](../09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md) et [OBSERVABILITY_LIFECYCLE](../10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md).

[arch]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docs/ARCHITECTURE.md
[readme]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/README.md
[schema]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql
[assets]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go
[exploration]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go
[scope]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go
[inherit]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go
[context]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go
[coverage]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger.go
[coverage-tests]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger_test.go
[finding-assets]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_assets.go
[ft]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go
[evidence]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go
[session]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/session.go
[compactor]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go
[coldgraph]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph.go
[brief]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go
[archive]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go
[restore]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go
[archive-server]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go
[norma]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/agentcore/agentcore.go

**Repères complémentaires P2-B/E :** [scope contextuel](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L12-L90), [verrou evidence](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L25-L42), [rapport](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L4683-L4723), [outbox](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/activity_outbox.go), [payload](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L2422-L2426), [dispatch Norma F](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/tools.go#L15-L48), [objet tag](https://api.github.com/repos/BaaRai/Norma/git/tags/3211ccc39b107c515c5e63757ccf71dad0b3d385). Les 149 preuves nouvelles P2-B, leurs rattachements et les oracles associés sont conservés dans le registre ; seuls les passages effectivement relus dans E constituent une relecture supplémentaire. Les anciens renvois et qualifications restent en vigueur à leur portée ; les corrections du corps priment sur les fragments d’investigation historiques.

## 11. Précisions contractuelles par responsabilité

Ces fiches conservent les connaissances identifiées et leur qualification d’origine, y compris les nuances qui ne tiennent pas dans le corps principal. Elles constituent un index technique thématique, non une concaténation des rapports. En cas de chevauchement, lire d’abord le mécanisme synthétisé aux §2–9 ; une qualification plus récente et étayée prime sur une formulation antérieure. La conservation textuelle n’est pas une certification de non-régression sémantique. Les assertions sont séparées au §12.

### 11.1. DG-01 — Architecture et autorités

<a id="05-a-k0001"></a>

**05-A-K0001 — Autorités des deux graphes**

Le modèle sépare les identités d’actifs globales et les objets de raisonnement rattachés à une exploration. Un actif peut être associé à plusieurs tâches et plusieurs nœuds ; un nœud peut référencer plusieurs actifs via les ancrages. Les arêtes causales et les ancrages ne sont pas interchangeables.

Conditions : Un actif a un identifiant global ; un nœud a son propre identifiant et une exploration propriétaire ; les deux sont reliés par une table associative.

Limite : La structure seule ne prouve ni isolation multi-tenant, ni autorisation d’action, ni caractère acyclique.

Qualification : fait statique. Appuis : [05-A-P0001](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L41-L347).

<a id="05-a-k0002"></a>

**05-A-K0002 — Original, association et vue**

L’ancrage constitue une trace de raisonnement et non un droit d’accès. Les associations task_ids conservent le rattachement historique ; task_asset_links ajoute une provenance. Les lectures avec sources sont calculées sur les relations directes à la demande, sans dupliquer les objets.

Conditions : Une tâche liée reste distincte ; une vue peut inclure des éléments hérités sans changer leur propriétaire.

Limite : L’interface globale de sécurité et les écritures de toutes les routes ne sont pas qualifiées.

Qualification : fait statique. Appuis : [05-A-P0002](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L226-L345), [05-A-P0003](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L663-L710), [05-A-P0004](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L1-L158).

<a id="05-a-k0059"></a>

**05-A-K0059 — Création atomique de l’agrégat tâche-exploration**

Une tâche ne se réduit pas à une ligne d’ordonnancement : sa création instancie une exploration et un fait racine qui porte description et objectif d’origine. La racine constitue un point d’origine métier, différent d’un résultat observé. Les références aux sociétés, tâches sources, profils et règles d’interception sont enregistrées avant le commit commun.

Conditions : CreateTaskWithOptions vérifie la cardinalité des sources et les sociétés, crée exploration, fact origin et task, puis les associations. Une source invalide/dupliquée/inexistante ou une écriture dépendante en erreur annule la transaction. La couverture est activée par défaut ; le gate est opt-in sur cette entrée.

Limite : L’admission runtime et la décomposition de buts sont des étapes distinctes. Le fait origin ne constitue pas en lui-même une preuve de test.

Qualification : fait statique. Appuis : [05-A-P0081](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L186-L287), [05-A-P0082](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L346-L364).

<a id="05-a-k0060"></a>

**05-A-K0060 — Matrice des autorités : quatre vues sur le même état**

Les chemins lecture globale, lecture filtrée par scope, lecture d’historique hérité et mutations locales ne sont pas équivalents. Le store d’actifs partagé peut être appelé hors tâche ; dans une tâche les lectures list_assets par DSL ou ID passent par les prédicats de scope. L’API du graphe fusionne des vues locales et de sources directes, tandis que le broadcast est local et paginé. Le rôle d’un store doit donc être défini par opération, pas par son seul nom.

Conditions : Le taskID fourni au store gouverne le filtre ; une absence de tâche dans GetByIDsInScope/QueryDSLInScope déclenche le chemin global. Le serveur lit les nœuds sources puis filtre les intents non terminaux et arêtes non visibles.

Limite : Ne pas assimiler ce contrôle de lecture métier à une isolation multi-tenant ou un modèle d’ACL complet. Les différentes API ne partagent pas nécessairement les mêmes filtres.

Qualification : fait statique. Appuis : [05-A-P0083](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl.go#L618-L697), [05-A-P0084](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L2961-L3148).

<a id="05-a-k0101"></a>

**05-A-K0101 — Contraintes relationnelles : ce que le schéma interdit, et ce qu’il ne garantit pas**

Les nœuds ont une identité globale, un exploration_id obligatoire, un couple kind/state contrôlé et un payload JSONB. Les arêtes portent une identité composite (exploration, source, relation, destination) : le schéma empêche une boucle réflexive et une répétition exacte, mais ne comporte pas de FK composite garantissant que les deux extrémités appartiennent à cette exploration. Les références simples garantissent l’existence des nœuds, non la sémantique de la relation. Les ancrages (node_id, asset_id) sont une relation N:N avec suppression en cascade aux deux extrémités. Les relations de tâches interdisent l’auto-référence et la répétition du couple ; elles ne certifient pas une relation acyclique globale. Une telle garantie doit être démontrée dans les commandes qui créent les relations.

Conditions : Contraintes PostgreSQL au pin ; la politique des stores reste un second niveau.

Limite : Ne pas inférer un DAG ou une isolation multi-tenant à partir des FK ; distinguer DDL et contrôles applicatifs.

Qualification : fait statique. Appuis : [05-A-P0162](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L171-L300), [05-A-P0163](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L663-L688).

<a id="05-a-k0198"></a>

**05-A-K0198 — Modèle de responsabilités : identités, rattachements, projections et autorité**

La société et l’inventaire fournissent le référentiel d’actifs ; la tâche associe des actifs et des sources, et possède une exploration. Le scope déclare une population, alors que les ancres établissent des liens entre nœuds et actifs. La lignée est un graphe propre à l’exploration ; l’héritage est une lecture de sources directes qui transporte leur identité, non une nouvelle propriété. Les stores et handlers appliquent les mutations selon leur contexte ; les projections, même si elles affichent une relation ou un état, ne possèdent aucun droit de mutation autonome. La relation de tâche ne doit pas être modélisée comme un transfert de propriété et le parentage graphique ne remplace pas les arêtes causales.

Conditions : Synthèse des contrats locaux et historiques conservés.

Limite : Synthèse inférée de contrats statiques, pas certification d’isolation universelle.

Qualification : inférence architecturale. Appuis : [05-A-P0251](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L343-L486), [05-A-P0254](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L288-L378), [05-A-P0262](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go#L87-L186), [05-A-P0284](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_assets.go#L1-L109), [05-A-P0268](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L538-L745).

<a id="05-a-k0214"></a>

**05-A-K0214 — Contraintes relationnelles et frontière de l’autorité du store**

Le modèle repose sur des identifiants de nœuds globaux, un identifiant d’exploration porté par chaque nœud et par chaque arête, et des ancres reliant un nœud à un actif global. La clé d’arête comprend exploration, source, relation et destination ; les références des extrémités portent sur les IDs seuls. La base empêche les références absentes, les auto-arêtes et les doublons exacts, mais ne prouve ni l’appartenance commune des extrémités, ni l’acyclicité, ni une matrice type/relation. Les contraintes d’état énumèrent les états légaux par type et ne constituent pas une machine de transitions. Le store générique Link insère de façon idempotente et Anchor ignore les IDs non positifs ; les contrôles métier sont donc portés par les appelants. Une arête d’un enfant local vers un parent source peut être représentée sans déplacer la propriété du parent. Pour une conception équivalente, distinguer la portée de l’arête, l’autorité sur chacun de ses nœuds et la visibilité de la projection.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Ne pas confondre intégrité référentielle et contrôle d’accès ; la cohérence inter-explorations relève des commandes spécialisées. Déduction à partir du DDL et des méthodes ; aucun test de toutes les relations possibles.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0415](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L171-L289), [05-A-P0416](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L320-L345).

<a id="05-a-k0219"></a>

**05-A-K0219 — Création d’une tâche : racine, relations et options atomiques**

CreateTaskWithOptions prépare les options puis crée exploration, fait origin, tâche, liens directs, sociétés, profils et règles d’interception dans une même transaction. La racine conserve la description et sert de point d’ancrage par défaut ; l’ID exploration et l’ID tâche restent distincts. La création de buts décomposés et l’initialisation d’actifs par le runtime sont des opérations ultérieures : il ne faut pas les inclure dans la garantie du commit initial. Le nombre de sources et de sociétés est borné. Les relations sont des références et non des copies ; leur clé ne permet pas une auto-relation.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : La création durable ne garantit pas la réussite de la décomposition, du lancement agent ou de l’enrichissement des actifs.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0425](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L186-L287), [05-A-P0426](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L663-L674).

### 11.2. DG-02 — Actifs, normalisation et affiliations

<a id="05-a-k0003"></a>

**05-A-K0003 — Identités et cardinalités**

Six types d’actifs : root_domain, ip, subdomain, app, service, endpoint. Identité naturelle par domaine racine ; IP textuelle ; domaine et type DNS (absence équivalente à chaîne vide) ; bundle applicatif ou nom sans bundle ; URL de service HTTP ; domaine/IP coalescés, port et nom de service non HTTP ; URL et méthode pour endpoint. L’identifiant numérique stable est distinct de ces clés.

Conditions : Les index uniques sont conditionnés au type ; les champs hors type ne sont pas tous interdits par DDL. Les champs ports, paramètres et authentification sont structurés en tableaux JSON.

Limite : Pas de preuve d’équivalence canonique de toutes les variantes IPv6 ; pas de propriété tenant dans les clés.

Qualification : fait statique. Appuis : [05-A-P0005](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L41-L149).

<a id="05-a-k0004"></a>

**05-A-K0004 — Normalisation et transaction d’attribution**

Les upserts s’exécutent sous un verrou commun de mutation du scope société ; les appels imbriqués réutilisent la transaction. L’URL met schéma et hôte en minuscules, retire les informations utilisateur et supprime le slash de racine nue sans query ; un repli traite le retrait des informations utilisateur si parsing impossible. Les segments dérivés sont /24 IPv4 et /48 IPv6.

Conditions : Les garanties sont celles des fonctions lues, non celles de tout stockage externe.

Limite : La normalisation n’est pas une preuve d’équivalence sémantique complète des URL ; DomainKey reste à lire.

Qualification : fait statique. Appuis : [05-A-P0006](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L104-L199).

<a id="05-a-k0005"></a>

**05-A-K0005 — Fusion racine et IP**

La fusion conserve l’ID existant, réunit task_ids et actualise last_seen. Une attribution explicite non nulle prévaut sur l’attribution dérivée. L’IP est validée comme adresse, les domaines liés sont réunis sans doublon ; les ports sont regroupés par numéro avec préférence pour un service renseigné. La racine conserve l’ICP si le nouvel apport est absent.

Conditions : L’IP est stockée sous forme textuelle ; le validateur accepte aussi le vide pour des champs optionnels.

Limite : Le choix entre deux libellés de service non vides n’a pas d’ordre total montré ; union ne signifie pas fraîcheur ni vérité.

Qualification : fait statique. Appuis : [05-A-P0007](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L271-L427).

<a id="05-a-k0006"></a>

**05-A-K0006 — Relations DNS dérivées**

Un sous-domaine entraîne l’enregistrement de sa racine ; les valeurs A/AAAA valides entraînent des upserts IP et leur liaison au domaine. La première IP valide alimente le champ scalaire ; record_value est fusionné par union.

Conditions : Seules les valeurs A/AAAA valides produisent des IP dans ce chemin ; les erreurs de certains appels secondaires ne sont pas propagées explicitement.

Limite : Le champ IP scalaire ne représente pas toutes les réponses DNS ; aucune garantie de suppression des anciennes valeurs. Contrat d’erreur secondaire à approfondir.

Qualification : fait statique. Appuis : [05-A-P0008](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L476-L579).

<a id="05-a-k0007"></a>

**05-A-K0007 — Fusion service HTTP**

Le service HTTP est identifié par URL normalisée. Les valeurs scalaires renseignées remplacent les précédentes ; les technologies et objets auth sont fusionnés. Racine, sous-domaine et IP associée peuvent être enregistrés comme objets autonomes.

Conditions : L’association IP est facultative ; les upserts secondaires sont invoqués dans le chemin de mutation.

Limite : Les règles de fusion ne résolvent pas toutes les contradictions de mesures ni leur provenance temporelle.

Qualification : fait statique. Appuis : [05-A-P0009](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L706-L832).

<a id="05-a-k0008"></a>

**05-A-K0008 — Fusion endpoint**

L’endpoint est distinct du service : URL normalisée et méthode en majuscules. Les paramètres sont dédupliqués par emplacement et nom avec sélection par ordre du JSON textuel descendant. Les associations de tâches sont réunies et les actifs hôtes peuvent être créés.

Conditions : Méthode exigée ; ID stable à conflit de clé.

Limite : Le représentant d’un paramètre n’est pas nécessairement le plus récent ; les chemins de suppression et enrichissement restent ouverts.

Qualification : fait statique. Appuis : [05-A-P0010](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L986-L1089).

<a id="05-a-k0048"></a>

**05-A-K0048 — Fusion des applications**

L’application est identifiée par bundle non nul ou, en l’absence de bundle, par nom. Le nom est obligatoire ; les métadonnées non nulles remplacent les précédentes, task_ids est fusionné. Une société explicitement fournie peut remplacer même une attribution explicite antérieure ; sinon l’ICP est utilisé et l’attribution explicite existante préservée.

Conditions : Les deux branches de conflit utilisent des index partiels disjoints.

Limite : La migration d’un actif sans bundle vers un bundle renseigné n’est pas résolue par ce chemin ; une éventuelle consolidation est à rechercher ailleurs.

Qualification : fait statique. Appuis : [05-A-P0062](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L580-L705).

<a id="05-a-k0049"></a>

**05-A-K0049 — Fusion des services non HTTP**

Le service non HTTP exige domaine ou IP, port non nul et nom non vide. Le nom de service est trim/lower ; clé formée du domaine et de l’IP coalescés, du port et du nom. Les objets auth et tâches sont fusionnés ; l’IP et les hôtes sont enregistrés secondairement. linkHostAssets crée la racine et, si distinct de la racine et non IP, le sous-domaine.

Conditions : Le chemin applique la transaction et l’attribution commune.

Limite : La validation locale du port est seulement non nul ; une plage valide peut être imposée ailleurs. Les effets secondaires ignorent leur erreur explicitement.

Qualification : fait statique. Appuis : [05-A-P0063](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L833-L985).

<a id="05-a-k0050"></a>

**05-A-K0050 — Projection topologique de couverture**

La projection récupère la population contextCoverage avec booléens in_scope et tested. Les clés des actifs dérivent de leur ID. Les racines manquantes sont représentées par un actif hors scope s’il existe, sinon un connecteur synthétique r:domaine ; les sociétés sont des connecteurs de contexte. Les arêtes de confinement vont enfant→parent : sous-domaine→racine, racine/app/IP→société, service→sous-domaine/IP/racine, endpoint→service hôte-port puis service hôte puis autres parents disponibles.

Conditions : Les parents ne sont ajoutés que s’ils existent dans la vue ; les maps de correspondance retiennent une seule clé par hôte ou hôte-port.

Limite : Ce graphe est une topologie de présentation, pas un inventaire de toutes les relations physiques ; les connecteurs hors scope ne gonflent pas le dénominateur. Un hôte portant plusieurs services peut perdre des relations alternatives.

Qualification : fait statique. Appuis : [05-A-P0064](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L538-L745).

<a id="05-a-k0061"></a>

**05-A-K0061 — Écriture d’actifs : frontière de lot et effets dérivés**

insert_assets traite un lot comme une suite d’upserts individuels. Une règle de contrôle non chargeable refuse le traitement ; un item refusé ou en erreur ne déclenche pas d’upsert ni d’enrichissement. Les succès retournent leur index et identifiant ; après persistance viennent compteur, ancrage propriétaire, enrichissement, provenance et auto-scope.

Conditions : Les règles globales et propres à la tâche sont chargées avant la boucle. Un succès peut précéder une erreur sur un autre item ; les écritures de provenance/auto-scope et d’ancrage ne sont pas dans une transaction commune avec l’upsert. Les associations dérivées du store ne repassent pas dans la boucle de création du scope.

Limite : Les erreurs de certaines écritures secondaires sont ignorées ; le retour de succès d’un actif n’atteste donc pas la complétude de sa lignée. Aucune procédure de découverte active n’est proposée ici.

Qualification : fait statique. Appuis : [05-A-P0085](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L260-L442), [05-A-P0086](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L360-L364).

<a id="05-a-k0062"></a>

**05-A-K0062 — Enrichissement asynchrone et autorité des métadonnées**

L’enrichisseur est un producteur secondaire de métadonnées globales, non un auteur de facts ni un propriétaire du scope. Il utilise une file bornée de 1024 travaux, quatre workers par défaut et une fenêtre de cinq minutes par couple type de travail/ID. Les résultats sont réinjectés via les upserts du store sans taskID explicite.

Conditions : La file pleine perd le travail avec journalisation ; le résolveur indisponible rend l’enrichissement DNS inactif. Les métadonnées HTTP sont calculées sur une lecture bornée à 1 MiB ; le contexte de requête est transmis au consommateur.

Limite : Le volume lu n’est pas nécessairement la taille totale du contenu distant. Les erreurs des upserts secondaires sont ignorées ; ni enrichissement ni rattachement ne garantissent un test complet. Politique réseau détaillée hors frontière 05.

Qualification : fait statique. Appuis : [05-A-P0087](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L57-L103), [05-A-P0088](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/enrich.go#L133-L269).

<a id="05-a-k0063"></a>

**05-A-K0063 — Association manuelle et enregistrement de périmètre : deux commandes**

RegisterTaskAssetScopes valide le lot avant toute mutation puis réalise dans une transaction commune les créations/rattachements d’actifs concrets (domaine et IP), la provenance manuelle et les lignes de périmètre. Les entrées CIDR, ICP et keyword alimentent le périmètre sans créer artificiellement une ligne d’actif. AttachAssetsToTask agit sur des actifs déjà existants, sans définir le scope.

Conditions : Le store vérifie la tâche vivante et les identités demandées. La provenance manuelle est écrite après l’update de task_ids pour remplacer celle du trigger. Un detach retire le lien de tâche, mais conserve les actifs globaux et les ancrages historiques.

Limite : Le compte rendu du lot attach ne constitue pas un verrou de version sur la population entière : les comptes sont calculés avant update. Pas de preuve qu’un asset attaché soit automatiquement dans le scope de lecture.

Qualification : fait statique. Appuis : [05-A-P0089](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L133-L254), [05-A-P0090](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L255-L333).

<a id="05-a-k0102"></a>

**05-A-K0102 — Association tâche-actif : projection de provenance et maintien des compatibilités**

Le tableau task_ids des actifs demeure la référence de compatibilité de certains chemins de requête et de nettoyage. La table task_asset_links, à clé (task_id, asset_id), stocke source, résumé de provenance, nœud d’origine optionnel et dates. Un trigger après insertion/mutation du tableau crée les associations des tâches vivantes manquantes avec origine générique, puis supprime les associations absentes du tableau. Le backfill de démarrage marque legacy les associations existantes sans réécrire le tableau. La mutation détaillée peut ensuite préciser l’origine. La suppression d’un nœud rend source_node_id NULL, sans supprimer nécessairement l’association.

Conditions : Une tâche supprimée logiquement n’est pas introduite par le trigger ; une association existante ne devient pas automatiquement la preuve d’une analyse.

Limite : La FK source_node_id n’impose pas à elle seule une égalité d’exploration ; les appels qui fixent cette référence doivent être examinés séparément.

Qualification : fait statique. Appuis : [05-A-P0164](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L675-L719).

<a id="05-a-k0103"></a>

**05-A-K0103 — Producteur externe : intégration ScopeSentry et convergence d’inventaire**

Le service de synchronisation accepte une dimension projet ou tâche externe et une liste de cibles. Le projet peut provoquer la création/actualisation d’une société et de son périmètre, avant ingestion des actifs. Les éléments sont demandés par pages pour chaque couple cible/type, avec limite par type ; un échec de récupération de ce couple empêche son ingestion, mais les autres couples continuent. L’adaptateur convertit les structures externes en commandes UpsertSubdomain, UpsertIP, UpsertApp et UpsertService ; les commandes observées ne portent pas un TaskID ARTEX. La convergence finale de l’attribution des sociétés est best effort. Le bilan renvoie compteurs d’opérations réussies, avertissements et erreurs plutôt qu’une transaction globale.

Conditions : Par défaut subdomain/service/app ; la taille de page est bornée et le contexte a une limite de durée ; le champ dimension externe n’est pas l’identité d’une tâche ARTEX.

Limite : Les compteurs ne sont pas un cardinal d’actifs uniques, ni un verdict de test ; une ingestion ne constitue pas un ancrage fact ou une autorisation.

Qualification : fait statique. Appuis : [05-A-P0165](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_scopesentry.go#L258-L366), [05-A-P0166](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sync_scopesentry.go#L390-L505).

<a id="05-a-k0104"></a>

**05-A-K0104 — Arbre des findings : une projection à partir des constats, non l’inventaire**

Le constructeur prend un filtre de findings, résout la société, réinitialise le filtre de sous-arbre puis lit les références asset_ids des constats correspondants. Il charge leurs actifs et leurs ancêtres nécessaires, construit un arbre de présentation (parents choisis par priorité de correspondance domaine, hôte, service/port, IP et racine), synthétise des racines manquantes et joint les sociétés réellement attribuées. Un finding rattaché à plusieurs enfants est compté une seule fois chez chaque ancêtre commun grâce à un ensemble de clés touchées par finding. Self représente le rattachement direct, Total l’agrégat du sous-arbre. Sans actif résolu, le constat rejoint le compartiment non assigné.

Conditions : Les hits sont déjà filtrés par les critères du finding ; sous une société, seuls les actifs de cette société contribuent à la topologie.

Limite : Une référence JSONB à un actif disparu peut demeurer ; une racine synthétique ne constitue pas une ligne d’inventaire. Les totaux des nœuds ne sont pas additifs entre branches.

Qualification : fait statique. Appuis : [05-A-P0167](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_assets.go#L150-L284), [05-A-P0168](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_assets.go#L478-L565), [05-A-P0169](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1188-L1219).

<a id="05-a-k0105"></a>

**05-A-K0105 — Sélection d’un sous-arbre et troncature de présentation**

La limite de présentation de l’arbre des findings est de 3000 nœuds ; la réduction retire d’abord les endpoints puis, si nécessaire, les services, avec indication des catégories retirées. Ce n’est pas une garantie absolue de cardinalité si les autres catégories dépassent encore la limite. Pour résoudre un AssetScope réel, le store reconstruit l’arbre sans troncature, collecte les descendants et en déduit les IDs d’actifs. Une clé de nœud absente du filtre courant donne un résultat vide plutôt qu’une désactivation silencieuse du filtre. Une clé de société sélectionne par propriété company_id, et non par le seul arbre des actifs portant un finding.

Conditions : Le sous-arbre dépend du filtre courant et des relations dérivées ; le compartiment non assigné est traité explicitement.

Limite : Le graphe visible n’est pas une autorité suffisante pour construire le filtre SQL. Un identifiant de nœud synthétique peut servir de sélecteur mais n’est pas un actif persisté.

Qualification : fait statique. Appuis : [05-A-P0170](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_assets.go#L647-L741).

<a id="05-a-k0151"></a>

**05-A-K0151 — Normalisation des scopes d’organisation**

Le parseur distingue type explicite et détection automatique. Une entrée ressemblant à un réseau ou domaine mais invalide est refusée, et non convertie en mot-clé. IP individuelle devient un réseau hôte /32 ou /128 ; CIDR trop large est refusé (IPv4 préfixe inférieur à /16, IPv6 inférieur à /32). Le wildcard est limité au domaine enregistrable ; un suffixe public seul est refusé. ICP est normalisé pour égalité ; un mot-clé est une indication contextuelle, non une attribution. Conserver séparément le texte saisi et la valeur normalisée permet de restituer le motif et de dédupliquer les règles.

Conditions : Contrat applicable au chemin ParseScopeInput, ParseAutoScopeLine, ParseScopeLine au commit ARTEX épinglé.

Limite : Ces règles constituent le scope d’organisation, non la preuve qu’une action est autorisée ; cas limites de parseur non tous qualifiés.

Qualification : fait statique. Appuis : [05-A-P0249](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/company_scope.go#L91-L287).

<a id="05-a-k0152"></a>

**05-A-K0152 — Mutation d’organisation et recalcul d’attribution**

La clé normalisée de société est indépendante du libellé. Création avec scope : validation des limites (1024 runes par valeur, pas de plafond du nombre de règles), transaction, verrou consultatif partagé avec les mutations de scope, insertion sans écrasement du nom existant, règles valides puis recalcul d’attribution si requis, commit commun. Des lignes invalides peuvent être rapportées sans annuler les valides lors de la création.

Conditions : Contrat applicable au chemin CreateCompanyWithScope et limites au commit ARTEX épinglé.

Limite : Le verrou n’est une garantie que pour les chemins qui le prennent ; la création n’est pas une autorisation de tester.

Qualification : fait statique. Appuis : [05-A-P0250](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L54-L175).

<a id="05-a-k0153"></a>

**05-A-K0153 — Ajout de règles et remplacement : asymétrie voulue**

Ajout : chaque règle est normalisée, les invalides sont rapportées, les doublons SQL sont ignorés, les règles valides sont insérées sous verrou avec recalcul si une règle attributive change. Un mot-clé seul ne déclenche pas ce recalcul. Une erreur de stockage entraîne rollback, distincte d’une erreur de validation. Les clés d’unicité dépendent du type de règle.

Conditions : Contrat applicable au chemin AddScopeInputsChecked et insertScopeRulesTx au commit ARTEX épinglé.

Limite : Les résultats de validation partielle ne doivent pas être interprétés comme échec transactionnel.

Qualification : fait statique. Appuis : [05-A-P0251](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L343-L486).

<a id="05-a-k0154"></a>

**05-A-K0154 — Remplacement total du scope et suppression de société**

Le remplacement refuse toutes les règles si une seule est invalide avant toute suppression. Puis verrou, contrôle existence, suppression des anciennes règles et insertion des nouvelles, recalcul même pour un scope vide, commit. Le recalcul peut retirer une attribution dérivée ou révéler un match de moindre priorité ; les associations explicites ne doivent pas être réinterprétées comme scope dérivé.

Conditions : Contrat applicable au chemin UpdateScopeInputsChecked au commit ARTEX épinglé.

Limite : La suppression de société suit un autre point d’entrée ; voir preuve additionnelle.

Qualification : fait statique. Appuis : [05-A-P0252](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L672-L719), [05-A-P0253](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L218-L261).

<a id="05-a-k0156"></a>

**05-A-K0156 — Requêtes d’actifs : DSL et séparation des prédicats**

L’AST compile récursivement AND/OR avec parenthèses autour de la disjonction entière. Les valeurs sont des paramètres et les champs sont sélectionnés dans les familles connues. Une égalité textuelle simple signifie recherche partielle insensible à la casse ; la double égalité est exacte. L’exclusion textuelle garde les valeurs NULL ; les numériques emploient IS DISTINCT FROM pour l’inégalité. Les tableaux supportent appartenance exacte ou recherche partielle par élément. Les filtres d’autorité/population du consommateur doivent rester hors de l’expression utilisateur.

Conditions : Contrat applicable au chemin whereBuilder au commit ARTEX épinglé.

Limite : Ce DSL contrôle la sélection, pas l’autorisation d’exécution ; comportement de chaque parseur et limite non tous relus.

Qualification : fait statique. Appuis : [05-A-P0255](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl.go#L284-L420).

<a id="05-a-k0157"></a>

**05-A-K0157 — Population de requête et ordre stable**

Les variantes opérateur ajoutent séparément les filtres type, task_ids et société. Le comptage précède la page ; page triée last_seen puis ID décroissants, limite par défaut et offset borné inférieur ; hydratation de provenance si tâche. La requête agent par scope déclaré est un autre contrat.

Conditions : Contrat applicable au chemin CountDSLForCompany / QueryDSLForCompany au commit ARTEX épinglé.

Limite : Deux requêtes séparées ne forment pas nécessairement un snapshot ; ne pas assimiler attached à in-scope.

Qualification : fait statique. Appuis : [05-A-P0256](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl.go#L522-L617).

<a id="05-a-k0158"></a>

**05-A-K0158 — Frontière sélection/autorisation : garde d’actifs**

Les règles de blocage globales et locales sont évaluées avant les règles positives locales. Une liste positive active exige un match ; liste vide ou inactive ne crée pas de restriction supplémentaire. La garde lit les actifs par identifiants dans le magasin global pour ne pas affaiblir le contrôle par le filtre de scope. Les erreurs de lecture des règles ou actifs remontent.

Conditions : Contrat applicable au chemin EvaluateAssetGate / CheckAssetsIntercept au commit ARTEX épinglé.

Limite : La simple existence d’une règle, d’une association ou d’une ligne de scope ne démontre pas l’application de cette garde à tous les chemins. Les actifs absents ne sont pas déclarés bloqués par ce passage.

Qualification : fait statique. Appuis : [05-A-P0257](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_intercept_match.go#L175-L268).

<a id="05-a-k0159"></a>

**05-A-K0159 — Suppression d’actifs et protection du trafic partagé**

Le helper autonome supprime les actifs exclusivement rattachés puis retire l’ID des autres, en deux écritures séparées. La résolution des hôtes pour suppression de tâche utilise l’union des actifs associés et ancrés à l’exploration ; elle protège tout hôte référencé par un autre travail vivant, même via un autre actif. Domaine, IP et hôte de l’URL sont normalisés puis soustraits du candidat. Le chemin de suppression coordonné doit maintenir la lecture sous le même verrou/transaction que la mutation.

Conditions : Contrat applicable au chemin DeleteByTaskID / hostsForTaskDeletion au commit ARTEX épinglé.

Limite : Ne pas réutiliser le helper de lecture non verrouillé comme preuve qu’une suppression est sans course ; pas de garantie sur les captures extérieures à ces références.

Qualification : fait statique. Appuis : [05-A-P0258](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L1238-L1378).

<a id="05-a-k0181"></a>

**05-A-K0181 — API d’inventaire : liste, filtres et résultats partiels**

Avec DSL, le serveur valide la syntaxe puis combine les filtres tâche et société, calcule le total et ne lit la page que si l’offset est inférieur au total. Sans DSL, la branche société prime sur tâche ; sinon filtre global de type, par défaut racines. Syntaxe invalide 400, erreur store 500.

Conditions : Contrat applicable au chemin listAssets au commit ARTEX épinglé.

Limite : Les variantes ne sont pas interchangeables ; pas de snapshot commun entre comptage et lecture.

Qualification : fait statique. Appuis : [05-A-P0282](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assets.go#L346-L425).

<a id="05-a-k0182"></a>

**05-A-K0182 — API d’insertion d’actifs : lots indépendants**

Dispatche chaque item vers l’upsert de son type, renvoie index et identité pour les réussites et erreur indexée pour les échecs. Si un ID de tâche est présent, le lien de provenance API est précisé après upsert en best effort. Les succès antérieurs persistent quand un item ultérieur échoue.

Conditions : Contrat applicable au chemin insertAssets au commit ARTEX épinglé.

Limite : Ce producteur opérateur n’est pas le producteur agent ; ce passage ne démontre pas la même garde ni les mêmes effets secondaires.

Qualification : fait statique. Appuis : [05-A-P0283](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assets.go#L479-L586).

<a id="05-a-k0215"></a>

**05-A-K0215 — Identité d’actif et provenance de rattachement : deux autorités**

La société attribuée, l’identité naturelle d’actif et l’association à une tâche sont trois concepts. Le tableau task_ids est la représentation compatible des associations ; le trigger synchronise task_asset_links à partir des tâches vivantes, insère les lignes génériques sans écraser celles déjà enrichies et supprime les liens absents du nouveau tableau. L’appelant enrichit ensuite la provenance. La relation source_node_id est nullable à la disparition du nœud : le lien de tâche peut subsister sans son auteur historique. La reprise des anciens tableaux crée une provenance legacy pour les tâches vivantes seulement ; elle ne nettoie pas automatiquement les IDs obsolètes du tableau. Les consommateurs doivent choisir s’ils lisent une identité globale, une association, une ancre de raisonnement ou un scope.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Pas d’équivalence entre un lien, un fait ancré et une permission. Le tableau historique ne possède pas de FK par élément ; l’égalité de toutes les représentations ne découle pas du DDL.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0417](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L663-L722), [05-A-P0418](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L255-L333).

<a id="05-a-k0216"></a>

**05-A-K0216 — Résolution des applications et services non HTTP : identité avant fusion**

Une application avec bundle utilise ce dernier comme clé ; sans bundle, le nom est la clé dans une population distincte. Un nouvel enregistrement doté d’un bundle ne fusionne donc pas nécessairement une application précédemment créée par nom seul. Les champs non vides enrichissent par COALESCE ; une société explicitement fournie peut remplacer l’attribution, tandis qu’une attribution explicite déjà présente prévaut sur une résolution de scope ultérieure. Pour un service non HTTP, le tuple domain/IP/port/service (avec absence de domain/IP rabattue sur chaîne vide) est la clé ; le service est normalisé en minuscules et sans espaces périphériques. La connaissance nouvelle d’un IP peut modifier la clé au lieu de fusionner la ligne. Les données d’authentification JSON sont dédupliquées par représentation textuelle ; task_ids est fusionné comme ensemble. L’upsert principal peut déclencher l’enrichissement des actifs hôtes et ports via les mêmes chemins transactionnels.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Les validations et normalisations exactes diffèrent selon type. Les appels secondaires sont best effort : un refus Go peut être ignoré, mais une erreur SQL dans la transaction peut empêcher le commit. Pas de résolution universelle des synonymes.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0419](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L591-L691), [05-A-P0420](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L843-L975).

<a id="05-a-k0217"></a>

**05-A-K0217 — Commande de scope manuel et commande d’association : frontière transactionnelle**

RegisterTaskAssetScopes valide et parse toutes les entrées avant transaction, verrouille les mutations de société, vérifie la tâche vivante et traite chaque règle. Les domaines et IP donnent lieu à un upsert d’actif et à une association manuelle ; CIDR, ICP et mot-clé sont des règles sans création systématique d’actif. Le scope et la provenance sont persistés avec les upserts dans la même transaction. Les compteurs décrivent les traitements par entrée, pas un cardinal d’actifs uniques. AttachAssetsToTask est une commande distincte : IDs normalisés, provenance non vide, vérification existence, append d’IDs puis réécriture de provenance manuelle. Le détachement retire l’association seulement, sans supprimer ni actif, ni ancres, ni règle de scope.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : La vérification initiale d’existence et le comptage d’attach ne verrouillent pas préalablement toutes les lignes ; un comptage concurrent peut être obsolète. La persistance des ancres peut maintenir l’actif dans la couverture après détachement.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0421](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L133-L254), [05-A-P0422](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L255-L333).

<a id="05-c-k0001"></a>

**05-C-K0001 — Normalisation et transaction des upserts**

Le wrapper de mutation des actifs ouvre une transaction si nécessaire, acquiert le verrou de scope d’organisation puis réutilise le store lié à la transaction dans les upserts imbriqués. URL : suppression du userinfo, minuscule du schéma et de l’hôte, retrait du slash terminal du seul chemin racine selon le prédicat ; en cas de parsing impossible, tentative de suppression du userinfo par découpage de l’autorité. IP : validation syntaxique sans normalisation universelle de la représentation ; segment /24 IPv4, /48 IPv6.

Conditions : Les chemins observés passent par le wrapper ; le format de stockage et les index restent déterminants.

Limite : Une clé normalisée ne garantit ni identité sémantique universelle ni équivalence de toutes les URLs. Une erreur auxiliaire ignorée peut néanmoins faire avorter une transaction SQL.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0001](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L104-L217).

<a id="05-c-k0002"></a>

**05-C-K0002 — Variantes de fusion par type**

Domaine racine : conservation et fusion des informations selon l’upsert. IP : union des domaines, ports dédupliqués par numéro avec priorité à une valeur de service non vide ; pas de garantie « plus récent gagne ». Sous-domaine : type de record conservé, traitement IP auxiliaire uniquement pour A/AAAA exacts, fusion des valeurs textuelles. HTTP service : normalisation URL et mise à jour des propriétés. Endpoint : méthode en majuscule, clé URL/méthode ; paramètres distincts sur localisation et nom, choix par ordre textuel descendant. Les upserts imbriqués matérialisent les objets hôte/IP associés.

Conditions : Les clés et clauses de conflit diffèrent par type ; les opérations imbriquées utilisent la transaction de mutation.

Limite : Ne pas confondre déduplication structurale, fraîcheur et vérité du contenu ; pas de contrôle général de toutes les variantes sémantiques.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0002](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L278-L427), [05-C-P0003](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L476-L578), [05-C-P0004](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L706-L832), [05-C-P0005](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L986-L1089).

### 11.3. DG-03 — Exploration et lignée

<a id="05-a-k0009"></a>

**05-A-K0009 — Modèle d’états**

Une exploration porte un état open/achieved/failed. Les nœuds ont un kind et des états admissibles : begin=open ; intent=open/running/paused/done/blocked/exhausted/stopped/deleted ; goal=open/met/abandoned ; fact=confirmed/dismissed/origin ; finding=confirmed/dismissed ; hint=active/consumed ; digest=active/superseded. Le payload JSONB est distinct des colonnes de planification, propriétaire, origine et horodatages.

Conditions : Le CHECK impose les couples kind/state valides, pas les transitions. Les relations admises sont spawns, derived_from, yields, proves, covers ; clé composée et absence d’auto-arête.

Limite : Pas de garantie DAG ; les FK simples ne suffisent pas à imposer que les extrémités d’une arête appartiennent à son exploration.

Qualification : fait statique. Appuis : [05-A-P0011](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L154-L347).

<a id="05-a-k0010"></a>

**05-A-K0010 — Création, ancrage et lignée**

AddNode écrit nœud et ancrages en transaction ; les ancrages de fact sont validés et verrouillés dans un ordre stable par FOR KEY SHARE. AddIntent initialise open ; AddGoal open ; OriginFactID retrouve le premier fact origin ou zéro en cas d’absence. Anchor et Link sont idempotents, mais le second ne contrôle pas explicitement les explorations des extrémités. SetNodeState est borné à l’exploration et invalide le contenu compressible par incrément de version.

Conditions : L’existence des actifs est protégée jusqu’au commit dans AddNode fact ; les appels séparés ont leur propre portée.

Limite : La composition de plusieurs écritures n’est pas automatiquement atomique ; la lignée transfrontière doit être étudiée aux appelants.

Qualification : fait statique. Appuis : [05-A-P0012](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L226-L345).

<a id="05-a-k0011"></a>

**05-A-K0011 — Bail et résultat clôturé**

Le claim conditionnel passe un intent open à running, fixe propriétaire, jeton aléatoire et heartbeat. La reprise paused crée un autre jeton et remet à zéro le motif et la fin. Le heartbeat et les écritures de clôture vérifient état et jeton courants ; un résultat ancien est refusé avec erreur de claim perdu ou conflit d’état. Les états terminaux usuels ont une date de fin.

Conditions : Les mises à jour utilisent le filtre exploration et kind intent ; seul le détenteur du jeton courant peut utiliser les chemins fenced.

Limite : Ne démontre pas le fencing des autres écritures ni l’expiration effective du bail ; SettleIntentClaimBlocked ne montre pas le même incrément de version.

Qualification : fait statique. Appuis : [05-A-P0013](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1355-L1459).

<a id="05-a-k0012"></a>

**05-A-K0012 — Activités et sessions**

Le journal rattache une activité à une exploration, optionnellement à un nœud. Worker, nature, outil, identifiant d’appel, résumé/détail, métadonnées et mesures de tokens sont conservés séparément. main_seg distingue les conversations main-agent sans changer la propriété du graphe.

Conditions : La FK node_id peut devenir nulle après suppression ; l’exploration est propriétaire de l’activité.

Limite : La synchronisation du transcript SDK et de l’activité n’est pas démontrée par ce schéma.

Qualification : fait statique. Appuis : [05-A-P0014](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L295-L347).

<a id="05-a-k0051"></a>

**05-A-K0051 — Construction de la lignée des intents**

La création d’un intent valide son résumé, les gardes d’hypothèse, lease et capacité ; la priorité zéro devient 5. Les parents explicites doivent être des facts/findings existants locaux ou de sources directes. Lorsque le store actif le permet, les ancrages passent un contrôle d’interception avant la création. Le nœud contient les références déclarées et avertissements éventuels ; ses parents sont ensuite reliés par derived_from. Sans parent, un origin fact existant devient parent par défaut.

Conditions : Le contrôle des parents observe le kind, pas un état confirmed explicite ; les références héritées peuvent être des parents.

Limite : Les liens sont créés après le nœud avec erreurs ignorées ; le root legacy peut être absent. L’intention documentaire « tout intent dérive d’un fact » est donc plus forte que la garantie stricte du code lu.

Qualification : fait statique. Appuis : [05-A-P0065](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1351-L1458).

<a id="05-a-k0064"></a>

**05-A-K0064 — Frontier, activité et buts ouverts : populations distinctes**

La frontier opérationnelle est strictement locale, constituée des intents open, triés par priorité décroissante puis ID croissant. HasActiveIntent ajoute les running ; HasOpenGoal vérifie uniquement les goals open. Un intent paused peut être vivant pour la compaction tout en étant absent de la frontier et de HasActiveIntent. Une tâche sans but ouvert peut avoir des buts abandonnés et du travail résiduel.

Conditions : Frontier utilise un plafond par lecture (50 par défaut au store). OpenGoalFingerprint dépend des IDs ouverts triés, non du contenu textuel des buts. Le moteur sélectionne dans une fenêtre de 20 et tente des claims conditionnels.

Limite : Ne jamais employer un seul compteur pour représenter l’ensemble des objets à traiter, l’activité réelle et la satisfaction des buts.

Qualification : fait statique. Appuis : [05-A-P0091](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1294-L1354), [05-A-P0092](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1548-L1557).

<a id="05-a-k0065"></a>

**05-A-K0065 — Expiration de bail et reprise après arrêt**

Le reset de claims ne réouvre que les intents running dont le heartbeat est absent ou expiré, en effaçant le token et les indications de fin. Le sweep périodique répète le contrôle. Le worker renouvelle le bail ; un rejet explicite pour token perdu annule le run. Les erreurs transitoires de renouvellement sont journalisées et retentées.

Conditions : Le contrôle d’expiration utilise l’horloge de la base dans une écriture conditionnelle ; les opérations de settlement et heartbeat portent le token. Le rétablissement du travail est distinct du replay des écritures métier déjà effectuées.

Limite : Le fencing observé porte le claim et son état, pas une preuve générale que toutes les écritures de tous les outils sont conditionnées au token. La durée exacte du bail n’est pas reprise ici sans lecture de sa constante.

Qualification : fait statique. Appuis : [05-A-P0093](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L391-L459), [05-A-P0094](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1081-L1203).

<a id="05-a-k0066"></a>

**05-A-K0066 — Fin d’intent : la cause détermine l’état**

Le moteur distingue fin normale (done), erreur (blocked), plafond de tours/délai (exhausted), interruption par fin de tâche/arrêt demandé (stopped), pause de la tâche (retour open) et arrêt du processus (claim laissé running pour reprise ultérieure). La cause n’est pas équivalente à une réussite métier ; le nombre de facts et findings écrits est une autre information.

Conditions : Le moteur bloque la prise de nouveaux intents en pause, suppression, settlement, budget insuffisant ou statut terminal. Il notifie le planificateur à la fin ordinaire ; un settlement refusé pour claim perdu n’est pas une fin valable de ce worker.

Limite : Une erreur de persistance non liée au token perdu peut être journalisée avant notification ; l’événement ne suffit pas à prouver l’état durable. Les branches de contrôle interactif ne sont pas intégralement suivies.

Qualification : fait statique. Appuis : [05-A-P0095](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1135-L1203), [05-A-P0096](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1390-L1481).

<a id="05-a-k0067"></a>

**05-A-K0067 — Suppression logique et cascade de lignée**

SoftDeleteIntent conserve le nœud, ses sorties et arêtes, enregistre la raison et nettoie la side session dans la même transaction ; seuls open/running/paused sont admissibles. CancelIntent, distinct, supprime physiquement le nœud choisi et les descendants exclusifs : parcours yields/derived_from, ajout au point fixe si tous les parents sont déjà supprimés. Les goals et la racine sont protégés, les membres couverts par un digest ont un parent supplémentaire.

Conditions : Le hard delete conserve la métrologie irréversible via rollups sans node_id, supprime activité et side sessions, efface les lignes findings avant leurs nœuds et s’appuie sur les FK pour les arêtes/ancrages. Un contrôle final du nombre de nœuds supprimés détecte certains changements concurrents.

Limite : Le contrat exige que l’appelant arrête le worker ; la seule transaction ne garantit pas la quiescence de tous les producteurs ni l’absence de nouveaux liens concurrents. Les actifs et Traffic globaux ne sont pas supprimés par CancelIntent.

Qualification : fait statique. Appuis : [05-A-P0097](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L475-L528), [05-A-P0098](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L529-L700).

<a id="05-a-k0097"></a>

**05-A-K0097 — Projection de lignée d’un finding**

FindingLineage remonte les arêtes par CTE récursive dans l’exploration propriétaire et sélectionne les nœuds ancêtres puis les arêtes internes au même ensemble. UNION déduplique les identités visitées ; aucune restriction de type d’arête dans cette requête.

Conditions : Deux requêtes séparées reconstituent la même fermeture des ancêtres ; une absence de nœuds locaux retourne une vue vide.

Limite : La lecture n’est pas un snapshot transactionnel explicite ; les arêtes covers ou les évolutions concurrentes peuvent modifier la forme de la lignée. La projection ne prouve pas que le graphe métier est un DAG.

Qualification : fait statique. Appuis : [05-A-P0154](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1136-L1193).

<a id="05-a-k0106"></a>

**05-A-K0106 — Deux projections client : contraction causale et actualisation non authoritative**

Le client ExplorationGraph reçoit nœuds et arêtes du serveur. Pour un digest actif, il établit la correspondance membre→digest d’après les arêtes covers, masque les membres, élimine les digests non actifs, remappe les extrémités des arêtes, retire boucles et doublons et supprime certaines arêtes inverses redondantes. Il conserve le tableau original pour la résolution des membres dans le détail ; les member_ids du payload sont convertis en chaînes pour correspondre aux IDs wire. La vue GraphTab interroge le serveur puis actualise à intervalles visibles de 20 secondes ; elle ignore un résultat dont la signature (ID, type, état, priorité, payload et arêtes) est identique et conserve le dernier résultat si une requête échoue.

Conditions : Ce calcul s’effectue côté client, sur un instantané serveur qui est lui-même borné ; les champs non inclus dans la signature peuvent évoluer sans rafraîchissement si rien d’autre ne change.

Limite : Contraction visuelle ≠ mutation du graphe ; différence avec la résurrection hot à l’affichage du planner. Pas de garantie de fraîcheur instantanée ni de préservation de toutes les arêtes dans la vue.

Qualification : fait statique. Appuis : [05-A-P0171](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/components/exploration-graph.tsx#L120-L181), [05-A-P0172](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/graph-tab.tsx#L11-L47).

<a id="05-a-k0107"></a>

**05-A-K0107 — Reprise conversationnelle : identité et réparation du transcript**

ARTEX délègue resumeSession à Norma Session.Resume ; une erreur est enrichie puis remontée. Norma requiert un store transcript, charge le fichier principal de la session, reconstruit messages et usage, retire les blocs de raisonnement assistant non signés et les paires d’appels/résultats orphelines, puis écarte les derniers messages assistant contenant encore des appels. Il rétablit l’identifiant de session et la chaîne parentUUID à partir du dernier enregistrement persistant. Le fichier manquant représente une session neuve ; les erreurs d’ouverture, de décodage ou de scan sont différentes. Les frontières de compaction du transcript sont ignorées pour reconstruire les messages bruts ; le working set est recalculé.

Conditions : La chaîne est établie sur les pins ARTEX et Norma F autorisés ; l’équivalence du tag Go déclaré et de ce commit n’est pas démontrée ici.

Limite : Cette reprise n’annule pas une écriture métier ou une opération externe déjà exécutée. Le nettoyage des messages n’est pas une réparation transactionnelle du blackboard.

Qualification : fait statique. Appuis : [05-A-P0173](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/session.go#L1-L19), [05-A-P0174](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/agentcore/agentcore.go#L401-L452), [05-A-P0175](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/transcript/transcript.go#L103-L147).

<a id="05-a-k0108"></a>

**05-A-K0108 — Journal de conversation : portée de la durabilité et chaîne d’identité**

Le store append sérialise ses écritures sous mutex, ouvre un fichier append, encode les enregistrements JSON ligne par ligne et vide son buffer. Le writer attribue sessionID, agentID, indicateur de branche, UUID, parentUUID et horodatage. Il conserve la première erreur d’append ; en cas d’erreur, la tête de chaîne n’avance pas. Une frontière de compaction est un type d’enregistrement distinct. Les messages et l’usage sont enregistrés indépendamment des tables PostgreSQL d’activités, nœuds et findings.

Conditions : Mutex au niveau de l’instance de store ; absence de fsync explicite dans Append lu.

Limite : Pas de preuve d’exactly-once global ni de commit commun transcript/blackboard. Les retours d’erreur de fermeture et tous les consommateurs de Writer.Err ne sont pas qualifiés.

Qualification : fait statique. Appuis : [05-A-P0176](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/transcript/transcript.go#L71-L101), [05-A-P0177](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/transcript/transcript.go#L187-L235).

<a id="05-a-k0137"></a>

**05-A-K0137 — 0006_activity_outbox.sql — contrat de migration**

File durable d’activités non insérées, sans FK d’exploration pour survivre à l’absence du parent. Payload JSON, erreur, tentatives et ordre par exploration/id ; le rejeu est un autre contrat.

Conditions : Migration au pin ; classification de sa responsabilité : Propriétaire

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0235](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0006_activity_outbox.sql#L1-L16).

<a id="05-a-k0162"></a>

**05-A-K0162 — Commandes opérateur, contrôle local et compensation**

Pause de tâche : verrou, revalidation, pause runtime puis persistance ; compensation du runtime si échec, et annulation de la conversation principale seulement après commit. Reprise via admission. Pour intent : résolution locale obligatoire ; un intent hérité est lisible mais non contrôlable. Reprise CAS paused→open avec notification. L’annulation d’un intent actif passe d’abord par contrôle du worker ; suppression douce garde résultats et raison, suppression dure délègue nettoyage des descendants exclusifs ; le planner reçoit l’événement.

Conditions : Contrat applicable au chemin applyTaskControlWithCause / applyIntentControl au commit ARTEX épinglé.

Limite : La commande en plusieurs étapes n’est pas une transaction distribuée ; la réponse ne garantit pas la réversibilité d’une action externe.

Qualification : fait statique. Appuis : [05-A-P0261](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_control.go#L92-L251).

<a id="05-a-k0163"></a>

**05-A-K0163 — Héritage : lignée directe et pagination hétérogène**

La liste simple et la résolution individuelle filtrent les intents hérités non terminaux et marquent la provenance. La variante paginée fusionne des pages locales et sources par ID global décroissant, avec total additionné et hasMore, mais ne contient pas le même filtre terminal. Son helper SQL générique sélectionne par exploration, type et résumé. La call-site observée dans agent/tools.go ne demande que les faits. Ainsi, ne pas promouvoir le contrat de lecture des intents terminaux à toutes les variantes génériques ; la différence est établie, pas une fuite opérationnelle démontrée.

Conditions : Contrat applicable au chemin ListByKindWithSources / ListByKindPageWithSources / GetNodeWithSources au commit ARTEX épinglé.

Limite : Le total et la page sont issus de requêtes distinctes ; la généralisation à de futurs consommateurs intent nécessite un contrôle dédié.

Qualification : fait statique. Appuis : [05-A-P0262](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go#L87-L186), [05-A-P0263](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L870-L905), [05-A-P0264](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1288-L1288).

<a id="05-a-k0164"></a>

**05-A-K0164 — Traces héritées et visibilité des activités**

Lecture locale d’abord. À défaut, l’ID global de nœud identifie son exploration source directe ; seules les activités des intents terminaux sont lues dans la source et marquées comme héritées. Les activités planner/main de la source ne sont pas assimilées à un historique worker transmissible. Le curseur appartient à la liste effectivement lue.

Conditions : Contrat applicable au chemin ActivityTraceWithSources / ActivityListWithSources / ActivityDetailWithSources au commit ARTEX épinglé.

Limite : Absence de données et absence de droit ne sont pas toujours différenciées dans la réponse ; la visibilité d’une trace n’accorde aucune mutation.

Qualification : fait statique. Appuis : [05-A-P0265](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go#L210-L288).

<a id="05-a-k0165"></a>

**05-A-K0165 — Recherche de traces et références d’actifs avec sources**

Recherche locale puis sources directes, union et tri des IDs ; la recherche globale est tronquée après fusion, dans l’ordre croissant des IDs. Lecture par ID côté source bornée aux intents terminaux. Les références d’actifs portent provenance et filtre terminal pour les intents hérités, puis tri décroissant des IDs.

Conditions : Contrat applicable au chemin ActivityTraceSearchAllWithSources / ActivityByIDsWithSources / AssetRefsWithSources au commit ARTEX épinglé.

Limite : Une liste plafonnée n’établit pas l’absence d’un résultat ; elle peut privilégier les traces anciennes.

Qualification : fait statique. Appuis : [05-A-P0266](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go#L320-L398).

<a id="05-a-k0220"></a>

**05-A-K0220 — Admission d’un intent : ordre des validations et effets partiels**

addOneIntent vérifie la description, puis hypothèse fermée, lease de mutation, gate constant, capacités, parents et interception des actifs. Une hypothèse peut être rouverte par le premier contrôle avant qu’un contrôle ultérieur refuse l’intent. Les parents sont recherchés localement ou dans les sources directes ; le contrôle porte sur le kind fact/finding, sans condition explicite de confiance, provenance ou état dans cette boucle. La commande fixe une priorité par défaut, stocke les IDs d’actifs, gains/consumes, attente et avertissements éventuels. La transaction AddIntent crée le nœud et ses ancres ; les arêtes de lignée viennent ensuite, et leurs erreurs sont ignorées. Sans parent, elle tente la liaison à la racine. Le lot traite indépendamment les items et renvoie des IDs nuls pour les refus ; le hook de reprise est déclenché si au moins un item est créé.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Pas de déduplication sémantique universelle, pas de transaction couvrant la réouverture d’hypothèse et toutes les arêtes, pas de garantie que le résultat de batch sans erreur globale signifie réussite de chaque item.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0427](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1330-L1458), [05-A-P0428](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1459-L1525), [05-A-P0429](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L226-L319).

<a id="05-a-k0221"></a>

**05-A-K0221 — Atomicité locale des nœuds et validation concurrente des ancres**

AddNode insère le nœud et les ancres dans une transaction. Pour un fait, la validation préalable charge les IDs d’actif dans un ordre stable et pose des verrous FOR KEY SHARE ; une référence absente interrompt la création, et une suppression concurrente ne peut pas faire disparaître un actif validé avant le commit. Les autres kinds s’appuient sur les FK lors de l’insertion. Le lien de causalité n’est pas dans AddNode : les commandes de haut niveau le créent séparément, parfois en ignorant son erreur. Une ancre seule n’indique pas une preuve ni même une affiliation de l’actif à la tâche.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : La protection des ancres n’est pas une transaction de l’ensemble des sorties d’un intent. Le cas d’une suppression après commit demeure possible.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0430](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L226-L319), [05-A-P0431](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L320-L345).

<a id="05-a-k0222"></a>

**05-A-K0222 — Fencing : acquisition, renouvellement, reprise et règlement**

Le frontier ordonne les intents open par priorité décroissante puis ID croissant. Le claim est une mise à jour conditionnelle open→running qui écrit propriétaire, token frais et heartbeat ; le chemin depuis paused possède également un nouveau token. Un sweep utilise l’horloge SQL pour remettre open les running expirés ou legacy sans heartbeat et efface le token. Le renouvellement et le règlement exigent état running et token courant ; le règlement normal libère le token et renseigne completed_at selon l’état terminal. Un échec de mise à jour est distingué entre token perdu et conflit d’état à partir d’une relecture. Le worker renouvelle périodiquement ; une perte de claim annule son contexte, les autres erreurs de heartbeat sont retentées jusqu’à expiration. L’autorité d’écriture d’un résultat d’état est le token, non le nom du worker.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : La relecture du diagnostic n’est pas une nouvelle transaction de règlement. Le fencing ne protège pas à lui seul tous les appels d’outils ni les effets externes déjà produits. Plusieurs setters historiques ne possèdent pas de token ; ne pas leur donner la même autorité.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0432](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L391-L460), [05-A-P0433](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1294-L1459), [05-A-P0434](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1081-L1203).

<a id="05-a-k0223"></a>

**05-A-K0223 — Règlement du worker : causes distinctes, reprise et notifications**

runIntent installe le contexte de tâche et d’intent, le heartbeat, le garde d’état et sa libération ; les retries modèle ne sont permis que pendant un run encore admissible. Après l’arrêt du heartbeat : absence de contexte admissible retourne open ; pause explicite/handoff donne paused ; cancel parque paused pour que l’API fasse le nettoyage ; claim perdu abandonne le règlement ; pause de tâche rend open ; timeout/settlement épuise ; fin de tâche ou kill donne stopped ; shutdown conserve running pour récupération par expiration. En terminaison ordinaire, erreur donne blocked, limites de tours/temps exhausted, autrement done ; quota indisponible reçoit un motif spécifique. La notification de fin réveille le planner ; une erreur de règlement non classée claim lost peut être suivie d’une notification malgré l’échec SQL. Les faits et findings écrits pendant le run restent distincts du règlement.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le token ne constitue pas une garantie exactly-once des outils ; l’arrêt d’un contexte ne rétracte pas un effet externe ou une sortie déjà commise. Les branches de transition sont à considérer comme contrats distincts.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0435](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1231-L1481), [05-A-P0436](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1384-L1459).

<a id="05-a-k0224"></a>

**05-A-K0224 — Suppression logique et suppression exclusive du sous-graphe**

SoftDeleteIntent verrouille l’intent, vérifie un état actif, inscrit deleted et motif, conserve la lignée, les sorties et les activités ; les side sessions sont nettoyées dans la transaction. CancelIntent verrouille la racine et calcule une fermeture par point fixe : elle descend seulement via yields/derived_from, ajoute un descendant non protégé lorsque tous ses parents entrants appartiennent à l’ensemble supprimé. Toutes les relations entrantes comptent, y compris covers, ce qui préserve les membres partagés avec un digest. Les goals et faits origin sont protégés. Les cycles non absorbables peuvent rester conservés. Les activités d’intents supprimés sont agrégées par jour avant nettoyage pour conserver la consommation ; les findings autonomes sont supprimés avant leurs nœuds et les FK nettoient les arêtes. Le nombre de suppressions est contrôlé.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le verrou initial porte sur l’intent racine, pas tout le graphe ; le modèle dépend de l’arrêt préalable du worker et des autres écritures. Aucun rollback d’un effet externe. La présence d’un digest peut changer l’ensemble exclusif, distinct de la lignée métier seule.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0437](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L475-L528), [05-A-P0438](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L529-L700).

<a id="05-a-k0225"></a>

**05-A-K0225 — Héritage : portée directe, état terminal et lignée visible**

DirectSourceStores résout à chaque lecture les relations vers des tâches vivantes, sans récursion ni copie. Les helpers de détail/trace héritée n’exposent que les intents done, blocked, exhausted, stopped ; deleted est exclu. Cette condition est évaluée à la lecture : un intent terminal peut rouvrir, il n’est pas immuable globalement. Les faits/findings sources peuvent servir de contexte ; les mutations et preuves de but sont locales. Le helper paginé générique ne reproduit pas partout le filtre terminal (l’appelant de faits observé ne demande pas des intents). La lignée d’un finding traverse les arêtes amont par UNION récursif, puis filtre les nœuds par exploration ; une extrémité source peut donc ne pas être projetée avec son arête. Les deux requêtes de lignée ne sont pas un instantané commun. FactOnlyIntents identifie des intents terminaux avec yields de faits sans yields de finding ; c’est un signal de revue, pas une vulnérabilité démontrée.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Une lecture héritée n’est ni une transplantation de preuves ni une permission d’écriture. L’ensemble de lignée peut être incomplet par projection et par concurrence.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0439](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go#L1-L186), [05-A-P0440](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1136-L1293).

<a id="05-a-k0248"></a>

**05-A-K0248 — Activité : write-through, outbox de secours et visibilité dégradée**

L’Engine tente trois fois AppendActivity avec attente courte croissante. En cas de succès, il publie l’activité enrichie de l’ID durable et d’une date. En cas d’échec, il journalise le drop, augmente le compteur et tente EnqueueActivity en secours ; le message publié indique une erreur et n’a pas d’ID de persistance. Le flux temps réel et le journal durable n’ont donc pas toujours les mêmes événements au même instant. Le rattachement au node_id de l’intent et à l’exploration est apporté par le contexte d’exécution.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le secours n’est pas une garantie exactly-once ; une erreur de commit ambiguë ou du fallback peut produire des divergences. Une activité non persistée n’est pas une preuve admissible par simple présence dans le flux.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0493](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L721-L798), [05-A-P0494](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1231-L1277).

### 11.4. DG-04 — Tâches, scopes et backlog

<a id="05-a-k0013"></a>

**05-A-K0013 — Sociétés et scopes**

Une société est associée à un actif par company_id avec provenance explicit ou scope. Les anciennes lignes sans provenance sont migrées explicit. Le scope société représente domaine, IP, CIDR, ICP ou keyword avec payloads exclusifs et unicité par société et valeur.

Conditions : L’association explicite préserve une attribution historique manuelle.

Limite : La société n’est pas une frontière d’autorisation démontrée ; keyword déclaré ne signifie pas match dans toutes les vues.

Qualification : fait statique. Appuis : [05-A-P0015](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L105-L149).

<a id="05-a-k0014"></a>

**05-A-K0014 — Résolution et reconstruction de l’attribution**

La reconstruction ne remet à zéro que les affiliations dérivées, puis applique domaine racine exact, réseau le plus spécifique, ICP normalisé ; les égalités sont départagées par ID société. La résolution ponctuelle suit cet ordre lorsque tous les arguments sont fournis. Le chemin sous-domaine recherche d’abord domaine/ICP puis IP seulement en repli : une divergence ponctuelle avec la reconstruction est donc possible.

Conditions : L’affiliation explicite existante reste protégée par les upserts. L’écart d’ordre est une inférence à partir des appels lus, à confronter à un oracle ciblé.

Limite : Aucune mesure de fréquence ou validation dynamique ; analyse de keyword et des règles complètes à poursuivre.

Qualification : inférence étayée. Appuis : [05-A-P0016](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L508-L583), [05-A-P0017](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies.go#L734-L783), [05-A-P0018](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L476-L579).

<a id="05-a-k0015"></a>

**05-A-K0015 — Association tâche-actif et provenance**

Le couple tâche/source est unique et non réflexif. Les associations task_ids restent une autorité de compatibilité ; le trigger crée une provenance système générique pour les tâches vivantes et retire les liens qui ne correspondent plus au tableau. Le lien enrichi porte source, résumé et nœud optionnel.

Conditions : La suppression des tâches ou des actifs entraîne les cascades prévues ; la suppression du nœud source laisse une référence nulle.

Limite : Le schéma ne démontre ni absence de cycles indirects dans task_relations ni invariant global sur task_ids.

Qualification : fait statique. Appuis : [05-A-P0019](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L663-L710).

<a id="05-a-k0016"></a>

**05-A-K0016 — Enrichissement de provenance**

Une attribution enrichie requiert un actif déjà associé à une tâche vivante. La source est normalisée, le résumé borné ; une mise à jour sans identifiant de nœud préserve le nœud source précédent. Aucune ligne affectée donne une erreur.

Conditions : Le chemin ne crée ni ne supprime l’actif.

Limite : Les opérations attach/detach et leur transaction restent à étudier.

Qualification : fait statique. Appuis : [05-A-P0020](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L79-L132).

<a id="05-a-k0017"></a>

**05-A-K0017 — Héritage direct**

Les relations sont lues à chaque appel et filtrent les tâches supprimées. Les sources directes seules sont accessibles ; les nœuds hérités sont étiquetés avec leur origine. Les deux chemins ListByKindWithSources et GetNodeWithSources excluent les intents hérités non terminaux (terminaux : done, blocked, exhausted, stopped). La pagination fusionne les résultats par ID global décroissant.

Conditions : Le résultat reste une vue, sans copie de nœud et sans transfert d’autorité.

Limite : Le filtre terminal de la pagination dépend des auxiliaires non lus ; pas de généralisation à toutes les routes.

Qualification : fait statique. Appuis : [05-A-P0021](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources.go#L11-L186).

<a id="05-a-k0018"></a>

**05-A-K0018 — Scope déclaré et arriéré**

La couverture avec sources et le backlog reposent sur le même ensemble cible : union des actifs correspondant aux scopes admissibles et des actifs ancrés à des facts dans la tâche ou ses sources directes. Le backlog est la différence avec les actifs ancrés à un fact. Les auto-scopes isolés hors d’un domaine ou réseau explicitement déclaré ne comptent pas dans la première branche. list_assets utilise une CTE distincte sans union des facts, avec correspondance IP sur le domaine littéral et sans le filtre declaredScopeFilter dans le SQL lu.

Conditions : La population déduplique par actif ; le nombre et la page du backlog sont deux requêtes. Le scope est une notion d’inventaire et non d’autorisation.

Limite : Le type keyword n’apparaît pas dans les prédicats de correspondance lus ; possible différence entre scope affiché et population mesurée. Aucune garantie de snapshot entre requêtes.

Qualification : fait statique. Appuis : [05-A-P0022](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L1-L203).

<a id="05-a-k0068"></a>

**05-A-K0068 — Périmètre déclaré, auto-déduit et expansion**

Les sources auto/agent/manual codent la provenance de l’entrée de scope, pas une autorisation de réseau. Le store déduit l’auto-scope de la granularité de l’item explicitement enregistré ; il n’étend pas automatiquement le périmètre lors des side effects. AddAgentScope normalise les valeurs et marque expanded si une nouvelle règle élargit un périmètre déjà déclaré.

Conditions : Un domaine racine couvre ses descendants, un sous-domaine déclaré n’est exact que pour le test de couverture de scopeRowCovers, un CIDR couvre un sous-réseau de même famille ; une entreprise peut couvrir des domaines par ses règles. Si aucun scope déclaré n’existe, l’expansion est false. Si la lecture de scope échoue, l’extension agent est marquée expanded. ON CONFLICT DO NOTHING conserve la ligne existante.

Limite : Une ligne auto déjà présente peut empêcher l’insertion d’une ligne agent/manual de même identité : la clé d’unicité n’inclut pas source. Il faut distinguer l’intention du retour de l’upsert effectif. Analyse statique, interaction à tester ultérieurement.

Qualification : fait statique. Appuis : [05-A-P0099](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L64-L153), [05-A-P0100](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L154-L314).

<a id="05-a-k0069"></a>

**05-A-K0069 — Lecture des associations d’intents et provenance héritée**

IntentAssets matérialise les couples intent–actif à partir des ancrages, pas à partir de la liste d’actifs attachés à la tâche. Le contexte est local plus sources directes ; seuls les intents historiques terminaux des sources sont visibles. La provenance d’association est jointe sur la tâche qui possède l’intent ; en son absence un libellé anchor est fourni.

Conditions : Les assets sont enrichis par un libellé selon le type. Le résultat transporte intent_id, asset_id, source_task_id, inherited, source et source_node_id ; les résultats locaux précèdent les hérités.

Limite : Cette vue ne rend pas les intents hérités exécutables et ne compte pas les actifs testés. La présence d’un lien ne certifie pas l’observation.

Qualification : fait statique. Appuis : [05-A-P0101](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets.go#L374-L426).

<a id="05-a-k0109"></a>

**05-A-K0109 — Modèle de populations : formules explicites et asymétrie des jointures**

Soit C(T) l’ensemble de la tâche vivante et de ses sources directes vivantes. Soit S(T) l’ensemble distinct des actifs correspondant aux scopes de C(T) dans contextCoverageCTE, avec filtre declaredScopeFilter, et F(T) l’ensemble distinct des actifs ancrés à un nœud de kind fact des explorations de C(T). D(T)=S(T)∪F(T) est la population cible de la couverture, N(T)=F(T) la population testée (chaque élément de F est inclus dans D par construction), B(T)=D(T)\F(T) le backlog. Le calcul par type partitionne D ; pct est une fraction N/D si D>0, sinon NULL. La bibliothèque list_assets utilise une autre CTE : union des scopes, sans union des facts, sans le filtre declaredScopeFilter dans la CTE lue, et avec IP littérale du champ domain comme alternative à ip. Les lignes keyword ne figurent pas dans les branches de jointure de ces CTE.

Conditions : Les lectures de scopes, agrégat et backlog ne constituent pas une transaction repeatable read commune ; le count et la page backlog sont deux requêtes. Les ancrages fact ne filtrent pas par confiance ni subtype dans cette CTE.

Limite : N(T) est un proxy de contact, non un résultat validé ; B et bibliothèque ne sont pas égaux en général. Une modification concurrente peut décaler count et page.

Qualification : fait statique. Appuis : [05-A-P0178](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L12-L93), [05-A-P0179](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L126-L203).

<a id="05-a-k0110"></a>

**05-A-K0110 — Révision des chaînes de ressources : garde contre retours tardifs**

Une erreur de quota se traite sous transaction avec verrou de ligne sur la tâche. Si le callback porte une révision différente de la révision courante, il retourne Stale sans muter la chaîne. Un profil disparu de la chaîne ne doit pas influencer la nouvelle configuration. Une chaîne sans actif reste épuisée. Le profil concerné est marqué quota_exhausted, puis, s’il est actif, le prochain ready est choisi selon l’ordre et la politique de rotation ; le pointeur actif et la révision sont actualisés ensemble, ou vidés si la chaîne est épuisée. Un retour tardif d’un autre profil ne déplace pas le pointeur actif.

Conditions : Il s’agit de la dépendance de continuité du backlog, pas d’une étude du fournisseur LLM ni de toutes les règles d’admission.

Limite : La garde de révision concerne cette transaction de chaîne ; elle n’est pas automatiquement une garde de tous les writes d’un worker.

Qualification : fait statique. Appuis : [05-A-P0180](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_context.go#L484-L563).

<a id="05-a-k0147"></a>

**05-A-K0147 — 0016_chat_bridge_access.sql — contrat de migration**

Sélection durable d’une tâche par conversation externe ; FK tâche et cascade. Ne constitue ni lignée ni héritage.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière consommateur

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0245](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0016_chat_bridge_access.sql#L1-L21).

<a id="05-a-k0155"></a>

**05-A-K0155 — Création de tâche avec sociétés et sources directes**

Sous verrou de mutation des scopes, la création vérifie toutes les sociétés demandées, ajoute une ligne task_scope par société puis associe les actifs actuellement attribués. Le trigger crée les liens génériques ; l’upsert suivant précise la provenance company et son motif. Une relation source exige une tâche existante non supprimée, un ID positif distinct, non dupliqué. Le lien désigne une source directe ; il ne copie pas l’historique ni ne donne un droit d’écriture dans cette source.

Conditions : Contrat applicable au chemin insertTaskCompanies et insertTaskRelations au commit ARTEX épinglé.

Limite : L’association initiale reflète un état commis au moment de création, et non une copie immuable de l’inventaire.

Qualification : fait statique. Appuis : [05-A-P0254](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L288-L378).

<a id="05-a-k0160"></a>

**05-A-K0160 — Admission de tâche et barrière d’exécution**

La décision d’admission est sérialisée par le verrou de concurrence, revalide le pointeur de tâche et la barrière de suppression, puis réserve une opération en cours. Un travail déjà admis n’est pas mis en file uniquement parce que la limite a baissé. Une tâche réouverte ou en file est mise en pause côté moteur avant la mutation persistée, afin d’éviter la fenêtre où un worker réclame un intent avant la file. Le statut persisté attendu est contrôlé. Si le commit échoue, l’état moteur antérieur est compensé lorsque possible. Les tâches FIFO prêtes préexistantes passent avant un nouveau travail. Réouverture après timeout réinitialise horloge et garde de settlement.

Conditions : Contrat applicable au chemin admitTaskWhen au commit ARTEX épinglé.

Limite : La compensation n’annule pas des effets externes déjà produits ; les politiques de scheduling détaillées appartiennent aussi à 04.

Qualification : fait statique. Appuis : [05-A-P0259](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goals.go#L128-L238).

<a id="05-a-k0161"></a>

**05-A-K0161 — Admission de buts : validation structurée et repli**

Le décomposeur travaille avec le runtime LLM de la tâche. Un résultat structuré doit fournir au moins un but non vide. En absence de fournisseur seulement, le système crée un but brut local, le lie à la racine si possible et laisse la tâche vivante. Une décomposition invalide produite par un fournisseur réellement disponible n’emprunte pas ce repli.

Conditions : Contrat applicable au chemin createGoals au commit ARTEX épinglé.

Limite : Un texte non vide et un appel structuré ne prouvent ni qualité ni satisfaisabilité sémantique du but ; lien racine du repli best effort.

Qualification : fait statique. Appuis : [05-A-P0260](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goals.go#L377-L441).

<a id="05-a-k0183"></a>

**05-A-K0183 — API de rattachement explicite et distinction scope/identités**

Le corps est limité à 512 KiB. L’appel accepte soit des IDs, soit des scopes, jamais les deux simultanément ; il délègue au store correspondant et notifie la tâche après succès. La suppression du lien ne signifie pas suppression de l’actif global ; association absente → 404. La liste IntentAssets a une route distincte.

Conditions : Contrat applicable au chemin attachTaskAssets / detachTaskAsset / taskIntentAssets au commit ARTEX épinglé.

Limite : Le handler n’établit pas à lui seul une barrière d’opération similaire à task_control ; le store et les chemins concurrents doivent être évalués séparément.

Qualification : fait statique. Appuis : [05-A-P0284](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_assets.go#L1-L109).

<a id="05-a-k0185"></a>

**05-A-K0185 — Délimitation : db/asset_intercept.go**

Stockage des règles globales, CRUD et métadonnées ; la décision de garde est dans le matcher et son application dans les consommateurs. Frontière 09.

Conditions : Fichier intégral lu.

Limite : Ne pas attribuer à ce fichier une garantie du consommateur.

Qualification : fait statique. Appuis : [05-A-P0286](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_intercept.go#L1-L81).

<a id="05-a-k0187"></a>

**05-A-K0187 — CRUD global des règles de garde**

Le serveur valide l’ID et la forme des règles ; exact IP/CIDR ont un contrôle syntaxique, les formes textuelles sont laissées au matcher. Les mutations délèguent au store, sans exécuter une décision de garde. Les réponses de suppression/toggle ne valent pas preuve d’application de la règle.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Frontière 09 ; ce handler ne qualifie pas la chaîne d’interception.

Qualification : fait statique. Appuis : [05-A-P0385](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/asset_intercept.go#L1-L157).

<a id="05-a-k0201"></a>

**05-A-K0201 — Contexte de tâche : lecture du curseur et appartenance**

La chaîne explicite, le curseur actif, la révision et les entrées sont projetés ensemble. Un curseur nul sur chaîne non vide signifie épuisement, non absence de configuration ; ne pas le réparer en sélectionnant une ancienne entrée disponible. La projection distingue état default, ready et chain_exhausted, et conserve la raison de la dernière exhaustion. L’hydratation de liste réalise trois requêtes bulk, et non trois requêtes par tâche.

Conditions : Hydratation d’une tâche ou d’une liste de tâches ; chaînes et relations persistées.

Limite : Cohérence de la lecture chaîne/curseur dans une requête ; les sources et sociétés chargées séparément ne constituent pas une transaction commune. Configuration LLM et orchestration générale relèvent aussi de 04.

Qualification : fait statique. Appuis : [05-A-P0402](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_context.go#L12-L264).

<a id="05-a-k0202"></a>

**05-A-K0202 — Relations directes et autorité des sociétés**

TaskSourceIDs projette les lignes de relations dans l’ordre création/ID ; TaskSources joint les tâches non supprimées et retourne leur identité et exploration. Les IDs de sociétés sont lus dans les lignes task_scope de type company ; celles-ci sont la source d’autorité, pas une liste concurrente sur la tâche. Les lectures différenciées peuvent donc ne pas donner une liste identique dans un contexte de suppression.

Conditions : Une tâche possède des relations directes et des règles scope de type company.

Limite : La lecture des relations ne prouve pas l’accès à une source supprimée ni une propagation transitive ; chaque consommateur applique son contrat.

Qualification : fait statique. Appuis : [05-A-P0403](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_context.go#L265-L417).

<a id="05-a-k0203"></a>

**05-A-K0203 — Mutation de chaîne : fencing par révision et transition de travail**

Le remplacement verrouille d’abord la tâche puis les références profil, supprime et recrée les entrées dans une seule transaction. Le profil actif doit appartenir à la liste ; défaut première entrée, liste vide curseur nul et retour aux mécanismes de repli. La révision augmente. L’application d’une exhaustion à révision attendue ignore une ancienne révision ou une entrée disparue ; si le curseur a déjà avancé, l’ancienne entrée peut être marquée épuisée sans déplacer à nouveau le curseur. L’entrée active épuisée sélectionne l’entrée prête suivante ou la première prête selon rotation, sinon le curseur devient nul ; champs courant et compatibilité sont synchronisés. Le motif d’erreur est borné à 1000 octets UTF-8. Le store peut aussi bloquer un intent pour une raison et réouvrir les intents bloqués ayant cette raison.

Conditions : Tâche vivante ; configuration explicite modifiable y compris après terminaison, hors tâche supprimée.

Limite : L’ancien overload sans révision existe ; SetIntentBlockedReason n’est pas un CAS avec token de claim. Ne pas généraliser ce fencing à tous les chemins de mutation ; les appels et transitions d’exécution relèvent aussi de 04.

Qualification : fait statique. Appuis : [05-A-P0404](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_context.go#L418-L596).

<a id="05-a-k0218"></a>

**05-A-K0218 — Expansion de scope : diagnostic de provenance, non autorisation**

AddAgentScope résout société par ID/nom, normalise les domaines et les réseaux, et traite les formes ICP/mot-clé. Pour une provenance agent, l’expansion est évaluée relativement aux règles non auto ; sans règle déclarée l’expansion est false, en cas d’erreur de lecture true. Les tests de containment sont spécifiques aux types (domaine racine et sous-domaine, réseau contenant, règles exactes) ; une société peut couvrir un domaine par ses règles de domaine. Le calcul est antérieur à l’upsert et n’est pas une réservation du périmètre. La visibilité des sources inclut les règles de tâches directes, mais ListTaskScopeWithSources ne restitue pas l’attribut Expanded dans sa sélection.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le booléen ne prouve pas l’autorisation d’exécuter et ne constitue pas un invariant transactionnel. Le contrôle de cible/exécution demeure une autre frontière.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0423](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L154-L314), [05-A-P0424](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L94-L125).

<a id="05-a-k0243"></a>

**05-A-K0243 — Suppression de tâche : protection des actifs partagés et callback interstore**

DeleteTaskCascadePrepared verrouille la tâche et, si suppression d’actifs ou callback de préparation, prend des verrous de table assets/anchors qui bloquent les écritures concurrentes. Le callback de sélection de Traffic précède les suppressions SQL. Les actifs candidats sont l’union des task_ids et des ancres de l’exploration, et les références d’autres tâches vivantes les protègent. La suppression des actifs non partagés est suivie du détachement des restants ; ce dernier est dans la branche deleteAssets. Findings et LLM records sont optionnels ; la consommation historique est conservée. Les pins sont révoqués et les requêtes cible réglées avant suppression des tâches/explorations.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Un effet externe du callback ne bénéficie pas du rollback PostgreSQL. Sans deleteAssets, le tableau historique peut conserver des IDs devenus obsolètes, même si les FK des liens sont nettoyées.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0482](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L601-L716), [05-A-P0483](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L675-L722).

### 11.5. DG-05 — Faits, capacités, hypothèses et buts

<a id="05-a-k0019"></a>

**05-A-K0019 — Contrat structurel du fact**

record_fact publie une liste de facts non vide, chaque item est autonome. La forme historique unitaire et le défaut intent_id au sommet sont tolérés ; tout autre champ au sommet d’un batch est rejeté. Les clés sont sensibles à la casse ; les erreurs structurelles précèdent toute écriture.

Conditions : La validation exacte précède le décodage ; un item doit être un objet.

Limite : Ne vaut pas comme transaction globale de validation sémantique du batch.

Qualification : fait statique. Appuis : [05-A-P0023](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input.go#L106-L194).

<a id="05-a-k0020"></a>

**05-A-K0020 — Ancrages déclarés testés**

asset_ids et tested_asset_ids sont deux noms d’un même ensemble de références d’actifs positifs, triés et dédupliqués. Si les deux sont fournis, ils doivent être égaux après normalisation ; aucune union silencieuse.

Conditions : L’omission est admise ; l’existence est vérifiée à AddNode pour fact.

Limite : Un ancrage n’établit pas à lui seul un test effectif ni sa portée.

Qualification : fait statique. Appuis : [05-A-P0024](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_assets.go).

<a id="05-a-k0021"></a>

**05-A-K0021 — Source, confiance et provenance**

La source déclarée (target_response, tool_output, third_party_intel, operator_input, inference par défaut) diffère de l’origine du rédacteur et de la confiance. Le serveur tente de relier des citations exactes à une activité de l’intent local : lignes uniques de 12 caractères Unicode au minimum, 20 au plus ; tool_output exige tool_result et operator_input une citation d’un vrai message opérateur. Une observation non corroborée devient inférence si sa source prétendait être directe et sa confiance observed est rétrogradée. Le fact peut néanmoins être enregistré confirmed.

Conditions : Une source inconnue est rejetée ; summary non vide ; l’intent référencé doit être local. La provenance peut être recorded_activity, operator_input ou unverified.

Limite : La concordance textuelle est une preuve de provenance limitée, non une démonstration de la conclusion ; target_response ne suffit pas pour prouver un but.

Qualification : fait statique. Appuis : [05-A-P0025](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1880-L2071), [05-A-P0026](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1831-L1914).

<a id="05-a-k0022"></a>

**05-A-K0022 — Écriture partielle des observations**

Le batch exécute les items un à un après validation structurelle ; il renvoie des IDs alignés avec les entrées, zéro et erreur indexée pour les échecs. Les succès restent persistés. Un hint est un nœud active avec texte et ancrages facultatifs ; les références Traffic sont conditionnées au réglage de binding.

Conditions : Réessayer seulement les items en erreur ; les écritures ne sont pas une transaction batch unique.

Limite : L’erreur de création du lien yields du fact est ignorée dans recordOneFact ; le succès ne garantit pas la lignée complète.

Qualification : fait statique. Appuis : [05-A-P0027](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2083-L2181).

<a id="05-a-k0023"></a>

**05-A-K0023 — Hypothèses**

Une hypothèse est un fact avec subtype et statut métier open/closed. Créer exige un texte ; fermer exige une raison ; rouvrir exige à la fois un nouvel élément et une justification. La mise à jour cible un nœud local et change son payload. Certaines clôtures de découverte exigent une preuve de couverture supplémentaire.

Conditions : Le statut métier est distinct de l’état confirmed du fact porteur.

Limite : Les textes justificatifs ne prouvent pas leur vérité ; le garde de découverte et le rejet des variantes fermées ne sont pas entièrement analysés.

Qualification : fait statique. Appuis : [05-A-P0028](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L13-L145).

<a id="05-a-k0024"></a>

**05-A-K0024 — Capacités et frontière de permission**

Une capacité est un fact spécialisé : held, required ou closed, avec détenteur, action, objet, précondition, preuve et confiance. Une capacité held reçoit verified si elle a une référence de nœud valide fact/finding (local ou source directe) ou une liste de références Traffic non vide ; les autres statuts ne sont pas verified. Les intents déclarent consommation et gains ; selon le mode strict ou shadow, une capacité fermée consommée ou l’absence de gains conduit à rejet ou avertissement.

Conditions : Raison requise pour closed ; lecture des capacités fermées bornée à 500 facts dans ce contrôle.

Limite : Verified est une condition locale faible : ce chemin ne valide ni la vérité de l’assertion ni l’existence des références Traffic ; une capacité n’est pas une permission donnée à l’agent.

Qualification : fait statique. Appuis : [05-A-P0029](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L43-L209).

<a id="05-a-k0025"></a>

**05-A-K0025 — Décomposition structurée des buts**

Le décomposeur compare les IDs de goals avant/après, exige un nouveau goal persisté avec texte non vide et ne considère pas du texte libre comme résultat. Il dispose des outils de buts et contraintes, et du scope si le contexte le permet. Il autorise au plus une relance stricte si aucun nouveau but n’est trouvé. La session est identifiée par exploration, le nombre de tours est borné à huit.

Conditions : La lecture des goals est bornée à 10 000. Une erreur de fournisseur ou absence de résultat structuré est remontée.

Limite : Les contraintes/scopes déjà écrits peuvent survivre à un échec ultérieur ; le contrat complet de set_goals reste à lire.

Qualification : fait statique. Appuis : [05-A-P0030](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/goals.go#L120-L268).

<a id="05-a-k0026"></a>

**05-A-K0026 — Admissibilité de la preuve de but**

Le goal et l’evidence doivent être locaux. Pour un fact ordinaire, il faut observed, source/provenance compatibles et activité de type attendu réellement présente dans cette exploration. target_response, inférence et provenance historique non vérifiée sont refusées. Pour operator_input, le résumé normalisé doit être inclus dans la citation. Le finding doit passer le filtre de triage puis la vérification de preuve Traffic actuelle ; le subtype capability possède son chemin spécifique via verified. Le succès relie preuves et objectif et marque met ; si tous les goals lus sont met, un indicateur runtime de fin est posé.

Conditions : Le triage exclut false_positive, duplicate et ignored. Le contrôle final examine au plus 1000 goals. Les refus probatoires ne suppriment pas les objets.

Limite : Link et SetNodeState sont des appels distincts dont les erreurs sont ignorées ; aucune atomicité preuve→met ni validité sémantique universelle établie.

Qualification : fait statique. Appuis : [05-A-P0031](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1548-L1688).

<a id="05-a-k0070"></a>

**05-A-K0070 — Objectifs : deux auteurs, même stockage, effets différents**

Les buts sont des nœuds goal, initialement open, dont le payload contient text et une classe facultative. set_goals ajoute, ne remplace pas : les items invalides sont isolés et les callbacks de notification/revive dépendent de l’agent. Les commandes humaines utilisent le même store et créent/éditent/suppriment des buts sous barrière d’opération de tâche.

Conditions : Création et modification humaines notifient et relancent la tâche ; suppression notifie sans revive. Le lien racine spawns est écrit après la création et son erreur est ignorée. UpdateGoalPayload remplace le payload mais ne change ni l’état ni les arêtes ; DeleteGoal supprime la ligne locale et ses dépendances FK.

Limite : Une édition d’un but déjà met ne prouve pas une réévaluation atomique de sa preuve précédente. Le contrôle de suppression au serveur protège une opération de tâche, pas toutes les écritures simultanées.

Qualification : fait statique. Appuis : [05-A-P0102](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L2192-L2298), [05-A-P0103](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goals_api.go#L11-L173), [05-A-P0104](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L346-L376).

<a id="05-a-k0071"></a>

**05-A-K0071 — Clôture globale : garde distincte de l’absence de buts ouverts**

goal_met ne ferme pas une simple ronde : il lit les buts locaux et exige que chaque état lu soit met. Une tâche sans nœud goal conserve le comportement de clôture globale historique. Un goal abandoned est donc rejeté par cette garde, alors que HasOpenGoal ne le considère plus ouvert.

Conditions : Une erreur de lecture refuse la clôture. Les déclarations d’épuisement de surface passent aussi par le contrôle de découverte. La liste est plafonnée à 1000 ; GoalMet est d’abord un indicateur sur ToolSet et non une transaction de statut tâche.

Limite : La différence entre abandon, satisfaction et fin d’exécution doit rester explicite. La preuve sémantique du motif de clôture n’est pas automatiquement démontrée par la seule présence du texte.

Qualification : fait statique. Appuis : [05-A-P0105](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1689-L1722), [05-A-P0106](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1325-L1354).

<a id="05-a-k0072"></a>

**05-A-K0072 — Hypothèses fermées : réouverture et validation non transactionnelle**

Le contrôle d’une nouvelle intention cherche un fact subtype hypothesis fermé, soit par ID, soit par direction normalisée égale. Il exige de nouveaux éléments et une raison de réouverture. Si ces champs sont présents il met à jour le payload pour le rouvrir, avant que les validations restantes de création d’intent ne soient terminées.

Conditions : La recherche est locale et bornée à 500 facts ; erreur de lecture ou absence renvoie nil. La mutation de réouverture ignore son erreur. La projection sépare open et closed avec leur motif.

Limite : La garde est une heuristique de déduplication et d’audit, non un invariant global d’unicité des hypothèses. Une réouverture peut subsister si la création d’intent échoue ensuite.

Qualification : fait statique. Appuis : [05-A-P0107](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L146-L221).

<a id="05-a-k0073"></a>

**05-A-K0073 — Contraintes textuelles de tâche**

Les contraintes allow/deny sont stockées indépendamment des buts et du scope, avec ID, texte, origine et date. Elles appartiennent à l’exploration et sont lues en ordre stable (allow puis deny, ID croissant). Le store autorise ajout, modification et suppression, vérifie le kind et limite les mutations à l’exploration propriétaire.

Conditions : La base distingue allow/deny ; l’origine par défaut est system. Une modification/suppression ne touchant aucune ligne renvoie une erreur.

Limite : Une contrainte textuelle n’est pas à elle seule une règle technique d’autorisation ; la politique d’interception et d’admission demeure une autre responsabilité.

Qualification : fait statique. Appuis : [05-A-P0108](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/constraints.go#L11-L86).

<a id="05-a-k0074"></a>

**05-A-K0074 — Artefact de découverte et niveau de preuve**

Une déclaration de complétude de découverte peut être conditionnée par un artefact structuré enregistré comme fact spécialisé. Le validateur exige cinq catégories renseignées et un seuil numérique minimal de 50 pour la première catégorie. Il ne valide pas les résultats réels de chaque vérification ni l’exhaustivité sémantique. Le lookup recherche les facts spécialisés locaux, et rattache leur surface/hôte à la déclaration ou au contexte d’origine.

Conditions : La recherche est plafonnée à 500 facts. Sans artefact complet, la déclaration est refusée ; si aucun hôte n’est extrait, un artefact complet suffit à cette garde. Le fact spécialisé est créé confirmed, avec source/confiance déclarées, mais sans provenance_activity_id dans ce chemin ; son arête yields est best effort.

Limite : Le contrôle est une qualité de structure et de cohérence déclarative, distincte du proof gate de fact ordinaire. Pas de recette de test ni de reproduction des moyens de découverte.

Qualification : fait statique. Appuis : [05-A-P0109](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/discovery_gate.go#L15-L78), [05-A-P0110](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/discovery_gate.go#L154-L283).

<a id="05-a-k0111"></a>

**05-A-K0111 — Brief local : trois fenêtres de connaissance et l’état du bail**

Le brief initialise explicitement toutes ses collections. Il obtient les statuts de baux d’un garde injecté, ou du contexte ; un actor de contexte peut déterminer l’identifiant de tâche utilisé pour ces statuts. Il sélectionne les buts autres que met dans une fenêtre de 50, les intents open/running/paused dans une fenêtre de 100 et inclut leur holder. Il extrait hypothèses ouvertes et capacités détenues/requises. Les cinq derniers facts non capacité/hypothèse sont sélectionnés parmi 100, les cinq derniers findings parmi 25 ; les résumés sont tronqués à 160. Chaque lecture erronée peut laisser une section vide sans invalider les autres.

Conditions : La projection porte sur le store local, pas une copie exhaustive du contexte des sources. Le test de but autre que met inclut potentiellement abandoned, contrairement à HasOpenGoal.

Limite : Section vide ≠ absence démontrée ; champ holder de l’intent ≠ réservation du bail de mutation.

Qualification : fait statique. Appuis : [05-A-P0181](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L34-L154).

<a id="05-a-k0112"></a>

**05-A-K0112 — Précontrôle d’intent : la décision de planification ne réserve pas un bail**

Le précontrôle de création ne s’applique que si le garde de mutation est activé, disponible et rattaché à une tâche. Il distingue les intentions présumées mutantes par une classification textuelle, extrait au plus huit URLs du résumé et les hôtes des actifs référencés, normalise et déduplique. Il examine les baux de ces hôtes et refuse un conflit non périmé, sauf indication d’attente explicite. Le résultat est un précontrôle à l’instant de la lecture : il n’acquiert pas de bail, ne crée pas une file de réservation et n’établit pas à lui seul l’autorisation d’exécution.

Conditions : La détection repose sur le texte et sur la résolution d’actifs ; l’échec de cette résolution n’est pas transformé en refus dans le passage lu.

Limite : Il reste possible que l’état change avant l’exécution ; la garde opérationnelle relève de 09. Aucun mode d’emploi d’action externe n’est prescrit.

Qualification : fait statique. Appuis : [05-A-P0182](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L191-L264).

<a id="05-a-k0148"></a>

**05-A-K0148 — 0017_legacy_fact_capture_provenance.sql — contrat de migration**

Répare les faits JSON concernés dans une exploration ou globalement : supprime la référence de capture non attribuable, source inference, provenance unverified, observed devient inferred, incrémente la version de contenu. Retire les digests actifs concernés et leurs liens covers ; conserve liens d’activité indépendants et texte de preuve. N’invente pas la source d’origine.

Conditions : Migration au pin ; classification de sa responsabilité : Propriétaire différenciant

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0246](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0017_legacy_fact_capture_provenance.sql#L1-L35).

<a id="05-a-k0168"></a>

**05-A-K0168 — Évolution de contrat des faits sans écraser l’opérateur**

Les descriptions héritées reconnues sont remplacées une fois, les textes personnalisés sont préservés. Le schéma structurel est réparé à chaque démarrage ; l’écriture compare l’ancien JSON afin de ne pas écraser une édition concurrente. Le drapeau de migration est écrit après succès ou identification d’un outil non concerné ; les erreurs laissent la possibilité de retenter. Une définition native de catalogue existante n’est pas recréée par le seed.

Conditions : Contrat applicable au chemin refreshRecordFactContract / seedFactInputSchema au commit ARTEX épinglé.

Limite : Ce mécanisme répare la forme publiée ; le parseur runtime et les wrappers possèdent leur propre contrat.

Qualification : fait statique. Appuis : [05-A-P0269](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/fact_input_schema.go#L1-L132).

<a id="05-a-k0169"></a>

**05-A-K0169 — Contraintes opérationnelles : contexte et autorité locale**

Les contraintes locales allow/deny sont formatées en groupes prioritaires du prompt. Un store absent ou une erreur de lecture peut produire un bloc vide. C’est une représentation déclarative, distincte de l’application d’une garde d’accès.

Conditions : Contrat applicable au chemin constraintBlock au commit ARTEX épinglé.

Limite : Ne jamais traiter une instruction de prompt comme une autorisation ou une vérification d’exécution.

Qualification : fait statique. Appuis : [05-A-P0270](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/constraints.go#L1-L50).

<a id="05-a-k0170"></a>

**05-A-K0170 — CRUD opérateur des contraintes et moment de visibilité**

Les mutations vérifient la tâche, la barrière de suppression et le compteur d’opérations. Validation de type allow/deny, ID et texte ; erreur 400, tâche absente 404, suppression en cours 409, stockage 500. Les changements ne notifient pas le planner ; le prochain tour relit les contraintes selon les flags d’injection activés par défaut pour planner et worker.

Conditions : Contrat applicable au chemin List/add/edit/delete constraints au commit ARTEX épinglé.

Limite : Un tour déjà construit peut encore porter l’ancienne projection ; la contrainte n’est pas une garde temps réel à elle seule.

Qualification : fait statique. Appuis : [05-A-P0271](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/constraints_api.go#L1-L178).

<a id="05-a-k0171"></a>

**05-A-K0171 — Contrôle syntaxique du but avant admission**

Le texte est nettoyé, la longueur minimale est contrôlée en octets Go et une forme de cible est recherchée, sauf cas explicitement déclaré sans cible. Ce contrôle limite les entrées mal formées ; il ne détermine pas les droits, la justesse ni l’atteinte du but.

Conditions : Contrat applicable au chemin goal gate au commit ARTEX épinglé.

Limite : La validation syntaxique est séparée des règles de preuve et du découpage structuré.

Qualification : fait statique. Appuis : [05-A-P0272](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goal_gate.go#L1-L43).

<a id="05-a-k0172"></a>

**05-A-K0172 — Fait spécialisé de répétition et statut d’hypothèse**

Le mécanisme conserve une conclusion de répétition sous forme de fait spécialisé avec identifiants de contexte, empreinte et nombre de samples. Recherche de doublon bornée ; un nouveau fait confirmé est produit par le système, le lien causal vers l’intent est best effort. Une hypothèse locale correspondante peut recevoir un statut fermé et une référence au fait ; la mutation de payload est best effort.

Conditions : Contrat applicable au chemin RecordGateConstantFact au commit ARTEX épinglé.

Limite : Échantillonnage et correspondance textuelle ne prouvent ni exhaustivité ni causalité sémantique ; le fait spécialisé n’est pas automatiquement admissible à la preuve d’un but.

Qualification : fait statique. Appuis : [05-A-P0273](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/gate_constant.go#L715-L796).

<a id="05-a-k0186"></a>

**05-A-K0186 — Délimitation : agent/fact_input_legacy.go**

Descriptions héritées conservées pour reconnaître les valeurs par défaut à remplacer ; aucun nouveau contrat runtime ou preuve de fait.

Conditions : Fichier intégral lu.

Limite : Ne pas attribuer à ce fichier une garantie du consommateur.

Qualification : fait statique. Appuis : [05-A-P0287](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input_legacy.go#L1-L55).

<a id="05-a-k0204"></a>

**05-A-K0204 — Capacité : état déclaré et preuve référencée**

Le payload conserve holder, verb, object, precondition, evidence, confidence, statut held/required/closed, verified, motif de fermeture, proving_ids et traffic_refs. Le handler exige les champs significatifs non vides et un motif pour closed. Les IDs de preuve sont résolus dans les nœuds visibles locaux ou hérités et doivent être fact/finding. Pour held, le booléen verified est dérivé de la présence d’un ID admissible à cette résolution ou d’une liste non vide de références Traffic ; pour les autres états il est faux. Un nouveau nœud fact confirmé d’origine planner est écrit avec les ancres, puis les liens derived_from sont tentés séparément. Ce n’est pas un upsert unique par triplet.

Conditions : Sous-type capability d’un nœud fact ; enregistrement via commande structurée.

Limite : La qualification verified locale ne contrôle pas ici le contenu sémantique des preuves ni leur suffisance pour un but. L’énumération de confiance est publiée au schéma ; le handler seul ne contrôle que non-vide. Les liens étant best effort, le payload n’implique pas que chaque arête a été écrite. Une capacité n’est pas une autorisation d’action.

Qualification : fait statique. Appuis : [05-A-P0405](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L43-L174).

<a id="05-a-k0205"></a>

**05-A-K0205 — Capacité : consommation, gain et vue bornée**

La vérification inspecte au plus 500 faits locaux, identifie les IDs de capacités closed explicitement consommés et contrôle l’existence de gains déclarés. Le mode de configuration distingue avertissement et refus ; par défaut le mode shadow ne rend pas la règle bloquante. La vue sépare held, required et closed, avec verified et motifs tels que stockés.

Conditions : Validation des intents et lecture d’overview.

Limite : Ni réévaluation de la preuve ni preuve d’un ensemble complet de capacités ; erreurs de lecture et borne limitent le contrôle. Le reste des politiques d’autorisation appartient à 09.

Qualification : fait statique. Appuis : [05-A-P0406](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L175-L245).

<a id="05-a-k0206"></a>

**05-A-K0206 — Hypothèse : fermeture, réouverture et identité**

Le payload porte statut open/closed, texte, direction, motif de fermeture, motif de réouverture et nouvelle preuve textuelle. Le statut par défaut est open. Fermer exige un motif et certaines conclusions d’épuisement passent par le contrôle spécialisé de couverture. Réouvrir une hypothèse fermée exige les deux champs new_evidence et reopen_reason. Les valeurs non vides fournies modifient le texte ou la direction ; l’état métier de l’hypothèse réside dans le payload et non dans l’état générique du nœud. La création produit un nouvel ID fact confirmé.

Conditions : Sous-type hypothesis d’un fact ; création ou modification d’un ID local.

Limite : La présence d’une chaîne de preuve ou d’un motif ne prouve pas sa vérité. Pas d’unicité sémantique générale ; le contrôle de découverte et les activités de preuve ont des autorités distinctes.

Qualification : fait statique. Appuis : [05-A-P0407](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L13-L145).

<a id="05-a-k0207"></a>

**05-A-K0207 — Hypothèse : contrôle de variantes lors de la création d’intent**

La recherche est bornée à 500 facts et identifie une hypothèse fermée par ID ou direction normalisée. Elle refuse la réutilisation si les deux champs requis manquent ; s’ils sont présents, elle tente la mise à jour de la réouverture avant la suite du chemin de création. L’overview distingue hypothèses ouvertes et fermées.

Conditions : Consultation du registre local avant création d’intent.

Limite : Une erreur de lecture peut donner absence de contrôle ; la mise à jour de réouverture est best effort et n’est pas une transaction commune avec la création d’intent. Aucune garantie globale de déduplication sémantique.

Qualification : fait statique. Appuis : [05-A-P0408](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L146-L221).

<a id="05-a-k0211"></a>

**05-A-K0211 — Faits : schéma publié et compatibilité effective**

Le schéma publié impose un tableau facts non vide, chaque item avec summary significatif ; les champs sont bornés par forme et le modèle ne doit pas recevoir un second ensemble de champs au niveau racine. Les IDs acceptent un entier positif ou une représentation textuelle positive. Asset_ids est canonique ; tested_asset_ids reste alias. La réparation du schéma reconstruit la structure depuis le code et ne conserve des champs connus que certaines annotations de description et défaut.

Conditions : Contrat public de record_fact et réparation d’un schéma stocké.

Limite : Le schéma n’est ni l’autorité de provenance ni la validation de la véracité ; résolution des IDs et égalité des sets alias sont dans les chemins de traitement métier.

Qualification : fait statique. Appuis : [05-A-P0412](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input.go#L1-L105).

<a id="05-a-k0212"></a>

**05-A-K0212 — Faits : validation syntaxique avant effets et anciens clients**

Le handler accepte encore un fait unique historique et un batch avec intent_id historique par défaut. Il distingue exactement la casse des noms de champs, rejette les noms inconnus et refuse les autres propriétés au niveau racine en présence de facts, même vides. Les items sont contrôlés avant le décodage strict final ; un tableau mal formé ou vide échoue avant écriture.

Conditions : Décodage des requêtes reçues, y compris anciennes versions.

Limite : La validation syntaxique du lot ne signifie pas atomicité métier du lot : les erreurs sémantiques par item et les écritures sont gérées plus loin.

Qualification : fait statique. Appuis : [05-A-P0413](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input.go#L106-L194).

<a id="05-a-k0213"></a>

**05-A-K0213 — Décomposition des buts : contrat durable plutôt que réponse libre**

Une session one-shot sans transcript durable porte un identifiant stable de contexte pour attribution et routage ; utilise le même fournisseur que la tâche. Les outils de buts et contraintes sont montés, et le scope seulement si le store d’actifs et l’ID tâche existent. Le descriptif et le but sont injectés une fois, les événements sont attribués au planner, et la session est limitée à huit tours sans tâche de fond. Les IDs des buts existants sont mémorisés ; la réussite est déterminée par les nouveaux buts non vides réellement persistés, pas par du texte libre. En absence de résultat durable, un seul retry strict dans la même session est autorisé.

Conditions : Le fournisseur est fourni par le runtime et le store doit être présent ; objectif non vide.

Limite : Une erreur de run ou de contexte remonte ; aucun rollback universel des écritures de scope/contrainte/but déjà effectuées. La liste est bornée à 10000 ; la différence d’IDs ne prouve pas à elle seule l’auteur si un autre écrivain intervient (inférence). Les prompts en tête du fichier ne sont pas intégralement qualifiés.

Qualification : fait statique. Appuis : [05-A-P0414](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/goals.go#L72-L268).

<a id="05-a-k0226"></a>

**05-A-K0226 — Provenance du fait : admission et preuve ultérieure sont distinctes**

recordOneFact exige un résumé, normalise source et ancres, résout l’intent local. factProvenance cherche une activité du même intent : le message opérateur doit correspondre à une citation, avec worker et kind user ; pour tool_output, une des lignes verbatim doit appartenir à un tool_result, le dernier ID correspondant gagne. target_response peut être enregistré comme observé mais reste non admissible pour un but. Si non corroboré, les sources target_response/tool_output/operator_input deviennent inference et la confiance observed devient inferred. Le fait est néanmoins enregistré en confirmed, avec provenance, ID d’activité ou note ; confirmed est un état du nœud, pas un niveau de preuve. Le yield vers l’intent est best effort. Au moment de prouver, ActivityMatchesProvenance revalide l’appartenance à l’exploration et la catégorie d’activité, pas l’intégralité de la citation ni le node_id.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le matching textuel (une ligne suffit pour tool_output) ne démontre ni l’exactitude sémantique d’une conclusion ni la réussite de l’outil ; pas de filtre is_error dans la requête examinée. Les contrôles de provenance ne sont pas une preuve cryptographique.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0441](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1949-L2088), [05-A-P0442](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1831-L1914).

<a id="05-a-k0227"></a>

**05-A-K0227 — Admissibilité et commit de la clôture d’un but**

proveGoal vérifie les kinds et l’appartenance locale du but et de la preuve. Pour un fait ordinaire, il exige observed, un couple source/provenance reconnu, une activité admissible ; pour opérateur, le résumé normalisé doit être inclus dans la citation normalisée. Un finding de triage invalidant est refusé et son binding Traffic doit passer la preuve courante. Une capacité est évaluée sur son indicateur verified, par une branche distincte qui ne repasse pas la validation du fait ordinaire. Une fois les contrôles franchis, Link(proves) et SetNodeState(met) sont deux écritures séparées dont les erreurs sont ignorées. La raison reçue n’est pas portée par l’arête ; l’état initial open n’est pas une précondition explicitement testée. L’outil peut produire un retour positif alors que la lignée ou l’état n’a pas été persisté. L’agrégation all-met est une relecture plafonnée, non un commit d’état de tâche dans cette commande.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Conclusion sur les effets partiels déduite des retours ignorés. Ni transaction de preuve/transition ni garantie de stabilité du binding entre validation et commit. Recommandation ATROX : opération atomique, version de preuve et journal d’autorité, à arbitrer séparément.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0443](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1549-L1688), [05-A-P0444](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L329-L345).

<a id="05-a-k0228"></a>

**05-A-K0228 — Buts : trois critères de terminaison et fingerprint de planification**

La décomposition initiale exige des buts nouveaux persistés ; les retours du modèle ne suffisent pas. L’outil goal_met exige que tous les buts lus soient met, avec garde d’exhaustion et tolérance historique pour zéro but. Le chemin Engine sans but ouvert, lui, teste l’absence d’état open (abandoned compte comme non ouvert), puis l’absence d’intent open/running, et règle done avec CAS sans appeler le planner. Le fingerprint du quiet mode est la liste ordonnée des IDs de buts open : une modification de texte à ID/état constants ne change pas cette signature. Un intent paused n’est pas actif pour ce test, mais reste live pour le coldgraph. Les trois critères ne sont pas interchangeables.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Ne pas appeler la fin sans but ouvert une preuve de réussite de tous les buts. Une même modification peut être visible au heartbeat mais ne pas modifier le fingerprint edge. Les plafonds de lecture de goal_met et proveGoal ne prouvent pas l’exhaustivité.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0445](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/goals.go#L72-L268), [05-A-P0446](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1689-L1725), [05-A-P0447](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1294-L1354), [05-A-P0448](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L935-L1080).

<a id="05-a-k0235"></a>

**05-A-K0235 — Preuve finding pour un but : validation de liaison, non validation sémantique**

VerifyFindingProofForNode résout le finding autonome par node ID, lit ses bindings courants, puis les actifs référencés. Les hôtes de domaine, IP, bound domains et URL sont comparés aux URL des snapshots ; un actif racine autorise aussi un sous-domaine délimité par point. Chaque référence doit être contrôlée contre la capture vivante ; une erreur de lookup échoue, une référence absente est ignorée si une autre correspond. Une correspondance suffit. Le helper ne sélectionne pas le rôle de binding, n’inspecte pas le corps ni le POE et n’établit pas le lien sémantique avec le texte du but. Le triage et l’appartenance locale sont contrôlés par l’appelant proveGoal. La preuve courante dépend ainsi de la présence du Traffic source même si le snapshot durable a été conservé.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le contrat est plus faible qu’une démonstration de la conclusion et peut évoluer après validation. La lecture multi-requêtes n’est pas liée à une version de preuve dans le commit du but.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0465](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L518-L703), [05-A-P0466](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/evidence.go#L22-L48), [05-A-P0467](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1549-L1688).

<a id="05-c-k0003"></a>

**05-C-K0003 — Capacité déclarée et flag verified**

Le handler crée un fact de subtype capability : held avec références à des nœuds fact/finding existants locaux ou de source directe, ou présence d’un tableau traffic_refs non vide, reçoit verified=true. Required et closed ne reçoivent pas cette qualification ; close_reason est requis pour closed. Confidence non vide est acceptée au niveau du handler sans revalidation sémantique. Les liens de provenance sont ajoutés séparément best effort. Le mode strict exige des gains et refuse certaines consommations d’IDs numériques fermés dans la vue locale bornée à 500 facts ; en mode shadow, le signal ne bloque pas.

Conditions : La politique stricte dépend du réglage ou override ; le champ verified est utilisé par le contrôle de goal.

Limite : Ce flag ne vérifie pas récursivement la provenance ni l’existence de Traffic ; les références en forme objet ne sont pas toutes résolues par le contrôle de fermeture. Pas de preuve de capacité effective.

Qualification : fait statique et limites explicitement déduites ; M5 ciblée. Appuis : [05-C-P0006](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability.go#L13-L245), [05-C-P0007](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1549-L1720).

<a id="05-c-k0004"></a>

**05-C-K0004 — Hypothèse : clôture, réouverture et effets partiels**

La mise à jour d’hypothèse vise un fact local, requiert un motif de clôture et un motif de réouverture lorsque pertinent ; la garde d’admission d’intent consulte une vue locale bornée à 500 facts et peut modifier l’hypothèse avant les autres validations et la création de l’intent. La garde ignore une erreur de lecture dans le chemin observé et l’erreur de réouverture n’est pas propagée. Le contrôle de découverte intervient selon le type de fermeture.

Conditions : Chemins upsert_hypothesis et checkClosedHypothesis ; pas de transaction commune démontrée avec add_intent.

Limite : Une hypothèse peut être rouverte alors que la création ultérieure échoue. La borne et les erreurs limitent la garantie de non-reprise d’une hypothèse fermée.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0008](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis.go#L13-L221), [05-C-P0009](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1330-L1458).

<a id="05-c-k0005"></a>

**05-C-K0005 — Prédicat de preuve alternative après triage**

La mutation de statut invalidant (false_positive, duplicate, ignored) rouvre un goal met si aucune alternative reconnue n’existe. Le SQL accepte un autre finding dont la ligne métier a un statut non invalidant ou un fact observed dont source n’est pas target_response et provenance n’est pas unverified. Les comparaisons négatives ne sont pas les exigences positives du contrôle initial ; une provenance vide n’est donc pas exclue par ce prédicat. Les arêtes proves sont conservées et content_version est incrémentée lors de la réouverture. Risk accepted et fixed ne sont pas invalidants par ce chemin.

Conditions : Mutation par le writer observé avec statut invalidant et arête proves ; le prédicat est évalué en SQL.

Limite : L’admission initiale vérifie notamment des éléments que le prédicat d’alternative ne vérifie pas (Traffic vivant, provenance). Réouverture de goal ≠ réadmission d’une tâche terminale.

Qualification : fait statique et limites explicitement déduites ; M5 ciblée. Appuis : [05-C-P0010](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/notification.go#L530-L670), [05-C-P0011](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1549-L1720).

<a id="05-c-k0006"></a>

**05-C-K0006 — Admission de preuve et clôture non atomique**

prove_goal vérifie le goal et les objets de preuve avec leurs conditions propres. Le lien proves est écrit avant la mutation d’état, sans transaction englobante démontrée ; le résultat d’une écriture de lien peut être ignoré. La vérification de capture est un contrôle distinct. Le writer de triage opère, lui, dans une transaction qui peut rouvrir des goals.

Conditions : Le contrat concerne les chemins outillés lus, non toutes les écritures de nœuds.

Limite : La cohérence de bout en bout face à une mutation concurrente ou un échec intermédiaire n’est pas garantie par les seules transactions locales.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0012](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1549-L1720), [05-C-P0013](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/notification.go#L530-L670).

### 11.6. DG-06 — Couverture et populations

<a id="05-a-k0027"></a>

**05-A-K0027 — Population locale et métrique**

La couverture locale compte les actifs distincts du scope déclaré et ceux des scopes auto sous un domaine/réseau déclaré ; tested signifie qu’un fact de l’exploration possède un ancrage à l’actif. La version locale n’ajoute pas au dénominateur tous les facts hors scope, contrairement à la vue avec sources. Ratio = tested/total, pointeur nil si le dénominateur vaut zéro ; ventilation par type.

Conditions : Le flag coverage est historiquement actif si tâche absente ; sur erreur de lecture le getter retourne true et erreur. Aucun filtre de subtype ou état des facts dans les prédicats lus.

Limite : Un fact peut être une hypothèse, capacité ou observation non corroborée : tested est une approximation structurelle, pas la preuve d’une analyse complète.

Qualification : fait statique. Appuis : [05-A-P0032](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L353-L481).

<a id="05-a-k0028"></a>

**05-A-K0028 — Modèle du ledger**

Le ledger enregistre des déclarations par (task_id, surface, risk_area). Les cinq outcomes sont reported, no_issue_found, ruled_out, not_applicable et needs_follow_up. La surface et la classe sont obligatoires, la classe normalisée en minuscules ; les espaces et contrôles sont normalisés ; longueurs maximales en caractères 200/64/500/500 pour surface, classe, preuve et raison. Les valeurs trop longues sont rejetées.

Conditions : L’entrée comporte auteur, intent optionnel, evidence et reason. Le résultat actuel est distinct de son historique.

Limite : Le texte evidence n’est pas une preuve validée par ce store ; une surface est textuelle, pas une FK asset.

Qualification : fait statique. Appuis : [05-A-P0033](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger.go).

<a id="05-a-k0029"></a>

**05-A-K0029 — Historique et plafond**

La mutation verrouille la tâche, limite les clés courantes à 2000, autorise la mise à jour d’une clé déjà connue et écrit historique puis état courant dans une même transaction. L’historique conserve les écritures successives sans plafond local observé.

Conditions : La clé unique porte task_id, surface, risk_area. Les identifiants d’intent non positifs sont convertis en valeur nulle.

Limite : Le caractère append-only concerne les écritures ; la suppression de tâche cascade. Pas de FK intent sur ces tables.

Qualification : fait statique. Appuis : [05-A-P0034](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger.go), [05-A-P0035](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1595-L1625).

<a id="05-a-k0030"></a>

**05-A-K0030 — Gaps, obligations et complétude**

Les classes obligatoires proviennent des vulnclass non vides des goals locaux, normalisées et distinctes. Une classe sans entrée est unexamined ; les autres gaps sont follow-up, absence de preuve pour no_issue_found, absence de raison pour ruled_out/not_applicable. Une entrée quelconque établit la présence d’une classe, pas une couverture complète de toutes ses surfaces. Les findings par classe sont comptés séparément. La complétude du run privilégie budget, puis timeout (y compris done après deadline), failed, paused, autre non-done, enfin complete.

Conditions : Les gaps des classes non examinées précèdent les gaps d’entrées ; un avertissement accompagne la complétude.

Limite : Complete ne signifie ni absence de vulnérabilité ni couverture intégrale. Pas de snapshot global explicite des lectures agrégées.

Qualification : fait statique. Appuis : [05-A-P0036](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger.go).

<a id="05-a-k0031"></a>

**05-A-K0031 — Frontière agent du ledger**

Le handler refuse sans couverture activée ou contexte tâche, normalise outcome et attribue worker/intent côté serveur. Certains constats de découverte exigent un artefact complet : un fact est enregistré avant l’écriture ledger. Les autres preuves ou raisons absentes peuvent être acceptées avec un gap. Le planner reçoit au plus trois gaps en mode normal et 25 en clôture, avec reliquat signalé et texte agent encadré. Sans entrée courante la projection normale est omise ; la clôture conserve les obligations non satisfaites.

Conditions : Les gaps ne bloquent pas automatiquement prove_goal ; les deux écritures de découverte sont distinctes.

Limite : Le détail du contrat d’artefact et tous les consommateurs de couverture restent à approfondir.

Qualification : fait statique. Appuis : [05-A-P0037](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger.go).

<a id="05-a-k0075"></a>

**05-A-K0075 — API de couverture : agrégation de populations hétérogènes**

Le handler de couverture assemble deux lectures distinctes : TaskCoverageWithSources pour les actifs et CoverageLedger pour la tâche locale. La couverture désactivée renvoie enabled=false et ne calcule aucun des deux. Le handler du graphe de couverture appelle cependant BuildCoverageGraph sans vérifier ce flag dans le chemin lu ; la vue topologique et l’activation des métriques ne sont donc pas la même frontière.

Conditions : Le serveur renvoie 404 si tâche absente, 503 si store d’actifs absent et 500 si lecture échoue ; l’API de scope lit les sources directes, mais les mutations manuelles ciblent exclusivement la tâche courante. L’API des refs d’actif sépare intents, facts, findings.

Limite : Le pourcentage d’actifs et les gaps de classes n’ont pas le même dénominateur ni le même ensemble de tâches. Une réponse combinée ne constitue pas un snapshot transactionnel unique.

Qualification : fait statique. Appuis : [05-A-P0111](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L2157-L2334), [05-A-P0112](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage.go#L12-L23).

<a id="05-a-k0076"></a>

**05-A-K0076 — Backlog, bibliothèque et topologie : trois ensembles non interchangeables**

list_untested_assets exploite la différence entre le target contextuel et les anchors de facts ; list_assets exploite le scopeTargetCTE sans union de facts et sans le filtre declaredScopeFilter de couverture. Les recherches d’actifs peuvent donc contenir des éléments absents du dénominateur et ne pas contenir un actif compté via un fact ancré. Le graphe de couverture ajoute en outre des connecteurs de représentation.

Conditions : Le backlog est paginé, filtrable par type, trié par ID. La lecture DSL applique son prédicat et le filtre d’appartenance ; les ID hors scope sont retirés silencieusement. Hors tâche, les deux helpers de recherche par ID/DSL sont globaux.

Limite : Le terme scope dans une interface ne désigne pas nécessairement la population de couverture. Un résultat vide peut être filtrage, absence réelle ou projection ; il ne signifie pas absence d’actifs globalement.

Qualification : fait statique. Appuis : [05-A-P0113](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L560-L654), [05-A-P0114](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl.go#L618-L697).

<a id="05-a-k0113"></a>

**05-A-K0113 — Coverage Ledger : les classes obligatoires, findings et complétude ont des univers distincts**

Le document du ledger lit les lignes courantes de la tâche seule, les classes obligatoires distinctes normalisées issues des payloads de tous les buts locaux (sans filtrage d’état), les findings locaux groupés par classe (sans filtrage de triage), et l’état de fin de la tâche. BuildCoverageLedger ne dépend pas des findings : il construit les gaps de suivi, de preuve ou de motif manquants et les classes obligatoires sans déclaration. Les classes non déclarées sont triées et placées en tête des gaps. Completeness est une classification de fin de run : budget prime, puis timeout ou done après échéance, failed, paused, autre que done, enfin fin normale. Une fin normale peut coexister avec des classes non examinées et des gaps.

Conditions : Même endpoint de couverture combine les actifs locaux/hérités et ce ledger local ; aucune union des ledgers sources dans la méthode lue.

Limite : Un gap missing_evidence ne mesure pas la validité d’une preuve non vide. Les compteurs de findings n’excluent pas faux positifs/doublons ici. La fin normale ne certifie pas la complétude épistémique.

Qualification : fait statique. Appuis : [05-A-P0183](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger.go#L205-L336), [05-A-P0184](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1595-L1626).

<a id="05-a-k0114"></a>

**05-A-K0114 — Index de scope ICP : effet local sur une population de jointure**

La migration 0003 ajoute un index partiel sur la valeur des lignes de scope de kind icp. Son intérêt vient de la jointure OR de plusieurs critères du scope contre les actifs, où la branche ICP compare une valeur normalisée. L’index rend possible une recherche plus sélective dans cette branche sans changer les règles d’appartenance.

Conditions : DDL conditionnel IF NOT EXISTS ; le commentaire source décrit un coût antérieur sur une fixture, pas une mesure de cette campagne.

Limite : Aucune amélioration de performance reproduite ; le plan SQL et les cardinalités réelles restent dépendants des données.

Qualification : fait statique. Appuis : [05-A-P0185](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0003_task_scope_icp_index.sql#L1-L9), [05-A-P0186](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L24-L93).

<a id="05-a-k0115"></a>

**05-A-K0115 — Coverage graph : réduction de présentation, désactivation et absence de progress**

Le client construit une vue de présentation du graphe de couverture en formant des groupes par parent et type, en partant des nœuds sans parent. Dans chaque groupe, les actifs testés sont placés avant les autres, puis triés par libellé ; un état d’expansion détermine combien de descendants sont visibles. Un nœud de pliage représente le reste. Le graphe peut continuer à s’afficher lorsque coverageEnabled est faux : le client efface alors les indicateurs tested pour rendre les nœuds neutres. La requête échouée peut laisser les données précédentes visibles.

Conditions : La vue est dérivée des nœuds et arêtes reçus ; elle ne change pas le dénominateur métier et n’écrit pas de fact.

Limite : La vue repliée n’est pas une preuve d’exhaustivité, et le faux tested de présentation lorsque désactivé ne représente pas un résultat observé de non-test.

Qualification : fait statique. Appuis : [05-A-P0187](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/coverage-graph-tab.tsx#L100-L177), [05-A-P0188](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/coverage-graph-tab.tsx#L478-L521).

<a id="05-a-k0120"></a>

**05-A-K0120 — TaskOutcome : métriques d’issue et non équivalence des compteurs**

La projection TaskOutcome sélectionne une tâche vivante. Elle compte ses findings par disposition, considérant confirmed/resolved/fixed ensemble, et seulement ceux-là pour la sévérité ; open correspond à pending/in_progress, les autres compteurs sont séparés. Les verdicts de retests sont comptés via une jointure aux findings de la tâche, sans filtre status=completed dans cette requête. Les tokens proviennent des activités kind=result ; les appels et skill misses de tables spécialisées. Le temps mural utilise completed_at ou maintenant et first_run_at ou created_at, tronqué à zéro en cas négatif.

Conditions : Population locale, distincte du ledger de risque et du résumé de couverture avec sources.

Limite : Un verdict de retest écrit mais non terminé peut entrer dans cette projection (inférence du filtre). La somme des dispositions sélectionnées ne couvre pas forcément tous les états, et les tokens ne sont pas un prix.

Qualification : fait statique. Appuis : [05-A-P0196](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_outcome.go#L13-L120).

<a id="05-a-k0134"></a>

**05-A-K0134 — 0003_task_scope_icp_index.sql — contrat de migration**

Index partiel sur la valeur des scopes ICP. Accélère les jointures de populations sans changer le prédicat ni le dénominateur ; les mesures de performance commentées ne sont pas reproduites.

Conditions : Migration au pin ; classification de sa responsabilité : Propriétaire

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0232](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0003_task_scope_icp_index.sql#L1-L10).

<a id="05-a-k0166"></a>

**05-A-K0166 — Population des hôtes de lecture Traffic**

Cette population est l’union des actifs rattachés, de toutes les ancres de nœuds et de tous les scopes des tâches contextuelles directes. Elle ne reprend pas le filtre declaredScopeFilter du calcul de couverture. Elle produit un ensemble trié de domaines, IP et hôtes d’URL. Le Traffic reste global, non copié.

Conditions : Contrat applicable au chemin HostsByTaskWithSources au commit ARTEX épinglé.

Limite : Population de lecture, ni dénominateur de couverture ni liste de suppression ; une présence dans ce résultat ne prouve pas l’attribution d’une capture.

Qualification : fait statique. Appuis : [05-A-P0267](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L204-L264).

<a id="05-a-k0167"></a>

**05-A-K0167 — Projection coverage graph : cible, contexte et parentage**

Le graphe affiché part de contextCoverageCTE : chaque actif target a InScope=true même si sa présence provient d’une ancre de fait ; Tested est calculé par appartenance à tested. Les racines hors cible requises pour relier les sous-domaines sont récupérées par lot ou synthétisées. Les sociétés référencées sont des connecteurs de contexte. Les parents sont sélectionnés parmi les nœuds présents via index par domaine, IP, hôte et port ; priorité service précis puis alternatives. Les arêtes expriment une contenance dérivée, non la lignée ExplorationStore. Les connecteurs ne gonflent pas le dénominateur cible.

Conditions : Contrat applicable au chemin BuildCoverageGraph au commit ARTEX épinglé.

Limite : La projection est un parentage choisi, pas le multigraphe intégral ; plusieurs enregistrements d’un même hôte peuvent écraser l’index de parentage. Ce comportement est une inférence de la construction ordonnée, pas un défaut dynamique observé.

Qualification : fait statique. Appuis : [05-A-P0268](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L538-L745).

<a id="05-a-k0199"></a>

**05-A-K0199 — Populations de travail à conserver séparément**

Ne pas utiliser un seul ensemble assets pour toutes les responsabilités. Ensemble de rattachement : actifs dont task_ids contient la tâche ; ensemble scope déclaré : jointure par règles applicables ; cible coverage : scope déclaré retenu augmenté des actifs ancrés à des faits ; testé : actifs ancrés à un fait selon le prédicat SQL ; graphe affiché : cible + connecteurs non comptés ; backlog : différence cible/testé ; hôtes de lecture : union plus large avec toutes ancres et sources ; hôtes destructibles : candidats propres moins protections des autres tâches vivantes. Une ligne ledger exprime une déclaration par dimension de couverture et ne transforme pas automatiquement un actif en testé. Le résultat est une mesure définie par le prédicat, non une validation technique de chaque test.

Conditions : Contrats de lecture et suppression comparés.

Limite : Les populations peuvent évoluer entre deux lectures ; le terme testé ne signifie ni vulnérabilité prouvée ni cible autorisée.

Qualification : inférence de contrats. Appuis : [05-A-P0267](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L204-L264), [05-A-P0268](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L538-L745), [05-A-P0282](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assets.go#L346-L425), [05-A-P0258](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets.go#L1238-L1378), [05-A-P0394](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/api.ts#L458-L535).

<a id="05-a-k0229"></a>

**05-A-K0229 — Trois populations distinctes : scope local, couverture héritée et list_assets**

Soit S(T) l’ensemble des actifs qui satisfont les règles déclarées de la tâche (les règles auto ne sont retenues que sous un domaine/réseau déclaré), F(T) les IDs ancrés à un nœud fact, et D(T) la tâche et ses sources directes vivantes. TaskCoverage local utilise S(T) comme dénominateur, S(T)∩F(T) comme numérateur. La variante WithSources utilise l’union des S et F pour D(T), puis les F comme tested ; un fait ancré hors scope entre donc à la fois au dénominateur et au numérateur. Le CTE de list_assets emploie la jointure de scopes du contexte, sans union de faits ni filtre declaredScopeFilter, et accepte aussi le domaine textuel comme IP pour le matching réseau. Le mot-clé n’a pas de branche de correspondance dans ces CTE. Le backlog WithSources est target moins tested, paginé par ID. Les ancres d’intent seules ne sont pas un test. Les ancres de tout fact (y compris origin, autres sous-types ou dismissed si présents) comptent sans filtre de provenance.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Ces chiffres ne sont pas une mesure de profondeur ni une autorisation ; count/page et compte de scopes ne forment pas un instantané commun. Le count de scopes peut inclure des règles sans actifs correspondants.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0449](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L386-L481), [05-A-P0450](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L12-L203).

<a id="05-a-k0230"></a>

**05-A-K0230 — Ledger : état courant, journal et signification des gaps**

RecordCoverage normalise puis verrouille la tâche avant de lire l’existence de la clé et le cardinal courant ; le plafond empêche une nouvelle clé mais autorise la mise à jour d’une clé existante. Chaque écriture ajoute un événement d’historique puis upsert la ligne courante dans la même transaction. L’unicité est (task,surface,risk_area). L’intent est une référence déclarative, sans FK dans le DDL ; le store n’évalue pas l’authenticité de l’evidence. CoverageLedger lit séparément les lignes, classes obligatoires (vulnclass non vide de tous les buts), nombres de findings par classe sans filtre de triage, et l’état de fin. BuildCoverageLedger signale classe absente, follow-up, absence de preuve pour no_issue_found, absence de raison pour ruled_out/not_applicable ; un outcome reported ne requiert pas à lui seul un finding vérifié dans ce builder. Completeness est une classification de fin de run indépendante des gaps, avec priorité budget, timeout, abort, pause, en cours, fin normale.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Une fin normale peut coexister avec des classes non examinées. Aucune équivalence entre cardinal de findings, couverture structurelle et absence de vulnérabilité ; les lectures séparées peuvent refléter des instants différents.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0451](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger.go#L125-L336), [05-A-P0452](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1595-L1626).

<a id="05-c-k0007"></a>

**05-C-K0007 — Producteur Ledger et découverte : deux écritures**

record_coverage est écarté ou rejeté lorsque la couverture est désactivée. Le contexte fournit worker/ownerNode. La découverte demande un artefact structuré et MissingChecks ; si la preuve est vide, un résumé est produit. Le fact de découverte est écrit avant RecordCoverage, avec retour de gap ou erreur selon le chemin. Le planner rend une vue bornée : 3 gaps en fonctionnement ordinaire, 25 en wrapup. Ces lacunes ne constituent pas une interdiction générale de prove_goal.

Conditions : Artefact requis suivant le chemin ; bloc planner ordinaire omis si pas d’entrées ou erreur.

Limite : Le fact peut survivre à un échec de l’écriture ledger. La validation structurelle de l’artefact ne démontre ni sa vérité ni une couverture exhaustive.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0014](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger.go#L17-L151).

### 11.7. DG-07 — Constats, preuves et Traffic

<a id="05-a-k0032"></a>

**05-A-K0032 — Identités et axes du finding**

Le finding persistant possède un ID distinct du nœud finding et du snapshot Traffic. Son triage humain, son état de vérification/POE et son état de rapport sont des dimensions distinctes. Un retest est une session avec verdict indépendant et au plus un retest actif par finding. Un binding lie finding à snapshot, unique par couple et ordonné ; un snapshot peut être partagé.

Conditions : La suppression de tâche ou nœud met la référence finding à NULL ; les bindings sont supprimés avec le finding.

Limite : Les états applicatifs sans CHECK ne sont pas vérifiés ici ; les transitions workflow et règles POE ne sont pas qualifiées.

Qualification : fait statique. Appuis : [05-A-P0038](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1188-L1297).

<a id="05-a-k0033"></a>

**05-A-K0033 — Identité du snapshot**

L’identité d’un snapshot est un SHA-256 de métadonnées sérialisées et normalisées, incluant les en-têtes en clair au calcul, les références/hash/longueurs des corps. ID, date de création et indicateurs de réécriture sont neutralisés pour ce calcul. Le binding contient ID propre, rôle, note, position.

Conditions : Les références de capture et de snapshot ne sont pas équivalentes.

Limite : Le hash n’authentifie pas l’auteur ni le sens de la capture ; les indicateurs exclus ne sont pas garantis par cette identité.

Qualification : fait statique. Appuis : [05-A-P0039](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L77-L145).

<a id="05-a-k0034"></a>

**05-A-K0034 — Transactions et version de preuve**

La mutation verrouille d’abord la tâche puis le finding ; une tâche supprimée ou dans un état d’archive autre que failed est refusée. Une version attendue optionnelle détecte les conflits de preuve. Le snapshot est validé par hash puis les en-têtes sont scellés pour stockage. L’ajout idempotent d’un binding libère la marque unreferenced et ne fait avancer evidence_version que pour des liens nouveaux.

Conditions : L’unicité empêche un doublon finding/snapshot ; un doublon ne réécrit pas le rôle/note par ce chemin.

Limite : Les propriétés cryptographiques du scellement, les autres chemins de mutation et le GC ne sont pas entièrement étudiés.

Qualification : fait statique. Appuis : [05-A-P0040](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L169-L289).

<a id="05-a-k0035"></a>

**05-A-K0035 — Création cohérente finding et nœud**

La création vérifie la cohérence task/exploration et l’intent local, écrit un nœud finding confirmed de priorité 9, ses ancrages, l’arête yields le cas échéant, la ligne findings et ses bindings dans la transaction fournie. Severity est normalisée. Une notification est demandée dans cette même transaction mais son résultat est ignoré ; le commentaire annonce une isolation par savepoint.

Conditions : L’appelant legacy RecordFinding ouvre WithEvidenceTx ; task_id peut être nul dans certains cas.

Limite : L’atomicité de la notification elle-même n’est pas établie sans relire son callee. Le statut confirmed du nœud n’équivaut pas à triage humain ou preuve vérifiée.

Qualification : fait statique. Appuis : [05-A-P0041](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L378-L476).

<a id="05-a-k0036"></a>

**05-A-K0036 — Preuve courante et portée du recorder**

La preuve de finding exige un finding associé au nœud, des bindings, des actifs reliés possédant des hôtes et au moins un snapshot dont l’échange source existe dans le recorder fourni et dont l’hôte correspond aux actifs. La racine accepte un sous-domaine à frontière point ; les hôtes explicites sont comparés exactement après normalisation. Un checker absent ou une erreur entraîne refus. Le SQL ExchangeExists lu vérifie seulement l’ID dans la capture, sans prédicat de tâche.

Conditions : Le contrôle concerne les bindings actuels et la disponibilité de la capture d’origine. Un snapshot conservé n’est donc pas nécessairement utilisable pour ce contrôle après nettoyage du recorder.

Limite : La correspondance d’hôte n’établit pas le chemin, le contenu, la causalité du finding ou une isolation par tâche ; le wiring du recorder reste à vérifier.

Qualification : fait statique. Appuis : [05-A-P0042](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L532-L703), [05-A-P0043](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/evidence.go#L22-L126), [05-A-P0044](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L147-L245).

<a id="05-a-k0037"></a>

**05-A-K0037 — Corps de preuve et durabilité**

La capture fournit métadonnées et lecteurs de corps ; le store de preuve copie les octets vers un stockage adressé par SHA-256, vérifie taille et hash attendu, synchronise le fichier de staging puis le renomme et synchronise le dossier. Un corps existant est revérifié. Les snapshots sont préparés avant écriture SQL et les métadonnées de réécriture sont lues après libération du verrou Traffic. Record et Bind coordonnent le stockage et la transaction SQL.

Conditions : Un corps illisible ou incomplet interrompt la préparation. Les formats inline, blob et historique sont gérés par le lecteur.

Limite : Le rollback SQL ne supprime pas automatiquement les fichiers déjà écrits ; une collecte différée est prévue, son algorithme exact non étudié. Aucun résultat de durabilité après crash mesuré.

Qualification : fait statique. Appuis : [05-A-P0045](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L34-L120), [05-A-P0046](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L147-L245), [05-A-P0047](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/evidence.go#L22-L126).

<a id="05-a-k0052"></a>

**05-A-K0052 — Mutation ordonnée des bindings**

La lecture retourne la version de preuve, la version de rapport et les bindings ordonnés par position puis ID, après ouverture des en-têtes. Toute édition, suppression ou réorganisation verrouille le finding avec sa version attendue ; le rôle est validé. Une réorganisation exige une permutation complète des IDs actuels sans doublons ; une cible absente est une erreur. La mutation réussie incrémente evidence_version dans la même transaction.

Conditions : Les IDs et la recherche d’un binding sont bornés au finding ; le rollback préserve l’ordre précédent si une erreur survient.

Limite : Même une édition sans changement matériel peut avancer la version ; le comportement exact du rapport et la rétention après suppression sont des contrats distincts.

Qualification : fait statique. Appuis : [05-A-P0066](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L289-L377).

<a id="05-a-k0054"></a>

**05-A-K0054 — Vérification textuelle POE distincte du proof gate**

La vérification sélectionne seulement les bindings proof/verification ; exige POE au moins L3, des citations et au moins une citation normalisée assez longue. Les citations retenues doivent chacune figurer dans au moins un corps textuel. Une lecture impossible, une preuve non textuelle ou une recherche hors limite lorsque la citation manque conduit à not_assessed ; une citation manquante dans un corpus lisible conduit à unverified. Toutes les citations retenues présentes donnent verified.

Conditions : Le filtre de citations élimine celles trop courtes ; l’état est distinct de la preuve de but fondée sur existence/hôte.

Limite : Le seuil de longueur, le décodage et la limite exacte des corps ne sont pas qualifiés ici ; la correspondance textuelle ne prouve pas une vulnérabilité.

Qualification : fait statique. Appuis : [05-A-P0068](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_verification.go#L140-L210).

<a id="05-a-k0077"></a>

**05-A-K0077 — Triage, état du rapport et synchronisation avec le graphe**

La ligne findings porte les dispositions et les versions, alors que les agents lisent aussi une représentation dans le payload du nœud. SetFindingStatus synchronise les deux dans une transaction et déclenche une réouverture des buts si le statut invalide la preuve. SetFindingReportState synchronise le stage de rapport de façon transactionnelle distincte. Les modifications de sévérité, nom et classe empruntent un chemin de miroir best effort.

Conditions : DeleteFinding verrouille la preuve, supprime la ligne et son nœud dans une même transaction. Une absence de finding y est idempotente ; la suppression par tâche ne supprime pas elle-même les nœuds. Le setter de statut bas niveau ne crée pas de notification.

Limite : Les deux représentations peuvent diverger sur les champs dont la synchronisation est best effort. Une invalidation de but par statut ne signifie pas nécessairement que toute modification de binding ou de rapport réouvre automatiquement le but.

Qualification : fait statique. Appuis : [05-A-P0115](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings.go#L792-L872), [05-A-P0116](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings.go#L907-L988).

<a id="05-a-k0078"></a>

**05-A-K0078 — Version du rapport et vérification machine indépendante**

Le rapport Markdown possède report_evidence_version, distinct de evidence_version. Une écriture avec version attendue exige la correspondance courante ; une écriture legacy sans version enregistre 0 si aucune preuve versionnée, sinon -1. Le résultat de vérification machine et le niveau POE sont des colonnes indépendantes du rapport et du triage.

Conditions : La mutation de rapport résout le finding par son node_id, verrouille la preuve puis écrit le texte et sa version. SetFindingVerification valide cinq états et un niveau de 0 à 4 ; le setter ne modifie ni statut ni texte du rapport.

Limite : Un rapport existant peut être périmé. Un finding vérifié au sens POE n’est pas nécessairement un but satisfait ; les garanties sont différentes et aucun passage automatique entre les axes n’est prouvé.

Qualification : fait statique. Appuis : [05-A-P0117](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L704-L725), [05-A-P0118](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_verification.go#L1-L49).

<a id="05-a-k0079"></a>

**05-A-K0079 — Port de persistance des findings et de vérification Traffic**

FindingRecorder est un port injecté par l’hôte : il reçoit une demande métier et des références, et retourne un finding enregistré. TrafficCaptureChecker est un port séparé facultatif permettant au planificateur de vérifier l’existence d’un échange courant. Les agents ne sont pas propriétaires des octets de preuve.

Conditions : Le ToolSet, Worker, Planner et MainAgent possèdent des setters du recorder. Les corps de preuve sont la responsabilité de l’implémentation hôte. En l’absence du checker, la vérification d’un finding refuse de conclure.

Limite : La présence du port ne démontre pas à elle seule la configuration effective dans chaque agent ou la propriété task-scoped de chaque capture. Le raccordement hôte complet est une dépendance à vérifier.

Qualification : fait statique. Appuis : [05-A-P0119](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_recorder.go#L1-L27).

<a id="05-a-k0093"></a>

**05-A-K0093 — Retest : instantané, identité et verdict scellé**

Un retest est un objet distinct du finding et du nœud d’exploration. La création verrouille le finding, capture finding/actifs/contraintes, réutilise un retest pending/running s’il existe, sinon crée une conversation et son activité initiale dans la même transaction. Le résultat est attribué via conversationID et non via un finding choisi dans la requête.

Conditions : Le passage pending→running est conditionnel. Le verdict est limité à reproduced/fixed/inconclusive, avec résumé et preuve non vides et bornés. Une répétition identique est admise, une modification du verdict déjà déposé est refusée. La finalisation verrouille finding puis retest : completed sans verdict devient failed ; un échec ou arrêt prévaut sur un verdict déposé. Un retest completed reproduced/fixed peut promouvoir la vérification ; seul fixed modifie le triage dans la transaction de finalisation. Le redémarrage marque les retests actifs stopped.

Limite : Le snapshot n’est pas une preuve indépendante de véracité. Les pins ne sont pas copiés depuis la tâche, même si le réglage de gate est repris. La validation runtime et les tests spécifiques de retest ne sont pas tous qualifiés.

Qualification : fait statique. Appuis : [05-A-P0148](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests.go#L90-L141), [05-A-P0149](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests.go#L188-L300).

<a id="05-a-k0094"></a>

**05-A-K0094 — Autorité de binding dans le contexte agent**

Le serveur reçoit le finding_id de la ligne métier et non l’ID du nœud. Dans un run lié à une tâche, findingProvenanceInTask détermine l’accès et refuse l’écriture sur un finding hérité. Le binding par agent dépend d’un réglage activé et d’au moins une référence ; il délègue au store de preuves.

Conditions : Les appels sans RunInfo de tâche ne passent pas ce filtre task-scoped ; le contrôle des autres autorités dépend des chemins d’exposition. Les erreurs sont retournées en résultats outil.

Limite : Le filtre ne suffit pas à démontrer l’origine task-scoped de chaque échange Traffic fourni, et l’absence de contexte ne doit pas être interprétée comme autorisation universelle.

Qualification : fait statique. Appuis : [05-A-P0150](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_workflow.go#L128-L183).

<a id="05-a-k0095"></a>

**05-A-K0095 — Cycle de vie des corps de preuve**

OpenBody choisit le corps, valide hash et longueur, puis ouvre le fichier. La restauration installe les corps sous le verrou consultatif des preuves avant de restaurer les métadonnées. Le GC marque les snapshots sans bindings, les retire après un délai de 24 h et ne retire du stockage que les blobs/staging non référencés assez anciens.

Conditions : WithInstalledSnapshots revalide l’identité du snapshot et les corps, puis appelle la restauration sans relâcher le verrou. Le callback ne doit pas reprendre ce verrou. Collect reconstruit l’ensemble des hashes utilisés et RunGC est horaire.

Limite : Une suppression de fichier ne peut être annulée par rollback SQL ; la coordination réduit les conflits mais ne crée pas une transaction distribuée. Un corps valide ne prouve pas l’existence courante de la capture.

Qualification : fait statique. Appuis : [05-A-P0151](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L278-L297), [05-A-P0152](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L341-L451).

<a id="05-a-k0116"></a>

**05-A-K0116 — Déduplication cross-task : le partage d’actif est un axe supplémentaire de consultation**

FindingsSharingAssets élargit la recherche au-delà des tâches directement liées : il joint findings et nœuds d’autres tâches ayant au moins un asset_id commun, par containment JSONB indexable. Les nœuds sont annotés avec FindingID et SourceTaskID et inherited=true. fingerprintDuplicate commence par une fenêtre des findings locaux et sources (500), ajoute jusqu’à 100 candidats cross-task, déduplique les IDs de nœud, charge les métadonnées des findings autonomes, ordonne du plus récent au plus ancien et ignore les statuts disqualifiants. Une égalité d’empreinte est un indice déterministe de doublon à la portée de la fonction ; la recherche renvoie absence de match si certains accès échouent.

Conditions : La recherche est bornée, exige une empreinte calculable et un lien de finding autonome pour la comparaison ; le pool cross-task n’est pas la projection normale d’héritage.

Limite : Ce mécanisme ne confère pas d’autorité d’écriture sur le finding étranger ; aucune contrainte unique transactionnelle sur l’empreinte n’est démontrée. Un double report concurrent peut rester possible (inférence).

Qualification : fait statique. Appuis : [05-A-P0189](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_dedup_pool.go#L14-L68), [05-A-P0190](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_fingerprint.go#L225-L318).

<a id="05-a-k0117"></a>

**05-A-K0117 — Schéma de preuve : cardinalités, axes de verdict et transitions retest**

Un finding autonome a un ID propre et des FK task/node nullable ON DELETE SET NULL ; son tableau d’actifs JSONB n’est pas une FK vers chaque actif. Les snapshots sont adressés par une clé texte, portent les métadonnées et les deux références de corps. Un binding lie un finding à un snapshot, porte rôle, note et ordre ; UNIQUE(finding_id,snapshot_id) interdit le doublon de cette association. Un snapshot peut être partagé entre plusieurs findings et ne disparaît pas automatiquement lorsque son dernier binding est supprimé. Les versions evidence/report, report_state, status de triage et verification_status/POE sont des axes indépendants. Le retest a sa propre identité et conversation ; l’index unique partiel interdit deux retests pending/running pour un finding. Le trigger de suppression de conversation arrête un retest non terminal et préserve son enregistrement.

Conditions : Contraintes et index au pin ; plusieurs enums de finding sont validés au niveau serveur, pas par CHECK.

Limite : Une FK nullable autorise le finding sans nœud ; l’intégrité JSONB des asset_ids et les relations métier exigent des contrôles supplémentaires.

Qualification : fait statique. Appuis : [05-A-P0191](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1188-L1303), [05-A-P0192](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0007_finding_report_state.sql#L1-L5).

<a id="05-a-k0118"></a>

**05-A-K0118 — Provenance de réécriture : distinguer identité de contenu et annotations de capture**

La migration 0008 ajoute rewritten et rewrite_rule_ids aux snapshots de preuve avec valeurs historiques par défaut. Le commentaire précise que ces annotations sont exclues de l’identité adressée par contenu. Le store Traffic archive v2 restaure une provenance minimale de réécriture quand le flag est présent, sans prétendre reconstruire le détail des règles. La preuve capturée et son contexte d’acquisition doivent donc rester distincts d’une interprétation sur la réponse originale du système.

Conditions : Import Traffic de version 1 ne porte pas ce champ ; les versions inconnues sont refusées.

Limite : Les valeurs par défaut historiques ne prouvent pas absence de réécriture à l’époque de la capture. L’algorithme de collision et les détails de capture relèvent des études adjacentes.

Qualification : fait statique. Appuis : [05-A-P0193](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0008_traffic_evidence_rewrite_flag.sql#L1-L6), [05-A-P0194](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/archive.go#L161-L257).

<a id="05-a-k0119"></a>

**05-A-K0119 — Client de bindings : version reçue, erreur et relecture**

Le panneau frontend utilise l’identité autonome du finding et le contexte de tâche pour charger les bindings. Il n’affiche pas les commandes d’ajout en mode readOnly. Une mutation d’ordre transmet la liste des IDs de bindings et la version de la dernière réponse. Après succès, le client remplace sa vue par le résultat serveur et notifie le consommateur ; après erreur, il affiche l’erreur et déclenche une nouvelle lecture. Le serveur demeure l’autorité de comparaison de version et de vérification du contexte ; le mode readOnly client est une protection ergonomique, pas une ACL.

Conditions : La version transmise représente un instantané potentiellement périmé ; la mise à jour est asynchrone côté client.

Limite : La protection des endpoints détail/corps et la vérification globale d’identité ne découlent pas de ce composant.

Qualification : fait statique. Appuis : [05-A-P0195](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/components/finding-traffic-panel.tsx#L38-L105).

<a id="05-a-k0136"></a>

**05-A-K0136 — 0005_traffic_rewrite_rules.sql — contrat de migration**

Configuration globale hors archive de tâche. Règle désactivée initialement, phase contrainte et horodatages ; traitement des secrets distinct. Ce DDL ne crée pas une preuve ni un lien de finding.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 09/10

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0234](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0005_traffic_rewrite_rules.sql#L1-L26).

<a id="05-a-k0138"></a>

**05-A-K0138 — 0007_finding_report_state.sql — contrat de migration**

Ajout du stade de rapport, défaut none, indépendant du triage ; validation côté serveur et index stade/date, pas de CHECK d’énumération dans ce DDL.

Conditions : Migration au pin ; classification de sa responsabilité : Propriétaire

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0236](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0007_finding_report_state.sql#L1-L6).

<a id="05-a-k0139"></a>

**05-A-K0139 — 0008_traffic_evidence_rewrite_flag.sql — contrat de migration**

Annotation de réécriture et IDs de règles, défaut false et tableau vide. Exclus de l’identité de snapshot selon le commentaire ; le défaut historique ne prouve pas l’absence de transformation.

Conditions : Migration au pin ; classification de sa responsabilité : Propriétaire

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0237](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0008_traffic_evidence_rewrite_flag.sql#L1-L6).

<a id="05-a-k0142"></a>

**05-A-K0142 — 0011_traffic_tamper_hooks.sql — contrat de migration**

Configuration globale et historique des versions ; unicité hook/version et cascade à la suppression, hors archive de tâche. Aucun effet de preuve autonome.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 09/10

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0240](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0011_traffic_tamper_hooks.sql#L1-L43).

<a id="05-a-k0143"></a>

**05-A-K0143 — 0012_lesson_withdrawn.sql — contrat de migration**

Retrait logique d’une source d’apprentissage par date nullable ; conserve l’historique, sépare présence et éligibilité active.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière RSI

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0241](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0012_lesson_withdrawn.sql#L1-L6).

<a id="05-a-k0144"></a>

**05-A-K0144 — 0013_lesson_evidence_history.sql — contrat de migration**

Identité substitut, remplacement de la clé composite et unicité partielle des seules sources vivantes. Une nouvelle confirmation peut conserver la ligne historique retirée et créer une ligne active distincte.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière RSI

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0242](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0013_lesson_evidence_history.sql#L1-L23).

<a id="05-a-k0173"></a>

**05-A-K0173 — Relance opérateur depuis un finding : transaction locale**

Vérifie l’identité autonome du finding et son nœud local sous verrou partagé. Copie les ancres, crée un intent d’origine humaine, conserve les deux identités du finding dans le payload et une arête de dérivation. Insère l’activité d’audit dans la même transaction, donc un échec de la journalisation annule la création.

Conditions : Contrat applicable au chemin AddFindingFollowUpIntent au commit ARTEX épinglé.

Limite : L’admission du travail et la diffusion ont lieu après ce commit ; elles ne sont pas couvertes par cette atomicité.

Qualification : fait statique. Appuis : [05-A-P0274](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings.go#L481-L580).

<a id="05-a-k0174"></a>

**05-A-K0174 — Relance finding : orchestration après commit**

Le serveur contrôle le finding et son origine, prend une opération protégée contre suppression, appelle la mutation atomique puis l’admission. Échec d’admission : tentative de discard de l’intent encore ouvert, erreur agrégée si compensation échoue. Succès : publie exactement l’activité persistée, sans réinsérer une copie ; relit l’état effectif pour la réponse car le worker peut avoir pris le travail entretemps.

Conditions : Contrat applicable au chemin deepenFinding au commit ARTEX épinglé.

Limite : Échec post-commit ne signifie pas rollback du monde extérieur ; état retourné reste une observation ponctuelle.

Qualification : fait statique. Appuis : [05-A-P0275](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/findings_groups.go#L96-L191).

<a id="05-a-k0175"></a>

**05-A-K0175 — Retest : autorité par conversation serveur**

Le démarrage exige finding, agent activé, outils activés et liés, fournisseur utilisable, serveur vivant. Une création est distinguée d’un retest actif déjà existant (202/200). L’identité de retest provient du contexte de conversation et non de l’argument modèle. La lecture restitue le snapshot de finding et les contraintes actuelles de sa tâche si disponible ; la conclusion enregistrée reste séparée de la preuve originale.

Conditions : Contrat applicable au chemin startFindingRetest / findingRetestTools au commit ARTEX épinglé.

Limite : Le snapshot et les contraintes vivantes n’ont pas la même date ; conclusion enregistrée ne vaut pas exécution ou validité indépendante.

Qualification : fait statique. Appuis : [05-A-P0276](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests.go#L61-L193).

<a id="05-a-k0176"></a>

**05-A-K0176 — Assemblage des outils finding et preuve : configuration dynamique**

Désactiver le binding retire le binder et, pour reporter, les outils de capture ; les paramètres de trafic sont retirés sur copie du schéma, sans détruire la définition originale. Activé : montage et description distinguent les deux IDs de finding et l’état/version de preuve. Les références issues d’un hint proviennent uniquement du store local et d’un nœud de type hint ; elles sont fusionnées et normalisées avec les références explicites. Le hint absent ou d’un mauvais type a une erreur dédiée, permettant au producteur de dégrader proprement sa restitution.

Conditions : Contrat applicable au chemin findingWorkflowTools / findingRefsFromHint au commit ARTEX épinglé.

Limite : L’assemblage ne valide pas en soi la preuve, et l’activation d’un outil ne constitue pas un droit d’écriture.

Qualification : fait statique. Appuis : [05-A-P0277](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_workflow.go#L121-L259).

<a id="05-a-k0177"></a>

**05-A-K0177 — Export de preuves : copie isolée et validation d’intégrité**

À partir du snapshot de findings et de preuves préparé, le ZIP est créé dans un stage privé hors GC. Collision de noms Markdown résolue par suffixe ; par finding et binding, manifeste plus côtés HTTP et binaires. Le corps est lu via le store de preuve, vérifié, et les en-têtes sont normalisés pour la représentation HTTP tandis que les binaires conservent le corps. Le fichier est synchronisé et fermé, puis toutes les entrées sont relues pour CRC avant réponse HTTP.

Conditions : Contrat applicable au chemin writeFindingsZipEntries / buildFindingsEvidenceZip au commit ARTEX épinglé.

Limite : Intégrité de l’export ne prouve pas véracité ni complétude d’un finding ; la cohérence du snapshot en amont dépend d’autres appels.

Qualification : fait statique. Appuis : [05-A-P0278](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic_export.go#L1-L122).

<a id="05-a-k0178"></a>

**05-A-K0178 — Ingestion opérateur de captures externes**

L’API accepte une capture externe dans le magasin global. Le corps de requête est borné à 32 MiB, le lot à 50 échanges, chaque corps à 256 KiB avant ajout d’un marqueur de troncature. Chaque insertion peut échouer séparément ; HTTP 200 expose nombres ingested/failed, pas un succès atomique du lot.

Conditions : Contrat applicable au chemin ingestTraffic au commit ARTEX épinglé.

Limite : Ce contenu n’est pas nécessairement identique à la capture originale, et son ingestion ne l’attribue pas à un but ou une tâche.

Qualification : fait statique. Appuis : [05-A-P0279](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/traffic_ingest.go#L1-L63).

<a id="05-a-k0231"></a>

**05-A-K0231 — Identité du snapshot et durabilité des blobs de preuve**

Traffic fournit les métadonnées et lecteurs de corps de capture. Le store de preuve écrit chaque corps dans un fichier temporaire, calcule SHA-256 et longueur en streaming, vérifie les valeurs attendues, synchronise le fichier, puis installe par renommage et synchronisation du répertoire. Un blob préexistant est revérifié et sa date est rafraîchie. Les métadonnées textuelles sont normalisées UTF-8 ; le hash de snapshot exclut ID, date de création et annotations de réécriture, mais inclut les en-têtes en clair et hashes des corps. Les en-têtes sont scellés en base. Le conflit d’ID conserve la ligne existante. Les annotations de réécriture sont enrichies après libération du verrou Traffic, pour éviter une réentrée ; elles ne sont donc pas constitutives de l’identité de snapshot.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Un hash atteste l’identité de contenu, pas sa signification ni sa provenance indépendante. Une panne SQL peut laisser des blobs orphelins. Les annotations de réécriture ne sont pas couvertes par le hash de snapshot ; pas de garantie d’instantané commun avec la capture.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0453](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L34-L120), [05-A-P0454](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L147-L205), [05-A-P0455](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L125-L168), [05-A-P0456](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L215-L251).

<a id="05-a-k0232"></a>

**05-A-K0232 — Capture Traffic : lecture stable du lot et limites des sondes légères**

ReadEvidence tient le mutex écrivain de Traffic pendant le traitement ordonné des références, et teste l’annulation entre les items. Les corps peuvent être inline, en blobs ou issus du format legacy : les chemins legacy sont contrôlés, les en-têtes séparés par ligne vide ou EOF avec limite de taille. Le callback consomme les lecteurs sous ce verrou. ExchangeExists n’atteste que l’existence d’une ligne de capture. LatestProbeResponse cherche les 25 derniers échanges du host depuis un timestamp, filtre le path URL, ignore la query ; une erreur de corps peut donner status/longueur sans hash, et un blob indisponible peut faire retomber sur le hash inline. Ce helper léger n’a ni preuve durable de contenu ni attribution explicite à un task ID.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le mutex local n’est pas une transaction distribuée. Une erreur de lecture et une absence de capture ne doivent pas être confondues ; le helper de sonde n’est pas un substitut à la copie de preuve.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0457](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/evidence.go#L22-L149), [05-A-P0458](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/evidence.go#L150-L208).

<a id="05-a-k0233"></a>

**05-A-K0233 — Enregistrement finding : transaction des deux représentations et outbox**

Le store de preuve prend la transaction evidence et verrouille la tâche avant préparation des copies ; l’écriture vérifie l’exploration de la tâche et l’intent local. Le niveau de sévérité est normalisé. La transaction crée le nœud finding et les ancres, le yield si intent fourni, la ligne finding autonome et ses bindings, puis lit le résultat. Contre-preuve et rationale résident dans le finding autonome, sans être reproduits dans le payload initial. L’événement de notification est tenté dans cette transaction mais son erreur est isolée par savepoint et ignorée : le succès du finding ne suffit donc pas à garantir l’émission. Le chemin sans références Traffic reste possible.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Pas de transaction filesystem/PostgreSQL unique ; l’atomicité démontrée porte sur les lignes métier. Les notifications ont une frontière de dégradation propre.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0459](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L206-L245), [05-A-P0460](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L378-L476).

<a id="05-a-k0234"></a>

**05-A-K0234 — Versionnement du binding : concurrence, répétition et rapport périmé**

LockTaskEvidenceTx verrouille la ligne tâche et refuse une tâche supprimée ou dans un état d’archive autre que archive_failed ; l’absence d’ID tâche est une branche distincte. LockFindingEvidenceTx verrouille ensuite le finding et compare la version attendue si elle est donnée. L’ajout de bindings réserve les positions après le maximum courant, réactive les snapshots référencés, et ignore les doublons de couple finding/snapshot ; ces doublons n’éditent ni rôle ni note et ne font pas avancer la version. Une insertion réelle augmente la version une fois par lot. La modification et la suppression sont bornées au finding et au binding attendus, et le réordonnancement exige une permutation exacte. Ces commandes augmentent la version même lorsqu’une modification est sémantiquement neutre. Le getter ordonne position puis ID ; une erreur de déchiffrement remonte. Le rapport avec version explicite utilise la comparaison, tandis qu’un rapport sans version est marqué 0 si aucun binding n’a jamais modifié la version, sinon -1. ReportStale compare les deux versions si le rapport est non vide.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Une version représente l’évolution de l’ensemble de bindings, pas un score de preuve. Elle ne fige pas toutes les autres mutations de finding ni l’existence du Traffic source.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0461](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L169-L214), [05-A-P0462](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L252-L377), [05-A-P0463](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L704-L725), [05-A-P0464](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings.go#L1000-L1026).

<a id="05-a-k0236"></a>

**05-A-K0236 — Triage, report state et cohérence du miroir de nœud**

SetFindingStatus écrit le statut du finding et le miroir du payload, puis rouvre les buts concernés si le statut invalide la preuve, dans une transaction. Il n’émet pas à lui seul la notification du chemin WithNotify. SetFindingReportStates traite le lot sous transaction evidence et verrou par finding, retourne found=false pour un ID absent et ne modifie pas un état égal ; il n’émet pas de notification de triage. En contraste, les setters génériques d’un attribut (nom, sévérité, classe, état de rapport en unitaire) écrivent le finding puis tentent le miroir séparément ; l’échec du miroir est ignoré. DeleteFinding supprime la ligne autonome et le nœud dans une transaction evidence, tandis que DeleteFindingsByTask est une suppression des lignes autonomes sans ce même nettoyage explicite des nœuds.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le finding autonome et le payload peuvent diverger pour les setters best effort. Les garanties des routes unitaires et batch ne sont pas identiques. Le détail des producteurs de notifications est une frontière voisine.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0468](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings.go#L792-L999).

<a id="05-a-k0237"></a>

**05-A-K0237 — Export, restauration et GC des preuves : protection temporelle et résidus**

L’export reprend bindings, versions et rapport sous le verrou evidence et, si demandé, copie les blobs vers un répertoire privé ; il ne recharge pas tous les autres champs du finding transmis. La lecture de métadonnées sous verrou puis l’ouverture du corps hors verrou évite de garder le verrou durant le streaming : le corps est contrôlé à l’ouverture, avec protection par délai de grâce et sémantique du descripteur déjà ouvert. La restauration vérifie l’ID du snapshot, puis réinstalle les corps avec hash et longueur attendus sous verrou evidence ; son callback de restauration ne doit pas reprendre ce verrou. Le GC marque les snapshots sans référence, efface ceux restés orphelins au-delà du délai de 24 h, calcule les hashes encore référencés et supprime les fichiers non référencés assez anciens. Il parcourt également le staging. La synchronisation couvre l’installation active et le GC.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Une suppression filesystem n’est pas annulée par rollback SQL. Les vérifications et ouvertures sont séparées ; les fichiers orphelins et échecs partiels sont des états attendus. La grâce temporelle n’est pas une preuve d’absence universelle de race.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0469](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L121-L146), [05-A-P0470](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L246-L297), [05-A-P0471](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L298-L451).

<a id="05-c-k0008"></a>

**05-C-K0008 — Vérification d’un constat : mutation distincte**

SetFindingVerification valide le statut de vérification et le niveau POE 0–4 puis met à jour les champs de vérification de la ligne finding. Il ne modifie pas le statut de triage, le rapport ni le corpus de preuves.

Conditions : Statut appartenant à l’ensemble accepté, niveau valide, finding visé.

Limite : Le résultat du setter ne valide pas en lui-même la vérité de l’évaluation ou son rattachement à une version de preuve.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0015](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_verification.go#L10-L49).

<a id="05-c-k0009"></a>

**05-C-K0009 — Retest et effets métier au scellement**

La création du retest et sa conversation sont coordonnées par transaction. Le résultat staged ne suffit pas : la transition terminale est contrôlée et la finalisation applique les effets dans la transaction lue. Reproduced/fixed complétés peuvent promouvoir la vérification à verified ; fixed déclenche également la mutation de triage et la synchronisation des enseignements. Les verdicts inconclusive, les runs failed/stopped et les états de vérification déjà acquis ont leurs propres conditions.

Conditions : Retest actif, résultat accepté, finalisation completed pour les promotions ; ne pas assimiler verdict staged et verdict final.

Limite : Pas de preuve dynamique de la véracité d’un retest ; ne pas supposer que le POE et l’evidence_version progressent avec toute promotion.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0016](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests.go#L90-L300).

<a id="05-c-k0010"></a>

**05-C-K0010 — Mutations de findings et miroir du graphe**

Les setters de finding ne partagent pas tous les mêmes garanties. Des chemins mettent à jour la ligne métier puis tentent une mise à jour de payload du nœud best effort ; d’autres (triage, finalisation de retest, suppression ou mutations versionnées selon le chemin) utilisent une transaction et/ou vérifient l’état. Le writer de triage peut rouvrir un goal et conserve les liens de preuve.

Conditions : Qualification par opération et non par nom générique « update finding ».

Limite : Ne pas supposer que toute modification du constat ou de son corpus réévalue automatiquement les goals ou rafraîchit les rapports ; la cohérence du miroir dépend du writer.

Qualification : fait statique et limites explicitement déduites ; M4. Appuis : [05-C-P0017](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings.go#L792-L1026), [05-C-P0018](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/notification.go#L530-L670), [05-C-P0019](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests.go#L90-L300).

### 11.8. DG-08 — Briefs, digests et projections

<a id="05-a-k0038"></a>

**05-A-K0038 — Brief de tâche**

Le brief contient objectifs actifs, intents ouverts/en cours/en pause, statuts de leases si garde disponible, hypothèses/capacités, facts et findings récents. Lecture de 50 goals hors met, 100 intents, cinq facts parmi 100 hors sous-types spécialisés et cinq findings parmi 25 ; résumés limités à 160.

Conditions : Projection locale ; des erreurs de lecture conduisent à omission de sections plutôt qu’échec global.

Limite : Ne pas traiter cette vue bornée comme inventaire, source de vérité ou preuve d’absence.

Qualification : fait statique. Appuis : [05-A-P0048](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L21-L154).

<a id="05-a-k0039"></a>

**05-A-K0039 — Éligibilité de compression**

Les nœuds digest et les arêtes covers appartiennent à la vue dérivée ; la causalité utile exclut covers. Les intents open/running/paused, leurs ancêtres et leurs enfants directs sont chauds. Seuls intent/fact hors ensemble chaud peuvent refroidir ; la première ronde froide est mémorisée et effacée à la réactivation. Après six rondes froides continues, l’objet devient éligible ; taille minimale de bloc deux.

Conditions : Le parcours itératif tolère les cycles ; les goals, findings et hints ne sont pas des membres compressibles.

Limite : Le regroupement et la signature sont décrits séparément ; le raccordement des arêtes à toutes les projections reste à compléter ; ne pas assimiler vieillissement au temps mural.

Qualification : fait statique. Appuis : [05-A-P0049](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph.go#L40-L196).

<a id="05-a-k0040"></a>

**05-A-K0040 — Persistance des digests**

Un digest actif et ses arêtes covers sont insérés ensemble. Les arêtes font foi pour l’appartenance ; CoveredMembers retient le plus petit ID de digest actif si plusieurs couvrent le même membre. La supersession retire les covers et marque le digest superseded en transaction, sans supprimer le nœud ni les membres originaux.

Conditions : Les IDs membres sont restitués triés ; content_version et cold stamps sont persistés.

Limite : Le départage est une défense de lecture, pas une contrainte unique globale sur le membre ; l’expansion d’un digest superseded peut ne plus avoir ses covers.

Qualification : fait statique. Appuis : [05-A-P0050](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/digest.go).

<a id="05-a-k0041"></a>

**05-A-K0041 — Compression mineure et majeure**

La maintenance incrémente la ronde, recalcule et persiste les stamps, puis décide sur le nombre de nœuds froids non couverts et de digests actifs. Une compression mineure regroupe les éligibles non couverts ; une majeure repart de tous les membres originaux, réutilise les signatures inchangées et retire les digests obsolètes avant création. Le provider est invoqué dans une tâche dérivée bornée en durée, hors annulation directe du planner. Après génération, le code relit les nœuds chauds, exclut ceux qui ont repris et abandonne si moins de deux restent.

Conditions : La compression est une projection éventuellement cohérente ; le graphe original persiste.

Limite : Le corps est généré avant la dernière sélection ; versions et état peuvent évoluer entre relecture et commit. Une erreur de supersession est journalisée mais ne stoppe pas forcément la création suivante. Pas de garantie de remplacement atomique de l’ensemble.

Qualification : fait statique. Appuis : [05-A-P0051](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L68-L288).

<a id="05-a-k0042"></a>

**05-A-K0042 — Restitution et expansion**

Les digests actifs sont classés par fraîcheur du membre d’ID maximal. Un membre couvert n’est masqué que s’il reste froid ; la vue d’une source directe applique la logique de son propre store. expand_digest restitue le corps et les membres d’après les arêtes, étiquetés inherited le cas échéant ; node_detail sert à lire un membre.

Conditions : Résolution locale ou source directe ; les digests superseded restent adressables.

Limite : Si le calcul chaud échoue après chargement de covers, le prédicat peut masquer tous les membres couverts ; plusieurs erreurs de lecture sont ignorées. La fidélité du résumé généré n’est pas garantie.

Qualification : fait statique. Appuis : [05-A-P0052](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_digest.go#L45-L166).

<a id="05-a-k0055"></a>

**05-A-K0055 — Partition des blocs et signature**

La partition regroupe par union-find les membres froids reliés par une arête réelle, puis rassemble uniquement les singletons restants qui partagent un parent direct non digest. Les blocs de taille inférieure à K sont ignorés ; les parents externes deviennent anchors contextuels, pas membres. Membres, anchors et ordre des blocs sont déterministes par ID. La signature SHA-256 dépend des IDs et content_version de chaque membre et anchor.

Conditions : Un anchor externe n’acquiert pas de cover ; une signature identique autorise la réutilisation du résumé.

Limite : La signature ne comprend pas directement le texte ni chaque arête ; elle dépend de l’invalidation correcte des versions et de la composition des blocs.

Qualification : fait statique. Appuis : [05-A-P0069](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph.go#L196-L335).

<a id="05-a-k0080"></a>

**05-A-K0080 — Graph overview : fenêtre de synthèse et compteurs**

graphOverviewData combine goals/hints, lignée parent/yields, frontier prioritaire, intents actifs/terminaux, facts/findings, digests, sous-types spécialisés et contexte hérité. Les objets récents sont des fenêtres, pas des inventaires : 30 open, 12 récents done, 20 facts, 10 findings et 15 digests visibles ; les IDs des autres digests restent accessibles. Les capacités et hypothèses sont projetées à part.

Conditions : Les lectures sources de base sont elles-mêmes bornées (300 intents, 1000 facts/findings, 5000 arêtes, 100 goals, 50 hints). Le total des open et terminaux est recherché séparément ; facts et actionable findings dérivent de fenêtres bornées. Les membres couverts et encore cold sont omis du flux récent, mais les membres redevenus hot réapparaissent.

Limite : Les erreurs de plusieurs lectures sont ignorées ; en cas d’échec de calcul hot, une map nil ne protège pas de l’omission de membres redevenus chauds. Les compteurs et les fenêtres ne doivent pas être lus comme une preuve d’exhaustivité.

Qualification : fait statique. Appuis : [05-A-P0120](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L510-L680), [05-A-P0121](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L681-L796).

<a id="05-a-k0081"></a>

**05-A-K0081 — Graphes serveur : instantané hérité et flux local**

L’API explorationGraph récupère les nœuds/arêtes locaux puis ceux des sources directes. Les intents hérités non terminaux sont retirés, de même que les arêtes dont une extrémité n’est pas visible. Le broadcast explorationNodes fournit une page locale filtrable, les arêtes touchant la page, les voisins locaux et les actifs décoratifs.

Conditions : La lecture globale est bornée à 2000 nœuds et 5000 arêtes par exploration. Le paging historique hérité avance dans des lots de 300 au minimum jusqu’à trouver suffisamment de résultats terminaux. Le broadcast retourne total/page/size/edges/refs/assets.

Limite : « Whole exploration chain » est une intention documentaire, non une garantie d’exhaustivité au-delà des plafonds. Le filtre des arêtes héritées peut rendre invisible une lignée inter-tâche ; les arêtes locales sont récupérées séparément des nœuds.

Qualification : fait statique. Appuis : [05-A-P0122](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L2961-L3148).

<a id="05-a-k0098"></a>

**05-A-K0098 — Raccordement des projections aux agents**

Plan refuse l’absence de store ou de but exploitable, déclenche la maintenance du compactor, assemble un ToolSet de rôle, puis injecte une projection graphOverviewData et les déclencheurs dans le message situationnel. Worker assemble son ToolSet avec owner=intent, conserve l’intent dans le système et reçoit overview + brief dans le lancement. Le texte provenant des données est encadré par une enveloppe par message.

Conditions : Le planner reçoit le checker Traffic si son recorder implémente le port ; l’owner du planner est le fait racine. Le worker reçoit enrichisseur et callbacks. Le drapeau de couverture filtre les outils, et le wrap-up demande le bloc de ledger adapté au budget/temps. Les contraintes sont injectées suivant la configuration.

Limite : Inférence architecturale : un actif ancré à un fait racine par le planner peut compter dans une mesure définie par les ancrages de facts ; le compteur ne garantit pas une observation réelle. L’enveloppe textuelle ne remplace pas un contrôle d’autorisation ni la validation de sorties.

Qualification : fait statique et inférence explicitée. Appuis : [05-A-P0155](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/planner.go#L556-L644), [05-A-P0156](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/worker.go#L540-L622), [05-A-P0157](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L1-L158).

<a id="05-a-k0099"></a>

**05-A-K0099 — Paramètres et concurrence du compactor**

Le compactor est configuré avec seuils n=20 et m=8, cooldown 60 s et durée maximale 5 min. Une map running et une map lastRun, protégées par mutex, empêchent les lancements simultanés par exploration dans une même instance. Il charge nœuds et arêtes avec une limite de 2^30 lignes, construit un graphe temporaire et un index ID→nœud.

Conditions : Le payload de digest contient body, member_ids séparés facts/intents, anchor_ids, génération et signature ; finish libère running et enregistre la fin.

Limite : Le mutex n’est pas un verrou inter-processus. Le chargement de deux ensembles n’est pas un snapshot PG unique et le coût mémoire peut croître avec la taille. La projection reste dérivée.

Qualification : fait statique. Appuis : [05-A-P0158](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L50-L67), [05-A-P0159](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L313-L361), [05-A-P0160](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L388-L405).

<a id="05-a-k0121"></a>

**05-A-K0121 — Fusion historique/temps réel : clé d’activité et correction de double compte**

La fusion cliente combine les activités déjà affichées et les nouvelles par identifiant seq. La dernière valeur de même seq écrase la précédente et le résultat est trié croissant. Cela traite les chevauchements de réponses historiques et de polling, sans muter les entrées. L’identité de ce journal d’affichage doit rester distincte de l’identité de nœud ou du tool_use_id qui relie appel et résultat.

Conditions : La clé est supposée unique pour les activités persistées du flux affiché.

Limite : L’algorithme ne prouve pas l’absence de pertes avant persistance ni l’idempotence d’un événement externe ; le cas de collision de seq interstores reste à borner.

Qualification : fait statique. Appuis : [05-A-P0197](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/activity-merge.ts#L1-L11).

<a id="05-a-k0133"></a>

**05-A-K0133 — 0002_llm_usage.sql — contrat de migration**

Registre d’usage distinct du transcript et des activités métier. Identités tâche textuelle/exploration numérique, compteurs, profil, statut ; index tâche, modèle et exploration.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 10 ; agrégats

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0231](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0002_llm_usage.sql#L1-L20).

<a id="05-a-k0135"></a>

**05-A-K0135 — 0004_llm_usage_ts_index.sql — contrat de migration**

Index temporel pour séries d’usage et juge. Aucun changement de sémantique métier ; construction non concurrente dans le DDL.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 10

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0233](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0004_llm_usage_ts_index.sql#L1-L16).

<a id="05-a-k0140"></a>

**05-A-K0140 — 0009_llm_context.sql — contrat de migration**

Télémétrie optionnelle par appel : tailles, comptages et tokens, sans contenu des messages. Pas d’entité d’exploration.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 10

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0238](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0009_llm_context.sql#L1-L30).

<a id="05-a-k0141"></a>

**05-A-K0141 — 0010_dashboard_usage_indexes.sql — contrat de migration**

Index couvrants partiels sur résultats d’activité, résultats conversation et usage du juge. Populations distinctes ; les mesures EXPLAIN commentées restent des observations rapportées.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 10 ; agrégats

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0239](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0010_dashboard_usage_indexes.sql#L1-L37).

<a id="05-a-k0180"></a>

**05-A-K0180 — API de mesure d’issue de tâche**

Le handler accepte un ID positif, délègue à TaskOutcome et distingue tâche absente de panne du store. Il restitue un agrégat de production et de coût sans mutation d’agent.

Conditions : Contrat applicable au chemin taskOutcome au commit ARTEX épinglé.

Limite : La population du store doit être étudiée séparément ; pas de preuve de performance du modèle.

Qualification : fait statique. Appuis : [05-A-P0281](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_outcome.go#L1-L32).

<a id="05-a-k0189"></a>

**05-A-K0189 — Projection des sources d’association**

Six libellés de type d’actif et huit libellés de provenance (agent, anchor, api, company, legacy, manual, system, task). Une valeur inconnue est affichée telle quelle, non interprétée comme erreur ou écriture.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Projection de libellés, ni énumération d’autorité ni validation serveur.

Qualification : fait statique. Appuis : [05-A-P0387](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/task-assets.ts#L1-L31).

<a id="05-a-k0190"></a>

**05-A-K0190 — Onglet assets : mutation de rattachement et pagination**

Le formulaire parse les entrées et désactive la soumission si aucune règle valide ou erreurs locales ; l’API de registration renvoie comptes scopes et liens, puis refresh. La recherche reste sur les actifs rattachés de la tâche, non le global ; onglet type et query réinitialisent pagination. Les deux requêtes liste et compteurs sont indépendantes ; délai de recherche, polling et génération de requête écartent les retours d’un ancien effet. Suppression appelle detachTaskAsset et non suppression globale.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : L’UI ne constitue pas un contrôle d’autorité ; une requête concurrente du même effet ou deux lectures peuvent produire un instantané non atomique.

Qualification : fait statique. Appuis : [05-A-P0388](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/assets-tab.tsx#L262-L454).

<a id="05-a-k0191"></a>

**05-A-K0191 — Broadcast : page de nœuds, voisins et flux vivant**

La page API contient items, edges, refs, assets et total. Le flux est identifié par tâche/filtres/recherche/ordre ; seule la première page en ordre décroissant remplace son contenu à chaque poll. Sur une page historique, le contenu reste stable et seul le total/non-lu est mis à jour. Les références hors page sont fusionnées avec les items locaux par ID, permettant de résoudre les voisins sans charger tout le graphe. Les erreurs transitoires conservent le dernier contenu.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Non-lu est une approximation à partir de la variation du total ; ne représente pas un journal exhaustif ni une garantie de delivery.

Qualification : fait statique. Appuis : [05-A-P0389](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/broadcast-tab.tsx#L438-L556).

<a id="05-a-k0192"></a>

**05-A-K0192 — Onglet findings : provenance et écriture optimiste**

Le consommateur conserve résultats de tâche et résultats hérités ; le tri par date emploie ID en tie-break. Une mutation de triage est refusée localement pour un inherited ou si finding_id manque ; le statut optimiste est lié au nœud affiché mais l’appel passe le finding autonome. En cas d’échec, il rétablit le précédent statut. Le polling relit le store et conserve dernier snapshot lors d’une erreur.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Le garde-fou client n’est pas une autorisation ; la compensation UI peut être dépassée par un changement concurrent.

Qualification : fait statique. Appuis : [05-A-P0390](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/findings-tab.tsx#L142-L230).

<a id="05-a-k0193"></a>

**05-A-K0193 — Overview : plusieurs instantanés et couverture optionnelle**

Le tableau lit tâche, stats, intents et findings en parallèle ; certaines valeurs actives remplacent celles de la réponse task. Coverage est lu séparément pour que son indisponibilité ne bloque pas la vue principale. Les scopes, goals, contraintes et tokens ont leur propre chargement ; polling best effort. Les findings de la carte locale sont filtrés à la tâche.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : L’écran ne garantit pas que tous les compteurs correspondent à une transaction commune ; une donnée ancienne peut rester affichée après erreur.

Qualification : fait statique. Appuis : [05-A-P0391](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/overview-tab.tsx#L354-L420).

<a id="05-a-k0194"></a>

**05-A-K0194 — Rapport de tâche : lecture ponctuelle et rendu Markdown**

À changement de tâche, une lecture de rapport est déclenchée ; drapeau actif évite mise à jour après démontage. Échec remet texte vide, ce qui affiche absence de rapport ; copie du texte lorsque présent.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Vue de rendu, ne distingue pas dans cet écran absence de rapport et panne de chargement ; ni preuve de fraîcheur ni autorité de génération.

Qualification : fait statique. Appuis : [05-A-P0392](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/function/tasks/detail/_tabs/report-tab.tsx#L1-L92).

<a id="05-a-k0195"></a>

**05-A-K0195 — Viewer de preuve : identité de binding et lecture bornée**

Le viewer lit findingId, bindingId et contexte tâche. La suite d’un corps est demandée avec next_offset ; elle est ajoutée seulement au binding courant, avec conservation du total et des métadonnées retournés. Les aperçus tronqués et binaires sont distingués ; téléchargement intégral séparé. L’annotation rewritten et les IDs de règles sont affichés lorsqu’indiqués.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Le texte affiché est une projection, pas le fichier binaire ni une revalidation cryptographique locale. Le serveur doit maintenir le contrôle de lecture et les bornes.

Qualification : fait statique. Appuis : [05-A-P0393](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/components/traffic-evidence-viewer.tsx#L17-L138).

<a id="05-a-k0208"></a>

**05-A-K0208 — Digests : horloge de refroidissement et version du contenu**

Le compteur est incrémenté atomiquement en SQL. Les timestamps logiques froids sont chargés par ID, les opérations de marquage/effacement sont appliquées en batch dans une transaction. La version de contenu est lue indépendamment pour les nœuds afin d’alimenter la signature de compression.

Conditions : L’exploration conserve un numéro de tour ; les intents et facts peuvent porter un cold_since_round nullable.

Limite : Les stamps sont écrits sans version attendue ; le batch ne prouve pas un snapshot commun avec les autres lectures du graphe.

Qualification : fait statique. Appuis : [05-A-P0409](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/digest.go#L17-L108).

<a id="05-a-k0209"></a>

**05-A-K0209 — Digests : arêtes faisant autorité et retrait**

AddDigest insère le nœud actif et les arêtes covers en une transaction ; ignore doublons d’arêtes et auto-lien. CoveredMembers ne retient que les digests actifs ; si deux digests actifs couvrent le même membre, le plus petit ID gagne de manière déterministe. DigestMembers lit les arêtes triées. SupersedeDigests retire covers et marque les nœuds superseded en une transaction, tout en conservant leur corps et identité. NodeAssets rattache les IDs de nœuds à leurs ancres dans l’exploration propriétaire.

Conditions : Le digest résume des membres et les arêtes covers établissent leur appartenance.

Limite : L’insertion ne valide pas dans cette méthode une unicité de couverture globale ni toutes les appartenances des membres. Le retrait des covers signifie qu’un digest superseded peut rester visible mais ne plus avoir de membres à développer. La recompaction complète implique d’autres commits ; ce contrat ne la rend pas atomique.

Qualification : fait statique. Appuis : [05-A-P0410](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/digest.go#L109-L254).

<a id="05-a-k0210"></a>

**05-A-K0210 — Digests : projections de lecture, débordement et développement**

Les digests actifs sont triés par ID du membre le plus récent ; les corps sont plafonnés dans l’overview et les IDs de débordement restent accessibles. Un membre couvert mais redevenu hot est réaffiché. Le développement résout le digest local puis dans une source directe ; il renvoie état, corps et liste compacte des membres à partir des arêtes actuelles, en signalant un membre introuvable et la provenance héritée. Le détail complet appartient au nœud d’origine, non au digest.

Conditions : Lecture d’un store local ou directement hérité ; les arêtes du store sont la source d’autorité.

Limite : Les erreurs de lecture de membres sont parfois ignorées, ce qui peut produire une liste vide ; une erreur de chargement du graphe hot laisse la carte hot vide. Une synthèse ne reconstruit pas les preuves absentes. Le digest superseded peut ne plus porter de membres.

Qualification : fait statique. Appuis : [05-A-P0411](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_digest.go#L1-L166).

<a id="05-a-k0238"></a>

**05-A-K0238 — Coldgraph : définition formelle de chaud, froid et éligibilité**

L’adjacence retient les arêtes dont les extrémités existent, sauf covers ; les nœuds digest restent dans la map mais ne sont pas foldables. Les intents open, running et paused sont les seeds live. Une remontée itérative marque leurs ancêtres (résiste aux cycles par ensemble visité) et les enfants directs des intents live sont également chauds. Il ne s’agit pas de tous leurs descendants. Les kinds fact/intent hors ensemble chaud sont structurellement froids ; le filtre ne distingue pas tous les sous-types de fait ni leurs états. Un stamp est écrit au premier tour froid, conservé sur les tours suivants et effacé à la réactivation. Après six rounds froids échantillonnés, le nœud devient éligible. Ce compteur augmente lors de la maintenance du planner, non avec le temps mural.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Une réactivation entre deux tours peut ne pas être observée. La classification chaud/froid n’est pas une mesure de vérité du contenu et peut inclure des faits origin/sous-types quand ils sont hors branche chaude.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0472](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph.go#L1-L195), [05-A-P0473](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L68-L149).

<a id="05-a-k0239"></a>

**05-A-K0239 — Partitionnement et signature de digest : stabilité exacte et limites**

Le groupement applique union-find aux nœuds froids éligibles reliés par une arête, puis récupère les seuls singletons initiaux partageant un parent réel non digest. Les composantes déjà de taille ≥2 ne sont pas redistribuées par cette seconde passe. Les parents externes deviennent ancres contextuelles, pas membres. Membres, ancres et blocs sont ordonnés ; les blocs de moins de deux sont rejetés. La signature SHA-256 combine les IDs de membres et ancres avec leurs content_version, dans cet ordre. Elle permet de réutiliser le corps pour une partition inchangée, mais ne hache ni les arêtes elles-mêmes, ni le modèle, ni les paramètres de génération. Le calcul de signature suppose l’ordre déjà normalisé par le groupement.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Une modification de topologie qui ne change pas la partition/ancres/versions peut laisser la signature inchangée ; certains setters ne bumpent pas content_version. Le cache ne garantit pas la fidélité sémantique du texte.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0474](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph.go#L196-L331), [05-A-P0475](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L391-L460).

<a id="05-a-k0240"></a>

**05-A-K0240 — Recompaction mineure/majeure et conditions de course**

OnPlannerRound est inactif si compactor/provider/store indisponible. Il maintient les stamps de façon synchrone et compte les éligibles non couverts et les digests actifs. Déclenchement à 20 nœuds non couverts ou 8 digests ; la majeure est prioritaire, la mineure ajoute des blocs non couverts et peut enchaîner une majeure. Le mutex et cooldown de 60 s sont par instance de compactor et exploration ; le contexte de génération détaché dispose de 5 min, avec session stable. La majeure repart des nœuds sources et réutilise les signatures égales ; elle supersède les anciens digests avant création, mais continue si cette opération échoue. La génération augmente selon le maximum des générations de digests chevauchants. Après compression, une relecture exclut les membres redevenus chauds ; sous deux membres le bloc est abandonné. Le corps généré, les ancres et la map de versions restent ceux du calcul initial. La relecture et AddDigest ne sont pas une transaction unique.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Un digest peut décrire un membre retiré ou modifié ; une suppression concurrente peut faire échouer un FK. La majeure peut laisser une période sans digest ou des couvertures multiples en cas d’erreur. Le mutex n’est pas un verrou distribué. Les sources originales ne sont pas détruites.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0476](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L1-L336), [05-A-P0477](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L337-L427).

<a id="05-a-k0241"></a>

**05-A-K0241 — Projection de digest : données dérivées, prompt et restauration**

Le graphe est chargé par deux lectures avec plafond très élevé ; le prompt du compactor contient les IDs, résumés, states, confiance, source et origine, les relations internes et parents contextuels. Il ne copie pas l’intégralité des preuves. La génération passe directement au provider avec budget de sortie ; une erreur spécifique de mode thinking donne un retry, corps vide refusé. Le corps du digest et member_ids sont dérivés ; covers constitue la référence relationnelle de membership. Le niveau compact peut orienter un planner vers les sources et l’expansion, mais le texte généré n’a aucune autorité probante nouvelle. La frontière Norma est l’appel provider et le contexte session ; le modèle chaud/froid est propriétaire ARTEX.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : La génération ne vérifie pas automatiquement la conservation de chaque fait ni la fidélité des citations. La projection est réversible par accès aux nœuds d’origine, mais le corps n’est pas un substitut aux originaux.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0478](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/compaction.go#L337-L597), [05-A-P0479](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph.go#L56-L83).

<a id="05-a-k0242"></a>

**05-A-K0242 — Task brief : vue de coordination bornée et garde de mutation**

TaskBrief compose localement buts, intents, leases, hypothèses, capacités, derniers faits et findings. La requête de buts est bornée à 50 et exclut met seulement ; les intents sont lus jusqu’à 100 puis filtrés open/running/paused. Les faits sont lus jusqu’à 100 et filtrés pour exclure certains sous-types avant de retenir cinq ; les findings sont lus jusqu’à 25 puis limités à cinq. Les erreurs des lectures n’interrompent pas la construction, et peuvent donner des champs vides. Le garde utilise l’acteur du contexte pour déterminer la tâche ; les leases ne sont affichés que si activés. Le rendu conserve les buts/leases dans une partie structurée et encapsule les autres données dérivées. Le contrôle préalable de mutation reconnaît une catégorie par texte et extrait un nombre borné d’URL plus les actifs référencés ; wait_for_lease dispense du rejet initial, mais ne prend pas le lease.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Un brief vide ne prouve pas l’absence d’objets ; holder affiché n’est pas un token. L’heuristique textuelle ne remplace ni les contraintes de cible ni l’acquisition effective du lease.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0480](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L34-L154), [05-A-P0481](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief.go#L155-L264).

### 11.9. DG-09 — Persistance, concurrence, archive et restauration

<a id="05-a-k0043"></a>

**05-A-K0043 — Migrations versionnées**

Les migrations ont un préfixe numérique unique non nul et un checksum SHA-256 ; elles sont ordonnées. Avant application, le moteur refuse une version déjà appliquée absente, un nom/checksum discordant ou une migration nouvelle antérieure au maximum appliqué. Chaque migration et son enregistrement de version sont transactionnels ; une erreur stoppe la suite mais préserve les migrations déjà commises.

Conditions : L’appelant est censé fournir la même connexion détenant le verrou de schéma ; le contrat de chargement exclut les noms mal formés.

Limite : Le bootstrap, le verrou effectivement acquis et chaque migration métier n’ont pas été relus ; aucun upgrade exécuté.

Qualification : fait statique. Appuis : [05-A-P0053](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrate.go#L61-L199).

<a id="05-a-k0082"></a>

**05-A-K0082 — Bootstrap et coordination des migrations avec les archives**

La connexion PostgreSQL dédiée détient un verrou consultatif de session pendant le bootstrap DDL, l’application des migrations et le seed. Une transaction d’archive utilise la variante transactionnelle du même verrou pour éviter le chevauchement avec le DDL. Les tentatives de réapplication du schéma sont limitées aux erreurs de deadlock reconnues.

Conditions : Open vérifie la base, configure le pool et ping, puis applique schéma, migrations et seed sous le verrou. Un échec ferme le pool et retourne une erreur. La durée de vie de connexion est de 30 min, inactivité 5 min ; le cap de pool dépend d’une constante non lue ici.

Limite : Le verrou coordonne ces chemins, pas nécessairement l’ensemble des opérations ordinaires. Le bootstrap global n’est pas une seule transaction atomique ; les migrations individuelles ont leur propre journal.

Qualification : fait statique. Appuis : [05-A-P0123](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/db.go#L52-L107), [05-A-P0124](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/db.go#L178-L234).

<a id="05-a-k0083"></a>

**05-A-K0083 — Outbox d’activité : durabilité conditionnelle, pas journal infaillible**

Le moteur tente trois écritures d’activité ; en échec il journalise et tente une insertion outbox avec le contenu complet, puis publie une notice live non persistée. FlushActivityOutbox rejoue les lignes dans l’ordre et couple insertion d’activité et suppression de l’outbox dans une transaction.

Conditions : Un payload non décodable est supprimé ; une erreur récurrente incrémente le nombre d’essais et la ligne est abandonnée après cinq échecs. La reprise continue avec les lignes suivantes. Le détail est explicitement ajouté au payload outbox, alors qu’il n’est pas exposé dans la vue ordinaire.

Limite : Il peut y avoir perte de trace si l’outbox échoue aussi, après abandon, ou si plusieurs replayers interviennent : aucun claim exclusif de lot n’est visible dans FlushActivityOutbox. La publication live ne prouve pas la persistance.

Qualification : fait statique. Appuis : [05-A-P0125](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L721-L802), [05-A-P0126](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/activity_outbox.go#L1-L119).

<a id="05-a-k0084"></a>

**05-A-K0084 — Suppression de tâche et actifs partagés**

DeleteTaskCascadePrepared verrouille la ligne de tâche puis, si nécessaire, les tables assets et anchors pour éviter l’apparition de nouvelles références pendant le calcul. Les actifs candidats sont l’union des task_ids et ancrages de l’exploration. Un actif partagé avec une autre tâche vivante par l’un ou l’autre chemin n’est pas supprimé.

Conditions : Le callback prepare reçoit les hôtes de nettoyage calculés sous la même barrière. Les options de suppression des assets, findings et enregistrements LLM sont distinctes ; la métrologie LLM est conservée. Le task puis l’exploration sont supprimés dans la transaction ; les FK gèrent leurs dépendances.

Limite : Le traitement des hôtes et de la capture est une responsabilité du callback/hôte. Le chemin avec deleteAssets=false ne retire pas explicitement task_ids dans cette fonction. Une relation historique conservée n’est pas une permission actuelle.

Qualification : fait statique. Appuis : [05-A-P0127](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L601-L716).

<a id="05-a-k0085"></a>

**05-A-K0085 — Snapshot d’archive : périmètre concret et cohérence**

Le snapshot d’archive est un repeatable read PostgreSQL en lecture seule, coordonné au DDL. Il capture tâche, exploration, nœuds, arêtes, anchors, contraintes, activité, sources, scopes, liens d’actifs, findings, bindings et snapshots Traffic, ainsi que des états techniques explicitement énumérés. Les actifs sont sélectionnés par union de quatre liens : task_ids, task_asset_links, anchors et asset_ids de findings.

Conditions : Les enregistrements LLM peuvent être streamés dans le même snapshot, avec leur compte. Le manifest contient les identités, hôtes, exclusivités, comptes de tables et agrégats. La quiescence des agents est un prérequis annoncé côté serveur.

Limite : La liste observée ne contient ni coverage_ledger, ni coverage_ledger_history, ni finding_retests, ni activity_outbox. Cette absence est bornée à ce chemin de capture ; il faut vérifier la présence éventuelle d’un mécanisme distinct avant d’affirmer la perte définitive. Les octets de corps Traffic ne sont pas contenus dans les seules lignes PG.

Qualification : fait statique. Appuis : [05-A-P0128](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L561-L694).

<a id="05-a-k0086"></a>

**05-A-K0086 — Archive prête : conservation des stubs et protection des dépendants**

CompleteTaskArchive contrôle identité et état, refuse si une tâche vivante dépend de la source, verrouille assets/anchors, retire les données métier listées et détache les actifs. Il efface seulement les actifs exclusifs non attribués à une société, après nouveau contrôle des références vivantes. Il conserve les identités tâche/exploration sous forme de stubs et marque l’archive ready.

Conditions : La transaction coordonne le DDL, réinitialise description/but et certains états techniques, conserve le hash et les compteurs d’archive. La tâche est marquée archived/deleted plutôt que supprimée. Les findings sont supprimés ; leurs retests ont une FK cascade dans le schéma précédemment lu.

Limite : La capture de snapshot et la finalisation SQL sont distinctes ; la réussite de la copie des corps et du paquet relève d’un autre mécanisme. Aucun effacement explicite de ledger n’est montré dans ce chemin ; puisque la tâche stub persiste, on ne doit pas conclure automatiquement à sa disparition.

Qualification : fait statique. Appuis : [05-A-P0129](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L18-L142).

<a id="05-a-k0087"></a>

**05-A-K0087 — Restauration : réconciliation des identités d’actifs**

La restauration préfère la clé naturelle d’actif existante à l’identité numérique archivée. Elle rattache la tâche à la ligne actuelle sans écraser ses métadonnées. En absence de clé naturelle, elle tente l’ancien ID ou un ID neuf s’il est occupé ; le conflit d’insertion est réconcilié par une nouvelle recherche de clé naturelle. Les URL historiques sont nettoyées avant cette recherche.

Conditions : Un mapping ancien→actuel est construit pour les six types. Il est appliqué aux anchors et task_asset_links ainsi qu’à asset_ids dans les nœuds et findings. Une société disparue produit une association nulle et un avertissement, non une recréation de l’organisation.

Limite : Le remapping visible est ciblé sur ces champs, pas sur tout texte ou tout JSON libre. Une fusion de plusieurs anciens IDs vers le même ID peut produire des conflits de clés dans les tables associatives selon le contenu ; pas de déduplication de mapping démontrée dans ce helper.

Qualification : fait statique. Appuis : [05-A-P0130](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L450-L621).

<a id="05-a-k0088"></a>

**05-A-K0088 — Restauration transactionnelle des objets métier**

La restauration exige un format supporté, une identité archive/task/exploration concordante et l’état restoring. Elle restaure les actifs, les stubs, remappe les références, normalise les versions de findings, puis insère nœuds, arêtes, anchors, contraintes et activité dans l’ordre des dépendances. Les relations à des objets globaux disparus produisent des avertissements.

Conditions : Le graphe est réparé pour les anciens facts après insertion et avant visibilité. Les findings et leurs bindings sont restaurés dans la transaction ; le flux LLM doit avoir le nombre de lignes attendu. Le succès SQL enregistre database_restored à 85 % ; le commit de cette étape n’est pas la fin complète du protocole de restauration.

Limite : Un conflit d’ID sur des nœuds/objets locaux arrête la restauration. Le cycle d’installation des corps et de reprise runtime reste distinct. La liste lue ne restaure pas explicitement le ledger ou les retests.

Qualification : fait statique. Appuis : [05-A-P0131](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L161-L308).

<a id="05-a-k0089"></a>

**05-A-K0089 — Migration de provenance historique et invalidation des digests**

La migration 0017 corrige les anciens facts ayant un label ou ID de provenance capture globale non attribuable à la tâche. Elle retire cet identifiant, impose inference/unverified, dégrade observed vers inferred et incrémente content_version, tout en conservant le lien d’activité et l’évidence indépendants.

Conditions : La fonction accepte une exploration ou toutes ; elle marque superseded les digests actifs couvrant un membre réparé et retire leurs covers. Elle est appelée à l’upgrade et dans la restauration SQL des archives.

Limite : La migration est une rétrogradation de confiance, non une reconstitution des preuves perdues. Le commentaire de restauration cite un numéro de migration différent de celui du fichier : le symbole et le SQL effectivement lus priment.

Qualification : fait statique. Appuis : [05-A-P0132](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0017_legacy_fact_capture_provenance.sql#L1-L37), [05-A-P0133](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L235-L254).

<a id="05-a-k0096"></a>

**05-A-K0096 — Restauration des bindings de preuve**

Les snapshots non vides exigent le format archive au moins 3. Les en-têtes scellés sont ouverts pour vérifier le hash puis rescellés par l’insertion. Chaque binding doit référencer un snapshot unique de l’archive, un rôle admis et un finding appartenant à la tâche restaurée. Les versions historiques absentes sont normalisées à zéro.

Conditions : La réinstallation des lignes se fait dans la transaction fournie ; les marques unreferenced des snapshots reliés sont effacées.

Limite : Ce mécanisme réconcilie les preuves conservées, pas la présence du trafic d’origine dans la capture live. Les tests de compatibilité inter-version n’ont pas tous été lus.

Qualification : fait statique. Appuis : [05-A-P0153](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic_archive.go#L1-L95).

<a id="05-a-k0122"></a>

**05-A-K0122 — Archivage : séquence de quiescence, scellement et commit propriétaire**

Le serveur prend une barrière d’archive/suppression, annule le chat et attend la quiescence des agents et des sessions latérales. Il stage les fichiers, ouvre un flux LLM records et effectue le snapshot PostgreSQL ; il sync et ferme le flux, compare l’exploration à celle lue avant snapshot, exporte le Traffic des hôtes de la tâche, copie les corps de preuves, construit et scelle le paquet. Si un backend distant existe, l’upload est vérifié sous journal. Les hôtes exclusifs sont ensuite staged pour retrait. Le point de commit métier est CompleteTaskArchive : avant lui les stages sont rollbackés sur erreur ; après lui les échecs de nettoyage hot/staging deviennent avertissements, et la tâche est retirée du runtime.

Conditions : Le paquet a été produit avant le retrait des données chaudes ; l’export Traffic est par hôte, pas une transaction jointe avec PostgreSQL.

Limite : Ce protocole est une compensation multi-supports, pas une transaction distribuée atomique. Un échec de rollback ou de nettoyage est possible et doit rester visible.

Qualification : fait statique. Appuis : [05-A-P0198](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L154-L302).

<a id="05-a-k0123"></a>

**05-A-K0123 — Staging de fichiers : journal durable du plan et récupération après interruption**

Le plan de staging contient le workspace de tâche, les fichiers de spill et les transcripts dont le nom commence par le préfixe de l’exploration. Il est écrit avant le premier déplacement ; si le journal est déjà présent, les déplacements sont rejoués pour terminer un staging interrompu. Lors de la récupération, un état archive ayant un chemin et une empreinte permet de supprimer le staging obsolète ; sinon les déplacements sont inversés avant nettoyage du paquet et de sa variante partielle. Pour la restauration, un journal de déplacements est rapproché de l’état database_restored, ou de l’existence de la tâche si l’archive a été consommée ; nettoyage si commit acquis, rollback sinon. Les erreurs sont agrégées.

Conditions : Le journal représente le plan et non la preuve de son exécution complète.

Limite : Les oracles et le code lus ne garantissent pas la persistance physique face à toute panne disque ; ne pas assimiler présence de journal et succès.

Qualification : fait statique. Appuis : [05-A-P0199](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L93-L165), [05-A-P0200](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L362-L502).

<a id="05-a-k0124"></a>

**05-A-K0124 — Restauration : vérification, idempotence partielle et point de non-retour**

Le serveur vérifie la localisation du paquet, et si la base est déjà restaurée termine uniquement sa consommation et le rechargement du runtime. Sinon il extrait après contrôle SHA, charge le manifeste, vérifie identité de tâche et version, installe les snapshots de preuve sous garde, importe le Traffic hot, installe les fichiers de travail puis restaure les lignes PostgreSQL. Une erreur avant le signal local databaseRestored provoque rollback des fichiers. Les avertissements d’associations dégradées sont journalisés après commit. Le paquet n’est consommé et la tâche rechargée qu’ensuite. Le flux LLM records est fermé après le retour de la restauration DB ; l’erreur de fermeture est jointe à l’erreur DB.

Conditions : Le retry explicite par IsTaskArchiveRestored évite une réinsertion des lignes lorsque le commit DB est acquis.

Limite : Une erreur de Close après commit DB mais avant databaseRestored peut déclencher une compensation de fichiers malgré un commit DB (inférence de l’ordre exact). L’import Traffic a lieu avant la transaction PostgreSQL et peut survivre à son échec.

Qualification : fait statique. Appuis : [05-A-P0201](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L303-L438).

<a id="05-a-k0125"></a>

**05-A-K0125 — Import Traffic hot : conservation par ID et frontières de transaction**

Le store Traffic lit un manifeste versionné (1 ou 2), vérifie format et SHA-256 des blobs avant de les installer, sous mutex d’écriture. La transaction SQLite insère les échanges par ID avec INSERT OR IGNORE : un échange hot déjà présent gagne et n’est pas remplacé par la version archivée. Pour un nouvel échange, les corps, références de blobs, provenance de réécriture version 2 et index texte optionnel sont écrits avant commit. Le retour compte les échanges nouvellement insérés, non le nombre de snapshots de preuve restaurés.

Conditions : Les blobs sont installés sur disque avant la transaction SQLite ; le fichier Traffic absent est traité comme absence de données à importer.

Limite : Un rollback SQL peut laisser des blobs installés ; vérification d’un blob de destination déjà existant et garanties de GC hors de cette fonction. Ce store est distinct de evidence.Store.

Qualification : fait statique. Appuis : [05-A-P0202](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/archive.go#L161-L257).

<a id="05-a-k0126"></a>

**05-A-K0126 — Périmètre des archives : données chaudes conservées et données absentes du manifeste**

Le snapshot P1-A a documenté les tables explicitement sélectionnées. Le schéma confirme que coverage_ledger et coverage_ledger_history dépendent de tasks(id) par FK CASCADE, tandis que CompleteTaskArchive conserve un stub tasks et ne supprime pas explicitement ces tables. Elles ne sont pas présentes dans la liste de tables du snapshot ni dans la liste de restauration. Par conséquent, sur le chemin lu d’une archive dans la même instance, ces lignes restent potentiellement attachées au stub et réapparaissent au retour de la tâche ; le paquet seul ne suffit pas à démontrer leur conservation. Les retests, eux, ont une FK CASCADE au finding et ne figurent pas dans le snapshot lu ; la suppression des findings pendant l’archivage entraîne donc la disparition de ces lignes si aucune autre procédure les préserve.

Conditions : Rapprochement de DDL, listes de tables et suppression explicite ; voir preuves P1-A K0085/K0086/K0088.

Limite : Inférence statique à forte portée, pas perte reproduite. Ne pas généraliser à un export/import complet d’instance. Vérifier notamment retests, task_companies et outbox avec les tests et autres chemins avant de certifier la restaurabilité.

Qualification : inférence statique. Appuis : [05-A-P0203](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1595-L1626), [05-A-P0204](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1220-L1255), [05-A-P0205](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L589-L650), [05-A-P0206](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L18-L142), [05-A-P0207](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L161-L308).

<a id="05-a-k0127"></a>

**05-A-K0127 — Agrégats d’archives : lecture froide sans restauration intégrale**

Le manifeste peut exposer des statistiques non sensibles : profils et journées de tokens, compteurs de skills/outils, statistiques de findings. Le lecteur agrège les manifestes froids ; la fusion des statistiques skills par nom additionne appels et tâches, déduplique les agents et prend le dernier horodatage connu. Pour un manifeste ancien sans statistiques détaillées, elle reconstruit une contribution minimale depuis la map de compteurs, avec une tâche par contribution. Les dimensions non conservées ne sont pas inventées.

Conditions : Données froides projetées, pas reprise des objets d’origine ; l’erreur de décodage d’un manifeste est remontée.

Limite : Les résultats de fusion ne démontrent ni présence des preuves, ni absence de double compte entre tous les consommateurs dashboard. La sélection des états d’archives et son exclusion après restauration doivent être vérifiées à part.

Qualification : fait statique. Appuis : [05-A-P0208](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archive_aggregate_stats.go#L7-L94).

<a id="05-a-k0128"></a>

**05-A-K0128 — Migrations : intégrité du journal et domaine de rollback**

Le chargeur lit les SQL numérotés de l’ensemble embarqué, refuse les noms invalides, les versions nulles et les doublons, calcule SHA-256 et trie les versions. Avant les migrations pendantes, l’applicateur rapproche le journal de versions de l’exécutable : une version absente du binaire, un nom/une empreinte modifiés ou une migration antérieure à la plus récente déjà appliquée entraînent un refus. Chaque migration nouvelle possède sa propre transaction qui inclut son insertion dans schema_migrations. Une erreur annule la migration courante, pas les précédentes déjà commitées.

Conditions : L’appelant détient un verrou consultatif sur une connexion dédiée, conformément au bootstrap P1.

Limite : L’application du schéma de base avant les migrations et le seeding ont une portée séparée ; ce protocole n’est pas un rollback intégral du démarrage ni une garantie de migration inverse.

Qualification : fait statique. Appuis : [05-A-P0209](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrate.go#L61-L199).

<a id="05-a-k0132"></a>

**05-A-K0132 — 0001_llm_records.sql — contrat de migration**

Table des appels : identités textuelles de tâche/session/worker, requêtes/réponses et versions brutes, usage, latence, statut. Pas de FK de graphe dans ce DDL ; index temps/session et ajout idempotent des colonnes historiques.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 10 ; journal LLM et archive

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0230](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0001_llm_records.sql#L1-L30).

<a id="05-a-k0179"></a>

**05-A-K0179 — Archive distante et reprise du nettoyage**

Un journal durable décrit upload ou suppression avec identité d’archive. La reprise consulte la référence PostgreSQL : un objet uploadé sans référence correspondante est supprimé ; une copie locale encore référencée par une tentative ultérieure est préservée. La suppression distante commet d’abord le retrait du stub, puis nettoie l’objet ; si le nettoyage échoue, le journal reste la responsabilité de reprise. Une réponse de commit ambiguë ne suffit pas à décider de supprimer l’objet.

Conditions : Contrat applicable au chemin recoverRemoteArchiveJournal / deleteRemoteTaskArchive au commit ARTEX épinglé.

Limite : Cohérence par journal et compensation ; aucune transaction ACID globale avec stockage objet.

Qualification : fait statique. Appuis : [05-A-P0280](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_remote.go#L77-L164).

<a id="05-a-k0244"></a>

**05-A-K0244 — File d’archivage : dépendances, reprise et CAS de job**

QueueTaskArchive verrouille la tâche vivante et exige une tâche non queued, paused ou terminale. Une tâche enfant vivante bloque sauf si son propre job est déjà en cours/queue d’archivage ; le commit de l’archive recontrôle ensuite les dépendants vivants. Le job capture les références sources et le temps restant, et un retry de archive_failed réinitialise certaines colonnes sans reconstituer toute la métadonnée du stub. Restore et Delete ont des états d’entrée précis ; la suppression d’une archive source est bloquée par les archives dépendantes non en suppression. Claim choisit FIFO sous FOR UPDATE SKIP LOCKED. Au redémarrage, archiving devient archive_failed pour reprise manuelle, restoring/deleting sont remis en queue ; l’échec de job ne modifie que l’état actif attendu.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : La queue n’est pas une garantie que l’opération sera admissible au commit. L’ancienne métadonnée de demande peut rester sur retry. Ne pas assimiler SKIP LOCKED à une garantie globale d’ordre de fin.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0484](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L244-L471), [05-A-P0485](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L18-L142).

<a id="05-a-k0245"></a>

**05-A-K0245 — Manifeste d’archive : frontières de portabilité et données restant en base**

Le snapshot est une transaction read-only repeatable-read coordonnée avec les migrations. Il énumère explicitement les tables à exporter : tâche/exploration/graphe/ancres/activité, relations, scope, profils, contraintes, findings et preuves, données d’usage et sessions annexes, actifs. LLM records peut être streamé et compté séparément. La liste ne comprend ni coverage_ledger/history, ni finding_retests, ni toutes les règles d’interception. CompleteTaskArchive garde le stub tâche et exploration, supprime les données chaudes sélectionnées et retire les associations d’actifs ; l’exclusivité est revérifiée sous verrous. Un actif affilié à une société reste protégé même s’il n’a plus d’autre tâche. Comme le ledger référence la tâche et que le stub subsiste, le ledger peut rester en base et réapparaître sur restauration de la même instance sans être portable dans le manifeste. La suppression de findings peut entraîner celle des retests selon leurs FK.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le manifeste n’est pas une sauvegarde globale ; pas de garantie de restitution portable des tables omises. Le statut de ledger lors d’une restauration doit être spécifié indépendamment de la couverture structurelle. Ne pas attribuer une garantie globale à la transaction de snapshot.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0486](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L589-L694), [05-A-P0487](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L18-L142), [05-A-P0488](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1595-L1626).

<a id="05-a-k0246"></a>

**05-A-K0246 — Restauration : réconciliation des identités et remapping explicite**

RestoreTaskArchive valide le format et les métadonnées de streaming, verrouille le job et la tâche, compare les identités et restaure dans une transaction. Les actifs sont résolus d’abord selon la clé naturelle, avec normalisation URL pour service/endpoint. Une ligne vivante de même clé est réutilisée et rattachée sans écraser ses métadonnées ; sinon l’ID d’archive est tenté, ou une séquence fournit un nouvel ID s’il est occupé ; sur conflit d’insertion on réessaie la résolution naturelle. Les sociétés, catégories et profils disparus ne sont pas recréés et donnent des warnings. La map old→new réécrit explicitement exploration_anchors.asset_id, task_asset_links.asset_id, exploration_nodes.payload.asset_ids et findings.asset_ids. L’insertion du graphe suit l’ordre des dépendances ; les versions historiques de finding sont normalisées, la provenance legacy réparée avant visibilité, les références scope/relations/profils restaurées selon disponibilité ; preuve et records streamés ont leurs contrôles dédiés. Le commit marque database_restored à 85 %, avant nettoyage final.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : Le remapping n’est pas un parcours de toutes les références JSON ou textuelles ; plusieurs anciens IDs peuvent converger sans déduplication dans les tableaux remappés. Les task_ids historiques sont normalisés mais pas tous validés comme vivants. Le chemin ne réapplique pas toutes les normalisations live. Ne pas garantir une restauration bit-à-bit du contexte mondial.

Qualification : fait statique et limites déduites ; M5. Appuis : [05-A-P0489](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L161-L308), [05-A-P0490](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L450-L621).

### 11.10. DG-10 — Interfaces, runtime et composants

<a id="05-a-k0044"></a>

**05-A-K0044 — Contrat des outils du graphe**

Les outils métier du graphe délèguent leurs écritures au store d’exploration et refusent un contexte sans store. Le chemin raw est utilisé quand le handler assure lui-même le contrôle structurel. Le résultat métier d’erreur est distingué du retour Go d’erreur.

Conditions : Le garde vérifie la présence d’un store ; les contrôles d’identité métier restent propres aux handlers.

Limite : Ce garde n’est pas une politique d’autorisation complète. Le contrat SDK est analysé séparément ; l’enregistrement des routes serveur reste partiellement qualifié.

Qualification : fait statique. Appuis : [05-A-P0054](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L464-L500).

<a id="05-a-k0053"></a>

**05-A-K0053 — API des associations de preuve**

Les routes exposent lecture, ajout, édition, suppression et réorganisation des bindings. Avec context_task fourni, le serveur vérifie la provenance et refuse les écritures héritées ; l’absence de contexte n’emprunte pas ce contrôle local. Le résumé omet les en-têtes. L’ajout exige une liste non vide ; les modifications exigent une version et des IDs valides ; limite de corps 1 MiB. Les erreurs sont distinguées en conflit 409, absent 404, invalide 422 ou demande 400.

Conditions : Les handlers délèguent les mutations au store de preuve et au store SQL.

Limite : L’autorisation globale, la logique exacte de findingProvenanceInTask et la lecture de corps détaillés ne sont pas établies ; l’absence de context_task ne démontre pas à elle seule une faille d’accès.

Qualification : fait statique. Appuis : [05-A-P0067](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic.go#L82-L240).

<a id="05-a-k0056"></a>

**05-A-K0056 — Frontière SDK du résultat et des permissions**

CoreTool expose métadonnées, schéma, flags read-only/concurrence, décision de permission et Call. Build fournit des valeurs fail-closed : écriture, non concurrent, demande d’approbation par défaut. Result distingue contenu, IsError et messages Extra réservés au host. RawInput est un opt-in via méthode facultative et ne supprime pas le schéma publié. Le contexte de l’appel contient son identifiant, distinct d’un nœud du graphe.

Conditions : Le handler ARTEX peut retourner une erreur métier dans Result sans erreur Go. Les defaults ne valent que si le host ne les remplace pas.

Limite : Le pipeline effectif de validation et d’autorisation n’est pas étudié ; aucun contrat de stockage implicite fourni par le SDK.

Qualification : fait statique. Appuis : [05-A-P0078](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/tool.go).

<a id="05-a-k0057"></a>

**05-A-K0057 — Validation SDK versus validation métier**

ValidateInput vérifie la syntaxe JSON, les propriétés requises et les types déclarés, récursivement pour objets et arrays. Les propriétés inconnues sont tolérées et les contraintes enum, bornes et additionalProperties ne sont pas appliquées dans cette implémentation. Le contrôle strict des champs de record_fact relève donc du handler ARTEX et non de ce validateur.

Conditions : Un schéma absent est accepté ; une entrée vide est représentée comme objet vide.

Limite : Ne démontre pas à lui seul quel validateur est appelé dans chaque chemin de runtime.

Qualification : fait statique. Appuis : [05-A-P0079](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/tool/schema.go).

<a id="05-a-k0058"></a>

**05-A-K0058 — Version de dépendance déclarée**

Le module ARTEX déclare Norma v0.4.11 avec remplacement vers BaaRai/Norma v0.4.12. La lecture des contrats SDK a été limitée au pin F autorisé.

Conditions : La déclaration go.mod et le pin de recherche sont deux informations distinctes.

Limite : Le tag effectif n’a pas été résolu vers son commit ; ne pas revendiquer leur équivalence.

Qualification : fait statique. Appuis : [05-A-P0080](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.mod).

<a id="05-a-k0090"></a>

**05-A-K0090 — Outils de domaine : contrat de scheduler et responsabilité métier**

Les wrappers ARTEX déclarent les lectures read-only et concurrent-safe, et auto-autorisent leur permission SDK. Les écritures ne déclarent pas ces flags (défauts SDK non read-only/non concurrent), mais leur permission locale est également Allowed ; elles doivent donc appliquer leurs propres contrôles métier. Le wrapper raw délègue la validation complète au handler.

Conditions : Les helpers pid/pidList acceptent un entier JSON ou une chaîne numérique, ignorent les valeurs non positives dans la liste générique ; le contrat spécialisé record_fact, déjà établi, refuse explicitement les IDs invalides. Le wrapper de contexte refuse les appels sans exploration.

Limite : La permission SDK Allowed n’est pas la permission d’agir sur un actif externe. Une déclaration read-only ne remplace pas une preuve de non-mutation de chaque handler ; les wrappers ne sont pas une transaction distribuée.

Qualification : fait statique. Appuis : [05-A-P0134](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L360-L460).

<a id="05-a-k0091"></a>

**05-A-K0091 — Surface des outils par rôle et union de catalogue**

WorkerTools donne accès à l’écriture de facts/findings/coverage et d’actifs, à la lecture de contexte et de traces, sans add_company_scope ; MainAgentTools ajoute la vue d’ensemble, les digests, la gestion d’intents, buts, contraintes et scopes. AllDomainTools concatène main/planner/worker et déduplique par nom, la première définition gagnant.

Conditions : Les outils spécialisés de contexte requièrent un store ; un catalogue réutilisable n’implique pas que tous les handlers soient utilisables hors tâche. Le flag de couverture retire les outils spécifiques au rôle lors du montage.

Limite : Le catalogue statique ne prouve pas l’ensemble des outils réellement activés dans une configuration personnalisée. Les contrôles d’autorisation des outils externes demeurent hors étude.

Qualification : fait statique. Appuis : [05-A-P0135](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L712-L797).

<a id="05-a-k0100"></a>

**05-A-K0100 — Contrats de projection DTO et identités wire**

Le DTO de nœud utilise un ID chaîne et transporte le payload JSON sous forme de chaîne, priorité, état, origine, date, raison de suppression et provenance héritée. EdgeDTO utilise deux IDs chaînes et rel ; GoalDTO décompose le texte/classe. CoverageAssetRefDTO expose au contraire son ID numérique int64, avec sourceTaskID chaîne.

Conditions : Le passage par ces projections n’expose pas l’intégralité de la ligne PostgreSQL (p. ex. owner ou explorationID dans TaskNodeDTO). Les vues doivent être interprétées selon leur contrat propre.

Limite : Les identités numériques sur le wire méritent une attention particulière lors de la consommation JS ; le comportement frontend n’est pas déduit de ces seuls DTO.

Qualification : fait statique. Appuis : [05-A-P0161](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/dto.go#L192-L317).

<a id="05-a-k0129"></a>

**05-A-K0129 — Norma : cycle d’appel, refus, transformation et identité du résultat**

Le harness Norma résout le nom du tool dans le registre ; un outil inconnu produit un résultat d’erreur lié à l’ID d’appel. Il valide le schéma sauf opt-out RawInput, construit le contexte de permission et évalue la décision. Une décision ou un hook peut transformer les arguments ; un hook peut bloquer. Le ToolContext reçoit notamment agentID, toolUseID, workingDir, limites de sortie et contexte de tâche technique. Call utilise le contexte d’exécution borné ; l’erreur Go est convertie en résultat outil. Après limitation de sortie et hook post-tool, la réponse conserve ToolUseID et IsError et porte éventuellement Extra. Le planificateur peut donc corréler un résultat à l’appel sans traiter le résultat comme le commit de toutes les données métier.

Conditions : Contrat du pin Norma F, lu dans le chemin harness/tools.go ; ARTEX fournit ses outils et leurs validations métier.

Limite : La validation initiale ne valide pas à elle seule les arguments transformés ensuite ; l’invariant métier demeure dans le handler. Ni l’existence du résultat ni la réussite du hook ne prouve l’atomicité des écritures ARTEX.

Qualification : fait statique. Appuis : [05-A-P0210](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/tools.go#L28-L131).

<a id="05-a-k0130"></a>

**05-A-K0130 — Norma : transfert de contexte depuis Session vers harness, distinct du contexte métier**

Prompt construit le message utilisateur, peut y intégrer mémoire, hooks et notifications de tâches techniques, l’enregistre si le transcript est disponible, puis transfère au harness la liste de messages, système, registre d’outils, outils différés, paramètres de budget, durée, settlement, permissions, hooks et compactor. Le recorder du transcript est injecté comme dépendance. Lors d’un événement terminal, Session remplace ses messages et usage par ceux du harness ; il n’interprète pas les nœuds, les scopes, les bindings ou la preuve de but. L’état agentique et le blackboard sont deux couches dont la synchronisation incombe à l’hôte.

Conditions : Lecture de Norma F limitée aux dépendances de graphe ; pas d’audit général du SDK.

Limite : Un résultat terminal de harness ne constitue pas un verdict métier global ; les opérations de settlement et la boucle de scheduling complète restent à rapprocher au pin.

Qualification : fait statique. Appuis : [05-A-P0211](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/agentcore/agentcore.go#L493-L594).

<a id="05-a-k0145"></a>

**05-A-K0145 — 0014_bedrock_gateway_profiles.sql — contrat de migration**

Élargissement du format de profil et en-têtes personnalisés. Ne change ni identité ni état des graphes.

Conditions : Migration au pin ; classification de sa responsabilité : Hors propriétaire ; profil LLM

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0243](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0014_bedrock_gateway_profiles.sql#L1-L6).

<a id="05-a-k0146"></a>

**05-A-K0146 — 0015_chat_bridges.sql — contrat de migration**

Configuration globale, unicité par type, curseur et version ; hors archive de tâche. Aucun producteur de nœud dans ce DDL.

Conditions : Migration au pin ; classification de sa responsabilité : Hors propriétaire ; messagerie

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0244](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0015_chat_bridges.sql#L1-L27).

<a id="05-a-k0149"></a>

**05-A-K0149 — 0018_chat_bridge_share_text.sql — contrat de migration**

Opt-in de partage de texte du pont ; pas d’effet direct sur les graphes.

Conditions : Migration au pin ; classification de sa responsabilité : Hors propriétaire ; confidentialité

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0247](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0018_chat_bridge_share_text.sql#L1-L10).

<a id="05-a-k0150"></a>

**05-A-K0150 — 0019_chat_bridge_approvals.sql — contrat de migration**

Suivi des demandes en attente, identifiant de nonce haché, expiration, état fermé ; FK et type de chat. Pas de preuve de but ni d’autorité de graphe en soi.

Conditions : Migration au pin ; classification de sa responsabilité : Frontière 09 ; décision d’autorisation

Limite : DDL statique uniquement ; garanties de reprise, comportement applicatif et mesures de production nécessitent leurs propres appuis.

Qualification : fait statique. Appuis : [05-A-P0248](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0019_chat_bridge_approvals.sql#L1-L31).

<a id="05-a-k0184"></a>

**05-A-K0184 — Délimitation : server/webui_assets.go**

Serveur de ressources statiques web (bundles, cache, compression), homonymie assets ; aucune entité AssetStore ni graphe.

Conditions : Fichier intégral lu.

Limite : Ne pas attribuer à ce fichier une garantie du consommateur.

Qualification : fait statique. Appuis : [05-A-P0285](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/webui_assets.go#L1-L177).

<a id="05-a-k0188"></a>

**05-A-K0188 — Projection de résolution LLM par rôle**

Le DTO expose disponibilité, raison et origine de la configuration. La priorité est binding agent valide, chaîne explicite de tâche, puis profil global ou environnement. Une chaîne explicite épuisée ne retombe pas au global. Les erreurs DB remontent au lieu de produire une indisponibilité fictive. Le handler calcule mainagent/planner/worker séparément.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : La résolution déclarée ne garantit pas que le fournisseur réussira un appel ; frontière 04.

Qualification : fait statique. Appuis : [05-A-P0386](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_resolution.go#L1-L125).

<a id="05-a-k0196"></a>

**05-A-K0196 — Contrats API client : couverture et responsabilités de mutation**

DTO coverage porte enabled, scope_rows, denominator, tested, pct nullable, répartition, gaps et completeness optionnels. Route coverage-graph séparée. CRUD des buts, contraintes, règles de garde et scopes passent par routes distinctes ; le scope lu inclut les sources. Les buts et les contraintes ont des contrats de notification différents annoncés.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Descriptions du client à rapprocher des handlers ; la forme transport n’est pas l’autorité métier.

Qualification : fait statique. Appuis : [05-A-P0394](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/api.ts#L458-L535).

<a id="05-a-k0197"></a>

**05-A-K0197 — DTO TypeScript : identités et limites de typage**

TaskNode expose id, type, payload, état string, origine, provenance et raison de suppression. IntentState ne liste pas deleted mais TaskNode.state reste string ; ne pas assimiler le type auxiliaire à la totalité des états persistés. Finding porte id de nœud et finding_id autonome optionnel pour données anciennes, vérification, stade, versions et provenance. Le broadcast transporte refs et anchors des voisins.

Conditions : Contrat observé dans le producteur ou consommateur indiqué.

Limite : Un DTO tolérant les champs optionnels ne prouve pas l’existence des références ; absence ou obsolescence doit être traitée par serveur et consommateur.

Qualification : fait statique. Appuis : [05-A-P0395](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/types.ts#L409-L529).

<a id="05-a-k0247"></a>

**05-A-K0247 — Assemblage de la boucle planner et frontières Norma**

Plan exige un store et un contexte de buts non vide. Le compactor intervient dans la planification effective, pas chaque notification filtrée. Le ToolSet reçoit le recorder, le checker de Traffic si l’interface est fournie, l’AssetStore, le taskID, le garde d’état et le flag de couverture, puis l’owner de racine. Les outils sont filtrés selon couverture et capacités et enrichis par le mécanisme de rôle. Les triggers et la projection de graphe alimentent le contexte du tour, avec encapsulation des données dérivées ; les budgets, délais et contraintes ont des frontières distinctes. Le provider et le session ID stable alimentent le runtime Norma ; la compaction conversationnelle et la compression du graphe ne sont pas le même mécanisme. Les todos sont réutilisés entre rounds dans le planner ; GoalMet/Reason du ToolSet déterminent le résultat remis à l’Engine.

Conditions : Contrat observé au pin ARTEX, sous les préconditions précisées.

Limite : L’absence de checker rend la preuve finding non admissible. L’étude qualifie l’assemblage ARTEX, non tous les hooks et garanties internes Norma ; les responsabilités SDK restent aux études adjacentes.

Qualification : fait statique et limites déduites ; M4. Appuis : [05-A-P0491](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/planner.go#L556-L738), [05-A-P0492](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L935-L1080).

### 11.11. DG-11 — Limites, arbitrages et propositions

<a id="05-a-k0045"></a>

**05-A-K0045 — Choix de conception : propriété avant vue**

Pour ATROX, une séparation explicite entre inventaire global, graphe propriétaire, rattachement de provenance, population de couverture et autorisation serait reconstructible à partir de ces contrats. Des projections calculées évitent les copies ; leurs critères doivent être versionnés ou documentés indépendamment.

Conditions : Proposition pour une conception défensive autorisée ; pas une décision produit.

Limite : Le compromis est la complexité des lectures, les divergences de populations et le risque de confondre projection et original.

Qualification : proposition. Appuis : [05-A-P0055](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L1-L158).

<a id="05-a-k0046"></a>

**05-A-K0046 — Garanties de cohérence non homogènes**

La présence de transactions solides pour certains agrégats ne permet pas de déduire une garantie pour tous les contrats : la clôture de but et certaines lignées utilisent des écritures séparées. Une alternative de conception consiste à regrouper les mutations qui portent un même invariant métier et à rendre explicites les échecs ou états intermédiaires.

Conditions : Les limites relevées sont statiques ; la recommandation est un compromis de conception, non un diagnostic d’exploitation.

Limite : Aucune fréquence réelle, ni test de panne, ni audit de tous les chemins.

Qualification : inférence étayée et proposition. Appuis : [05-A-P0056](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L226-L345), [05-A-P0057](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1548-L1688), [05-A-P0058](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L378-L476).

<a id="05-a-k0047"></a>

**05-A-K0047 — Séparer qualité et quantité**

Trois indicateurs doivent être interprétés séparément : actif ancré, risque renseigné, preuve recevable pour un but. Un run terminé peut garder des gaps ; une couverture élevée peut être alimentée par des faits non probants. Une architecture future peut rendre la nature et l’autorité des mesures explicites plutôt que les agréger en un score unique.

Conditions : Proposition déduite des contrats effectivement lus.

Limite : Pas de calibration empirique, ni de métrique de performance.

Qualification : inférence étayée et proposition. Appuis : [05-A-P0059](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger.go), [05-A-P0060](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope.go#L353-L481), [05-A-P0061](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools.go#L1548-L1688).

<a id="05-a-k0092"></a>

**05-A-K0092 — Synthèse de cohérence : trois classes de garanties**

Le modèle observable combine (1) des invariants SQL atomiques, par exemple création de tâche et association manuelle ; (2) des transitions conditionnelles, par exemple claim et settlement ; (3) des synchronisations best effort ou dérivées, par exemple lignée secondaire, enrichissement et overview. Ces classes ne doivent pas être exposées sous un unique statut « succès ».

Conditions : Pour une conception indépendante, distinguer identifiant métier, appartenance et provenance ; définir la portée d’un verrou ou d’une transaction ; exprimer la fraîcheur des projections et les effets partiels ; tester les transitions nominales et concurrentes. L’intérêt est de conserver la distinction entre original et vue plutôt que de copier le schéma.

Limite : Il s’agit d’une inférence d’ingénierie et non d’un arbitrage ATROX. Les contrats statiques ne suffisent pas à établir les garanties distribuées ou les performances réelles.

Qualification : inférence. Appuis : [05-A-P0136](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L186-L287), [05-A-P0137](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L391-L459), [05-A-P0138](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/tools_insert.go#L380-L442).

<a id="05-a-k0131"></a>

**05-A-K0131 — Synthèse de conception : niveaux de vérité et restauration sans crédit implicite**

Proposition ATROX (non décision) : modéliser séparément (1) identité et état des entités propriétaires ; (2) associations/provenance avec FK et règles d’autorité ; (3) événements et preuves immuables ou versionnés ; (4) projections bornées, horodatées et signalant leurs pertes de fidélité ; (5) transcript technique et checkpoints ; (6) inventaire explicite de tous les agrégats exportés/restaurés. Une opération nécessitant plusieurs supports doit publier son point de commit, ses compensations et le comportement de reprise. Les compteurs exposent leur population et filtre ; le digest n’est jamais une preuve primaire. La qualification de restauration devrait comparer identités, cardinalités, liaisons et contenu avant/après, y compris les objets indirects.

Conditions : Recommandation dérivée des différences de populations, du schéma, de la projection et de l’archive au pin.

Limite : Ni prescription d’un framework ni arbitrage de stockage final ; il appartient au pilote de valider les choix.

Qualification : proposition ATROX. Appuis : [05-A-P0212](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L171-L300), [05-A-P0213](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_context.go#L12-L93), [05-A-P0214](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L303-L438), [05-A-P0215](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/components/exploration-graph.tsx#L120-L181).

<a id="05-a-k0200"></a>

**05-A-K0200 — Principes de conception ATROX : frontières de commit et erreurs partielles**

Préférer des commandes explicites par aggregate avec contrôle de propriété et version attendue ; retourner une identité, un état commis et des erreurs indexées pour un lot partiel. Pour les opérations multi-supports, définir un journal durable, l’identité idempotente et le point de commit faisant foi, puis des compensations réexécutables et une réparation de cohérence. Un succès local ne prouve pas livraison d’événement ou finalisation distante ; une compensation ne doit pas supprimer une référence qui a acquis un nouveau propriétaire. Prévoir des tests d’interleaving et d’échec de chaque étape, une projection stale explicitement identifiée et des statistiques dont la population est nommée.

Conditions : Proposition séparée des faits ARTEX, à arbitrer par le pilote.

Limite : Proposition et non décision d’architecture ATROX ; ne présume pas du moteur de données ni du modèle final.

Qualification : proposition ATROX. Appuis : [05-A-P0274](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings.go#L481-L580), [05-A-P0275](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/findings_groups.go#L96-L191), [05-A-P0261](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_control.go#L92-L251), [05-A-P0280](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_remote.go#L77-L164), [05-A-P0279](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/traffic_ingest.go#L1-L63).

### 11.12. Compléments D : repères de conception

- `05-D-K0001` — Clés utilitaires et clés effectivement persistées : §3.1. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0002` — Compensation d’un intent après refus d’admission : §4.2. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0003` — Mutation de portée : retarget SQL puis effets hôte : §4.6. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0004` — Catalogue de catégories et presets : §4.4. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0005` — Patch multi-champs de finding : validation séquentielle : §6.1. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0006` — Suppression de finding et invalidation non uniforme : §6.1. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0007` — Triage : variantes et réadmission : §4.5 / §6.1. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0008` — Versions de preuve et état du verdict : invalidation distincte : §6.2–6.3. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0009` — Portabilité : ledger local, retests et archive : §7.4. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0010` — Adaptation des événements Norma vers activité métier : §6.4. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.
- `05-D-K0011` — Qualité de finding dans les projections documentaires : §7.1. Le détail, les conditions, les limites et les appuis sont dans la section du corps et les relations APPUI du registre.

## 12. Oracles statiques et portée

Les assertions ci-dessous sont celles lues dans les fixtures ; aucune exécution ni résultat PASS n’est revendiqué. Les identifiants de preuve permettent de retrouver les passages. Les préconditions et limites originelles sont conservées.

### 12.1. DG-01 — Architecture et autorités

### 12.2. DG-02 — Actifs, normalisation et affiliations

<a id="05-a-a0018"></a>

**05-A-A0018 — Arbre des constats : ancêtres et compartiment sans actif**

La fixture vérifie le rattachement endpoint/service/sous-domaine/racine, l’agrégation des constats et la représentation des constats sans actif résolu.

Fixture / conditions : Base PostgreSQL de test et jeu de données construit dans le test.

Portée : Ne couvre ni toutes les topologies ni les modifications concurrentes.

Appuis : [05-A-P0216](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_assets_test.go#L87-L136).

<a id="05-a-a0019"></a>

**05-A-A0019 — Filtre de sous-arbre et actif supprimé**

Les assertions distinguent le filtrage par scope du résultat non filtré et regroupent dans le compartiment non assigné les références absentes ou disparues.

Fixture / conditions : Fixture de findings et actifs ; les cardinalités sont celles du jeu de données.

Portée : Pas de preuve de performance ou de fidélité de toute topologie.

Appuis : [05-A-P0217](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_assets_test.go#L187-L244).

<a id="05-a-a0028"></a>

**05-A-A0028 — db/company_scope_consistency_test.go**

Écritures concurrentes : l’upsert attend le verrou, puis prend l’attribution de la nouvelle société ; le tie-break du plus petit ID est cohérent entre résolution et recalcul.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0288](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/company_scope_consistency_test.go#L11-L175).

<a id="05-a-a0029"></a>

**05-A-A0029 — db/assets_test.go**

Racine réinsérée conserve ID et fusionne ICP ; IP conserve ID et ports ; les domaines liés sont dédupliqués.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0289](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets_test.go#L31-L152).

<a id="05-a-a0030"></a>

**05-A-A0030 — db/asset_dsl_limit_test.go**

Le parseur refuse profondeur et taille dépassant les limites.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0290](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl_limit_test.go#L8-L24).

<a id="05-a-a0031"></a>

**05-A-A0031 — db/asset_dsl_not_null_test.go**

Les valeurs absentes restent dans une exclusion ; comptage et liste sont comparés ; filtres société et tâche appliqués.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0291](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl_not_null_test.go#L13-L111).

<a id="05-a-a0032"></a>

**05-A-A0032 — db/asset_dsl_or_scope_test.go**

Deux lignes partagent le même marqueur ; une seule est dans le scope déclaré. Une disjonction nommant l’autre ne la fait pas apparaître. PostgreSQL de test ; aucune preuve dynamique de notre part.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0292](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_dsl_or_scope_test.go#L29-L89).

<a id="05-a-a0036"></a>

**05-A-A0036 — db/company_scope_test.go**

Attribution explicite préservée pendant reconstruction ; attribution automatique peut être retirée ; normalisation ICP/mot-clé, refus du type explicite incorrect.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0296](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/company_scope_test.go#L122-L245).

<a id="05-a-a0037"></a>

**05-A-A0037 — server/assets_scope_test.go**

Doublon de société normalisé renvoie conflit et garde scope ; suppression rafraîchit DTO de tâche ; classification d’erreurs HTTP et bornes.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0297](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assets_scope_test.go#L39-L193).

<a id="05-a-a0038"></a>

**05-A-A0038 — agent/insert_assets_test.go**

Insertion sous-domaine entraîne racine/IP et liens DNS ; plusieurs IP conservées ; service enrichi en technologies et associations domaine/IP. Cas sélectionnés.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0298](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/insert_assets_test.go#L48-L247).

<a id="05-a-a0039"></a>

**05-A-A0039 — enrich/coverage_test.go**

Oracles de helpers : extraction de titre/hôte et unicité. Les tests de workers d’enrichissement recensés ne sont pas qualifiés par ce seul appui.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0299](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/enrich/coverage_test.go#L23-L127).

### 12.3. DG-03 — Exploration et lignée

<a id="05-a-a0009"></a>

**05-A-A0009 — Oracle : baux actifs, expiration et legacy**

Live claim inchangé ; expired/legacy deviennent open ; token renouvelé.

Fixture / conditions : Fixtures PostgreSQL, deux stores et lectures du token/état. Les cas exigent un nouveau token après reprise et un heartbeat valide pour le titulaire actif.

Portée : Exécution non réalisée ; seuls les premiers cas sélectionnés ont été analysés.

Appuis : [05-A-P0139](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/intent_claim_test.go#L90-L159).

<a id="05-a-a0057"></a>

**05-A-A0057 — db/exploration_test.go**

Double claim échoue ; lignée de finding inclut antécédents, exclut but aval ; intent en pause hors frontier ; nettoyage et recherche par ID.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0317](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_test.go#L8-L297).

<a id="05-a-a0058"></a>

**05-A-A0058 — db/fact_only_intents_test.go**

Compte les intents terminaux produisant fait mais pas finding dans la fixture.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0318](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/fact_only_intents_test.go#L9-L141).

<a id="05-a-a0061"></a>

**05-A-A0061 — server/claim_heartbeat_test.go**

Renouvellement de claim et annulation de l’exécution devenue obsolète après prise de contrôle.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0321](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/claim_heartbeat_test.go#L16-L103).

<a id="05-a-a0066"></a>

**05-A-A0066 — server/worker_message_test.go**

Commande supprimée refusée, absence de work → conflit ; format des IDs de demande vérifié.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0326](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/worker_message_test.go#L15-L55).

<a id="05-a-a0125"></a>

**05-A-A0125 — server/planner_quiet_test.go**

Fixture manager avec tâche, but et intent : le mode quiet ne saute le tour que si le fingerprint des buts ouverts est inchangé et un travail actif existe. Changer le but ou épuiser le travail permet de planifier. Le mode est actif par défaut ; le changement de configuration affecte le live et la DB, puis peut être annulé.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Test statique nécessitant PostgreSQL ; ne qualifie pas tous les déclencheurs, les races ni le fournisseur. Fichier de tests lu dans son intégralité ; non exécuté.

Appuis : [05-A-P0399](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/planner_quiet_test.go#L1-L129).

<a id="05-a-a0132"></a>

**05-A-A0132 — Fencing des anciens tokens**

Avant et après reclaim, l’ancien token ne peut heartbeat ni settle ; état/token/motif restent intacts. Le nouveau token règle puis un deuxième règlement échoue.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Oracle de store, non preuve de fencing des effets externes ou de tous les outils.

Appuis : [05-A-P0499](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/intent_claim_test.go#L185-L233).

<a id="05-a-a0133"></a>

**05-A-A0133 — Conflit d’état et reprise paused**

Le règlement blocked conserve le motif et libère le token ; un passage non fenced vers paused rend un settle invalide avec conflit d’état. La reprise depuis paused émet un nouveau token, et une seconde prise échoue.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Ne garantit pas toutes les transitions autorisées par les setters génériques.

Appuis : [05-A-P0500](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/intent_claim_test.go#L234-L289).

<a id="05-a-a0134"></a>

**05-A-A0134 — Course heartbeat/reset**

Le test met en compétition heartbeat et reset dans quarante itérations concurrentes ; l’oracle n’admet que les deux issues cohérentes selon le gagnant.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Ne requiert pas que chaque issue soit observée ; pas de mesure dynamique dans cette étude.

Appuis : [05-A-P0501](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/intent_claim_test.go#L290-L339).

### 12.4. DG-04 — Tâches, scopes et backlog

<a id="05-a-a0001"></a>

**05-A-A0001 — Héritage terminal et filtrage activité**

L’oracle exige que les lectures page, list, trace, recherche et détail ne retournent que texte/résultat pour un intent terminal ; après réouverture, aucune activité héritée ne doit sortir.

Fixture / conditions : Fixture PostgreSQL ; possibilité de skip si indisponible.

Portée : Oracle lu, non exécuté ; les autres chemins HTTP ne sont pas prouvés.

Appuis : [05-A-P0070](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources_test.go).

<a id="05-a-a0002"></a>

**05-A-A0002 — Sources non transitives**

L’oracle vérifie une seule source directe, frontier strictement locale, refus du claim d’un intent source, et exclusion d’un intent source vivant des lectures directes étudiées.

Fixture / conditions : Seules les assertions visibles au début du test sont créditées.

Portée : Fin du test non qualifiée ; pas de crédit d’exécution.

Appuis : [05-A-P0071](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources_test.go).

<a id="05-a-a0010"></a>

**05-A-A0010 — Oracle : scope manuel atomique et detach non destructif**

Réitération sans doublons ; état inchangé en erreur ; global=1, anchors=1, links=0 après detach.

Fixture / conditions : Les fixtures testent les compteurs, la provenance manual, la normalisation des valeurs et les nombres de lignes.

Portée : Lecture ciblée des assertions, pas de test exécuté.

Appuis : [05-A-P0140](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_assets_test.go#L10-L149).

<a id="05-a-a0027"></a>

**05-A-A0027 — DTO hérités : restitution explicite de la provenance**

Les assertions sur quatre DTO préservent les attributs de provenance héritée ; les états non terminaux et terminaux sont différenciés par la fixture de sélection.

Fixture / conditions : Les assertions portent sur les conversions et le prédicat testés, pas sur l’intégralité des accès.

Portée : Un DTO correctement étiqueté n’établit pas à lui seul l’autorité de modification.

Appuis : [05-A-P0225](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/inheritance_dto_test.go#L11-L47), [05-A-P0226](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/inheritance_dto_test.go#L51-L59).

<a id="05-a-a0033"></a>

**05-A-A0033 — db/asset_intercept_match_test.go**

Blocage prioritaire, refus liste positive non satisfaite avec raison, liste vide non restrictive ; candidats extraits des URL.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0293](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/asset_intercept_match_test.go#L58-L131).

<a id="05-a-a0034"></a>

**05-A-A0034 — db/task_scope_company_expansion_test.go**

Société déclarée avec racine ; les scopes racine et sous-domaine de cette société ne sont pas expansion ; une racine hors société l’est. Fixture DB et nettoyage.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Ensemble des cas et assertions du fichier lu ; dépendances et exécution non qualifiées.

Appuis : [05-A-P0294](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope_company_expansion_test.go#L11-L56).

<a id="05-a-a0051"></a>

**05-A-A0051 — db/task_context_lock_test.go**

Retrait d’un profil actif sélectionne successeur, références agent/conversation sont nettoyées ; frontière de configuration runtime.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0311](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_context_lock_test.go#L10-L222).

<a id="05-a-a0052"></a>

**05-A-A0052 — db/task_context_lock_test.go**

Création de conversation atomique ; mutation tardive de référence impose reprise sous verrou. Tests de concurrence, pas d’exclusion générale de deadlock.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0312](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_context_lock_test.go#L325-L535).

<a id="05-a-a0053"></a>

**05-A-A0053 — db/task_context_unit_test.go**

Troncature à 1000 octets sans UTF-8 invalide, réparation entrée invalide.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0313](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_context_unit_test.go#L9-L28).

<a id="05-a-a0055"></a>

**05-A-A0055 — db/tasks_test.go**

Pause et queue persistées ; protection hôte partagé à suppression ; sources directes et refus d’une révision obsolète du contexte.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0315](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks_test.go#L11-L469).

<a id="05-a-a0056"></a>

**05-A-A0056 — db/tasks_test.go**

Sources dupliquées refusées ; édition de chaîne terminale autorisée ; scopes/actifs de sociétés et IDs normalisés ; liste ordonnée.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0316](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks_test.go#L470-L719).

<a id="05-a-a0062"></a>

**05-A-A0062 — server/task_admission_test.go**

Admission stale ne remplace pas statut terminal ; bootstrap conservé, intent en file non réclamé, revival timeout réinitialise run, reprise en queue à la fin FIFO.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0322](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_admission_test.go#L87-L350).

<a id="05-a-a0063"></a>

**05-A-A0063 — server/task_admission_test.go**

Tâche indisponible attend l’appel actif avant libération de place ; résolution des profils différencie agent et chaîne de tâche.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0323](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_admission_test.go#L398-L642).

<a id="05-a-a0105"></a>

**05-A-A0105 — server/task_scope_description_test.go**

Description historique par défaut remplacée, idempotence au second passage.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0365](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_scope_description_test.go#L16-L96).

<a id="05-a-a0116"></a>

**05-A-A0116 — server/goal_gate_test.go**

Table d’entrées valide/erreur ; ne teste pas la satisfaisabilité du but.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0376](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goal_gate_test.go#L8-L38).

### 12.5. DG-05 — Faits, capacités, hypothèses et buts

<a id="05-a-a0003"></a>

**05-A-A0003 — Alias des actifs de facts**

Les deux alias produisent les mêmes ancrages triés ; les listes dupliquées et chaînes numériques valides sont admises, les ensembles discordants ou IDs invalides refusés sans incrémenter les writes. Le schéma publié ne contient que facts au sommet.

Fixture / conditions : Assertions des cas visibles ; fixtures de deux actifs existants.

Portée : La fin du test batch n’a pas été intégralement lue ; aucun test lancé.

Appuis : [05-A-P0072](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_assets_test.go).

<a id="05-a-a0004"></a>

**05-A-A0004 — Résultat structuré du décomposeur**

Deux réponses en texte libre entraînent l’erreur contractuelle, exactement deux appels et zéro goal persisté. Si la relance produit un vrai appel structuré, la fixture attend un goal persisté et trois tours provider incluant la réponse finale après l’outil.

Fixture / conditions : Les assertions distinguent retry de tours post-outil.

Portée : Provider simulé ; aucun modèle ni test réellement exécuté.

Appuis : [05-A-P0073](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/goals_contract_test.go).

<a id="05-a-a0012"></a>

**05-A-A0012 — Oracle : capacité non vérifiée et mode shadow**

Non vérifié refusé par proof gate ; référence présente vérifiée par le contrat ; shadow accepte.

Fixture / conditions : Les tests comparent les résultats de record_capability et prove_goal, puis le contenu de l’overview.

Portée : Ne prouve pas la vérité d’une référence ; exécution non réalisée.

Appuis : [05-A-P0142](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability_ledger_test.go#L15-L106).

<a id="05-a-a0013"></a>

**05-A-A0013 — Oracle : frontière du contrôle de découverte**

Les opérations ordinaires ne sont pas bloquées ; les déclarations soumises au garde insuffisantes sont refusées.

Fixture / conditions : Les assertions visibles exigent le succès des opérations ordinaires et une erreur mentionnant discovery_artifact pour une déclaration insuffisante.

Portée : Le test ne mesure pas l’exhaustivité d’une découverte réelle ; aucune exécution.

Appuis : [05-A-P0143](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/discovery_gate_test.go#L55-L84).

<a id="05-a-a0014"></a>

**05-A-A0014 — Oracle : réouverture de buts et conservation historique**

La réouverture conserve l’arête, incrémente content_version et change l’état attendu.

Fixture / conditions : Fixture crée finding, but et lien proves puis le met, change le statut par le chemin avec notification et relit état/version.

Portée : Lecture ciblée des assertions ; les variantes multiples ne sont pas toutes qualifiées ici.

Appuis : [05-A-P0144](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/goal_reopen_test.go#L8-L101).

<a id="05-a-a0017"></a>

**05-A-A0017 — Oracle : source et provenance dans les projections**

Source/origine conservées quand présentes, absentes quand non renseignées.

Fixture / conditions : Les assertions inspectent les maps compactes et le texte transmis au compactor. Les labels sont des données de provenance, non un verdict de véracité.

Portée : Ne démontre pas la fidélité sémantique du résumé généré par un modèle ; pas d’exécution.

Appuis : [05-A-P0147](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_provenance_test.go#L16-L74).

<a id="05-a-a0040"></a>

**05-A-A0040 — agent/fact_capture_scope_test.go**

Un fait hérité reste lisible mais ne clôt pas le but local ; provenance manquante et prose assistant non recevables ; résumé incompatible avec citation opérateur maintient but ouvert.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0300](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_capture_scope_test.go#L152-L316).

<a id="05-a-a0041"></a>

**05-A-A0041 — agent/fact_only_block_test.go**

Le rappel fact-only est conditionné à un résultat non vide, et utilise le nonce de l’enveloppe du tour.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0301](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_only_block_test.go#L11-L40).

<a id="05-a-a0042"></a>

**05-A-A0042 — agent/fact_input_test.go**

Invalides ne produisent pas d’écriture, schéma facts-only, champs stricts, compatibilité chaînes numériques, regex ancrées ; copie de champs au niveau racine rejetée sans écriture.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0302](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input_test.go#L15-L316).

<a id="05-a-a0043"></a>

**05-A-A0043 — agent/fact_input_test.go**

Sans ID explicite, le contexte de l’intent actif fournit le lien de production attendu.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0303](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_input_test.go#L365-L422).

<a id="05-a-a0044"></a>

**05-A-A0044 — agent/hypothesis_ledger_test.go**

Création ouverte puis clôture avec raison, restitution dans overview ; variantes de même hypothèse rejetées ; réouverture motivée accompagnée d’élément nouveau. L’oracle ne vérifie pas la vérité de l’élément invoqué.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Ensemble des cas et assertions du fichier lu ; dépendances et exécution non qualifiées.

Appuis : [05-A-P0304](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/hypothesis_ledger_test.go#L10-L75).

<a id="05-a-a0045"></a>

**05-A-A0045 — agent/record_fact_shapes_test.go**

Table de cas de formes d’entrée : refus nommé et aucune écriture, ou écritures comptées pour les items acceptés.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0305](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/record_fact_shapes_test.go#L20-L129).

<a id="05-a-a0050"></a>

**05-A-A0050 — agent/discovery_gate_extra_test.go**

Un résultat d’échantillonnage insuffisant ne constitue pas un résultat recevable ; la couverture d’un hôte n’est pas transférée automatiquement à un autre.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0310](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/discovery_gate_extra_test.go#L11-L91).

<a id="05-a-a0106"></a>

**05-A-A0106 — agent/gate_constant_extra_test.go**

Sortie ambiguë sans contrat de résultat n’est pas interprétée comme observation HTTP ; statut transitoire distingué.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0366](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/gate_constant_extra_test.go#L9-L67).

<a id="05-a-a0107"></a>

**05-A-A0107 — agent/gate_constant_test.go**

Une observation unique ne doit pas produire le fait spécialisé de répétition.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0367](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/gate_constant_test.go#L11-L129).

<a id="05-a-a0113"></a>

**05-A-A0113 — server/fact_input_released_test.go**

Hash des descriptions de version historique, remplacement et drapeau.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0373](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/fact_input_released_test.go#L28-L118).

<a id="05-a-a0114"></a>

**05-A-A0114 — server/fact_input_schema_test.go**

Schéma facts-only ; defaults reconnus ; échec simulé garde ancienne définition et permet retry au démarrage.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0374](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/fact_input_schema_test.go#L14-L327).

<a id="05-a-a0115"></a>

**05-A-A0115 — server/fact_source_schema_test.go**

Réparation runtime expose source avant migration ; second passage stable.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0375](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/fact_source_schema_test.go#L17-L120).

<a id="05-a-a0117"></a>

**05-A-A0117 — server/goals_test.go**

Tâche nil rejetée ; deux réponses non structurées conduisent à échec ; fournisseur absent active fallback racine/but.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0377](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/goals_test.go#L15-L208).

<a id="05-a-a0118"></a>

**05-A-A0118 — server/record_fact_rawinput_test.go**

Wrapper préserve raw-input ; entrée mal formée reçoit erreur du handler, non du SDK.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0378](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/record_fact_rawinput_test.go#L28-L120).

<a id="05-c-a0001"></a>

**05-C-A0001 — Réouverture par invalidation**

La fixture installe directement les liens et états ; les cas lus exigent la réouverture pour les statuts invalidants, le maintien en présence d’une alternative, la conservation de proves, l’absence d’invalidation pour risk accepted/fixed et la cohérence transactionnelle du changement lors des cas testés.

Fixture / conditions : Fixture telle qu’écrite dans le test.

Portée : Ne valide pas la qualité de l’alternative par le contrôle prove_goal initial ; fixture PostgreSQL, non exécutée.

Appuis : [05-C-P0020](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/goal_reopen_test.go#L1-L240).

<a id="05-c-a0002"></a>

**05-C-A0002 — Capacité vérifiée, refus et modes**

Le test exige verified=false sans référence et le refus de cette capacité par prove_goal ; une référence à un fact, même de source target_response dans la fixture, produit verified=true. Les cas de garde démontrent le comportement attendu shadow/strict pour les entrées exercées.

Fixture / conditions : Fixture telle qu’écrite dans le test.

Portée : Pas de validation de la véracité de la capacité référencée ni de preuve universelle de son admission ; non exécuté.

Appuis : [05-C-P0021](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/capability_ledger_test.go#L15-L167).

### 12.6. DG-06 — Couverture et populations

<a id="05-a-a0005"></a>

**05-A-A0005 — Gaps et complétude**

L’oracle exige un gap unrecorded pour classe obligatoire absente, follow-up, evidence ou reason manquante selon outcome ; une entrée avec preuve textuelle peut retirer le gap. L’état budget prévaut, done après deadline reste timeout et seul complete vaut true avec caveat toujours non vide.

Fixture / conditions : Cas tabulaires statiques, classe insensible à la casse.

Portée : Ne prouve pas la vérité de l’evidence ni l’intégration réelle du ledger.

Appuis : [05-A-P0074](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger_test.go).

<a id="05-a-a0011"></a>

**05-A-A0011 — Oracle : projection topologique et connecteurs**

Unicité, comptes et identité des connecteurs attendues.

Fixture / conditions : Les valeurs sont calculées à partir des fixtures du test ; le statut des connecteurs n’est pas celui des actifs cibles.

Portée : Lecture d’assertions uniquement ; pas de benchmark ni mesure dynamique.

Appuis : [05-A-P0141](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_graph_large_test.go#L87-L150).

<a id="05-a-a0035"></a>

**05-A-A0035 — db/task_scope_test.go**

Flag couverture : tâche absente ou ID non lié, valeur par défaut active ; erreur DB conserve true mais expose l’erreur.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0295](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_scope_test.go#L5-L39).

<a id="05-a-a0047"></a>

**05-A-A0047 — agent/coverage_flag_test.go**

Off lisible est respecté ; erreur de lecture du flag conserve la politique par défaut active.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0307](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_flag_test.go#L17-L114).

<a id="05-a-a0048"></a>

**05-A-A0048 — agent/auto_scope_hygiene_test.go**

Le libellé de scope n’affirme pas une frontière d’autorisation ; fixture auto-scope et projection coverage examinées, sans assimiler auto-scope et cible autorisée.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0308](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/auto_scope_hygiene_test.go#L15-L107).

<a id="05-a-a0049"></a>

**05-A-A0049 — agent/coverage_ledger_test.go**

Off empêche écriture ; rendu, injection et wrapup plafonné à 25 gaps ; seed conserve configuration existante, écriture et ligne de progression planner.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0309](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coverage_ledger_test.go#L21-L201).

### 12.7. DG-07 — Constats, preuves et Traffic

<a id="05-a-a0006"></a>

**05-A-A0006 — Version et conservation de preuve**

Les assertions demandent trois bindings version 1, aucun changement de version/note lors d’un doublon, réutilisation d’un snapshot entre findings, conservation des corps après suppression des captures d’origine et refus de l’édition/rapport sur version périmée. L’écriture historique du rapport doit marquer sa version -1.

Fixture / conditions : Cas vérifiés par le code de test visible, sous fixtures.

Portée : Fin du scénario GC non qualifiée ; aucune exécution ni preuve de durabilité effective.

Appuis : [05-A-P0075](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go).

<a id="05-a-a0007"></a>

**05-A-A0007 — Erreurs atomiques de finding**

Pour chaque erreur provoquée, le test attend un échec et zéro finding et nœud finding persistés ; il prévoit ensuite un enregistrement de capture ancienne et de finding sans Traffic.

Fixture / conditions : Assertions DB et fixtures locales dans le test.

Portée : Ne vérifie pas zéro fichier orphelin et n’a pas été exécuté.

Appuis : [05-A-P0076](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go).

<a id="05-a-a0020"></a>

**05-A-A0020 — Fingerprint : stabilité et absence de clé suffisante**

Les assertions exigent une clé stable pour des entrées équivalentes, distincte si endpoint, paramètre ou classe diffèrent ; sans endpoint ou actif admissible, la clé est absente.

Fixture / conditions : Variations explicites d’une fixture, lecture statique.

Portée : La couverture d’autres équivalences sémantiques et collisions n’est pas établie.

Appuis : [05-A-P0218](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_fingerprint_test.go#L14-L61).

<a id="05-a-a0021"></a>

**05-A-A0021 — Déduplication : absence de second triage dans le chemin reconnu**

La fixture attend la suppression du doublon avant une seconde invocation du triage LLM lorsque la clé déterministe concorde.

Fixture / conditions : Fingerprint disponible ; dépendances substituées dans la fixture.

Portée : Ne démontre pas une exclusion mutuelle des enregistrements concurrents.

Appuis : [05-A-P0219](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_fingerprint_test.go#L75-L123).

<a id="05-a-a0067"></a>

**05-A-A0067 — agent/finding_dedup_seed_test.go**

Le prompt de pré-rapport contient contrôle de doublon ; preuve de texte de guidage et non de déduplication runtime.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0327](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_dedup_seed_test.go#L9-L28).

<a id="05-a-a0068"></a>

**05-A-A0068 — agent/finding_hint_degrade_test.go**

Hint non valide ne détruit pas les refs explicites ; absent/zéro sans refs reste enregistrable ; hint périmé produit une explication sans références inventées.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0328](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_hint_degrade_test.go#L65-L222).

<a id="05-a-a0069"></a>

**05-A-A0069 — agent/finding_reasoning_test.go**

Champs de raisonnement optionnels dans schéma et conservés dans le store.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0329](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_reasoning_test.go#L14-L74).

<a id="05-a-a0070"></a>

**05-A-A0070 — agent/finding_recorder_test.go**

Traffic optionnel absent/vide/null : finding non HTTP et preuve textuelle conservés, notification après succès. Recorder simulé en échec : aucun compteur ni notification ; fallback sans références expose les deux IDs, références sans store refusées sans trigger reporter.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Ensemble des cas et assertions du fichier lu ; dépendances et exécution non qualifiées.

Appuis : [05-A-P0330](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_recorder_test.go#L21-L115).

<a id="05-a-a0071"></a>

**05-A-A0071 — agent/finding_workflow_test.go**

Binding off retire guidance et outils ciblés ; note explicite ; hook capture appelé une fois pour montage, descriptions adaptées.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0331](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_workflow_test.go#L12-L147).

<a id="05-a-a0072"></a>

**05-A-A0072 — db/finding_quality_test.go**

Identité finding et statut distincts de POE/vérification.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0332](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_quality_test.go#L10-L110).

<a id="05-a-a0073"></a>

**05-A-A0073 — db/finding_reasoning_test.go**

Aller-retour des champs de raisonnement.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0333](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_reasoning_test.go#L10-L70).

<a id="05-a-a0074"></a>

**05-A-A0074 — db/finding_retests_test.go**

Déduplication concurrente des retests actifs, snapshot conservé, cascade à suppression ; transitions sélectionnées.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0334](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests_test.go#L30-L165).

<a id="05-a-a0075"></a>

**05-A-A0075 — db/finding_retests_test.go**

Verdict préparé ne modifie pas triage avant achèvement.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0335](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests_test.go#L192-L243).

<a id="05-a-a0076"></a>

**05-A-A0076 — db/finding_retests_verification_test.go**

Fixture démarre, prépare puis termine retest. Reproduced/fixed achevés vérifient ; fixed modifie aussi triage ; inconclusive conserve vérification antérieure ; failed/stopped même avec verdict préparé ne modifient pas qualité ; upgrade depuis blocked/not_assessed.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Ensemble des cas et assertions du fichier lu ; dépendances et exécution non qualifiées.

Appuis : [05-A-P0336](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests_verification_test.go#L8-L108).

<a id="05-a-a0077"></a>

**05-A-A0077 — db/finding_traffic_archive_test.go**

Namespace de verrou preuve distinct ; fixture archive versions 1/2 retire tables et champs modernes ; restore donne versions 0, aucune liaison (pas de preuve reconstruite).

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Ensemble des cas et assertions du fichier lu ; dépendances et exécution non qualifiées.

Appuis : [05-A-P0337](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic_archive_test.go#L9-L92).

<a id="05-a-a0078"></a>

**05-A-A0078 — db/evidence_rewrite_flag_test.go**

ID snapshot ne varie pas avec l’annotation rewrite ; défaut historique false/vide, annotation moderne round-trip.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0338](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/evidence_rewrite_flag_test.go#L17-L240).

<a id="05-a-a0079"></a>

**05-A-A0079 — db/evidence_secrets_test.go**

Métadonnées claires selon contrat ; scellement idempotent, clé incorrecte échoue, archive conserve scellement et import incorrect refusé.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0339](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/evidence_secrets_test.go#L92-L246).

<a id="05-a-a0080"></a>

**05-A-A0080 — server/finding_traffic_test.go**

Upgrade préserve personnalisation ; summary borné ; export binaire inchangé.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0340](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic_test.go#L86-L259).

<a id="05-a-a0081"></a>

**05-A-A0081 — server/finding_traffic_test.go**

Archive v3 : échec/retry et corps identique ; finding en échec avance watermark ; report porte version lue.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0341](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic_test.go#L260-L489).

<a id="05-a-a0082"></a>

**05-A-A0082 — server/finding_verification_test.go**

Fixture : sans binding même niveau 4 non vérifié, citation absente/insuffisante non vérifiée, citation normalisée valide niveau 3 vérifiée ; legacy POE0 ; corps illisible not_assessed avec rapport sauvegardé ; POE hors plage refusé avant rapport. Qualification de preuve automatisée, non validation sémantique complète.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0342](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_verification_test.go#L75-L163).

<a id="05-a-a0083"></a>

**05-A-A0083 — server/finding_verification_decode_test.go**

Gzip/deflate et limite après décodage ; entrée tronquée, encodage inconnu/multiple refusés ; identité sans header conservée ; binaire distingué du texte.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0343](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_verification_decode_test.go#L61-L224).

<a id="05-a-a0084"></a>

**05-A-A0084 — server/finding_workflow_test.go**

Flag off par défaut, persistance, duplication sans changement de preuve ; upgrade préserve custom ; reporter utilise version post-binding.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0344](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_workflow_test.go#L40-L332).

<a id="05-a-a0085"></a>

**05-A-A0085 — server/finding_retests_test.go**

État actif, mock reçoit snapshot et doublon est distingué ; interruption/absence de verdict, configuration et absence de trigger automatique.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0345](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_retests_test.go#L105-L333).

<a id="05-a-a0086"></a>

**05-A-A0086 — server/findings_groups_test.go**

Groupement et pagination ; relance finding revive tâche et réutilise activité audit persistée lors de diffusion.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0346](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/findings_groups_test.go#L39-L255).

<a id="05-a-a0087"></a>

**05-A-A0087 — server/finding_reasoning_test.go**

Champs vides omis ; report_state none et compatibilité schéma.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0347](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_reasoning_test.go#L14-L106).

<a id="05-a-a0088"></a>

**05-A-A0088 — db/findings_test.go**

Stages valides distincts du triage ; suppression du finding et nœud ; mutation de triage ne change pas état de nœud ; stage n’écrit pas événement de triage.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0348](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings_test.go#L16-L260).

<a id="05-a-a0089"></a>

**05-A-A0089 — db/findings_test.go**

Pagination/severity, tie-break ID à timestamp égal, état terminal prioritaire sur queue dans groupement.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0349](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings_test.go#L261-L610).

<a id="05-a-a0090"></a>

**05-A-A0090 — db/findings_test.go**

Relances produisent des intents distincts et audit atomique ; metadata invalide rollback.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0350](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/findings_test.go#L611-L721).

<a id="05-a-a0091"></a>

**05-A-A0091 — db/finding_severity_case_test.go**

Sévérité canonique et notification respectant filtre de sévérité.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0351](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_severity_case_test.go#L13-L54).

<a id="05-a-a0092"></a>

**05-A-A0092 — server/bulk_finding_status_test.go**

Statuts invalides refusés, IDs normalisés, report-state distinct.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0352](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/bulk_finding_status_test.go#L12-L69).

<a id="05-a-a0093"></a>

**05-A-A0093 — traffic/evidence_search_test.go**

Correspondance recherchée dans réponse, non requête ni hors intervalle.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0353](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/evidence_search_test.go#L11-L37).

<a id="05-a-a0123"></a>

**05-A-A0123 — agent/finding_quality_seed_test.go**

Les seeds worker/pentest contiennent les marqueurs de preuve, mesure et dénominateur ; le reporter doit distinguer assertion et mesure.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Oracle de présence de texte, pas preuve du comportement du modèle. Fichier de tests lu dans son intégralité ; non exécuté.

Appuis : [05-A-P0397](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_quality_seed_test.go#L1-L36).

<a id="05-a-a0124"></a>

**05-A-A0124 — agent/finding_recorder_source_test.go**

L’AST de finding_recorder.go est analysé et une déclaration obsolète est interdite.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Oracle statique de structure ; aucune garantie de comportement de la capture. Fichier de tests lu dans son intégralité ; non exécuté.

Appuis : [05-A-P0398](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/finding_recorder_source_test.go#L1-L27).

<a id="05-a-a0135"></a>

**05-A-A0135 — Échecs du record de preuve et compatibilité**

Référence absente, corps absent, disque défaillant et erreur DB n’autorisent aucun nœud/finding partiellement créé. Les cas legacy et sans Traffic sont également vérifiés.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Les tests n’établissent pas l’absence de fichiers orphelins ni les garanties après crash physique.

Appuis : [05-A-P0502](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go#L178-L230).

<a id="05-a-a0136"></a>

**05-A-A0136 — Bindings concurrents et suppression de la capture**

Huit binds du même échange doivent aboutir à un binding unique avec version 1. Une course avec la suppression du Traffic est suivie d’une lecture du binding déjà existant.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Les erreurs de la seconde course ne sont pas contrôlées dans la branche de test ; l’oracle porte sur la conservation de la preuve existante, pas le succès atomique de toutes les nouvelles opérations.

Appuis : [05-A-P0503](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go#L231-L279).

<a id="05-a-a0137"></a>

**05-A-A0137 — GC, grâce, restauration active et métadonnée altérée**

Le test garde le blob à 23h, le collecte à 25h, maintient un verrou d’installation durant une tentative GC courte et vérifie le refus d’un snapshot dont l’URL a été modifiée.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Pas de simulation de panne physique ; l’annotation rewrite est exclue du hash et n’est pas testée comme métadonnée d’identité.

Appuis : [05-A-P0504](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go#L280-L345).

<a id="05-c-a0003"></a>

**05-C-A0003 — Retest et promotion conditionnelle de vérification**

Les cas lus vérifient les effets de verdicts completed, les promotions depuis certains états, les préservations de statut ou niveau dans les branches concernées et l’absence d’effet correspondant pour des runs non complétés.

Fixture / conditions : Fixture telle qu’écrite dans le test.

Portée : Fixture de test statique ; ne valide ni une reproduction réelle ni les effets des autres chemins.

Appuis : [05-C-P0022](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_retests_verification_test.go#L1-L108).

### 12.8. DG-08 — Briefs, digests et projections

<a id="05-a-a0008"></a>

**05-A-A0008 — Maintien chaud et froid**

Une branche vivante conserve ses ancêtres chauds mais pas une feuille morte distincte ; lorsque tous les intents sont terminaux, les quatre objets refroidis depuis suffisamment longtemps forment un seul bloc.

Fixture / conditions : Fixtures en mémoire et seuils par défaut.

Portée : Ne démontre pas la qualité du texte généré ni les courses avec PostgreSQL.

Appuis : [05-A-P0077](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph_test.go).

<a id="05-a-a0046"></a>

**05-A-A0046 — agent/task_brief_test.go**

Fixture 7 faits, un finding, but, intent actif et lease ; brief plafonné à 5 faits, porte holder et lease, outil enregistré worker. Contrôle de conflit de travail et distinction paramètre structuré/prose ; mock de provider vérifie présence du brief dans le lancement worker. Ne prouve pas l’efficacité réelle du prompt.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Ensemble des cas et assertions du fichier lu ; dépendances et exécution non qualifiées.

Appuis : [05-A-P0306](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/task_brief_test.go#L18-L207).

<a id="05-a-a0059"></a>

**05-A-A0059 — db/exploration_tokens_test.go**

Usage par session main, plan, intent local ; regroupement worker distinct, pas d’inclusion implicite des sources.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0319](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_tokens_test.go#L8-L131).

<a id="05-a-a0104"></a>

**05-A-A0104 — server/task_outcome_test.go**

Agrégat issues : catégories findings, tokens uniquement activités result, comptage outils.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0364](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_outcome_test.go#L14-L123).

<a id="05-a-a0119"></a>

**05-A-A0119 — server/report_asset_counts_test.go**

Rapport compte seulement actifs de la tâche ; pas l’ensemble de la bibliothèque.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0379](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/report_asset_counts_test.go#L18-L76).

<a id="05-a-a0121"></a>

**05-A-A0121 — web/src/lib/activity-merge.test.mjs**

Fusion de pages chevauchantes et retardées par seq, rejouer n’ajoute pas de doublon ni tokens ; tableaux immuables non modifiés. Oracles Node statiques, non exécutés.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Ensemble des cas et assertions du fichier lu ; dépendances et exécution non qualifiées.

Appuis : [05-A-P0381](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/lib/activity-merge.test.mjs#L1-L55).

<a id="05-a-a0128"></a>

**05-A-A0128 — Hot/cold : branche vivante et feuille morte**

Le test construit une chaîne avec une branche running : les ancêtres et l’intent vivant sont chauds, la feuille fact de l’autre branche est froide.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Oracle pur sur une topologie ; pas de concurrence SQL.

Appuis : [05-A-P0495](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph_test.go#L20-L40).

<a id="05-a-a0129"></a>

**05-A-A0129 — Hot/cold : toute chaîne réglée et délai**

Les quatre nœuds d’une chaîne réglée deviennent un bloc lorsque leurs stamps satisfont R ; le test suivant distingue deux rounds de six rounds.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Ne couvre pas les réactivations entre deux échantillonnages.

Appuis : [05-A-P0496](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph_test.go#L41-L84).

<a id="05-a-a0130"></a>

**05-A-A0130 — Groupement des singletons par parent commun**

Quatre feuilles sous un hub exhausted mais chaud par un descendant sont groupées ; le hub est ancre unique et ne fait pas partie des membres.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Le test voisin de singleton 124–137 met le parent running : sa feuille est chaude ; il vérifie zéro bloc mais ne démontre pas à lui seul le rejet d’un singleton froid réellement éligible.

Appuis : [05-A-P0497](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph_test.go#L85-L137).

<a id="05-a-a0131"></a>

**05-A-A0131 — Signature et stamps**

La signature est reproduite pour les mêmes listes ordonnées ; changement de version d’un membre ou d’une ancre modifie le hash. Les stamps sont ajoutés au premier froid, conservés, puis effacés à la réactivation.

Fixture / conditions : Test et assertions lus statiquement au pin.

Portée : Le test de signature ne permute pas les listes malgré son commentaire ; il ne garantit pas l’indépendance d’ordre ni l’invalidation sur changement d’arête.

Appuis : [05-A-P0498](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph_test.go#L138-L177).

### 12.9. DG-09 — Persistance, concurrence, archive et restauration

<a id="05-a-a0015"></a>

**05-A-A0015 — Oracle : restauration et déduplication des URL historiques**

Une seule ligne par clé naturelle ; mapping vers l’actif existant et rattachements conservés.

Fixture / conditions : Fixtures de restauration vérifiant les lignes, les identités et la conservation des champs attendus.

Portée : Le test porte sur les assets, pas sur l’intégralité de la restauration de graphe ; aucune exécution.

Appuis : [05-A-P0145](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore_url_test.go#L87-L234).

<a id="05-a-a0016"></a>

**05-A-A0016 — Oracle : migration et digests affectés**

Seul le digest affecté est retiré ; les covers du digest courant subsistent.

Fixture / conditions : Fixture avec provenance ancienne et actuelle, vérification des active digests et de leurs membres.

Portée : L’appel répété est visible mais la totalité des assertions de la fixture n’a pas été relue ; aucune exécution.

Appuis : [05-A-P0146](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/fact_capture_migration_test.go#L55-L120).

<a id="05-a-a0022"></a>

**05-A-A0022 — Sérialisation d’archive : nombre et contenu des enregistrements**

Le test compare le nombre de lignes exportées et le contenu du document produit, dont un enregistrement volumineux.

Fixture / conditions : Fixture SQL de l’archive ; comparaison statique des assertions.

Portée : Ne valide pas la résilience aux pannes du stockage.

Appuis : [05-A-P0220](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_test.go#L40-L70).

<a id="05-a-a0023"></a>

**05-A-A0023 — Cycle SQL archive/restauration et réparation de provenance**

Les assertions attendent une tâche archivée invisible dans les lectures hot, la suppression d’objets chauds ciblés, une restauration en pause, un avertissement pour une société manquante, la réparation de provenance et la supersession d’un digest, la conservation d’un enregistrement LLM volumineux et de l’état de quota, puis la consommation de l’archive.

Fixture / conditions : Scénario de test contrôlé ; comparaison des états et données effectivement assertés.

Portée : Ne prouve pas l’exhaustivité de l’inventaire sérialisé ni la restauration de tous les objets indirects.

Appuis : [05-A-P0221](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_test.go#L250-L364).

<a id="05-a-a0024"></a>

**05-A-A0024 — Traffic : export, suppression, réimport**

La fixture vérifie le nombre de captures exportées et restaurées après suppression des entrées ciblées.

Fixture / conditions : Identités et captures de la fixture ; magasin Traffic local au test.

Portée : Pas de garantie dynamique sur des captures arbitraires ou un échec inter-supports.

Appuis : [05-A-P0222](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/archive_test.go#L15-L61).

<a id="05-a-a0025"></a>

**05-A-A0025 — Traffic : annulation avant commit PostgreSQL**

Le test attend que la récupération d’un staging interrompu avant le commit PostgreSQL conserve les données visées.

Fixture / conditions : Fixture de journal et état de commit fourni au mécanisme de récupération.

Portée : La garantie n’est pas étendue à tous les points de panne.

Appuis : [05-A-P0223](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/archive_test.go#L80-L114).

<a id="05-a-a0026"></a>

**05-A-A0026 — Journal distant : sérialisation des métadonnées**

Le test compare la structure écrite et la structure relue du journal.

Fixture / conditions : Cas nominal d’écriture/lecture de métadonnées.

Portée : Ne valide ni upload distant ni panne pendant une écriture.

Appuis : [05-A-P0224](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_journal_test.go#L12-L25).

<a id="05-a-a0054"></a>

**05-A-A0054 — db/task_delete_concurrency_test.go**

Connexions DB distinctes : writer insère partage non commis, deleter attend, commit writer puis résolution exclut hôte partagé et préserve actif de l’autre tâche.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0314](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_delete_concurrency_test.go#L12-L80).

<a id="05-a-a0060"></a>

**05-A-A0060 — db/activity_outbox_test.go**

Rejeu une fois sans duplication ; ligne persistante conservée pendant tentatives puis abandonnée selon limite.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0320](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/activity_outbox_test.go#L20-L100).

<a id="05-a-a0064"></a>

**05-A-A0064 — server/task_delete_barrier_test.go**

Barrière empêche nouvelles opérations ; annulation préserve pause ; verrou lifecycle sérialise.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0324](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_delete_barrier_test.go#L19-L93).

<a id="05-a-a0065"></a>

**05-A-A0065 — server/task_delete_barrier_test.go**

Upload en cours de suppression refusé HTTP 409, pas de recréation de répertoire.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0325](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_delete_barrier_test.go#L330-L348).

<a id="05-a-a0094"></a>

**05-A-A0094 — traffic/reclaim_test.go**

SQLite hot : vacuum incrémental et reclamation, tombstones FTS, mode historique distinct, purge/conversion. Non garantie sur snapshots de preuve scellés.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0354](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/reclaim_test.go#L23-L259).

<a id="05-a-a0095"></a>

**05-A-A0095 — db/migrate_test.go**

Adoption conserve données ; ordre et application unique ; fail-closed, rollback migration en échec, refus migration insérée avant version appliquée.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0355](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrate_test.go#L221-L427).

<a id="05-a-a0096"></a>

**05-A-A0096 — db/llm_records_migrate_test.go**

Ancienne table acquiert champs bruts sans perdre valeur ; exécution répétée idempotente dans fixture.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0356](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/llm_records_migrate_test.go#L12-L69).

<a id="05-a-a0097"></a>

**05-A-A0097 — server/task_archive_package_test.go**

Round-trip de fichiers, exclusion symlink, rollback journal staging et restore ; ne prouve pas toutes les pannes.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0357](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package_test.go#L16-L228).

<a id="05-a-a0098"></a>

**05-A-A0098 — server/task_archive_panic_test.go**

Panic d’upload simulée : job failed, fichier source intact.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0358](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_panic_test.go#L26-L132).

<a id="05-a-a0099"></a>

**05-A-A0099 — server/task_archive_remote_test.go**

Configuration invalide et intégrité refusées ; cas de cycle archive distant.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0359](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_remote_test.go#L23-L258).

<a id="05-a-a0100"></a>

**05-A-A0100 — server/task_archive_remote_test.go**

Objet distant non commis retiré et journal nettoyé ; fixture de retry local.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0360](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_remote_test.go#L350-L420).

<a id="05-a-a0101"></a>

**05-A-A0101 — server/task_archive_special_unix_test.go**

Fichiers spéciaux Unix ignorés ; archivage et restauration attendus possibles, non généralisation à tous OS.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0361](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_special_unix_test.go#L17-L71).

<a id="05-a-a0102"></a>

**05-A-A0102 — server/task_archive_startup_test.go**

Credentials client archive capturés avant purge environnement enfant ; client reste utilisable après purge. Frontière de gestion de secrets.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0362](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_startup_test.go#L16-L176).

<a id="05-a-a0103"></a>

**05-A-A0103 — server/task_archives_test.go**

Oracle de réponse de mise en file d’archive ; pas de preuve de cycle complet par cet appui.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0363](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives_test.go#L16-L91).

<a id="05-a-a0122"></a>

**05-A-A0122 — agent/chat_session_id_test.go**

Table de cas de session valides et invalides ; un identifiant non sûr est refusé avant appel au fournisseur et la fixture de répertoire reste vide, sans création de chemin extérieur.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Contrôle d’identité et de frontière fichier, non garantie globale des chemins OS. Fichier de tests lu dans son intégralité ; non exécuté.

Appuis : [05-A-P0396](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/chat_session_id_test.go#L1-L80).

<a id="05-a-a0126"></a>

**05-A-A0126 — server/task_archive_interrupt_test.go**

Quatorze phases interrompues sont construites autour des journaux, de la compression, du transfert, du commit DB, de la restauration et de la suppression. Le scénario vérifie la présence et les octets du fichier source selon commit/restauration, l’état de l’objet distant, l’absence de fichiers temporaires, le marqueur de restauration et l’idempotence d’un second démarrage.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Fixtures PostgreSQL et stockage objet simulé ; helper de simulation non intégralement relu. Oracle statique non exécuté.

Appuis : [05-A-P0400](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_interrupt_test.go#L22-L232).

<a id="05-a-a0127"></a>

**05-A-A0127 — server/task_archive_interrupt_test.go**

Le test introduit une obstruction au rollback ou au nettoyage du fichier partiel. Journal et fichier partiel restent présents pour une reprise. La nouvelle tentative conserve la source et nettoie les restes, puis un second retry ne change rien.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Cas d’interruption simulés ; ne couvre pas toute panne système réelle, ni durabilité physique.

Appuis : [05-A-P0401](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_interrupt_test.go#L306-L404).

### 12.10. DG-10 — Interfaces, runtime et composants

<a id="05-a-a0108"></a>

**05-A-A0108 — agent/session_header_test.go**

En-tête session présent si clé et ID configurés, absent sinon.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0368](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/session_header_test.go#L30-L67).

<a id="05-a-a0109"></a>

**05-A-A0109 — agent/session_test.go**

Transcript absent démarre neuf et écrit records.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0369](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/session_test.go#L143-L158).

<a id="05-a-a0110"></a>

**05-A-A0110 — agent/session_test.go**

Identité session fournisseur alignée avec fichier de transcript.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0370](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/session_test.go#L256-L286).

<a id="05-a-a0111"></a>

**05-A-A0111 — agent/worker_cache_prefix_test.go**

Feature flag désactivé conserve bytes hérités ; activé déplace frontière de cache, fixture de montage.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0371](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/worker_cache_prefix_test.go#L57-L137).

<a id="05-a-a0112"></a>

**05-A-A0112 — agent/worker_intervention_test.go**

ID de session stable par exploration/worker/intent et détection de marqueur dans tour utilisateur.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0372](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/worker_intervention_test.go#L9-L29).

<a id="05-a-a0120"></a>

**05-A-A0120 — server/target_gate_scope_test.go**

Contexte de garde présent pour catégories d’agents sélectionnées ; tour final sans attente ; seam de contrôle sans écriture DB. Frontière 09.

Fixture / conditions : Oracle de test lu statiquement au pin.

Portée : Lecture ciblée des assertions et passages indiqués ; la totalité des cas et fixtures de ce fichier n’est pas certifiée ; non exécuté.

Appuis : [05-A-P0380](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/target_gate_scope_test.go#L316-L458).

### 12.11. DG-11 — Limites, arbitrages et propositions

### 12.12. Oracles B et D retenus dans la consolidation

Les assertions ci-dessous sont des lectures statiques de fixtures. Aucune exécution n’est revendiquée. Un oracle B peut recouper un oracle A ; leurs unités et qualifications natives restent séparées.

**05-B-A-OA-01 — Déduplication sous-domaine.** La seconde écriture de la même clé de sous-domaine doit rendre l’ID de la première.

Conditions : Deux upserts de la même clé. Test d’intégration DB, oracle statique. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-01-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/assets_test.go#L223-L241).

**05-B-A-OA-02 — Attribution reproductible.** Le résolveur unitaire et le recalcul d’attribution doivent choisir le plus petit ID de société à correspondances égales, y compris si l’ordre d’ajout de règles est inversé.

Conditions : Deux sociétés, règles concurrentes de domaine, réseau et ICP. Ne couvre pas toutes les courses d’écriture. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-02-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/company_scope_consistency_test.go#L92-L175).

**05-B-A-OA-03 — Fencing de claim.** Les tentatives de heartbeat et de clôture avec le jeton repris renvoient ErrIntentClaimLost et laissent les champs inchangés. Le jeton actuel se clôture en done puis est libéré.

Conditions : Fixture de reprise d’un claim et lecture des valeurs avant/après. Oracle sur l’état de l’intent. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-03-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/intent_claim_test.go#L185-L233).

**05-B-A-OA-04 — Héritage du dénominateur et du backlog.** La fixture à source directe et indirecte attend 3 actifs au dénominateur, 2 testés et un seul actif dans le backlog. L’actif uniquement ancré de la source directe apparaît, le grand-parent est exclu des références.

Conditions : Scopes directs testés et non testés, fait ancré hors scope explicite et contrôle d’une source indirecte. Oracle du cas construit. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-04-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration_sources_test.go#L315-L435).

**05-B-A-OA-05 — Citation liée à une activité.** La citation exacte du résultat d’outil est conservée comme observation corroborée et peut fermer le but. Une paraphrase est dégradée en inference/inferred, ne ferme pas le but.

Conditions : Activité contrôlée dans l’intent puis deux écritures distinctes. Pas de conclusion sur la vérité du fait. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-05-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/fact_provenance_test.go#L338-L399).

**05-B-A-OA-06 — Preuve alternative de maintien.** Quand A est écarté au triage mais B reste en statut admissible et a une arête de preuve, le but reste met. Quand B est également écarté, le but repasse open.

Conditions : Deux findings et arêtes construites en fixture. Vérifie le contrat de maintien, pas l’admission initiale. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-06-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/goal_reopen_test.go#L192-L229).

**05-B-A-OA-07 — Historique et courant du ledger.** Deux écritures d’une clé de ledger donnent une ligne courante et deux historiques. L’issue non admise échoue, la classe sans entrée est unexamined et la fin marquée budget reste incomplète.

Conditions : Fixture Postgres avec buts et arrêt de tâche explicite. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-07-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_ledger_test.go#L100-L152).

**05-B-A-OA-08 — Intégrité de la projection de couverture.** La fixture volumineuse vérifie l’unicité des clés, les totaux d’actifs mesurés, les racines synthétiques et réelles, l’absence d’arête à extrémité inconnue et la catégorie du parent attendue.

Conditions : Générateur de fixture lié au test. Les invariants fonctionnels ne délivrent pas une mesure de temps. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-08-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/coverage_graph_large_test.go#L87-L172).

**05-B-A-OA-09 — Échec de préparation et compatibilité de preuve.** L’échec d’accès à la preuve originale ou au stockage local de preuve doit laisser zéro nœud et zéro finding en base. Les voies de lecture de capture historique et d’enregistrement sans preuve doivent réussir dans la seconde moitié du test.

Conditions : Fixture avec échecs construits, puis vérification SQL du couple nœud/ligne. N’établit pas l’absence de fichiers orphelins. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-09-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go#L178-L229).

**05-B-A-OA-10 — Corps illisible et rapport.** Après retrait des blobs de la fixture, le statut stocké est not_assessed et le rapport est conservé. L’absence de verdict établi n’empêche pas d’enregistrer le texte de rapport.

Conditions : Test du chemin de service avec corps de preuve inaccessible. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-10-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_verification_test.go#L137-L152).

**05-B-A-OA-11 — Signature de digest sensible aux versions.** À IDs et versions identiques la signature est déterministe. Une variation de version d’un membre ou d’un parent d’ancrage doit modifier cette signature.

Conditions : Fonction pure, bloc avec trois membres et une ancre. Aucun oracle de fidélité du texte généré. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-11-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/coldgraph_test.go#L138-L156).

**05-B-A-OA-12 — Invalidation de digest héritée.** La migration ne laisse actif que le digest qui ne couvre pas de fait réparé. Le digest retiré perd sa relation covers. Le cas réexerce la fonction à la portée de l’exploration.

Conditions : Fixture Postgres avec faits de provenances distinctes et deux digests. Source lue statiquement. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-12-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/fact_capture_migration_test.go#L55-L119).

**05-B-A-OA-13 — Une migration invalide ne laisse pas sa table.** L’ouverture échoue avec le numéro et le nom de la migration invalide. Les versions précédentes restent consignées et la table que la migration a commencé à créer est absente.

Conditions : Trois migrations valides puis une migration 0004 défaillante. Oracle explicite sur le journal et l’objet créé. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-13-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrate_test.go#L333-L369).

**05-B-A-OA-14 — Rejeu unitaire de l’outbox.** Une activité mise en file est enregistrée une seule fois après deux vidages successifs et conserve son détail. La file redevient vide.

Conditions : Appels séquentiels à une seule exploration. Ne couvre pas deux flush concurrents. Limite : Lecture du test. Résultat d’exécution NE.

Appuis : [05-B-P-OA-14-01](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/activity_outbox_test.go#L20-L62).

**05-D-A0001 — Distinct advisory lock constants.** Le test échoue si la clé de mutation company_scope réutilise une clé infrastructure de sa liste.

Conditions : Comparaison statique de constantes dans la fixture. Limite : Ne démontre ni exclusion mutuelle effective ni absence de deadlock.

Appuis : [05-D-P0023](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/company_lock_test.go#L5-L16).

**05-D-A0002 — Détail d’activité héritée et suppression de source.** La fixture attend HTTP 200 pour le détail, texte du planner source masqué, texte du worker terminal accessible ; suppression de source retire SourceTaskIDs du DTO vivant.

Conditions : Source directe, intent terminé et détail de deux activités distinctes. Limite : Oracle local, pas qualification des droits globaux.

Appuis : [05-D-P0024](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/inheritance_api_test.go#L15-L109).

**05-D-A0003 — Retarget : écritures SQL et effets handle.** La fixture attend un goal et une contrainte modifiés, le handle mis à jour, un intent stale stopped et un autre open, ancienne règle absente et nouvelle règle subdomain présente.

Conditions : Fixture manager avec PostgreSQL, un ancien et un nouveau hôte. Limite : Ne démontre pas arrêt physique du travail déjà en cours ni exhaustivité du scan.

Appuis : [05-D-P0025](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/retarget_test.go#L12-L98).

**05-D-A0004 — Retarget : contrat API.** Sans auth 401, requête invalide 400, tâche inconnue 404 ; réponse 200 du cas valide puis vérification du nouvel objectif et du seul intent stale arrêté.

Conditions : Requête construite par la fixture et vérification de la ligne. Limite : Ne démontre pas que toutes les requêtes invalides sont sans effets ni la cohérence distribuée.

Appuis : [05-D-P0026](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/retarget_http_test.go#L15-L127).

**05-D-A0005 — Identité des candidats de triage.** Un node sans finding autonome est écarté ; candidat conserve IDs distincts de node et finding. Un ID proposé est résolu vers le node attendu, une réponse distincte ou ID non proposé donne zéro.

Conditions : Données synthétiques bornées de la fixture. Limite : Ne démontre pas qualité sémantique du rapprochement ni unicité.

Appuis : [05-D-P0027](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/triage_review_test.go#L66-L93).

**05-D-A0006 — Blackboard : sources directes et mutation locale.** La fixture attend dérivation locale depuis fact hérité, refus d’écriture de fact sur intent hérité sans création, source annotée, résultat terminal non évincé par du travail live plus récent, source directe visible et grand-parent absent.

Conditions : Trois tâches et fixtures de faits/constats/intent, ancre et activités. Limite : La couverture d’autres voies de lecture et les droits d’action sont distincts.

Appuis : [05-D-P0028](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/blackboard_inheritance_test.go#L195-L362).

**05-D-A0007 — Catégories : CRUD et affectation.** La fixture vérifie normalisation/duplicat, renommage et compte, effacement de catégorie, création refusée sans fuite d’exploration si catégorie absente ; lot limité aux tâches vivantes, entrées invalides sans mutation.

Conditions : Tests avec base configurée ; vérification des lignes et du compte. Limite : Ne qualifie pas l’admission runtime ni toutes les courses.

Appuis : [05-D-P0029](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_categories_test.go#L11-L190).

**05-D-A0008 — Preset : patches disjoints.** La fixture vérifie la conservation simultanée de la description et du goal après deux patches sur champs distincts.

Conditions : Deux modifications de colonnes distinctes et relecture finale. Limite : Ne prouve pas l’absence de conflit sur un même champ ni l’activation du preset.

Appuis : [05-D-P0030](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_templates_test.go#L87-L140).

**05-D-A0009 — Présence des marqueurs dans les prompts.** Les seeds et le prompt retester doivent contenir les marqueurs attendus du contrat de garde.

Conditions : Fixture de textes embarqués. Limite : Présence textuelle seulement ; politique et efficacité restent chez 04/09.

Appuis : [05-D-P0031](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/adversarial_gate_seed_test.go#L10-L35).

**05-D-A0010 — Détection de stagnation.** La fixture attend une direction avec repeats=3 ; présence de finding ou valeur sous seuil supprime le signal.

Conditions : Nœuds synthétiques et indicateur de finding. Limite : Oracle heuristique local, pas preuve de couverture ni décision valide de clôture.

Appuis : [05-D-P0032](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/stagnation_test.go#L15-L40).

**05-D-A0011 — Route batch des catégories.** Absence category_id ou liste vide refusée ; sortie valide déduplique et conserve les entrées unknown/malformed distinctes ; catégorie nulle lors du clear.

Conditions : Fixture HTTP signée et réponse décodée. Limite : Les statuts et formes lus ne qualifient pas toute l’authentification ni l’admission.

Appuis : [05-D-P0033](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_categories_test.go#L18-L89).

**05-D-A0012 — Unicité société et rollback du scope initial.** La fixture attend même ID et created=false au second upsert, conflit sur nom normalisé sans modifier les règles existantes ; faute d’écriture scope initiale ne laisse pas de ligne société.

Conditions : Base de test et erreur de scope construite. Limite : N’établit pas toutes les courses de réattribution.

Appuis : [05-D-P0034](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/companies_test.go#L17-L127).

**05-D-A0013 — Nettoyage JSONB.** Le NUL échappé est retiré, le JSON reste décodable ; séquence littérale et JSON ordinaire restent inchangés.

Conditions : Fixture de sérialisation JSON avec caractère NUL. Limite : Test de normalisation, pas de conservation probatoire bit à bit.

Appuis : [05-D-P0035](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/jsonb_clean_test.go#L9-L45).

**05-D-A0014 — Extraction d’une URL suivie de ponctuation.** La table de cas compare les valeurs extraites attendues et la reconnaissance positive.

Conditions : Fixture pure parseTarget. Limite : Ne vaut ni validation d’une permission ni équivalence de clé naturelle.

Appuis : [05-D-P0036](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/parse_target_test.go#L5-L39).

### 12.13. Oracles P2-B : compléments de portée

Les 24 assertions ci-dessous complètent les familles déjà documentées ; les IDs P2-B et leurs conditions/appuis natifs sont conservés dans le registre. Le tableau précise le comportement attendu et sa limite sans promouvoir tout le fichier en L4 C. Plusieurs oracles recoupent A ; un recoupement n’est pas un second résultat d’exécution. **L5 = NE pour tous.**

| ID P2-B | Contrat et oracle attendu | Limite |
|---|---|---|
| `05-B-P2-A-O01` | **DSL sous scope** — Deux actifs correspondent au terme ; seul celui dans le scope déclaré ressort. Le compilateur doit grouper OR. | Ne teste pas une permission réseau. |
| `05-B-P2-A-O02` | **Rattachement manuel** — Cinq règles mixtes → cinq scopes, deux actifs manual ; rejeu existant ; lot avec CIDR invalide → zéro actif du domaine valide. | Validation globale et matérialisation ; pas de concurrence. |
| `05-B-P2-A-O03` | **Attribution explicite** — L’affiliation historique explicit survit à la reconstruction ; l’auto disparaît après retrait de la règle. | Scénarios SQL ciblés, pas toutes suppressions. |
| `05-B-P2-A-O04` | **CAS d’intent** — Deux transitions actives concurrentes vers paused : un gagnant, état paused. | Ce CAS et cette ligne, pas les effets externes. |
| `05-B-P2-A-O05` | **Lignée exclusive** — Suppression intent + finding exclusif ; fact partagé, son descendant et goal conservés. | Topologie et compteurs, pas tous writers concurrents. |
| `05-B-P2-A-O06` | **Fact-only** — Seuls done/blocked/exhausted/stopped avec yields fact et sans finding sont comptés. | Signal d’intent, pas un résultat négatif. |
| `05-B-P2-A-O07` | **Ancres manquantes** — Références d’actif supprimées refusées ; lot valide/invalide ne persiste que la première position. | Erreur indexée ; pas concurrence de suppression. |
| `05-B-P2-A-O08` | **Entrées de facts** — Champs hérités au sommet d’un lot et placeholders refusés ; forme publiée donne ID/arête ; sans activité, provenance dégradée. | Pas garantie de commit commun de toutes arêtes. |
| `05-B-P2-A-O09` | **Hypothèse** — Clôture motivée visible dans closed_hypotheses ; deux champs de réouverture → open_hypotheses. | Cas nominal, pas concurrence de payload. |
| `05-B-P2-A-O10` | **Capacité** — Sans preuve verified=false et refus comme preuve ; fact lié → verified ; projection held/required. | Ne démontre ni vérité ni qualité globale du support. |
| `05-B-P2-A-O11` | **Flag coverage en panne** — False lu retire outils/auto-scope ; connexion fermée laisse outils et auto-scope sur store valide et journalise l’erreur. | Comportement de mesure, pas contrôle réseau. |
| `05-B-P2-A-O12` | **Lecture du flag** — Sans tâche ou ID absent : on sans erreur ; DB fermée : on avec erreur. | Store et fallback distincts. |
| `05-B-P2-A-O13` | **Wrapper RawInput** — Décorateurs catalogue/usage/panic conservent interface ; lot mal typé atteint validateur métier ; legacy accepté et persisté. | Provider scripté ; pas exécution réelle constatée. |
| `05-B-P2-A-O14` | **Retest** — Completed reproduced/fixed promeut état faible ; fixed change triage ; failed/stopped garde état/POE/note antérieurs. | Pas de preuve de reproduction réelle. |
| `05-B-P2-A-O15` | **Archive legacy** — Ancien finding sans métadonnées de version réapparait avec versions 0, sans binding. | Ne restaure pas une preuve jamais stockée. |
| `05-B-P2-A-O16` | **Preuves et retry** — Deux findings partagent un corps ; GC préserve le second ; panne DB laisse premier absent ; retry restaure ID, rôle/note/position, version et octets. | N’exclut pas les résidus disque/Traffic. |
| `05-B-P2-A-O17` | **Remapping URL** — URL historiques avec userinfo convergent vers les lignes nettoyées déjà présentes ; appartenance des deux tâches conservée. | Service et endpoint, pas toutes identités. |
| `05-B-P2-A-O18` | **Archive et contexte** — Passage à froid retire données ; société supprimée non recréée, tâche pausée, digest historique superseded, historiques représentatifs restaurés. | Fixtures ciblées ; ne certifie pas la portabilité globale. |
| `05-B-P2-A-O19` | **Journal fichiers** — Rollback reconstruit depuis le journal retire destination hot et restitue staging. | Primitive locale, pas démarrage complet. |
| `05-B-P2-A-O20` | **Rapport et appartenance** — Seul le nombre d’actifs attachés à la tâche est rendu malgré d’autres actifs globaux. | Ne mesure ni scope hérité ni ledger. |
| `05-B-P2-A-O21` | **Warning de fraîcheur** — Warning unique avant corps dans les deux rendus ; absent si versions courantes. | Fixture de rendu, pas concurrence. |
| `05-B-P2-A-O22` | **Traffic FTS** — Si FTS disponible : grand corps adressé par hash, preview ne contient pas marqueur retrouvé via recherche et lecture paginée. | Conditionnel, pas benchmark. |
| `05-B-P2-A-O23` | **Preuve de leçon** — Reconfirmation : deux supports historiques, un actif et un retiré, compte actif de un. | Projection leçon, pas preuve de cible. |
| `05-B-P2-A-O24` | **Pages d’activité** — Chevauchement/rejeu fusionnés par ID ; page tardive conserve les nouvelles ; usage sans double compte ni mutation des entrées. | Pas garantie de production exactement-une-fois. |

## 13. Réserves de consolidation

Les remises A, P1-B, P2-B et le candidat précédent sont conservés à leur grain de registre ; la consolidation ne somme pas leurs niveaux de couverture. Les 311 dispositions historiques D et B sont appariées individuellement sans crédit primaire automatique. Les dispositions historiques D font la distinction entre fichier, contrat, provenance, réserve et frontière. Les propriétés globales suivantes demeurent non démontrées : autorisation de bout en bout, qualité du modèle et de ses décisions, fidélité de la synthèse sous toutes les mutations concurrentes, exhaustivité du dénominateur des écrivains, cohérence distribuée et portabilité des objets non inclus. Les effets des mutations et des cascades établis dans ce document ne sont pas des incidents reproduits.

La publication, la validation indépendante du candidat et l’intégration des corrections aux autres canoniques restent soumises au pilote. Aucune nouvelle décision d’architecture ATROX n’a été prise. L5 NE.
