# ARTEX et Norma — Contrats d’exécution et frontières de confiance

Norma fournit le registre, le contrôle d’appel et le cycle conversationnel.
ARTEX fournit les règles métier, les décisions de périmètre, le montage des
contrôles réseau et fichiers, le cycle du travail et les magasins de preuves.
Une décision d’appel, un état de travail et une preuve conservée répondent à
trois questions différentes. Le code décrit ici est celui d’ARTEX
`becc47a` et du fork Norma `6f8b270` (v0.4.12), sélectionné par le
`replace` du module Go. [Dépendance effective][module]

## 1. De la demande à la décision

Dans le chemin standard de Norma, le registre résout le nom et le harness
valide les paramètres selon le schéma, sauf si l’outil déclare prendre en
charge sa propre validation. Norma construit ensuite le contexte de permission
et interroge l’outil sur son caractère lecture seule et sa décision locale.
Une interdiction explicite ou un refus de l’outil est prioritaire. Viennent
ensuite les règles du mode, les autorisations et, si nécessaire, le callback
de l’hôte. Sans autorisation finale, le harness produit un résultat d’outil
en erreur avant le handler. Les règles du moteur de permission portent sur
le nom de l’outil. Le périmètre métier relève de l’hôte. [Évaluation][perm] · [Dispatch][dispatch]

La décision de permission peut remplacer les paramètres. Le hook
`PreToolUse` voit ces paramètres, et peut à son tour bloquer ou les remplacer.
Les callbacks du registre reçoivent la même entrée. Le premier résultat
bloquant l’emporte et, en son absence, le dernier remplacement non vide est
retenu. Le dispatch transmet ensuite les paramètres au handler sans repasser
par la validation de schéma ni l’évaluation de permission. Une garantie
portant sur les valeurs finalement utilisées doit donc être appliquée à ces
valeurs au point d’effet. Si l’appel aboutit au handler, l’erreur Go est
convertie en résultat d’outil en erreur. Le post-hook reçoit le résultat après
bornage de la sortie et un événement d’échec supplémentaire est émis si le
résultat est en erreur. [Hooks][hooks] · [Dispatch][dispatch]

ARTEX monte plusieurs compositions de garde. La garde complète du Worker
et du Chat, lorsqu’elle est raccordée, peut appliquer les règles configurées
pour l’outil et le jugement de secours lorsqu’il est activé. Planner et
MainAgent reçoivent une garde préalable ciblée. Elle évalue les interdictions
intrinsèques et, lorsque raccordé, le contrôle de destination. Les opérations
administrant des définitions persistantes font l’objet de leur propre
contrôle intrinsèque en présence de l’intercepteur. Un refus intervient avant
une demande de destination. Une autorisation d’interception laisse la décision
de destination applicable. Celle-ci exige un contexte de périmètre, une garde
raccordée et l’activation du contrôle. Ces garanties sont liées au chemin
effectivement emprunté. Un appel direct d’un CoreTool ou d’un client de
connecteur relève de ses propres contrôles. [Compositions de la garde][guards] · [Intégration hôte](../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md)

Une demande peut se terminer sans exécuter l’appel alors qu’un enregistrement
d’approbation reste ouvert. Pour une demande simple de destination, la fin
du délai d’attente ou l’annulation du traitement laisse la demande ouverte.
Pour une demande combinée avec l’approbation de règle, le timeout ou
l’annulation tente de clore la ligne avec un motif. Le code tient compte
d’une décision humaine arrivée concurremment. La garde bloque aussi une
demande manuelle déjà annulée avant sa création. Le registre de garde est
borné en mémoire et la garde ciblée y enregistre les refus sans enregistrer
tous les passages autorisés. Une entrée d’autorisation précède le handler.
[Demande et attente][requests] · [Décision et audit][guard-decision]

## 2. Contrôles au point d’effet

