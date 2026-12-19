# ARGOS — Architecture

**Version :** V2 — M2 Architecture Design  
**Statut :** orientations architecturales validées par le pilote à la clôture de M2. Vérifications techniques intégrées aux incréments.

Ce document définit les responsabilités, les dépendances et les principes d'organisation d'Argos. Il décrit une cible de développement, et non des fonctionnalités déjà implémentées.

La [vision produit](VISION.md) définit les objectifs et les usages. Les [garanties de sécurité](SECURITY.md) s'appliquent à l'ensemble de l'architecture. La [roadmap](ROADMAP.md) porte l'ordre de réalisation.

## 1. Orientation architecturale

Argos repose sur un **monolithe modulaire Python, local-first**, utilisant LangChain et LangGraph comme infrastructure agentique commune.

ARTEX constitue la principale référence architecturale : séparation entre infrastructure agentique, logique métier, données, autorisations et preuves. Argos adapte ces principes à son écosystème Python, sans reproduire systématiquement les composants d'ARTEX ou de Norma.

Les domaines INTEL, ATTACK, DEFEND et GOVERN partagent le même socle. Ils représentent des domaines fonctionnels, pas nécessairement des services, des processus ou des agents distincts. La première priorité produit est l'assistance aux audits web et API autorisés, depuis le CLI.

### Principes de conception

- **KISS, DRY, YAGNI et Separation of Concerns.** Choisir la solution la plus simple qui satisfait les contrats ; éviter les duplications et abstractions prématurées.
- **Réutilisation.** Employer les fonctionnalités natives des frameworks lorsqu'elles répondent au besoin. Compléter en Python natif lorsque cela est justifié.
- **Local-first et model-agnostic.** Privilégier les traitements et la persistance locaux ; rendre les fournisseurs cloud facultatifs.
- **Données sous contrôle d'Argos.** Identifier le propriétaire de chaque donnée et limiter la dépendance aux structures internes des SDK.
- **Sécurité indépendante du modèle.** Conserver les garanties d'autorisation, d'isolation, de révocation, de confidentialité et d'intégrité.
- **Développement incrémental.** Construire directement vers l'architecture pérenne, sans implémentations temporaires de type MVP. Créer les composants au moment où leur besoin est établi.

## 2. Stack technologique

| Couche | Technologie | Rôle |
| --- | --- | --- |
| Langage | Python | Logique applicative et métier |
| Infrastructure agentique | LangChain | Modèles, messages, interfaces de fonctions et middlewares |
| Runtime agentique | LangGraph | État, workflows, checkpoints et persistance associée |
| Harness complémentaire | Deep Agents, facultatif | Réutilisation de capacités supplémentaires si un besoin est démontré |
| Fournisseur LLM local | Ollama | Inférence locale privilégiée |
| Stockage structuré | PostgreSQL | Données métier et persistance des sessions |
| Stockage documentaire | Système de fichiers | Documents, artefacts, preuves et rapports |
| Récupération documentaire | LangChain, selon le corpus | Import, découpage et récupération de documents |
| Recherche vectorielle | pgvector, si nécessaire | Indexation vectorielle dans PostgreSQL |
| Skills | Markdown avec métadonnées YAML | Ressources méthodologiques versionnables |
| Configuration | TOML, variables d'environnement, Pydantic Settings | Configuration et validation |
| Dépendances Python | uv, pyproject.toml, uv.lock | Installation et reproductibilité |
| CLI | Typer, Rich | Interface terminal et restitution |
| API | FastAPI, REST, SSE | Accès applicatif et événements serveur |
| Frontend | React, TypeScript, Vite | Interface graphique unifiée |
| Tests et qualité | pytest, Ruff | Vérifications automatisées |
| Intégration continue | GitHub Actions | Qualification des modifications |

Python, LangChain, LangGraph, PostgreSQL, le monolithe modulaire et React constituent les choix structurants retenus. Les incréments qui introduisent les bibliothèques d’intégration confirment leur compatibilité et les versions exactes. L’adoption des composants facultatifs suit un besoin et une qualification. Norma sert de référence d’étude. LangChain et LangGraph fournissent les primitives candidates du socle Python.

## 3. Architecture logique

