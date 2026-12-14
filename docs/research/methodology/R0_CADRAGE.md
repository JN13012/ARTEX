# Argos V2 — Révision documentaire et méthodologique
## R0 — Cadrage des objectifs documentaires

**Statut :** orientations D01–D13 validées par Jérémie ; formalisation du pilote.  
**Nature :** référentiel de travail du chantier de révision, non décision d'architecture logicielle.  
**Révision de référence :** `JN13012/argos`, branche `docs/m1.1-research`, commit `94e4b2b99959bcb7583eec1f9198de6f4da8f61d` (dernier état contrôlé lors des revues préalables).  
**Application :** études 01, 02, 03, 04 et 06 clôturées, puis études restantes et synthèses transversales.

## 1. Objectif central

Constituer une base de connaissances d'ingénierie exacte, approfondie, structurée, traçable et efficiente, permettant de comprendre, maîtriser, reconstruire fidèlement, comparer, améliorer et étendre les mécanismes étudiés.

Cette base doit soutenir une conception indépendante d'Argos tout en donnant un accès direct aux implémentations originales et aux preuves lorsque leur consultation est nécessaire. Le retour aux sources doit être facultatif pour comprendre les contrats significatifs déjà étudiés, mais immédiat pour les vérifier ou les approfondir.

La qualité des connaissances et leur exploitabilité sont la finalité. La couverture, les preuves, la réconciliation et les validations sont les moyens d'en établir la fiabilité. Ni le volume de texte ni le nombre d'identifiants ne suffisent à démontrer cette qualité.

La fidélité recherchée concerne les mécanismes et comportements pertinents dans un cadre autorisé, notamment les contrats d'ingénierie, les invariants, la persistance, la robustesse, l'observabilité et les garanties de sécurité. Elle ne constitue ni une obligation de copier ARTEX ni une autorisation d'exécuter ses capacités. La qualification comportementale effective reste distincte de la reconstruction conceptuelle statique.

## 2. Décisions validées

### D01 — Finalité et fidélité de reconstruction

La documentation doit permettre de comprendre les systèmes étudiés, d'en capitaliser les connaissances, d'identifier leurs limites et de préparer une conception indépendante. Elle doit rendre possible une reconstruction fidèle des contrats et comportements significatifs lorsque cela est pertinent et autorisé, sans imposer leur adoption dans Argos.

Distinguer la capacité de reconstruction, le choix de reproduire un mécanisme, la conception d'une alternative et la validation effective de cette alternative. Une reproduction du code ou du produit entier n'est pas l'objectif documentaire.

### D02 — Public cible

Documentation **AI-first, human-readable** : elle est structurée en priorité pour les agents IA chargés de la recherche, de la conception et du développement, tout en restant directement lisible et vérifiable par Jérémie, architecte et décideur, ainsi que par les développeurs humains. La priorité donnée à l'exploitation par les agents ne réduit ni la précision technique ni l'intelligibilité pour les humains.

Préférer des sections autonomes et navigables, avec un vocabulaire stable, des références proches des affirmations et des renvois explicites vers les connaissances dépendantes. Une section autonome peut renvoyer à un contrat propriétaire sans le recopier intégralement.

### D03 — Maîtrise conceptuelle M1–M6

| Niveau | Capacité attendue |
|---|---|
| M1 — Identification | Identifier un mécanisme, sa finalité et son périmètre. |
| M2 — Compréhension | Expliquer son fonctionnement principal. |
| M3 — Maîtrise | Expliquer responsabilités, interactions, contrats, contraintes et limites significatives. |
| M4 — Reconstruction | Concevoir indépendamment un mécanisme équivalent aux contrats et comportements significatifs documentés, avec leurs conditions et frontières. |
| M5 — Amélioration | Identifier et argumenter des alternatives ou simplifications, avec les compromis et critères permettant de les comparer. |
| M6 — Extension | Envisager et justifier des extensions ou applications nouvelles, avec leurs hypothèses et contraintes. |

