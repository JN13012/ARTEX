# ARTEX — Knowledge & Skills

## 1. Périmètre de l’étude

Revue documentaire et lecture statique d’ARTEX au commit `becc47a58fa8859274a9fcd5cd9e599173f5445b` et de son SDK Norma v0.4.12 au commit `6f8b270a424f028cd4657b6a91dd92277b13163b`.

Cette étude distingue les fonctionnalités documentées, les structures observées dans les sources et les garanties qui restent à qualifier. Elle ne constitue pas un guide d'exécution de tests offensifs.

## 2. Séparation des responsabilités

| Composant | Responsabilité | Propriétaire |
| --- | --- | --- |
| Knowledge pack | Taxonomies et références stables | ARTEX |
| Knowledge lookup | Consultation locale des référentiels | ARTEX |
| Skill registry | Chargement et représentation des skills | Norma |
| Contenu des skills | Instructions et ressources documentaires | ARTEX |
| Skill usage | Suivi des utilisations | ARTEX |
| Autorisation et isolation | Contrôles distincts des connaissances | ARTEX et environnement d’exécution |

Un référentiel décrit des concepts. Une skill contient des instructions. Ni l'un ni l'autre ne constitue une preuve, une permission ou une garantie de couverture.

## 3. Knowledge pack

Le pack embarqué dans le binaire contient les référentiels suivants. Le manifeste `sources.json` indique une récupération et une génération le 24 novembre 2026.

| Source | Identifiant | Entrées | Licence ou conditions |
| --- | --- | ---: | --- |
| MITRE ATT&CK Enterprise | `attack` | 706 | MITRE ATT&CK Terms of Use |
| OWASP Web Security Testing Guide | `wstg` | 133 | CC-BY-SA-4.0 |
| MITRE Common Weakness Enumeration | `cwe` | 956 | MITRE CWE Terms of Use |
| Total | | 1 795 | |

Ces chiffres décrivent le corpus étudié, pas les versions les plus récentes des référentiels publics.

### Structure des fichiers

```text
knowledge/
├── README.md
├── NOTICE
├── knowledge.go
├── knowledge_test.go
├── data/
│   ├── attack.json
│   ├── wstg.json
│   ├── cwe.json
│   └── sources.json
└── licenses/
```

Le générateur est situé dans `scripts/knowledge/build.py`. Les données sont produites à partir des sources officielles et enregistrées dans Git. Le manifeste conserve les URL, licences, dates de récupération, empreintes SHA-256 des sources et nombres d’entrées.

Le modèle `Entry` comprend les champs `id`, `name`, `category`, `status`, `description`, `truncated` et `url`. Certains champs sont facultatifs. Les descriptions sont abrégées ; le marqueur `truncated` signale les coupes et l’URL renvoie à la source complète.

Les données conservent leurs licences propres, distinctes de la licence AGPL-3.0 d’ARTEX. Le respect des conditions de redistribution doit être vérifié avant toute réutilisation.

### Portée des empreintes

Le générateur calcule le SHA-256 sur les octets de chaque source récupérée et reporte l'empreinte dans les métadonnées du fichier produit et du manifeste. Celui-ci déclare 706 entrées ATT&CK, 133 WSTG et 956 CWE. Le chargeur lit les trois fichiers embarqués et déduit leurs nombres d'entrées des tableaux décodés. Ses contrôles portent sur leur structure et leurs identifiants. La comparaison des empreintes des sources amont avec les octets d'origine reste à établir. [Générateur](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/knowledge/build.py#L53-L69) · [Écriture des métadonnées](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/scripts/knowledge/build.py#L199-L228) · [Manifeste](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/knowledge/data/sources.json#L1-L38)

## 4. Consultation des connaissances

Le package `knowledge` embarque les trois fichiers de données avec `embed.FS`. Il expose des fonctions de chargement, de consultation par identifiant et de recherche textuelle. Le README identifie `knowledge_lookup` comme l’interface de consultation en lecture seule.

La recherche privilégie les identifiants exacts ; elle normalise la casse et les espaces et utilise une recherche par mots-clés assortie d’un classement. Elle borne le nombre de résultats et peut restituer le nombre total de correspondances. Aucun calcul d’embeddings ni accès réseau n’est nécessaire à cette consultation.

Les tests versionnés portent sur le chargement des sources, les identifiants exacts, la normalisation, la recherche textuelle, les limites, les erreurs, le classement et la présence de noms et d’URL.