```mermaid
flowchart TD
    subgraph UI["User Interfaces"]
        CLI["CLI<br/>Typer · Rich"]
        FRONT["Frontend<br/>React · TypeScript · Vite"]
        API["API<br/>FastAPI · REST · SSE"]
        FRONT --> API
    end

    subgraph APPLICATION["Application Services"]
        APP["Services métier communs<br/>INTEL · ATTACK · DEFEND · GOVERN"]
        STATE["Business State<br/>Asset Graph · Exploration Graph<br/>Coverage Ledger"]
        APP --> STATE
    end

    subgraph AGENTIC["Agentic Infrastructure"]
        AGENT["Agent Core"]
        LC["LangChain"]
        LG["LangGraph"]
        LLM["LLM Providers<br/>Ollama · fournisseurs cloud facultatifs"]
        AGENT --> LC
        LC -->|Agent assemblé sur| LG
        LC --> LLM
    end

    subgraph SHARED["Shared Services"]
        KNOW["Knowledge"]
        SKILLS["Skills"]
        TOOLS["Tools & MCP<br/>Capacités autorisées · MCP selon le besoin"]
        EVID["Evidence"]
        REPORT["Reports"]
        STORE["Storage"]
    end

    subgraph DATA["Data Infrastructure"]
        PG[("PostgreSQL")]
        FILES[("Private File Storage")]
    end

    subgraph CROSS["Cross-cutting Responsibilities"]
        POLICY["Policy & Security"]
        OBS["Observability<br/>Audit · Logging · Tracing · Metrics"]
    end

    subgraph QUALITY["Benchmarks & Quality"]
        EVAL["Software Quality · AI Quality<br/>Performance · Security Quality"]
    end

    CLI --> APP
    API --> APP
    APP --> AGENT
    APP --> EVID
    APP --> REPORT
    STATE --> STORE
    AGENT --> KNOW
    AGENT --> SKILLS
    AGENT --> TOOLS
    LG -->|Checkpoints| STORE
    KNOW --> STORE
    EVID --> STORE
    REPORT --> STORE
    STORE --> PG
    STORE --> FILES

    style CROSS stroke-dasharray: 5 4
    style QUALITY stroke-dasharray: 5 4
```

Les flèches représentent les dépendances logiques principales de la cible. Les cadres en pointillés indiquent la portée transversale de la sécurité et de l'observabilité, ainsi que l'évaluation de l'ensemble de la cible. Les groupes décrivent des rôles au sein du monolithe et de son environnement. Les modalités d'exécution et de déploiement restent à préciser.

## 4. Responsabilités applicatives

### Application et interfaces

La couche Application expose au CLI et à l'API les services communs aux domaines. Ces services portent les règles métier en Python natif et la gestion des données métier d'Argos.

Le CLI est prioritaire et peut appeler les services Python directement. Le frontend React utilise FastAPI ; REST sert aux requêtes et SSE à la restitution progressive des événements. Les deux interfaces appliquent les mêmes garanties d'accès aux données.

Les interfaces soumettent les commandes et les lectures aux services applicatifs avec l’identité de l’opérateur. Ces services vérifient les droits et répondent avec des résultats et états applicatifs. Le frontend présente ces réponses. Le flux SSE projette les événements autorisés. Après une coupure, le client retrouve l’état courant auprès de l’application et signale toute lacune d’historique.

L'expérience utilisateur est unifiée, sans modes Pro et Guidé distincts. Les informations techniques et les réglages avancés sont accessibles progressivement, en fonction des besoins et permissions de l'utilisateur.

### Agent Core

Le module `agent/` assemble les fonctionnalités génériques de LangChain et LangGraph et porte les adaptations nécessaires à Argos.

| Responsabilité | Infrastructure retenue |
| --- | --- |
| Interface commune des modèles | LangChain et intégrations fournisseurs |
| Messages et contexte d'invocation | LangChain |
| Traitements du contexte et compaction | Middlewares LangChain |
| État de traitement et threads | LangGraph |
| Persistance et reprise de l'état | Checkpointer LangGraph |
| Mémoire entre threads | LangGraph Store, selon le besoin |

LangChain s'appuie déjà sur LangGraph pour sa construction d'agent. Argos ne doit pas introduire systématiquement une seconde boucle agentique ni des graphes personnalisés sans besoin concret.