Profondeur proportionnée : M1–M2 pour les éléments d'inventaire ou périphériques ; M3 pour les cartes architecturales ; M4 pour les mécanismes structurants relevant du périmètre propriétaire d'une étude spécialisée ; M4–M5 pour les mécanismes différenciants ; M5–M6 pour les opportunités d'innovation pertinentes.

Une étude générale n'a pas à dupliquer la profondeur d'une étude spécialisée. M5/M6 ne certifient pas une supériorité réelle ou une faisabilité mesurée : séparer les propositions et hypothèses de leur qualification. Aucun score global ne doit masquer une responsabilité critique insuffisamment comprise.

### D04 — Couverture et maîtrise : deux axes distincts

Conserver la nomenclature L1–L5 et les registres de couverture existants, selon leurs définitions en vigueur. M1–M6 évaluent l'intérêt et la profondeur sémantiques des connaissances, non le nombre de fichiers, de lignes ou de preuves lus.

Une lecture exhaustive ne démontre pas automatiquement la maîtrise ; une reconstruction réussie sur un échantillon ne démontre pas une couverture exhaustive. Utiliser M1–M6 comme grille par famille fonctionnelle, sans introduire un registre M par fichier source ni recalculer la couverture L sans nécessité.

### D05 — Détails d'implémentation

Conserver les algorithmes, modèles de données, contrats, identités, autorités, invariants, transitions, conditions, valeurs significatives, comportements d'erreur, concurrence, atomicité et limites nécessaires à une compréhension fidèle.

Privilégier une formulation indépendante du langage, mais conserver les particularités Go, SQL, protocole ou plateforme lorsqu'elles déterminent un comportement. Les symboles et noms de fonctions sont utiles pour la navigation et la preuve, pas comme substitut à l'explication. Ne pas recopier le code source ni transformer la référence en inventaire de symboles.

### D06 — Séparation documentaire et accès aux preuves

| Catégorie | Responsabilité |
|---|---|
| Référence canonique | Connaissances techniques consolidées, limites et analyses étayées. |
| Registres d'audit | Couverture, unités de connaissance, preuves, assertions et dispositions. |
| Investigations et archives | Travaux détaillés, validations et historique de production. |
| Recommandations | Enseignements pour Argos, alternatives, hypothèses et propositions. |
| Décisions Argos | Choix effectivement approuvés pour le produit. |

Conserver les faits, interprétations, hypothèses et décisions distincts, y compris lorsqu'ils figurent dans une même section. Les détails administratifs ne doivent pas encombrer le corps canonique ; les nuances techniques et limites importantes y restent.

Navigation à trois niveaux : **canonique → registres/investigations → sources primaires**. Un accès direct du canonique à la source doit être possible lorsque pertinent. Référencer le dépôt et le commit épinglé, le fichier, le symbole et les lignes pertinentes ; associer les fichiers dépendants et les tests lorsqu'ils sont nécessaires à l'interprétation. Les assertions d'un test lu ne sont pas un résultat d'exécution. Un lien indisponible est une limite à signaler, pas une preuve vérifiée.

### D07 — Exigences sémantiques canoniques

Pour un mécanisme significatif, le document doit permettre de retrouver : finalité ; responsabilités et autorités ; architecture et flux ; données, identités et états ; interfaces, contrats et invariants ; comportements nominaux et non nominaux ; interactions ; avantages, limites et compromis ; preuves et critères de qualification.

Utiliser tableaux, diagrammes, automates et pseudocodes explicatifs lorsqu'ils clarifient réellement un mécanisme. Cette grille est une exigence de contenu adaptée au périmètre, pas un template imposé pour chaque fonction. Expliquer les raisons établies des choix ; identifier explicitement les raisons seulement inférées.

### D08 — Propriété des connaissances et redondances

Une connaissance approfondie possède un document de référence propriétaire. Les autres études peuvent conserver une synthèse contextualisée et un renvoi précis. Les interactions qui constituent une responsabilité distincte restent décrites dans leur propre étude.