Le contrôle applicatif peut refuser une demande avant son exécution. Le
transport, les permissions du système de fichiers et l’identité OS
déterminent ensuite les accès réels. Dans la voie WebFetch contrôlée, ARTEX
raccorde les contrôles de connexion et de redirection et désactive le repli
direct lorsque la garde de destination est active. Le transport contrôlé
réévalue une nouvelle connexion et la refuse lorsque le contexte de périmètre
attendu manque ou que le contrôle requis est indisponible. À l’échelle du
déploiement, l’overlay réseau Linux optionnel porte un contrôle distinct
dans le pare-feu hôte. Le mode de surveillance journalise les décisions.
Le mode d’application rejette les nouvelles sorties visées, maintient un
refus initial pendant son installation et laisse les flux déjà établis
suivre les règles de connexion de l’hôte. La couverture IPv6 dépend d’une
configuration dédiée. La sonde d’isolation au démarrage couvre d’autres
propriétés. [Transport][transport] · [Décision de connexion][dial] · [Overlay réseau][network] · [Règles et démarrage][egress-start]

Pour les primitives fichiers remplacées par ARTEX, l’accès est résolu dans
une racine de travail et les opérations peuvent être exécutées sous
l’identité dédiée lorsque cette séparation est montée. Le chargeur de
skills applique son propre confinement à la racine des skills et au
répertoire de chaque définition. Les protections côté handler, racine de
fichiers et identité OS portent sur des surfaces différentes. Les tests de
workspace vérifient des cas précis de chemins internes et de sorties de
racine, y compris l’absence du contenu extérieur dans la réponse refusée.
[Primitives fichiers][files] · [Chargement des skills][skills] · [Assertions de confinement][file-tests]

Au démarrage, ARTEX exige que la sonde puisse utiliser la baisse de
privilèges. Elle agrège les erreurs des vérifications sur les chemins,
l’identité, l’environnement du processus et les accès à la base sans les
secrets du serveur, selon les cibles configurées. Un succès donne l’état
`isolated`. En Linux avec baisse de privilèges activée, un échec bloque le
démarrage, sous réserve de la dérogation de développement. Sur les hôtes où
cette séparation est indisponible, le démarrage peut se poursuivre en
`degraded`. L’état et sa cause sont journalisés et l’état est exposé à
l’opérateur authentifié. La sonde établit les observations qu’elle mesure.
L’isolation générale de chaque intégration, la concurrence et les sorties
réseau exigent leurs propres éléments de qualification. [Politique de démarrage][isolation] · [Sonde][probe] · [Assertions de démarrage][isolation-tests]

## 3. Accès aux données et retrait d’une autorisation

### Autorisations de destination et sessions opérateur

L’opérateur peut révoquer une approbation de destination persistée dans le
périmètre d’une tâche ou d’une conversation. Le stockage passe une
approbation active à `revoked`, horodate la transition et conserve le motif.
Répéter la révocation d’une ligne déjà inactive laisse son état intact.
Les décisions suivantes relisent les approbations actives lorsque ce contrôle
s’applique. La ligne révoquée sort alors de cette sélection. L’autorité d’une
autre règle applicable suit sa propre décision. La fermeture d’une connexion
déjà ouverte reste une propriété distincte du transport. Une fixture révoque
l’approbation entre le contrôle d’appel et l’ouverture de la connexion. Le
test vérifie qu’une nouvelle demande d’approbation est créée et que le
substitut de connexion reste inutilisé. [Révocation opérateur][revoke-api] · [Filtre et mise à jour][revoke-store] · [Contrôle des approbations actives][active-pins] · [Assertion au point de connexion][dial-revoke-test]

Le changement de mot de passe de l’opérateur écrit ensemble le nouveau
secret dérivé et sa version, puis actualise la version du processus après
réussite de l’écriture. Un échec conserve la version antérieure. Les flux
d’activité serveur vérifient le jeton pendant le rejeu, à la réception
d’événements et au battement périodique. Dans ce processus, un flux déjà
ouvert s’arrête à la prochaine vérification qui voit la version révoquée.
Les données transmises avant cette vérification suivent leur propre cycle
de conservation. [Changement de mot de passe][password-version] · [Flux d’activité][activity-stream-auth]

### Connecteurs et contenu non fiable

La visibilité détermine quelles ressources sont présentées dans une session.
L’habilitation détermine quelles données peuvent être consultées. La
permission d’effet est évaluée pour l’action et le périmètre concernés. ARTEX
filtre les skills par les liaisons persistées du rôle. Pour les connecteurs
concernés, ouverture et découverte interviennent au montage de session.
L’invocation d’une skill rend disponibles les outils associés dans la session,
avec restitution de cette disponibilité depuis l’historique sur la voie
prévue. Le raccordement exclut le rôle `auto`. La fermeture appartient au
cycle de session. Ces transitions décrivent des états de disponibilité.
Elles ne matérialisent pas un mandat d’action. [Montage des connecteurs][assembly]