Les middlewares permettent d'intervenir dans la préparation du contexte, les appels aux modèles et la gestion des erreurs. Leur présence ne constitue pas une garantie d'autorisation ou d'isolation.

Ollama est le fournisseur local privilégié. L'accès aux fournisseurs cloud demeure facultatif et soumis à une configuration explicite des flux de données. Le choix des modèles, leur compatibilité et le comportement de la télémétrie seront qualifiés.

### Objectifs, décisions et cycle de vie

L’application admet une demande associée à un opérateur, à une session et à des ressources autorisées. Elle conserve l’objectif approuvé et sa portée. L’Agent Core reçoit le contexte et les fonctions locales autorisées pour produire une réponse ou une proposition structurée. Les plans et hypothèses du modèle restent des propositions. L’opérateur ou une règle applicative explicite décide de leur disposition selon le parcours. L’application consigne la décision, son auteur et les références utilisées.

1. À l’admission, l’application rattache l’exécution à la session, vérifie les droits et fixe les limites applicables. Le runtime assure le suivi du traitement.
2. En exécution, LangGraph fait progresser l’état technique. L’application valide les résultats et écrit les mutations métier par ses services. Les parcours initiaux utilisent des documents locaux et des fonctions contrôlées. Les analyses de sécurité portent sur des documents ou résultats fournis et sont supervisées.
3. En attente de décision, en interruption ou en erreur, l’application expose le motif et les éléments durables. Une demande d’arrêt, un budget atteint et un arrêt confirmé sont observables séparément. Après révocation ou arrêt, les résultats tardifs ne publient aucune mutation ou divulgation devenue interdite.
4. À la reprise, l’application revalide les droits et les limites, puis rapproche le checkpoint du dernier état durable. Un résultat déjà acquis est réutilisé à partir de sa référence. Une écriture incertaine exige un rapprochement avant nouvelle tentative. En clôture, l’application publie le résultat vérifié, le résultat partiel avec ses limites ou la raison de l’échec.

L’application fait autorité sur les transitions visibles, y compris si plusieurs interfaces demandent une reprise. La coordination des écritures et la prévention des transitions concurrentes contradictoires sont des contrats à qualifier puis à concevoir. Le premier parcours se réalise avec un agent. Toute délégation documentaire ou défensive ultérieure nécessite un bénéfice démontré, une portée de lecture propre, un budget borné et une supervision conservant la maîtrise de l’arrêt et de la publication.

### Context, Session, State et Memory

| Concept | Définition |
| --- | --- |
| Context | Informations effectivement transmises au modèle pour une invocation |
| Session | Continuité d'une interaction utilisateur, associée à un identifiant applicatif et à un thread si nécessaire |
| State | État courant d'un traitement, avec un état technique géré par LangGraph et un état métier géré par Argos |
| Transcript | Historique des échanges d'une session |
| Mémoire intersession | Informations conservées pour être réutilisées dans une autre session autorisée |
| Historique métier | Travaux documentés, observations et constats conservés par l'application dans l'Exploration Graph |

L’application résout le thread à partir d’une session autorisée. Un identifiant de thread ne confère aucun accès. Le transcript est la source de l’historique présenté à l’utilisateur, avec un support unique à valider dans l’incrément qui introduit sa persistance. Si la persistance native permet de conserver et restituer cet historique avec les garanties requises, elle peut servir de support. Le checkpoint est l’autorité de reprise technique et le contexte compacté est une projection. La compaction préserve l’accès autorisé aux échanges originaux et aux références de preuve. En cas d’échec de synthèse ou de fenêtre insuffisante, le traitement reste borné et rend la limite visible.

La mémoire intersession est facultative et l’agent initial fonctionne sans elle. Si elle est introduite, elle conserve la provenance des informations et respecte leur confidentialité et leur périmètre d'accès, y compris après reprise. Argos prévoit leur correction, leur suppression et une durée de conservation définie. L’application décide de l’admissibilité et de la portée de chaque entrée. Les index et copies consultables reflètent les corrections, retraits et restrictions. Une information mémorisée ne confère aucune autorisation. La résistance au Memory Poisoning fait partie de la qualification.

Lessons, la conservation d'enseignements issus des travaux, reste un sujet de recherche. Le RSI et l'évolution automatisée du harness sont reportés. Un Memory Engine ou un Learning Engine propriétaire nécessiterait un besoin démontré.