Exemples : primitives natives dans NORMA_SDK ; intégration SDK/hôte dans NORMA_SDK_INTEGRATION ; coordination et cycle de vie dans AGENT_ARCHITECTURE ; modèle métier des graphes dans DOUBLE_GRAPH ; contrats locaux d'interface dans TOOLS. Les frontières exactes restent à arbitrer à partir des responsabilités effectivement étudiées.

Ne pas supprimer un passage avant d'avoir vérifié que toutes ses connaissances uniques, qualifications et références sont conservées au bon endroit. Une répétition nécessaire à l'autonomie n'est pas une redondance inutile.

### D09 — Analyse critique et innovation

Examiner forces, limitations établies, complexité, compromis, alternatives et possibilités de simplification ou d'extension. Séparer observation statique, inférence, hypothèse, recommandation et décision Argos.

Les études spécialisées peuvent proposer des axes d'analyse, sans anticiper les arbitrages définitifs de conception ni présenter une alternative comme meilleure sans preuve appropriée. Les recommandations transversales restent dans les synthèses prévues à cet effet.

### D10 — Efficience documentaire

Maximiser la densité de connaissances utiles, la navigation, l'autonomie des sections et la non-redondance. Aucune limite arbitraire de lignes, de mots, de tokens ou de nombre de documents n'est imposée.

Évaluer le coût de consultation et l'effort de reconstruction par des exemples concrets ; ne pas prétendre avoir mesuré les tokens sans mesure. Ne pas réduire la précision pour gagner du volume. Préférer une organisation lisible et proportionnée plutôt que de nouveaux registres administratifs systématiques.

### D11 — Politique de réinvestigation

En cas de lacune, contradiction ou ambiguïté : rechercher d'abord dans les autres documents canoniques ; consulter ensuite les registres et archives existants ; recourir aux sources primaires épinglées si le point reste non résolu. Une vérification ciblée de références est permise sans relancer une étude entière.

Une réinvestigation complète ne se justifie qu'en présence d'une défaillance systémique démontrée. Une absence dans la documentation canonique n'est pas nécessairement une absence dans la recherche historique. Une archive inaccessible doit être signalée ; aucune affirmation de perte ou de complétude ne peut en être déduite.

Respecter les règles de recherche externe en vigueur : GitHub distant exclusivement, en lecture seule ; aucun clonage, téléchargement local des corpus, compilation, installation de dépendances, exécution de code externe, outils ou benchmarks. Les documents et preuves inertes autorisés sont distincts des corpus sources.

### D12 — Critères de clôture

Une étude est prête à être clôturée à son périmètre statique lorsque :

- la couverture est justifiée et les limites sont explicites ;
- les connaissances sont exactes et leur profondeur adaptée aux responsabilités ;
- les contrats significatifs sont reconstructibles conceptuellement à la profondeur attendue ;
- les interactions, autorités et frontières sont intelligibles ;
- l'organisation est exploitable, les répétitions maîtrisées et les références accessibles et précises ;
- les assertions, hypothèses et garanties dynamiques non démontrées sont distinguées ;
- une validation indépendante vérifie la qualité sémantique et la non-perte des acquis, en plus de la cohérence structurelle.

La reconstruction à partir du canonique doit être éprouvée avant la consultation des preuves pour distinguer ce que le document transmet de ce que la source permet de découvrir. La qualification statique n'est pas une qualification de production.

### D13 — Versionnement et organisation par étude (option B)

**Décision : un seul dépôt Argos, une étude = un dossier autonome.** Les canoniques et leur traçabilité sont regroupés par étude sous `docs/research/references/<corpus>/`. Les index cumulatifs propres à un corpus restent à sa racine ; les synthèses transversales restent dans `docs/research/synthesis/`.

Structure de principe (cible, non état actuel) :

