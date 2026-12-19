# ARTEX — Observabilité et cycle de vie des données

ARTEX associe les données d’une tâche à plusieurs magasins. PostgreSQL porte l’état métier, les activités, les références de preuve et l’état du job d’archive. SQLite et les fichiers du magasin de trafic portent les échanges de la capture courante. Le magasin de preuves possède ses propres copies des corps. Le workspace, les sorties déportées et les transcripts ont leurs chemins sur disque. Un paquet froid rassemble une sélection de ces données. Quand plusieurs supports sont modifiés, le code combine barrières, journalisation des déplacements, transactions locales et réconciliation après interruption. [Assemblage des magasins][manager] · [Sélection SQL][snapshot] · [Sélection des fichiers][files] · [Réconciliation][worker]

Étude statique d’[ARTEX au commit becc47a][artex]. [Norma v0.4.12][norma] est la dépendance montée par l’hôte. Les preuves et la portée des assertions lues figurent dans le [bilan d’audit](traceability/BILAN_AUDIT.md). [Revue historique Argos V1][historique]

<a id="retour-aux-writers-pré-c2"></a>

[Retour aux writers pré-C.2 dans la revue V1][historique-c2]

**Sommaire**

- [1. Observabilité et journalisation](#1-observabilité-et-journalisation)
   - [1.1. Journal du serveur](#11-journal-du-serveur)
   - [1.2. Activité de tâche et trace de session](#12-activité-de-tâche-et-trace-de-session)
- [2. Télémétrie LLM](#2-télémétrie-llm)
- [3. Persistance et intégrité des preuves](#3-persistance-et-intégrité-des-preuves)
   - [3.1. Traçabilité des résultats](#31-traçabilité-des-résultats)
- [4. Archivage, compression et restauration](#4-archivage-compression-et-restauration)
   - [4.1. Admission et état durable](#41-admission-et-état-durable)
   - [4.2. Création et frontière de commit](#42-création-et-frontière-de-commit)
   - [4.3. Vérification et restauration](#43-vérification-et-restauration)
   - [4.4. Données comprises et dépendances actives](#44-données-comprises-et-dépendances-actives)
- [5. Reprise après interruption](#5-reprise-après-interruption)
- [6. Politique de conservation](#6-politique-de-conservation)
   - [6.1. Données sensibles](#61-données-sensibles)
   - [6.2. Sauvegarde d’installation](#62-sauvegarde-dinstallation)

<a id="observabilité-et-journalisation"></a>

## 1. Observabilité et journalisation

<a id="journal-du-serveur"></a>

### 1.1. Journal du serveur

Le binaire branche le logger standard sur un sink tôt au démarrage. Il masque les mots de passe dans les URL, continue d’écrire sur stderr et stocke les lignes non vides dans un anneau de 3 000 entrées. Chaque ligne reçoit une séquence de processus. Une fois PostgreSQL branché, le sink précharge jusqu’à 100 lignes SQL et ouvre une file de 2 000 entrées. Le consommateur insère dans `server_logs` et rattache l’identifiant SQL à la ligne si elle est encore en mémoire. Un buffer d’abonné de 256 entrées et la file SQL ont des envois non bloquants. Leur saturation fait perdre des lignes à la destination concernée. Une erreur d’insertion est écrite directement sur stderr et la ligne est abandonnée par l’écrivain SQL. L’annulation du contexte peut arrêter cet écrivain avant vidage. [Montage][log-main] · [Sink][logs] · [Écrivain SQL][logs-db]

L’API récente et le flux SSE emploient la séquence mémoire. Le flux s’abonne avant de rejouer au plus 1 000 lignes de l’anneau, puis ignore les lignes déjà couvertes par son curseur. L’API d’historique interroge PostgreSQL avec un autre curseur, `db_id`, vers les lignes plus anciennes. L’écran ouvre le flux avec `since=0` et déduplique ses pages SQL par `db_id` lorsqu’il en dispose. La séquence cesse d’être comparable après redémarrage. Un client lent peut sauter des lignes, et les pages SQL ne peuvent rendre que les lignes dont l’insertion a abouti. [Lecteurs et flux][log-api] · [Écran][log-ui]

<a id="activité-de-tâche-et-trace-de-session"></a>

### 1.2. Activité de tâche et trace de session

L’Engine tente jusqu’à trois écritures d’une activité pour son exploration. En cas de succès, il publie l’activité avec l’identifiant SQL reçu. Après échec, il journalise l’événement, tente de placer le payload complet dans l’outbox et publie un avis d’erreur sans identifiant SQL. Le SSE ordinaire filtre les identifiants inférieurs ou égaux à son curseur, ce qui exclut cet avis quand son identifiant vaut zéro et que le curseur est positif ou nul. L’outbox est rejouée pour les tâches rechargées au démarrage. Par ligne valide, insertion et retrait de l’outbox partagent une transaction. Une entrée illisible est retirée. Le cinquième échec de réinsertion entraîne son retrait et la poursuite du lot. L’enqueue peut lui-même échouer et le contrat de rejeu porte sur une ligne déjà entrée dans l’outbox. [Émission][activity-write] · [Rejeu][outbox] · [Démarrage][outbox-start]

Le flux d’activité utilise le dernier identifiant SSE reçu par le navigateur en priorité sur le curseur initial. Il s’abonne au canal de tâche, rejoue PostgreSQL par lots de 500, puis déduplique le chevauchement avec le direct. Une erreur de lecture ferme le flux pour permettre une nouvelle tentative au dernier identifiant reçu. Le canal direct abandonne les envois quand il est plein. Le rattrapage relit les lignes après le curseur fourni à la reconnexion, ce qui laisse hors de portée les trous déjà dépassés. Pour la conversation, les activités projetées et leur pagination servent l’opérateur. Le transcript JSONL de Norma conserve l’historique de session et suit son propre cycle de vie. Le SDK distingue fichiers de session et transcripts de sous-agents,. [SSE activité][activity-sse] · [Broadcast][activity-live] · [Lecteurs][activity-read] · [Transcript Norma][norma-transcript] · [Session et projections](../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#3-sessions-transcripts-et-historique-opérateur)

<a id="télémétrie-llm"></a>

## 2. Télémétrie LLM

L’hôte enveloppe le fournisseur général construit à partir d’une configuration non persistée et les fournisseurs associés à un profil retrouvé en base avec `llmrec.Recorder`. Les écrivains SQL dépendent de la présence du store. L’identité de tâche explicite du contexte prévaut sur l’identité déduite du nom de session, laquelle peut représenter une exploration. Le rôle peut également être fourni par le contexte. Dans le wrapper trois écritures ont des conditions et des usages différents. [Montage général][llm-wrap] · [Montage par profil][llm-wrap-profile] · [Identités et appels][rec]

| Écriture | Déclenchement et contrat |
| --- | --- |
| `llm_usage` | Comptabilisation des appels enveloppés, indépendante de la capture. Elle omet le cas où le modèle est vide et les quatre compteurs principaux sont nuls. Le callback éventuel reçoit l’usage avant la tentative SQL. Le statut et la latence accompagnent les compteurs d’entrée, de sortie, de lecture et d’écriture de cache. [Écriture][usage-write] |
| `llm_context` | Mesure locale de la requête assemblée avant l’appel, puis insertion à sa terminaison. Active par défaut, désactivée sur les valeurs explicites `0`, `false`, `off`, `no` de `ARTEX_CONTEXT_TELEMETRY`. La ligne porte des dimensions et des nombres, dont les compteurs disponibles du fournisseur. [Mesure et écriture][context] |
| `llm_records` | Capture diagnostique optionnelle, désactivée par défaut chez l’hôte. La bascule s’applique aux appels suivants. Elle conserve une vue normalisée et, si le transport a renseigné la capture, les corps bruts. Le miroir garde le premier corps de requête renseigné et jusqu’à huit réponses de 1 Mio chacune. Il enregistre les octets lus par le consommateur. Une absence de corps brut est possible même si l’enregistrement normalisé existe. [Réglage][record-setting] · [Capture][capture] · [Persistance][record-write] |

En mode flux, la finalisation par itération est gardée pour n’écrire qu’une fois. L’usage est accumulé, et les compteurs d’entrée et de cache répétés dans les deltas sont combinés par maximum, et la sortie est additionnée, conformément à la méthode de fusion de Norma. Le retour anticipé du consommateur est marqué en erreur si le contexte est annulé ou si le message terminal manque à ce moment. Si le fournisseur épuise son flux sans produire d’erreur, le chemin de terminaison normale enregistre un succès, même si ce chemin ne recontrôle pas la présence du marqueur de fin. Le mode synchrone relaie le résultat du fournisseur et tient compte de son erreur. Les insertions du recorder échouent par journalisation, sans modifier ce résultat. Elles sont distinctes et peuvent laisser une partie seulement des vues persistée. [Terminaison flux et synchrone][rec-call] · [Fusion dans Norma][norma-usage] · [Écritures][record-write]

La mesure sépare les segments système statiques et dynamiques à la frontière de la requête, puis compte les octets des segments nettoyés et joints. Elle mesure les schémas d’outils et les messages sérialisés par rôle. Les tailles des résultats d’outil et du dernier message sont des sous-mesures. Par appel, l’estimation attribue les tokens d’entrée au prorata des six parts d’octets. Les lignes sans dénominateur positif en octets ou en tokens sont exclues de ce calcul. Le résumé agrège par rôle et modèle et classe les tâches par consommation d’entrée. Cette attribution approxime la composition du contexte. Le résumé est accessible par une route de lecture avec fenêtre, filtre de tâche et limite. La fixture de composition citée par l’amont ne mesure ni les gains de cache d’une mission réelle ni le coût de la collecte en charge. [Mesure][context] · [Agrégation][context-db] · [Lecteur][context-api] · [Fixture et portée][context-fixture]

Le tableau global par profil additionne le ledger actif et les agrégats des tâches qui portent encore le marqueur d’archivage. La réactivation fait sortir la tâche des agrégats froids lorsque les lignes chaudes réapparaissent. Le coût affiché emploie les prix courants du profil retrouvé par nom. Il sépare entrée fraîche, lecture de cache, écriture de cache et sortie, avec entrée fraîche bornée à zéro après soustraction des deux compteurs de cache. Un profil sans prix applicable reste non chiffré. Le résultat est une estimation au tarif courant. [Agrégats par profil][usage-cost] · [Sélection froide][cold-aggregates] · [Valorisation][prices]

<a id="persistance-et-intégrité-des-preuves"></a>

## 3. Persistance et intégrité des preuves

Une preuve de trafic relie trois identités. L’identifiant d’échange désigne la source dans la capture, l’identifiant de snapshot désigne les métadonnées normalisées et les références aux corps, et la liaison rattache le snapshot au constat par rôle, ordre et note. L’identifiant SQL du constat et l’identifiant de son nœud d’exploration servent des interfaces différentes. Plusieurs constats peuvent partager un snapshot ou des corps. Le traitement ajoute la provenance de réécriture après la lecture de l’échange, hors du verrou d’écriture du trafic. L’identifiant du snapshot exclut notamment l’horodatage de création et les indications de réécriture. [Préparation][evidence-prepare] · [Identités, verrou et liaison][evidence-db]

Lors d’un enregistrement ou d’un rattachement, le store prend un verrou consultatif PostgreSQL commun avec la collecte et protège la ligne métier concernée. Il lit les octets du trafic, vérifie longueur et empreinte attendues, installe les corps adressés par contenu, puis écrit le snapshot et les liaisons en SQL. L’installation emploie une écriture temporaire, une synchronisation et un renommage. Un corps déjà présent est vérifié avant réemploi. Si le commit SQL échoue, des corps peuvent subsister sans lien et devenir collectables. Le corps d’une preuve liée reste lisible après suppression de l’échange courant. La comparaison des octets à une empreinte et à une longueur attendues établit l’intégrité relative à ces références. [Installation et lecture][evidence-body] · [Transactions de rattachement][evidence-write] · [Lecture][evidence-read]

La lecture résout d’abord la liaison. La consultation détaillée peut tenir le verrou pendant une lecture bornée. Le téléchargement long résout les métadonnées sous verrou puis vérifie et ouvre le corps hors verrou pour éviter qu’un client lent bloque les écritures. La grâce de collecte réduit le risque de disparition d’un corps récemment détaché. La vérification métier qui exige que l’échange source soit encore présent dans la capture a un contrat différent de la lecture du snapshot. [Lecteurs][evidence-read] · [API][evidence-api] · [Vérification de la source][evidence-source]

<a id="traçabilité-des-résultats"></a>

### 3.1. Traçabilité des résultats

L’ajout effectif d’une liaison et les modifications de liaison font évoluer `evidence_version`. Le rédacteur peut lire une liste avec sa version puis la transmettre lors de l’écriture du rapport. Sous verrou de ligne, une version fournie devenue obsolète fait échouer la mise à jour. Une écriture historique sans version persiste `0` quand aucune version de preuve n’existe, et `-1` sinon. Le rendu Markdown signale un rapport obsolète en comparant la version enregistrée avec celle des preuves courantes. Pour l’export, ARTEX relit le rapport, les versions et les liaisons sous le verrou des preuves. L’export avec pièces jointes matérialise des copies contrôlées des corps. [Versions de liaison][evidence-version] · [Écriture du rapport][report-version] · [Export][report-export] · [Rendu][report-view]

<a id="archivage-compression-et-restauration"></a>

## 4. Archivage, compression et restauration

<a id="admission-et-état-durable"></a>

### 4.1. Admission et état durable

PostgreSQL tient un job par tâche. Pour l’archivage, la tâche doit être en pause ou terminale et avoir quitté sa file d’exécution. Une source avec dépendant actif est bloquée, avec une exception à l’admission pour un dépendant déjà en cours d’archivage ou dans sa file. Au commit, une seconde vérification interdit tout dépendant encore actif. Le worker réclame les jobs par date de requête et identifiant dans une transaction qui verrouille la ligne et saute les lignes déjà verrouillées. Les valeurs d’état persistent. La phase et le pourcentage servent à la restitution. Une restauration est demandable en `ready` ou `restore_failed`, une suppression en `ready` ou `delete_failed`, avec vérification des dépendances d’autres archives pour cette dernière. [Admission et file][queue] · [Recontrôle au commit][compact]

<a id="création-et-frontière-de-commit"></a>

### 4.2. Création et frontière de commit

1. Le worker ferme l’admission des opérations concurrentes de tâche, annule la conversation, attend la quiescence et draine les questions latérales. Un échec arrête l’archivage avant la capture. Il journalise les déplacements du workspace, des sorties déportées et des transcripts sélectionnés, puis les déplace dans le staging. La sélection des transcripts combine le préfixe exact de l’exploration et les répertoires ou fichiers JSONL admissibles. [Barrière et staging][archive-begin] · [Sélection][files]
2. Un snapshot PostgreSQL en lecture répétable matérialise les lignes de 22 sélections explicites. Les enregistrements LLM lourds sont écrits en NDJSON à part dans la voie normale. Le trafic est exporté séparément lorsqu’un store est monté et qu’il existe des hôtes sélectionnés. Les corps de preuve associés aux snapshots SQL sont copiés sous verrou et vérifiés. Ces lectures successives ont des frontières distinctes. La quiescence des écrivains de tâche et le snapshot SQL bornent la cohérence de chaque étape. [Snapshot SQL][snapshot] · [Trafic et copies][archive-copies]
3. Le paquet produit est un tar Zstandard. Le manifeste désigne les objets SQL et le flux externe, et les répertoires embarquent les autres classes. L’écrivain ignore les liens symboliques et fichiers spéciaux. Il écrit un fichier partiel, calcule le SHA-256 du flux compressé, ferme, synchronise et renomme. Le chemin local calcule l’empreinte à l’écriture. L’option S3 journalise d’abord l’envoi, puis vérifie le stockage par relecture intégrale et contrôle du chiffrement serveur demandé. La relecture travaille par tranches complètes contrôlées et utilise l’ETag pour lire le même objet d’une tranche à l’autre. En cas d’échec de vérification, l’upload tente de retirer la version qu’il vient de créer. Un échec multipart signalé déclenche une tentative d’abandon avec son propre délai. Dans ces branches, la compaction SQL ne commence pas. [Paquet][pack] · [Envoi et vérification][s3] · [Journal distant][remote]
4. Le worker prépare le retrait du trafic des hôtes exclusifs, puis compacte la tâche en une transaction PostgreSQL. Celle-ci revalide l’identité, les dépendances et la propriété des actifs, supprime les lignes détachables, conserve des lignes minimales de tâche et d’exploration, et inscrit le chemin, l’empreinte et l’état `ready`. Après commit, le worker termine les purges du staging et arrête le runtime. Les erreurs de nettoyage du trafic ou des fichiers peuvent produire un avertissement alors que l’archive est déjà disponible. [Orchestration et suites du commit][archive-commit] · [Transaction][compact]

L’export de trafic sélectionne les échanges par hôtes dérivés des actifs. La compaction ne retire que les hôtes jugés exclusifs. L’export peut donc inclure des échanges d’un hôte partagé, et cette sélection ne constitue pas un rattachement causal échange–tâche. Les actifs candidats proviennent des associations directes, liens, ancres et références de constats. Lors de la compaction SQL, les actifs exclusifs sont revérifiés sous verrous et les associations partagées sont protégées selon les critères du store. [Sélection d’actifs et d’hôtes][archive-assets] · [Export SQLite][traffic-export] · [Recontrôle][compact]

<a id="vérification-et-restauration"></a>

### 4.3. Vérification et restauration

Le lecteur accepte les formats de tâche 1 à 3. Les paquets anciens peuvent porter les enregistrements LLM dans le manifeste. Le format 2 ou supérieur peut référencer le seul flux NDJSON attendu, dont la restauration contrôle le nombre de lignes. Les snapshots et liaisons de preuve sont admis à partir du format 3. Les anciens constats reçoivent des zéros pour leurs versions absentes. Le format interne de trafic suit sa propre version. La v1 n’a pas de provenance de réécriture et la v2 restaure une projection minimale de cette provenance. [Compatibilité][formats] · [Restauration SQL][restore-db] · [Versions des preuves][evidence-archive] · [Formats de trafic][traffic-import]

La restauration exige un emplacement géré. Quand l’empreinte attendue est fournie, elle est contrôlée avant extraction. Le lecteur impose des plafonds sur le nombre d’entrées et les octets extraits, valide les chemins et admet répertoires et fichiers ordinaires. Le téléchargement S3 contrôle taille et empreinte contre l’enregistrement SQL. La vérification de paquet précède la validation métier du manifeste, l’ouverture des champs scellés des preuves et la vérification des corps. Ces contrôles répondent à des objectifs différents. L’utilitaire de vérification S3 exerce un aller-retour sur un objet synthétique et son retrait. Il ne valide pas la restauration d’une tâche. [Extraction][extract] · [Vérification objet][s3] · [Validation de la restauration][restore-start] · [Utilitaire][archive-check]

Le restore installe les corps de preuve et maintient le verrou de preuve jusqu’au traitement SQL. Il importe le trafic si le magasin existe, installe ensuite les fichiers de tâche par renommage après contrôle des destinations, puis réhydrate PostgreSQL. La transaction exige les lignes existantes de tâche et d’exploration et les identités attendues. Elle remappe les références d’actifs, restaure le graphe en ordre de dépendances, répare la provenance héritée puis rattache constats et preuves, activités et compteurs. Une association globale disparue peut être omise avec avertissement. Une source héritée encore archivée est traitée comme indisponible. Pour les actifs, le restore rapproche par clé métier, réutilise la ligne correspondante ou alloue un nouvel identifiant en cas de collision, puis remappe ancres, liens et références. Les URL historiques des services et endpoints sont normalisées avant rapprochement. Un conflit d’identifiant pour une ligne de graphe ou une liaison de preuve invalide fait échouer la transaction. La tâche est rechargée à l’issue du nettoyage du paquet et de la fermeture du job, avec son état de pause et, au besoin, son coordinateur d’échéance. [Ordre des écritures et suites du commit][restore-flow] · [Installation des fichiers][restore-files] · [SQL et remappages][restore-db] · [Références globales][restore-refs]

L’import SQLite et les corps installés en amont du commit PostgreSQL peuvent rester après un échec ultérieur. Les destinations de fichiers disposent de leur propre rollback. L’import de trafic conserve l’échange déjà présent à identifiant égal, ce qui permet de répéter l’import sans dupliquer l’échange et peut préserver une version active différente. Les corps de preuve dépourvus de références rejoignent le périmètre de collecte. La validité du paquet et la réussite du commit métier sont donc deux états distincts. [Ordre et rollback][restore-flow] · [Import][traffic-import] · [Installation des preuves][evidence-install] · [Collecte][gc]

<a id="données-comprises-et-dépendances-actives"></a>

### 4.4. Données comprises et dépendances actives

| Classe | Paquet de tâche et effets sur l’actif |
| --- | --- |
| Tâche, exploration, graphe et activité | Lignes sélectionnées dans le manifeste. En froid, les lignes minimales de tâche et d’exploration conservent leurs identités, le graphe et l’activité de l’exploration sont compactés. L’outbox et les journaux du serveur sont hors de la sélection du paquet. L’outbox est une file indépendante sans clé étrangère vers l’exploration. [Sélection][snapshot] · [Compaction][compact] · [Outbox][outbox-schema] |
| Usage LLM, captures, autres compteurs | `llm_usage`, `llm_records`, `skill_usage` et `tool_usage` sont sélectionnés puis retirés de l’actif selon leurs clés de rattachement. `llm_context` est hors de ces sélections et du retrait d’archive observé. [Sélection][snapshot] · [Compaction][compact] |
| Constats, rapports, preuves | Lignes de constats et de rapport, liaisons, métadonnées et copies des corps en v3. Les lignes de constats sont retirées de l’actif. Les snapshots et corps partagés peuvent rester accessibles via d’autres liaisons et suivent la collecte. [Sélection][snapshot] · [Paquet de preuves][evidence-archive] · [Collecte][gc] |
| Trafic | Lot par hôtes si le store est disponible. Le retrait est limité aux hôtes exclusifs. La restauration peut réutiliser un échange déjà dans l’actif. [Orchestration][archive-copies] · [Import][traffic-import] |
| Workspace, sorties, transcripts | Déplacements des chemins sélectionnés, réinstallation vers des destinations absentes, rétablissement des droits des répertoires concernés. Le paquet ignore les liens et fichiers spéciaux. [Sélection][files] · [Paquet][pack] · [Restauration][restore-files] |
| Sessions, NOA et Lessons | Le paquet peut transporter le transcript sans inclure `main_sessions`, la racine NOA et son registre, ni les tables de Lessons. Le registre et les corps de blocs NOA ont leurs propres chemins dans le SDK. Les segments restent associés à l’exploration conservée lors de la compaction. La suppression de l’exploration les retire par cascade. Les preuves de Lessons référencent leur lesson par clé étrangère et gardent un identifiant de source sans clé étrangère vers le constat. La lecture compte les preuves non retirées sans joindre la source. Une provenance peut donc rester affichée pendant que son constat n’est plus dans l’actif, après compaction ou suppression. Un restore qui réinsère le constat avec le même identifiant rend de nouveau cette source disponible sur la même installation. [Sélection][snapshot] · [Segments][segments] · [Blocs NOA][norma-archive] · [Registre NOA][norma-noa-state] · [Schéma Lessons][lesson-schema] · [Requêtes Lessons][lessons] · [Portée du paquet et provenance](../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#portée-du-paquet-de-tâche) |
| Réglages globaux, clés et services | La restauration dépend de la base hôte, de l’identité de l’exploration, des objets globaux encore valides, de l’accès au backend froid et des clés nécessaires à l’ouverture des champs scellés. Un paquet seul ne restaure donc pas une installation. [Restauration][restore-db] · [Clés et scellement][secrets] · [Backend][s3] |

<a id="reprise-après-interruption"></a>

## 5. Reprise après interruption

Au démarrage, PostgreSQL transforme un archivage interrompu en `archive_failed` avec reprise manuelle, et remet en file restaurations et suppressions interrompues. Le serveur réconcilie les stages locaux avant de démarrer le worker. Une erreur de récupération de ces stages inhibe ce worker. L’échec de la remise en file SQL est journalisé séparément. La réconciliation distante est tentée avant les nouvelles prises de job et son échec n’inhibe pas les jobs locaux. [Transitions SQL][jobs-recover] · [Démarrage du worker][worker]

| Coupure | Autorité consultée et effet de la reprise |
| --- | --- |
| Déplacements ou compression avant publication de l’archive | Le plan local existe avant les renommages. Si PostgreSQL ne référence pas de chemin avec empreinte, la reprise remet en place les fichiers déplacés puis enlève le paquet et le fichier partiel. Une obstruction du rollback ou du nettoyage laisse le journal pour une reprise ultérieure. Avec chemin et empreinte persistés, elle purge le staging. [Reprise archive][stage-recover] |
| Retrait préparé du trafic avant ou après commit | Le magasin de trafic possède son journal de déplacement pour l’archivage. Au montage, l’état de visibilité de la tâche en PostgreSQL départage remise en place et finalisation du retrait. Une tâche encore accessible entraîne le retour du trafic préparé, une tâche masquée indique la finalisation. [Reprise trafic][traffic-recover] · [Autorité hôte][manager-recover] |
| Upload distant avant commit ou copie locale restante après commit | Le journal est synchronisé avant l’upload. Si le chemin SQL ne correspond pas à l’URI journalisée, l’objet est éligible au retrait. Si l’URI correspond, seule la copie locale est normalement temporaire. Une copie locale devenue le paquet autorisé d’un retry local est conservée. Un nettoyage en échec reste différé. Le journal porte une URI, sans version distante d’objet. [Journal et réconciliation][remote] |
| Installation des fichiers de restauration avant commit | Le plan de déplacement est écrit avant l’installation. Le code teste la visibilité de la tâche via la ligne d’archive. Avant commit, il inverse les déplacements des fichiers. Les imports de trafic déjà commis et les blobs sans liaison suivent leurs propres contrats. [Reprise restauration][restore-recover] · [Marqueur SQL][restored-marker] · [Ordre des écritures][restore-flow] |
| Commit de restauration effectué, paquet ou job encore présent | L’effacement des marqueurs `archived_at` et `deleted_at` indique que la base a été restaurée. La reprise conserve les fichiers installés et purge la zone d’extraction. Le job qui redémarre avec ce marqueur finit la consommation du paquet et la fermeture du job sans réinsérer les lignes. Si le job a déjà disparu, la reprise du stage peut consulter directement la tâche. [Marqueur][restored-marker] · [Court-circuit de rejeu][restore-start] · [Reprise des fichiers][restore-recover] |
| Suppression d’une archive froide | En local, le paquet est renommé en staging, puis les métadonnées sont supprimées après recontrôle transactionnel des dépendances. Sans ligne SQL, la reprise retire le stage. Si une suppression est toujours en cours ou en échec, elle laisse le stage au worker. En distant, le journal précède la suppression SQL et la disparition de la ligne autorise le retrait de l’objet. Les échecs post-commit peuvent laisser un objet en attente. [Suppression locale][cold-delete] · [Reprise locale][delete-recover] · [Suppression distante][remote] · [Transaction et dépendances][delete-db] |

Le parcours normal de rollback et la récupération après sortie du processus ont des comportements distincts. Par exemple, la branche de restauration NDJSON joint une éventuelle erreur de fermeture du fichier au retour du restore SQL avant de positionner son marqueur local `databaseRestored`. Si SQL a commis et que seule la fermeture échoue, le contrôle d’erreur et le defer suivent donc le chemin de rollback des fichiers alors que la base est réactivée. De même, le staging local et le journal objet ont des séquences de synchronisation différentes. La revue statique établit ces ordres et les conditions du code, avec des réserves sur les erreurs ambiguës, les reprises multi-processus, la durabilité sous panne matérielle et les résidus d’un stockage objet versionné. [Chemin de restauration][restore-flow] · [Journaux locaux][files-journal] · [Journal distant][remote] · [Limites d’exploitation][archive-doc]

<a id="politique-de-conservation"></a>

## 6. Politique de conservation

La suppression d’une tâche active draine ses opérations avant d’appeler le Manager. Les options demandent séparément le retrait des fichiers, du trafic, des actifs, des constats et des enregistrements LLM. La suppression SQL retire la tâche et l’exploration et conserve `llm_usage` comme historique comptable. Le trafic est préparé sous le verrou de la sélection d’hôtes. En cas d’échec de SQL, le code tente de restituer trafic et fichiers. Après commit, une purge de staging en échec laisse la tâche supprimée et remonte un avertissement dans la réponse. Cette suppression et l’archive froide ont des chemins distincts, notamment pour le journal de déplacement des fichiers. Un retrait de fichier par l’option vise workspace, sorties et transcripts sélectionnés. Les copies globales NOA et les liens Lessons demandent une vérification séparée de leurs propriétaires. [API de suppression][active-api] · [Manager][active-delete] · [Transaction][active-db] · [Sélection des fichiers][active-files]

Le GC des preuves s’exécute toutes les heures sous verrou consultatif. Il date les snapshots sans liaison, retire ceux qui dépassent la grâce de 24 heures puis marque les empreintes des snapshots restants. Il balaie les fichiers non marqués suffisamment anciens dans les répertoires de blobs et de staging. Les blobs partagés restent tant qu’un snapshot les référence. La grâce s’appuie sur des dates différentes pour les lignes et les fichiers. Le retrait de fichiers a lieu pendant la transaction SQL, avec une frontière de panne entre opérations sur disque et commit. La documentation de télémétrie décrit une purge temporelle manuelle de `llm_context`. Les versions d’objets et uploads multipart abandonnés dépendent aussi de règles du bucket. [Collecte][gc] · [Purge documentée][context-doc] · [Stockage objet][archive-doc]

<a id="données-sensibles"></a>

### 6.1. Données sensibles

Les mesures de taille évitent de persister le contenu dans leur table. Les captures détaillées, les preuves et les transcripts peuvent porter du contenu sensible. Le sink masque les mots de passe des URL. PostgreSQL scelle une liste de colonnes et clés de réglage avec AES-256-GCM et des données associées liées à la colonne ou à la clé. Les en-têtes de preuve scellés restent dans cet état dans le manifeste et nécessitent la clé à la restauration. Les corps sont copiés comme fichiers distincts. Le backend objet impose le chiffrement côté serveur configuré pour le dépôt d’un nouveau paquet. La confidentialité doit donc être lue pour chaque vue et chaque copie. [Masque du sink][logs] · [Scellement][secrets] · [Preuves archivées][evidence-archive] · [Vérification S3][s3]

<a id="sauvegarde-dinstallation"></a>

### 6.2. Sauvegarde d’installation

Le script produit un dump PostgreSQL compressé, en vérifie le flux gzip, et peut ensuite copier le répertoire de données dans un tar distinct. Il refuse d’écraser un dump existant, retire une sortie partielle en cas d’échec de la commande de production et fait tourner séparément les séries de sauvegardes, par défaut sur 14 éléments. Les deux copies sont prises successivement. Le script ne définit pas de point de restauration commun entre dump, fichiers et objets distants. La documentation de stockage demande de préserver l’accès aux objets et les éléments de configuration et de clés associés. Une archive de tâche consomme son paquet à la restauration et laisse des dépendances dans la base hôte, alors qu’une sauvegarde vise la récupération de l’installation. [Sauvegarde et rotation][backup] · [Sauvegarde du stockage froid][archive-doc]

[artex]: https://github.com/JN13012/ARTEX/tree/becc47a58fa8859274a9fcd5cd9e599173f5445b
[norma]: https://github.com/BaaRai/Norma/tree/6f8b270a424f028cd4657b6a91dd92277b13163b
[historique]: https://github.com/JN13012/argos/blob/71317641fc689bf79a28f57e1f2239cd8f319baa/docs/research/references/artex/10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md
[manager]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L462-L502
[snapshot]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L572-L692
[files]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L93-L160
[worker]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L51-L125
[log-main]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/cmd/artex/main.go#L128-L140
[logs]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/logsink.go#L40-L208
[logs-db]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/logs.go#L15-L85
[log-api]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L3417-L3526
[log-ui]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/web/src/app/(main)/system/logs/page.tsx#L49-L120
[activity-write]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/engine.go#L719-L794
[outbox]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/activity_outbox.go#L9-L117
[outbox-start]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L355-L378
[activity-sse]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L3529-L3640
[activity-live]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/broadcast.go#L22-L62
[activity-read]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/exploration.go#L1965-L2086
[llm-wrap]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L552-L588
[llm-wrap-profile]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server.go#L692-L728
[rec]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/llmrec.go#L25-L178
[usage-write]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/llmrec.go#L337-L367
[context]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/context_telemetry.go#L20-L174
[record-setting]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L534-L620
[capture]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/capture.go#L35-L183
[record-write]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/llmrec.go#L341-L429
[rec-call]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/llmrec/llmrec.go#L154-L324
[context-db]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/llm_context.go#L180-L317
[context-doc]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docs/context-telemetry.md#stopping-retention-and-write-cost
[context-fixture]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docs/context-telemetry.md#phase-a-baseline-report--recommendation-on-phases-b-and-c
[usage-cost]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/llm_usage.go#L133-L194
[prices]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/llm_usage.go#L349-L395
[evidence-prepare]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L147-L199
[evidence-db]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L51-L285
[evidence-body]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L34-L117
[evidence-write]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L213-L243
[evidence-read]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L246-L294
[evidence-api]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/finding_traffic.go#L241-L366
[evidence-source]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L532-L702
[evidence-version]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L252-L374
[report-version]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic.go#L704-L724
[report-export]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L121-L145
[report-view]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/report/findings.go#L251-L270
[queue]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L250-L425
[compact]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L18-L138
[archive-begin]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L154-L214
[archive-copies]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L194-L231
[pack]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L577-L699
[s3]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/archivestore/s3.go#L162-L372
[remote]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_remote.go#L15-L163
[archive-commit]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L231-L300
[archive-assets]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L655-L745
[traffic-export]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/archive.go#L55-L152
[formats]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L18-L26
[restore-db]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L161-L336
[evidence-archive]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/finding_traffic_archive.go#L10-L94
[traffic-import]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/archive.go#L154-L257
[extract]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L702-L775
[restore-start]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L303-L360
[archive-check]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/cmd/artex-archive-check/main.go#L24-L65
[restore-flow]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L362-L463
[restore-files]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L246-L356
[restore-refs]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L450-L693
[evidence-install]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L345-L376
[gc]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store.go#L378-L449
[lessons]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/lessons.go#L424-L457
[secrets]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/secrets.go#L24-L118
[jobs-recover]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L385-L396
[stage-recover]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L426-L500
[traffic-recover]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/traffic/traffic.go#L2026-L2160
[manager-recover]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L479-L501
[restore-recover]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L358-L424
[restored-marker]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives.go#L446-L460
[cold-delete]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archives.go#L465-L490
[delete-recover]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L503-L555
[files-journal]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package.go#L65-L83
[archive-doc]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/docs/task-archive-storage.md
[active-api]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/server_mgmt.go#L236-L302
[active-delete]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L1703-L1806
[active-db]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/tasks.go#L601-L712
[active-files]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/manager.go#L1844-L1903
[backup]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/backup.sh#L45-L93
[context-api]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/llm_context.go#L15-L40
[cold-aggregates]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L810-L830
[segments]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L350-L359
[lesson-schema]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/schema.sql#L1568-L1579
[outbox-schema]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/migrations/0006_activity_outbox.sql#L1-L15
[delete-db]: https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/task_archives_restore.go#L750-L808
[norma-transcript]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/transcript/transcript.go#L53-L132
[norma-usage]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/llm/types.go#L153-L184
[norma-archive]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/noaadapter/archive.go#L19-L74
[norma-noa-state]: https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/noaadapter/state_store.go#L76-L180
[historique-c2]: https://github.com/JN13012/argos/blob/71317641fc689bf79a28f57e1f2239cd8f319baa/docs/research/references/artex/10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md#retour-aux-writers-pré-c2