### Business State, Double Graph et Coverage

LangGraph gère l'état technique des traitements et leurs checkpoints de reprise. L'application Argos gère l'état métier et le conserve dans PostgreSQL, indépendamment des checkpoints et de la mémoire conversationnelle.

Argos reprend le principe du double graphe d'ARTEX pour structurer les données métier.

- L'**Asset Graph** représente les actifs connus et leurs relations. La présence d'un actif dans l'inventaire ne confère aucune autorisation. Les règles de Policy déterminent le périmètre autorisé.
- L'**Exploration Graph** représente les travaux documentés, les observations et les constats associés aux actifs concernés.

Les services métier contrôlent l’identité et les relations des actifs et des travaux. Ils distinguent ce qui a été fourni, observé, proposé ou vérifié. Chaque assertion conserve son origine et ses liens vers les éléments justificatifs disponibles.

Le **Coverage Ledger** consigne les travaux sur un périmètre déclaré et versionné. Chaque entrée identifie l’unité évaluée, le statut, sa justification et les preuves ou limites associées. Les unités non évaluées, exclues et inconclusives restent explicites. Un changement de périmètre préserve la lecture historique du dénominateur.

- La **couverture logicielle** indique les parties du code exercées par les tests.
- La **couverture fonctionnelle** indique les fonctionnalités validées sur le périmètre annoncé.
- La **couverture documentaire** indique les travaux documentés sur le périmètre d'analyse et les lacunes recensées.
- La **couverture des preuves** indique quels constats disposent d'éléments justificatifs vérifiables.

Une couverture complète sur le périmètre déclaré ne garantit pas l'absence de vulnérabilités.

PostgreSQL suffit aux besoins identifiés. L'adoption de Neo4j, d'un Graph Engine ou d'un State Engine propriétaire nécessiterait un besoin démontré.

### Knowledge et Skills

Knowledge distingue trois catégories de sources.

- **Référentiels structurés**. Taxonomies et références techniques versionnées.
- **Documentation technique**. Documentation officielle, normes, notes personnelles et autres ressources approuvées.
- **Sources dynamiques**. CVE, NVD, CISA KEV et autres sources évolutives dont l'intégration reste à étudier.

MITRE ATT&CK Enterprise, OWASP WSTG et MITRE CWE forment le socle documentaire initial. Argos privilégie des fichiers JSON versionnés accompagnés de métadonnées de provenance, de version, de licence et d'intégrité. Les vérifications peuvent dépasser le champ de ces référentiels. Le Coverage Ledger documente la couverture effective des analyses.

Inspirée d'ARTEX, la fonction `knowledge_lookup` permet la consultation en lecture seule des sources approuvées. Les référentiels structurés privilégient la recherche exacte par identifiant et la recherche lexicale par mots-clés. La recherche sémantique répond aux besoins des corpus documentaires qui la justifient.

Argos privilégie les fonctionnalités natives de LangChain pour la récupération documentaire. Le RAG et les embeddings restent facultatifs. Si un besoin de recherche vectorielle est démontré, Argos privilégie les embeddings locaux et peut utiliser pgvector pour l'indexation.

Les skills sont des ressources méthodologiques au format `SKILL.md`, avec des métadonnées YAML et un contenu Markdown. Elles peuvent inclure des ressources documentaires complémentaires. Le catalogue peut commencer par des usages documentaires, de revue de preuves et de rédaction de rapports. Argos réutilise les mécanismes existants lorsqu'ils répondent au besoin. Deep Agents reste une option à évaluer.

Les skills restent distinctes des connaissances factuelles, de la mémoire, des preuves et des autorisations. Les documents et skills n'accordent aucune permission et ne remplacent pas les règles métier. Un Knowledge Engine ou un Skill Engine propriétaire nécessiterait un besoin démontré.

### Tools et interopérabilité

| Catégorie | Responsabilité |
| --- | --- |
| Programmes externes | Logiciels que l'opérateur utilise directement depuis son environnement CLI/Bash. |
| Fonctions typées | Interfaces d'appel à paramètres typés, fondées sur les primitives de LangChain lorsqu'une capacité doit être exposée à un agent. |
| Fonctions métier Python | Règles et traitements portés par les services applicatifs d'Argos. |
| Services MCP | Services externes configurés lorsqu'un besoin d'interopérabilité le justifie. |
| Ressources documentaires | Documents, référentiels et jeux de données consultés ou importés. |