Les résultats d’outils peuvent être bornés et délimités comme données non
fiables dans la conversation. ARTEX active ce marquage par défaut. Les tests
vérifient le réglage et le raccordement des options, avec une assertion
structurelle pour ce dernier. Le marquage aide le modèle à interpréter la
provenance des données. Les restrictions d’accès et de divulgation restent
appliquées par les contrôles déterministes. [Activation][boundary] · [Assertions][boundary-tests]

Dans le montage du navigateur partagé, ARTEX associe un jeton de proxy au
run et remet une fonction de révocation au nettoyage du connecteur. Le
retrait supprime le jeton de la table en mémoire. Sur une connexion déjà
ouverte, le proxy vérifie le jeton, l’accès opérateur et le bail avant de
transmettre un nouveau message du client. L’envoi des événements du
navigateur relève d’une boucle distincte. La révocation du jeton établit
ainsi un refus au prochain contrôle de commande. L’arrêt immédiat de
toute transmission sur la connexion déjà ouverte reste à qualifier.
[Montage du navigateur][browser-setup] · [Proxy et révocation][browser-revoke] · [Boucles du proxy][browser-ws]

### Lessons et vues mises en cache

La route HTTP des Lessons passe par l’authentification de l’API. Celle-ci
contrôle la validité du jeton et sa version de mot de passe connue du
processus. Le handler valide l’identifiant de tâche et relit le store à
chaque requête. La sélection exclut les leçons retirées, limite les sociétés
à celles de la tâche et applique la catégorie, avec catégorie générique
possible. Le contexte des agents suit une durée de vie différente. À la
construction du bundle de tâche, la sélection est faite une fois et, en
mode injection, son rendu est conservé dans les agents du bundle. Un cache
atteint rend le bundle existant. L’invalidation liée à la reconfiguration
des profils vide la carte des bundles pour les accès suivants. La
modification unitaire de catégorie met à jour la base et la vue de cycle
de la tâche sans remplacer le bloc Lessons des agents déjà construits. Le
Worker et le Planner relisent ce bloc sur leurs propres objets. Une nouvelle
lecture HTTP peut donc diverger d’un bloc déjà construit après changement
de périmètre ou retrait d’une leçon. Les tests PostgreSQL observent le filtrage
par société et la disparition d’une leçon retirée lors d’une nouvelle
sélection. Leur oracle porte sur le lecteur SQL. [Authentification][auth] · [Middleware][auth-middleware] · [Route][route] · [Lecture et injection][lessons] · [Filtrage SQL][lessons-sql] · [Cache du bundle][cache] · [Invalidation de profils][profile-cache] · [Changement de catégorie][task-category] · [Worker][worker-lessons] · [Planner][planner-lessons] · [Test de portée][lesson-scope-test] · [Test de retrait][lesson-withdrawal-test]

### Transcripts et archives