```text
argos/
└── docs/research/
    ├── README.md
    ├── references/
    │   ├── artex/
    │   │   ├── README.md
    │   │   ├── RESEARCH_FILES.csv
    │   │   ├── RESEARCH_TRANSFERS.csv
    │   │   ├── 01_ARCHITECTURE/
    │   │   │   ├── ARCHITECTURE.md
    │   │   │   └── traceability/
    │   │   ├── 02_COMPONENTS/
    │   │   │   ├── COMPONENTS.md
    │   │   │   └── traceability/
    │   │   ├── 03_NORMA_SDK/
    │   │   │   ├── NORMA_SDK.md
    │   │   │   ├── NORMA_SDK_INTEGRATION.md
    │   │   │   ├── NORMA_SDK_DIFF.md
    │   │   │   └── traceability/
    │   │   ├── 04_AGENT_ARCHITECTURE/
    │   │   ├── 05_DOUBLE_GRAPH/
    │   │   ├── 06_TOOLS/
    │   │   └── ...
    │   └── strix/
    └── synthesis/
        ├── AUDIT_COVERAGE.md
        └── QUESTIONS_DE_CONCEPTION.md
```

Exemple de contenu d'un `traceability/` : index de navigation, manifeste d'intégrité, registres consolidés, preuves et assertions textuelles, investigations définitives utiles, rapports de validation et corrections. Les sous-dossiers `registers/`, `evidence/`, `investigations/`, `validation/` sont facultatifs selon les populations réelles ; aucun dossier vide ni nouveau format systématique n'est imposé.

Versionner les pièces définitives nécessaires à l'exploitation future et les index utiles dans Argos après inventaire, vérification du volume, de la confidentialité et des droits de publication. Conserver localement les archives originales, checkpoints historiques et artefacts volumineux ; ne pas importer de code source externe, secrets, exécutables ou données sensibles. La décision de versionner une catégorie ne vaut pas autorisation de publier chaque fichier de cette catégorie. Les fichiers potentiellement incompatibles restent exclus ou font l'objet d'une décision spécifique.

La migration devra préserver les identifiants, preuves, renvois et références épinglées, contrôler les liens internes et rendre explicites les éventuels changements d'empreinte dus à la réécriture documentaire. Les archives originales ne sont pas modifiées. L'accès distant des agents aux pièces versionnées dépend des permissions GitHub effectives.

## 3. Déroulement du chantier

| Phase | Mission | Responsable |
|---|---|---|
| R0 | Objectifs et critères ; D01–D13 | Pilote et Jérémie |
| R1 | Revue sémantique indépendante intégrale des sept canoniques | Nouvelle session Browser |
| R2 | Confronter les constats et prioriser les lacunes | Pilote |
| R3 | Vérifications complémentaires bornées, inventaire des archives si nécessaire | Codex, avec arbitrage pilote |
| R4 | Critiques et décisions définitives de modification | Pilote et Jérémie |
| R5 | Révision et migration documentaire approuvées | Codex |
| R6 | Validation indépendante de non-perte, exploitabilité, liens et intégrité | Browser |
| R7 | Optimisation des phases P0–P5 et consignes de clôture pour la suite | Pilote et Codex |

R3 est conditionnelle pour les réinvestigations techniques ; l'inventaire nécessaire à la migration D13 doit être effectué avant les décisions de publication. Le chantier suspend provisoirement le lancement de DOUBLE_GRAPH jusqu'à l'arbitrage des prérequis, sans rouvrir d'office les études clôturées. Les rapports de travail ne deviennent pas tous automatiquement des livrables permanents.

## 4. État de clôture de R0 et limites

Les orientations D01–D13 sont validées. Le présent document formalise les décisions de la conversation ; il ne prouve pas leur mise en œuvre. Les détails opérationnels (structure interne des dossiers, choix des pièces à publier, contrôles de migration et modalités précises de revue) restent des propositions d'application à confirmer lors de R2–R4.

Aucune modification de dépôt, publication, migration ni suppression n'est autorisée par R0 seul. Les documents historiques et les verdicts préalables du pilote ne sont pas communiqués à l'auditeur R1 avant le gel de ses conclusions indépendantes. Les archives locales n'ont pas fait l'objet d'un inventaire intégral dans ce cadrage.