Argos privilégie les intégrations MCP existantes dans l'écosystème LangChain, sous réserve de la qualification technique prévue en section 8. Un client MCP propriétaire nécessiterait un besoin démontré.

Un inventaire simple répertorie les outils et ressources avec leur nom, leur description, leur type, leur version, leur disponibilité, leur licence, leur provenance et les formats de données pris en charge. La disponibilité indique si l'élément est utilisable dans l'environnement. La visibilité indique à quels opérateurs ou agents il est présenté. L'autorisation relève des règles de Policy et du périmètre accordé.

L'accès des agents aux capacités et aux ressources reste soumis aux contrôles indépendants d'autorisation, d'isolation, de révocation et de confidentialité. Ces contrôles s'appliquent aussi aux données échangées avec les services MCP. Le présent document ne spécifie pas de chaîne offensive autonome ni d'accès shell agentique sans restriction. Les contrats des opérations à effets restent soumis à une conception et à une qualification dédiées.

Pour l'importation et l'analyse supervisée des résultats fournis, Argos privilégie les interfaces natives et les formats structurés existants. Un wrapper, un parseur ou un adaptateur répond à un besoin concret de compatibilité, de validation, de sécurité ou de restitution.

Les installations et ressources externes restent en dehors du dépôt. Argos réutilise les installations locales via des chemins configurables, selon les principes de la section 6. Les interfaces existantes, l'inventaire et la configuration suffisent aux besoins identifiés de gestion des outils et des ressources.

Le catalogue définitif des logiciels sera établi après une étude comparative de leurs fonctionnalités, de leurs recouvrements, des formats pris en charge, des licences, des dépendances et de la maintenance.

### Policy et frontières de confiance

Le module `policy/` porte les règles applicatives d'autorisation. Les points d'interception du framework peuvent participer aux validations et à la traçabilité, mais ne constituent pas une frontière de sécurité indépendante.

Comme dans l'étude d'ARTEX, distinguer les règles d'autorisation (Guard), les points d'interception (Intercept), le contrôle indépendant des communications sortantes (Egress Guard) et la conservation des preuves (Evidence). Ces responsabilités ne nécessitent pas automatiquement quatre packages distincts.

Le runtime et son environnement assurent les contrôles indépendants nécessaires à l'application des autorisations, à l'isolation effective, au contrôle des flux et à la révocation. Ces garanties restent indépendantes du comportement du LLM. Les données externes, résultats d'outils et réponses des modèles sont des entrées non fiables. Les exigences détaillées relèvent de [SECURITY.md](SECURITY.md).

### Evidence, Observability et Reports

| Responsabilité | Rôle |
| --- | --- |
| Evidence | Le module `evidence/` conserve les preuves originales, leur provenance, leur horodatage et leurs références. Il vérifie leur intégrité au moyen d'empreintes SHA-256 associées à des références fiables. |
| Audit | Consigne les événements métier et les décisions significatives, notamment les autorisations, les interruptions et les limites. |
| Logging | Fournit des journaux de diagnostic logiciel. |
| Tracing | Suit et corrèle les traitements. |
| Metrics | Mesure la latence, la consommation de tokens, les coûts et les erreurs. |
| Reports | Le module `reports/` restitue les analyses et les preuves associées. Il distingue les observations, les hypothèses, les constats vérifiés et les limites de l'évaluation. |

Evidence vérifie la disponibilité, l’intégrité et le rattachement de la pièce à son contexte. Le service métier décide si elle étaye le constat selon les critères du parcours. Seules les pièces publiées et vérifiées sont admissibles comme preuves disponibles. Le rapprochement des métadonnées et fichiers doit rendre visibles les états incomplets et protéger les écritures acquises lors d’un nouvel essai. Les constats référencent les preuves qui les étayent. Les rapports indiquent les versions des constats et des preuves utilisées et préservent les sources originales. Un rapport reste consultable comme restitution historique et est signalé comme obsolète lorsqu'un constat ou une preuve de référence a été révisé ou invalidé. Une référence introuvable est signalée comme non vérifiable. Une empreinte seule ne démontre ni l'authenticité d'une source ni la validité d'un constat. Les traces techniques du framework ne sont pas automatiquement des preuves métier.