Le paquet d’archivage sélectionne les fichiers de tâche et les entrées de
transcript associées à son exploration. Les archives NOA et leur registre
suivent leur propre cycle d’écriture. La sélection de fichiers décrit le
contenu du paquet. L’API authentifiée des archives expose les métadonnées
et met en file la restauration. Le travail de restauration ouvre le paquet
local ou récupère le paquet distant, puis vérifie son intégrité avant
d’importer. Cette vérification protège la concordance avec la référence
enregistrée. L’accès au stockage distant, les permissions effectives des
fichiers du transcript et de NOA, et les copies déjà distribuées relèvent
des autorités de stockage et de restitution. La couverture de révocation
de ces copies reste ouverte. [Sélection des fichiers][archive] · [API des archives][archive-routes] · [Handlers et mise en file][archive-api] · [Vérification du paquet][archive-verify] · [Transcripts Norma][transcript] · [Archives Norma][noa] · [Cycle des copies](../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#4-compaction-projection-et-archives-noa)

## 4. Arrêt, état persistant et reprise

### Signal d’arrêt et barrière d’écriture

ARTEX distingue deux contrats. `KillWork` envoie l’annulation au contexte du
travail et rend la main. Le contrôle opérateur
de pause ou d’annulation réserve l’action sur le travail courant, envoie
l’annulation puis attend le signal de fin. Un conflit, un délai ou une
déconnexion peuvent empêcher le retour d’une confirmation. À sa sortie,
le worker persiste une pause, ou une pause intermédiaire qui permet à l’API
de terminer le nettoyage d’une annulation. Le signal de fin est émis après
cette tentative d’écriture et en communique l’erreur éventuelle. La cause
d’annulation reste utilisable même si le demandeur a cessé d’attendre.
Un contexte annulé commande l’arrêt coopératif. Les effets externes déjà
produits et l’état durable du traitement doivent être constatés à leur
propre frontière. [Signal d’arrêt][kill] · [Attente du contrôle][control] · [État final][settle]

### Pause, reprise et nettoyage opérateur

L’API contrôle l’état de l’intent local. La reprise effectue une transition
conditionnelle de `paused` vers `open`. Pour annuler un intent en cours,
l’API attend le contrôle de fin avant la mutation de nettoyage. La suppression
logique conserve l’intent et sa filiation. La suppression physique retire
les descendants exclusivement possédés et préserve les productions partagées.
La perte du claim coupe le contexte du worker devenu obsolète et écarte
son résultat terminal. La suppression d’une tâche relève d’une autre
barrière. Le moteur refuse de nouvelles opérations pendant le démontage,
annule les routines enregistrées et attend leur sortie avant de nettoyer
son état. Les routines et backends externes ont leurs propres garanties
de terminaison. [Contrôle API][intent-control] · [État final][settle] · [Assertion sur le claim][claim-test] · [Arrêt du moteur][stop-task] · [Assertion sur les routines][stop-test]

### Échéance, transcript et restauration

Un changement de cible met à jour la tâche. La branche de nettoyage demande
ensuite l’arrêt de certains travaux repérés dans un ensemble borné d’intents
et tente de persister leur état. Le compteur reflète les écritures réussies.
Ce chemin ne donne pas une barrière d’arrêt ni une preuve de révocation
générale des accès en cours. Dans Norma, l’échéance du travail et l’annulation
du contexte parent sont également distinctes. Les fixtures discriminent un
dépassement suivi d’une phase de clôture et une annulation parent qui arrête
sans cette phase. [Changement de cible][retarget] · [Échéance][deadline] · [Assertions d’annulation][deadline-tests]

À la reprise, Norma recharge les messages si le transcript se lit, retire le
raisonnement incomplet et rétablit les paires appel/résultat. L’absence d’un
appel dans cette vue réparée ne permet pas de trancher son effet dans l’état
métier. La restauration d’une archive de tâche illustre aussi des autorités
distinctes. ARTEX importe le trafic, installe les fichiers puis restaure
PostgreSQL. Dans la variante avec flux d’enregistrements LLM, un échec de
fermeture du flux après réussite SQL peut déclencher le retour arrière des
fichiers alors que la base a déjà été rétablie. Le trafic importé plus tôt
suit son propre cycle. [Reprise Norma][resume] · [Restauration hôte][restore] · [Commit de restauration][restore-db]

## 5. Intégrité et portée des preuves

Le magasin de preuves matérialise les corps de requête et de réponse
sélectionnés. Il vérifie la longueur et, si fournie, l’empreinte d’origine.
Pour un nouveau corps, il synchronise le fichier temporaire, le renomme
vers son emplacement adressé par contenu, puis synchronise le répertoire.
Si le corps existe déjà, il le relit et rafraîchit son délai de grâce.
La liaison au constat, le rôle de la pièce et la version de preuve sont
gérés dans PostgreSQL. Une liaison déjà présente n’incrémente pas la
version par simple répétition. Un échec après une écriture fichier peut
laisser un blob orphelin et le collecteur applique un délai de grâce de
24 heures aux corps sans référence. La transaction SQL et les fichiers
restent deux frontières d’écriture. [Écriture et vérification][write] · [Transaction et liaison][bind] · [Versionnement][version] · [Collecte][collect]

La lecture des métadonnées résout le snapshot et les versions de preuve
et de rapport. Le lecteur du corps vérifie la longueur et l’empreinte des
octets avant d’ouvrir le fichier pour restitution. La résolution de la
liaison relève d’un verrou consultatif PostgreSQL pris dans la transaction.
La lecture en flux relâche ce verrou après résolution et utilise le stockage
adressé par contenu et le délai de grâce. Une pièce intègre établit la
concordance avec une référence, sous réserve de l’autorité et de l’intégrité
de cette référence. La pertinence de la pièce pour un constat et la fraîcheur d’un rapport sont
des propriétés distinctes. Les tests de magasin vérifient notamment des
échecs sans écriture partielle du constat ou de son nœud, la répétition de
liaison et le refus d’une modification fondée sur une version obsolète. [Lecture des preuves][read] · [Verrou transactionnel][evidence-lock] · [Versions et métadonnées][version] · [Assertions du magasin][evidence-tests]

Sur l’API de preuve, le contrôle d’accès résout le constat avant la liaison.
Lorsqu’un contexte de tâche est fourni, la route vérifie la provenance et
refuse la mutation d’un constat hérité. La lecture de détail et le transfert
du corps appliquent tous deux ce contrôle préalable, puis utilisent des
durées de verrou différentes. La transmission du corps suit sa connexion
HTTP. [Contrôle d’accès][evidence-access] · [Détail et transfert][evidence-http]

[module]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/go.mod#L83
[perm]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/permission/permission.go#L83-L150
[dispatch]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/tools.go#L28-L124
[hooks]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/hook/hook.go#L76-L108
[guards]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/guard/guard.go#L35-L103
[guard-decision]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/guard/guard.go#L135-L229
[requests]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/intercept/target_request.go#L157-L229
[transport]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/webfetch.go#L17-L30
[dial]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/intercept/target_dial.go#L41-L111
[network]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docker-compose.egress.yml#L1-L42
[files]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/filetools.go#L27-L173
[skills]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/pathconfine.go#L222-L305
[file-tests]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/symlink_confinement_test.go#L169-L268
[isolation]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/isolation.go#L63-L104
[probe]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/isolation_unix.go#L64-L114
[isolation-tests]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/isolation_test.go#L26-L121
[revoke-api]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/intercept.go#L570-L624
[revoke-store]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/target_pins.go#L119-L159
[active-pins]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/intercept/target_gate.go#L230-L263
[assembly]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/assembly.go#L31-L216
[boundary]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/untrusted_boundary.go#L13-L24
[boundary-tests]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/untrusted_boundary_test.go#L9-L64
[auth]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/auth.go#L220-L228
[auth-middleware]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/auth.go#L368-L392
[route]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L1117-L1122
[lessons]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/lessons.go#L36-L93
[lessons-sql]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/lessons.go#L419-L477
[cache]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_llm.go#L784-L850
[lesson-scope-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/lessons_test.go#L96-L215
[lesson-withdrawal-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/lessons_test.go#L504-L623
[archive]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L119-L153
[noa]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/noaadapter/archive.go#L27-L99
[kill]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L703-L714
[control]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L465-L542
[settle]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L1320-L1369
[retarget]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/retarget.go#L20-L72
[deadline]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/query.go#L390-L405
[deadline-tests]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/timeout_settle_test.go#L38-L105
[resume]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/agentcore/agentcore.go#L401-L449
[restore]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L375-L427
[restore-db]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L283-L307
[write]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L44-L117
[bind]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L147-L243
[version]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L252-L318
[collect]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L378-L434
[read]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L246-L294
[evidence-lock]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L26-L43
[evidence-tests]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go#L82-L228
[egress-start]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/egress-guard/entrypoint.sh#L129-L204
[dial-revoke-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/intercept/target_dial_pg_test.go#L110-L128
[password-version]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/auth.go#L610-L628
[activity-stream-auth]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L3594-L3635
[browser-setup]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_guard.go#L150-L170
[browser-revoke]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_cdp_proxy.go#L78-L96
[browser-ws]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_cdp_proxy.go#L182-L249
[profile-cache]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L771-L781
[task-category]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L1189-L1214
[worker-lessons]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/worker.go#L610-L621
[planner-lessons]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/planner.go#L630-L641
[archive-routes]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L834-L844
[archive-api]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L511-L569
[archive-verify]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L321-L341
[transcript]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/transcript/transcript.go#L60-L105
[intent-control]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_control.go#L166-L249
[claim-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/claim_heartbeat_test.go#L49-L102
[stop-task]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L312-L360
[stop-test]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_delete_barrier_test.go#L186-L229
[evidence-access]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic.go#L104-L136
[evidence-http]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic.go#L284-L365