**Limites :** la recherche lexicale ne garantit pas la pertinence sémantique ; un extrait abrégé ne remplace pas le document officiel. L’absence de résultat ne prouve pas l’absence d’une faiblesse ou d’un risque. Une référence trouvée ne valide pas un constat.

### Chargement, recherche et oracles

`Default` mémorise le résultat de `Load` à la première demande, y compris une erreur. `Load` échoue pour le pack entier si un fichier est illisible, si son JSON est invalide, si le nom déclaré diffère du nom attendu ou si la liste est vide. Il refuse aussi les entrées sans identifiant ou nom et les doublons d'identifiant au sein d'une source après normalisation. [Chargement](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/knowledge/knowledge.go#L54-L123)

`Search` travaille sur une source par appel. Il rejette une source inconnue et une requête vide. Un identifiant exact normalisé donne une entrée et un total de un. Dans la voie lexicale, tous les termes doivent apparaître comme sous-chaînes dans les champs concaténés. Le classement favorise le préfixe du nom, puis sa présence dans le nom et le préfixe de l'identifiant, avec départage par identifiant. Le total est calculé avant découpage. Une limite non positive donne cinq résultats au maximum et toute limite supérieure à vingt est ramenée à vingt. [Recherche](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/knowledge/knowledge.go#L164-L241)

Les neuf fonctions de test du package ont été lues statiquement. Elles vérifient notamment le nombre de sources et les tailles minimales des sources parcourues, l'identifiant exact, la normalisation, le classement sur fixture, les bornes, les erreurs et la présence de noms et d'URL. La présence d'une URL est une assertion sur les données, avec une portée distincte de l'exactitude de la citation et de l'accessibilité de sa destination. [Tests du package](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/knowledge/knowledge_test.go#L17-L171)

### Contrat de consultation côté ARTEX

L'interface hôte déclare `source` et `query` requis et accepte une limite facultative. Le gestionnaire décode le JSON, demande le pack embarqué, puis passe au moteur la source mise en minuscules sans espaces périphériques et la requête. Une erreur de décodage, de chargement ou de recherche devient un résultat d'erreur de l'outil, avec erreur Go nil. Une réponse normale projette la source normalisée, la requête débarrassée de ses espaces périphériques, les entrées retenues et le total. La lecture se fait sur le pack embarqué. [Contrat hôte](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/knowledge_tool.go#L12-L49)

Les cinq fonctions de test de l'hôte vérifient des éléments de la projection pour un identifiant exact et une recherche lexicale, le plafond et le total, trois refus d'entrée et le marqueur de lecture seule. La preuve du dernier test porte sur le marqueur exposé par le constructeur. Le cas d'erreur de chargement du pack reste couvert par lecture du contrat. [Assertions de l'hôte](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/knowledge_tool_test.go#L9-L90) · [Étude 06](../06_TOOLS/TOOLS.md#outil-knowledge-lookup)

## 5. Périmètre des référentiels

| Référentiel | Nature | Situation dans le pack étudié |
| --- | --- | --- |
| ATT&CK | Taxonomie des techniques adverses | Embarqué |
| WSTG | Guide de sécurité web | Embarqué sous forme d’entrées abrégées |
| CWE | Classification de faiblesses | Embarqué |
| OWASP Top 10 et API Top 10 | Sensibilisation et classification des risques | Pas de source dédiée dans le pack |
| OWASP ASVS | Exigences de vérification | Pas de source dédiée dans le pack |
| NVD, CISA KEV, OSV | Sources évolutives de vulnérabilités | Explicitement exclues du pack statique |
| Nuclei Templates | Ressources propres à un logiciel tiers | Distinctes du knowledge pack |

L'absence de source dédiée ne signifie pas que les concepts correspondants sont absents des autres documents. La documentation ne démontre pas qu’ARTEX impose une liste exhaustive de vérifications ni un ordre universel.

## 6. Skills

Le dépôt contient 11 répertoires avec un fichier `SKILL.md` : `api-recon`, `api-security`, `bbot-recon`, `codeaudit`, `edr-bypass-re`, `patch-diff`, `php2shell`, `playwright-cli`, `rea`, `scopesentry` et `third-party-code-review`.

Cet inventaire décrit les ressources présentes au SHA étudié, sans établir leur disponibilité effective, leur qualité, leur innocuité ou leur exhaustivité. Les procédures opérationnelles ne sont pas reproduites dans cette étude.

### Format et gestion

Norma définit le type `Skill`, un registre indexé par nom et la fonction `LoadDir`. Le format est Markdown avec métadonnées YAML. Le parseur reconnaît notamment `name`, `description`, `license`, `compatibility`, `when_to_use` et des déclarations MCP ; la présence d’un champ reconnu ne signifie pas qu’il est obligatoire dans chaque skill.

Les répertoires peuvent contenir des références et des ressources logicielles complémentaires. Les déclarations de visibilité ou de dépendances MCP ne constituent pas une autorisation indépendante d’exécution.

ARTEX ajoute des fonctions de gestion et de suivi, notamment dans `db/skill_usage.go`, `server/skill_usage.go`, `db/skill_gaps.go` et `server/skill_gaps.go`. La fréquence d’utilisation ne prouve pas la qualité d’une skill. Les tests de visibilité, de front matter, d’erreurs et d’import existent dans le dépôt ; ils n’ont pas été exécutés pour cette revue.

### Tolérance de chargement dans Norma

`LoadDir` remonte l'erreur de lecture du répertoire racine. Il examine les enfants directs, en recherchant `SKILL.md` dans les sous-répertoires et les fichiers `.md` à la racine. Les fichiers individuels illisibles sont ignorés. Si le nom manque, le nom de l'entrée du répertoire sert de repli après retrait du suffixe `.md`. Avec un en-tête délimité et un YAML invalide, les métadonnées restent vides et le corps est conservé. Pour les alias, `when_to_use` sert de repli lorsque `whenToUse` est vide, et `mcp` lorsque `mcps` vaut nil. Ces comportements relèvent des primitives du SDK. [Chargement et parseur](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/skill/skill.go#L207-L318)

### Portée des traces ARTEX

L'écriture d'une ligne de suivi peut échouer et renvoie une erreur au site appelant. La ligne porte notamment le nom, les identifiants contextuels disponibles, la longueur des arguments et l'indicateur `found`. Le code convertit les identifiants numériques non positifs et certaines chaînes vides en valeurs SQL nulles. L'agrégat général compte les lignes résolues par nom et compte les tâches distinctes via les identifiants renseignés. Le rapport des lacunes groupe les lignes par nom, agent et catégorie issue de la jointure vers la tâche. Il affiche les groupes ayant au moins un échec enregistré et compte les résolutions dans ces mêmes groupes. Ces agrégats portent sur les écritures présentes et sur les clés stockées. Une mesure exhaustive et l'attribution à une version précise du document restent à établir. [Écriture et agrégat](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/skill_usage.go#L17-L75) · [Rapport des lacunes](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/skill_gaps.go#L9-L51)

### Interprétation et consultation des traces

Dans la voie instrumentée examinée, l'écriture précède le retour de l'outil et peut donc précéder un échec. La présence d'une ligne avec `found` atteste une résolution de nom par le registre interrogé à cet instant. Un JSON illisible ou un nom vide ne génère pas de ligne dans cette voie. L'absence de base laisse l'outil sans ce suivi, et une erreur d'insertion est journalisée. La ligne conserve la longueur en octets des arguments et une clé nominale, de préférence le nom du répertoire lors d'une résolution. Elle ne contient pas d'empreinte du contenu ni de statut final. Une clé peut regrouper des usages avant et après modification du document. [Instrument de mesure](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/skill_usage.go#L33-L88)

La projection HTTP des lacunes accepte une limite de 1 à 500, avec 50 par défaut. Une valeur invalide donne HTTP 400, une erreur du store HTTP 500, et le succès renvoie les groupes et leur nombre dans la réponse. Ce nombre porte sur les groupes renvoyés après limitation. Le classement SQL utilise le nombre d'échecs décroissant, la date agrégée décroissante, puis le nom. Le rapport permet de relever des demandes non résolues parmi les traces disponibles. [Projection HTTP](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/skill_gaps.go#L9-L30) · [Agrégation](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/skill_gaps.go#L21-L51)

Deux tests de Norma vérifient la lecture du front matter et le repli en cas de YAML invalide. Un troisième porte sur la découverte de documents par `LoadDir`. La couverture de ces assertions est bornée à ces cas. [Tests Norma](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/skill/skill_test.go#L49-L85) · [Test de chargement](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/skill/skill_test.go#L104-L124)

## 7. Points forts et limites

| Point fort observé | Limite ou risque associé |
| --- | --- |
| Corpus embarqué et versionné | Obsolescence entre deux mises à jour |
| Provenance et licences documentées | Vérification juridique et intégrité des données à maintenir |
| Consultation sans réseau ni embeddings | Rappel lexical et descriptions limitées |
| Séparation des taxonomies et des skills | Cohérence documentaire à maintenir |
| Réutilisation du registre Norma | Dépendance au format et au SDK |
| Suivi de l’utilisation | Pas de mesure directe de l’efficacité |
| Documentation extensible | Risque de prompt injection ou de contenu tiers non fiable |

Les skills, les documents importés et leurs ressources doivent être traités selon leur provenance. Les contrôles d’accès, de confidentialité et d’isolation restent indépendants de leur contenu. Une instruction documentaire ne peut pas conférer de permission.

## 8. Questions de recherche pour Argos V2

Sans arrêter de nouvelle architecture, cette étude conduit à distinguer les besoins suivants :

- Consultation documentaire locale et citée de taxonomies versionnées.
- Recherche exacte et lexicale pour les identifiants ; évaluation d’un RAG uniquement si la recherche dans un corpus documentaire le justifie.
- Séparation entre connaissances approuvées, instructions documentaires, données de session et preuves.
- Vérification des licences et de la provenance des corpus.
- Tests de pertinence, de fidélité des citations et de résistance aux instructions non fiables sur des documents contrôlés.

Les orientations figurent dans le [dossier M2](../../../../M2_ARCHITECTURE_REVIEW.md). La [roadmap](../../../../ROADMAP.md#m8) situe les choix et vérifications des référentiels et skills. L’ajout de nouveaux référentiels doit répondre à un besoin documentaire identifié ; un Top 10 ne doit pas être présenté comme une classification exhaustive.

## 9. Maturité et limites de l’étude

L’étude est clôturée à portée documentaire statique pour le corpus, sa consultation, le chargement documentaire et la signification des traces d’usage.

Le pack, les interfaces de recherche et le registre de skills sont présents dans les sources. Leur présence ne démontre pas les performances des analyses, la qualité des contenus ou l’efficacité des protections en exploitation.

Aucun benchmark ni test n’a été exécuté. Les contenus complets des onze skills, les dépendances transitives et la conformité juridique d’une redistribution n’ont pas fait l’objet d’un audit exhaustif. Les fonctionnalités dynamiques de consultation des CVE ne sont pas établies par cette étude du pack.

### Bilan de la revue statique

| Population | Qualification établie |
| --- | --- |
| Référentiels déclarés dans le manifeste | L1 C sur les trois déclarations et trois fichiers de données. Le comptage des tableaux JSON au SHA épinglé concorde avec le manifeste, soit 706 + 133 + 956 = 1 795. L’examen sémantique individuel reste NE. [Données](https://github.com/JN13012/ARTEX/tree/becc47a58fa8859274a9fcd5cd9e599173f5445b/knowledge/data) |
| Chargement et recherche du package `knowledge` | L3 sur les contrats décrits ci-dessus. L4 C sur les neuf tests du package et les cinq tests du gestionnaire hôte, à portée de ces deux fichiers. Les liaisons hôtes restent qualifiées par la référence 06. |
| Chargement et format des skills dans Norma | L1 C sur les onze répertoires immédiats et leurs onze `SKILL.md`, vérifiés par métadonnées GitHub. L3 P sur le cycle de vie, avec le chargeur et le parseur examinés. L4 P sur trois tests documentaires de Norma. Le contenu opérationnel des skills est hors périmètre de cette revue. |
| Historique des usages et lacunes | L3 P sur l’ensemble de la responsabilité, avec preuve de l’écriture anticipée, de la clé nominale et de la projection des lacunes. La table de suivi examinée n’enregistre pas de version documentaire. L4 NE sur cette voie. |

L5 reste NE pour toutes les populations. Le comptage des entrées, la lecture des contrats et les assertions statiques ont des portées distinctes. La visibilité, les effets d’activation côté hôte, le remplacement et la reprise après une installation partielle restent des points ouverts. Les renvois vers les études 03 et 06 préservent la provenance des contrats adjacents.

## 10. Sources vérifiables

- [ARTEX — Knowledge README](https://github.com/JN13012/ARTEX/blob/becc47a5/knowledge/README.md)
- [Manifeste des sources](https://github.com/JN13012/ARTEX/blob/becc47a5/knowledge/data/sources.json)
- [Implémentation de la recherche](https://github.com/JN13012/ARTEX/blob/becc47a5/knowledge/knowledge.go)
- [Tests du knowledge pack](https://github.com/JN13012/ARTEX/blob/becc47a5/knowledge/knowledge_test.go)
- [Répertoire des skills ARTEX](https://github.com/JN13012/ARTEX/tree/becc47a5/skills)
- [Norma — registre et format des skills](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/skill/skill.go)
- [ARTEX — architecture](https://github.com/JN13012/ARTEX/blob/becc47a5/docs/ARCHITECTURE.md)