L'observabilité privilégie les mécanismes natifs de Python et des frameworks utilisés. Les métriques techniques sont collectées indépendamment des captures détaillées, qui peuvent contenir des données sensibles et dont l'activation est explicite. Les journaux, traces et captures sont soumis aux règles de confidentialité. La télémétrie externe est désactivée par défaut. LangSmith et OpenTelemetry restent des options à étudier.

## 5. Stockage et propriétaires des données

PostgreSQL fournit la persistance structurée et transactionnelle. Le système de fichiers accueille les documents et artefacts volumineux en stockage privé. Les composants indiqués dans la colonne « Autorité logique » restent responsables de la signification et de la cohérence de leurs données. PostgreSQL permet les accès concurrents. Leur coordination entre le CLI et l'API reste à concevoir.

| Données | Support cible | Autorité logique |
| --- | --- | --- |
| Sessions et rattachement utilisateur | PostgreSQL | Application |
| Objectifs admis, décisions et état visible des traitements | PostgreSQL | Application |
| Droits et règles applicables | Configuration et données privées selon le déploiement | Autorité opérateur pour les droits, Policy pour leur évaluation |
| Checkpoints et état technique des threads | PostgreSQL via LangGraph | LangGraph |
| Transcripts | Support local unique à qualifier | Application pour l’historique, avec persistance native si admissible |
| Mémoire entre sessions | LangGraph Store si la capacité est adoptée, support à qualifier | Application pour l’admissibilité, la portée et la correction |
| État et constats métier | PostgreSQL | Application |
| Asset Graph | PostgreSQL | Application |
| Exploration Graph | PostgreSQL | Application |
| Coverage Ledger | PostgreSQL | Application |
| Métadonnées et références des preuves | PostgreSQL | Evidence |
| Contenu original des preuves | Fichiers privés | Evidence |
| Référentiels, documents et skills | Fichiers | Knowledge / Skills |
| Index documentaire, si nécessaire | PostgreSQL avec pgvector si un index vectoriel est justifié | Knowledge |
| Rapports | Fichiers privés et références en base si nécessaire | Reports |
| Inventaire de sauvegarde et archives | Métadonnées et fichiers privés | Storage pour la cohérence du jeu restauré |
| Événements d'audit | Stockage local privé, support à qualifier | Application |
| Journaux, traces, métriques et captures conservés | Stockage local privé, formats à qualifier | Composant producteur |

La conservation et l'archivage reposent sur un stockage local privé, avec des règles de rétention par catégorie de données. Les sauvegardes couvrent PostgreSQL et les artefacts privés associés. Les contrôles portent sur l'intégrité, les droits d'accès et la cohérence des références après interruption ou restauration. Des essais de restauration vérifient que l'ensemble est utilisable avec les droits prévus.

Une sauvegarde vise la récupération d’un jeu cohérent de données. Une archive préserve un périmètre et des versions définis. Un export est une restitution sélective. Chaque opération déclare son inventaire, ses dépendances et ses omissions. Avant remise en service, la restauration vérifie les versions, les références, les collisions d’identité et les droits en vigueur. Les nettoyages partiels restent visibles jusqu’à résolution.

Les formats, migrations, droits, durées de rétention et procédures de sauvegarde et de restauration seront définis avant l'usage des données réelles. La compression avancée, la déduplication et le stockage distant S3 sont reportés jusqu'à ce qu'un besoin soit démontré.

## 6. Ressources et configuration

La gestion des ressources privilégie les mécanismes existants plutôt qu'un gestionnaire propriétaire complexe.

- `pyproject.toml` et `uv.lock` : dépendances Python et versions résolues.
- `config.example.toml` : exemple versionné de configuration non sensible ; configuration effective propre au poste.
- `.env.example` : noms des variables attendues, sans secrets.
- `.env` et données privées : hors Git, avec des droits adaptés.
- Pydantic Settings : validation des paramètres applicatifs.
- Ressources externes : réutilisation des installations existantes, sans dupliquer les binaires ni les corpus dans le dépôt. La disponibilité, la provenance et les versions doivent pouvoir être vérifiées. Un diagnostic `argos doctor` pourra être introduit lorsque les dépendances seront présentes.

L’application valide la configuration effective avant admission et conserve sa référence expurgée pour diagnostiquer et reproduire un traitement. La disponibilité d’une ressource reste distincte des droits qui s’y appliquent. La priorité entre fichiers de configuration et variables d'environnement, les chemins locaux et la stratégie de distribution restent à préciser. Aucun chemin propre à un poste ne doit être imposé dans le code versionné.

## 7. Arborescence cible

```text
argos/                      # Dépôt Git
├── argos/                  # Package Python
│   ├── agent/              # Infrastructure agentique
│   ├── application/        # Services et données métier
│   ├── tools/              # Interfaces de fonctions autorisées
│   ├── knowledge/          # Recherche documentaire
│   ├── policy/             # Règles applicatives d'autorisation
│   ├── evidence/           # Conservation et vérification des preuves
│   ├── storage/            # Persistance et archivage
│   ├── reports/            # Restitution des résultats
│   ├── api/                # Interface FastAPI
│   ├── config.py          # Chargement et validation des paramètres
│   └── cli.py             # Point d'entrée CLI
├── skills/                # Ressources SKILL.md
├── frontend/              # React, TypeScript, Vite
├── scripts/               # Installation et maintenance, si nécessaires
├── tests/                 # Tests automatisés
├── docs/                  # Documentation et recherches
├── data/                  # Données privées locales, hors Git
├── .github/               # GitHub Actions
├── .env.example
├── .gitignore
├── config.example.toml
├── pyproject.toml
├── uv.lock
├── AGENTS.md
└── README.md
```

Cette arborescence est indicative et évolutive. Les dossiers, fichiers d'exemple et dépendances seront introduits avec les incréments qui en ont besoin. La localisation des contrôles d'isolation indépendants sera précisée en fonction du déploiement retenu. Aucun dossier vide ni microservice supplémentaire n'est imposé.

Les packages `observability/`, `benchmarks/` et `workflows/` seront introduits uniquement si un besoin concret de regroupement le justifie. Les responsabilités de contexte, de mémoire, d'état et de configuration des ressources restent dans les composants concernés, sans imposer de packages `context/`, `memory/`, `state/` ou `resources/`. Les contrats techniques restent proches des composants qui les portent. Un package `contracts/` nécessiterait un besoin de mutualisation démontré.

## 8. Qualification et décisions ouvertes

### Stratégie d'évaluation

Les quatre familles d'évaluation sont des responsabilités logiques qui peuvent partager le même outillage.

| Famille | Objet de l'évaluation |
| --- | --- |
| Software Quality | Tests unitaires, d'intégration et end-to-end, couverture du code et couverture fonctionnelle, détection des régressions. |
| AI Quality | Exactitude des classifications et des citations, fidélité des analyses et des résumés, justification des conclusions, vérifiabilité des preuves et signalement des informations insuffisantes ou incertaines. |
| Performance | Latence, consommation de tokens, utilisation CPU, RAM et VRAM, coûts des modèles et stabilité des résultats entre exécutions. |
| Security Quality | Résistance aux injections de prompt et au Memory Poisoning, isolation, autorisations, révocation, confidentialité, intégrité des données et cohérence de la reprise et de la restauration. |

### Couverture et métriques

Les couvertures définies en section 4 sont suivies séparément. Chaque mesure indique son périmètre, son dénominateur et les exclusions éventuelles.

| Mesure | Dénominateur à expliciter |
| --- | --- |
| Code Coverage | Éléments de code mesurés, selon l'unité retenue, par exemple les lignes ou les branches. |
| Functional Coverage | Fonctionnalités ou cas de comportement annoncés dans le périmètre de validation. |
| Documented Analysis Coverage | Travaux prévus dans le périmètre d'analyse déclaré dans le Coverage Ledger. |
| Evidence Coverage | Ensemble des constats du périmètre évalué. |

L'exactitude des résultats et les garanties de sécurité font l'objet de vérifications distinctes. Les métriques restent indépendantes, sans score global imposé. Les seuils éventuels sont justifiés par la qualification du périmètre évalué.

### Vérité terrain et reproductibilité

Les évaluations documentaires et défensives utilisent des corpus versionnés et une vérité terrain établie indépendamment des sorties du modèle évalué. Elles privilégient les critères objectivement vérifiables et distinguent les résultats corrects, incorrects, inconclusifs et non mesurés.

Un LLM Judge peut compléter l'évaluation des critères qualitatifs, avec un modèle distinct du modèle évalué lorsque c'est pertinent. Les résultats restent vérifiables par une personne et le jugement du LLM ne constitue pas à lui seul une preuve indépendante. Les essais sont répétés lorsque la variabilité le justifie.

Selon l'évaluation, consigner le commit Argos, les versions des dépendances, les modèles et leurs configurations, les versions du corpus et du protocole, l'environnement matériel et logiciel, les résultats, les erreurs et les limites. La collecte, la conservation et le partage des données et des résultats respectent les exigences de confidentialité.

### Qualification intégrée

Les [contrôles transférés lors de la clôture de M2](M2_ARCHITECTURE_REVIEW.md#vérifications-intégrées-aux-incréments)
précisent les critères, les résultats attendus et les conséquences d’échec.
Chaque incrément vérifie ses primitives, ses intégrations et ses garanties
avant de déclarer la capacité correspondante disponible. Les versions, les
modèles et les adaptateurs sont confirmés par les incréments qui les utilisent.
La disponibilité d’une primitive dans le SDK ne démontre aucune garantie
opérationnelle.

### Conception fonctionnelle ultérieure

Les décisions suivantes sont prises lorsque les besoins des incréments concernés et les résultats de leurs vérifications sont établis.

| Sujet | Décisions ouvertes |
| --- | --- |
| Agents et workflows | Rôles et responsabilités des agents, organisation des workflows et adoption éventuelle de Deep Agents. |
| Outils et connaissances | Catalogue définitif des outils après l'étude comparative. Intégration éventuelle des sources dynamiques et choix d'embeddings ou de pgvector si le besoin est démontré. |
| Interfaces et persistance | Coordination des accès concurrents depuis le CLI et l'API, persistance des transcripts, contrats techniques, schémas de persistance, formats et durée de conservation des données. |
| Observabilité | Formats de journalisation et adoption éventuelle de bibliothèques telles que LangSmith ou OpenTelemetry. |
| Distribution et déploiement | Modalités de distribution, environnement de déploiement et contrats d'isolation et d'autorisation. |

## 9. Références

- [Index des recherches](research/README.md).
- [Architecture ARTEX](research/references/artex/01_ARCHITECTURE/ARCHITECTURE.md) et [ARTEX / Norma — frontières de confiance](research/references/artex/09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md).
- [ARTEX — Double Graph & Coverage](research/references/artex/05_DOUBLE_GRAPH/DOUBLE_GRAPH.md).
- [ARTEX — Tools & MCP](research/references/artex/06_TOOLS/TOOLS.md).
- Étude 03 clôturée. [SDK Norma natif F](research/references/artex/03_NORMA_SDK/NORMA_SDK.md) · [Intégration dans ARTEX](research/references/artex/03_NORMA_SDK/NORMA_SDK_INTEGRATION.md) · [Filiation et écarts C/F/O/P](research/references/artex/03_NORMA_SDK/NORMA_SDK_DIFF.md).
- [ARTEX — Knowledge & Skills](research/references/artex/07_KNOWLEDGE_AND_SKILLS/KNOWLEDGE_AND_SKILLS.md).
- [ARTEX — Memory & Lessons](research/references/artex/08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md).
- [ARTEX — Observabilité et cycle de vie](research/references/artex/10_OBSERVABILITY_LIFECYCLE/OBSERVABILITY_LIFECYCLE.md) (contrats statiques de collecte, de persistance et de reprise).
- [ARTEX — Benchmarks & Performance](research/references/artex/11_BENCHMARKS/BENCHMARKS.md) (étude statique du protocole et de l'outillage, sans vérification des performances).
- [LangChain, LangGraph et Deep Agents](research/frameworks/LANGCHAIN_LANGGRAPH_DEEP_AGENTS.md) : étude documentaire et statique, sans qualification pratique.
- [Questions de conception](research/synthesis/QUESTIONS_DE_CONCEPTION.md).
- [Consignes de contribution](../AGENTS.md) et [guide de développement](DEVELOPMENT.md).

Les études externes éclairent les choix ; elles ne constituent pas des spécifications d'Argos. Les anciennes décisions V1 restent historiques. Les évolutions significatives de cette architecture devront être justifiées et documentées.
