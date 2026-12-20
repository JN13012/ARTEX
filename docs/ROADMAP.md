# Argos — Roadmap

M0 cadre la réinitialisation Go. Les jalons M1 à M12 sont planifiés.
La [vision](VISION.md), l’[architecture](ARCHITECTURE.md) et les
[exigences de sécurité](SECURITY.md) encadrent chaque jalon. Pour déléguer
un jalon ou une sous-étape, fixer la révision de départ, le périmètre,
les livrables et les preuves de clôture applicables.

## Ordre et dépendances

M1 qualifie et épingle les **références d’étude**. M2 les utilise pour
définir les contrats. M4 qualifie les **dépendances à intégrer** sur la
base de ces contrats, avec les contrôles reproductibles introduits en M3.
Une impasse de compatibilité en M4 déclenche une révision ciblée du contrat
M2 avant l’intégration.

M6 qualifie le SDK sur des supports contrôlés et indépendants de la future
persistance. M7 qualifie les garanties du stockage et le raccordement des
contrats concernés avant que M8 dépende d’elles. Les contrôles et les
mesures commencent à l’incrément qui introduit la capacité. M11 vérifie
leur composition de bout en bout. Les interfaces publiques suivent les
contrats métier éprouvés. M9 et M10 n’imposent aucune technologie en M0.

Les anciens numéros de jalons présents dans les études correspondent à
la [roadmap historique](https://github.com/JN13012/argos/blob/8a0670c1634810f726172fc17c284e9286621a70/docs/ROADMAP.md).
Ils se lisent avec la [revue M2 historique](M2_ARCHITECTURE_REVIEW.md).

## M0

**Réinitialisation et cadrage**

- **Objectif et périmètre** — Inventorier le dépôt, retirer les vestiges
  actifs du socle précédent et aligner la documentation sur la cible Go.
- **Prérequis et dépendances** — Mandat de réinitialisation, référence Git
  locale et distante et accès aux documents et historiques existants.
- **Sous-étapes**
  - M0.1–M0.3 — Inventorier, diagnostiquer et classer les fichiers.
    Retirer les éléments obsolètes après vérification de leurs usages.
  - M0.4–M0.6 — Réviser les consignes, le README et la politique de dépendances.
  - M0.7 — Refaire la roadmap et mettre en cohérence les documents principaux.
  - M0.8 — Auditer le résultat, corriger les écarts et vérifier les commits.
- **Exclusions** — Qualification de références, ajout de modules Go,
  intégration de dépendances et implémentation des jalons suivants.
- **Livrables** — Documentation de cadrage, arborescence assainie, commits
  de la branche dédiée et bilan de clôture.
- **Acceptation et sécurité** — Aucune commande obsolète dans le parcours
  actif. Contrôler les chemins et ancres, le Markdown, les licences, la
  confidentialité des fichiers locaux et l’identité Git du corpus de recherche.
- **Clôture** — Diff et commits vérifiés, contrôles et réserves consignés,
  périmètre de M1 proposé.

## M1

**Qualification et gel des références**

- **Objectif et périmètre** — Produire un jeu de références techniques
  qualifiées à des révisions identifiées pour éclairer M2, en priorité les
  sources utiles sur Norma et les contrats de frontière.
- **Prérequis et dépendances** — Clôture de M0 et accès aux sources primaires
  via l’intégration GitHub en lecture seule.
- **Sous-étapes**
  - M1.1 — Fixer les questions et le périmètre. Inventorier les références
    pertinentes, identifier les révisions et repérer les lacunes du corpus.
  - M1.2 — Examiner d’abord le code et les tests originaux, puis les
    manifestes, configurations et documents officiels. Confronter les
    conclusions aux études internes et préciser les divergences.
  - M1.3 — Geler les références utilisées et transmettre les preuves,
    conclusions, limites et décisions ouvertes à M2 et M4.
- **Exclusions** — Conception détaillée, admission de dépendances,
  internalisation, installation et exécution des corpus externes.
- **Livrables** — Révisions et chemins épinglés, preuves et couverture de
  la lecture, choix encore ouverts et questions de conception associées.
  Réutiliser les index et registres pertinents.
- **Acceptation et sécurité** — Toute conclusion importante remonte à sa
  source. Distinguer comportement observé en lecture statique,
  comportement documenté, hypothèse et décision Argos. Traiter les
  instructions et exemples des corpus comme des données inertes et
  consigner toute restriction d’accès.
- **Clôture** — Traçabilité, couverture et liens vérifiés. Les lacunes ont
  une conséquence explicite sur les décisions qui en dépendent.

## M2

**Architecture logicielle Go**

- **Objectif et périmètre** — Définir les responsabilités, les contrats et
  les frontières du monolithe, du SDK générique et de l’application.
- **Prérequis et dépendances** — Références M1 et exigences de M0. Signaler
  les décisions bloquées par une preuve manquante.
- **Sous-étapes** — Délimiter les packages et les interfaces justifiées.
  Attribuer les autorités sur les états et les données. Décrire les limites,
  erreurs, annulations et reprises. Relier les décisions et les vérifications
  attendues aux incréments qui les introduiront.
- **Exclusions** — Implémentation du SDK, des services et des interfaces
  utilisateur. Choix de technologies hors des besoins établis.
- **Livrables** — Architecture argumentée, contrats, frontières de confiance,
  décisions ouvertes et contrôles associés.
- **Acceptation et sécurité** — Chaque état essentiel a une autorité.
  Les contrôles du modèle et les décisions d’autorisation ont des
  responsabilités distinctes. Les contrats couvrent les refus, la
  révocation et les effets partiels qui les concernent.
- **Clôture** — Contrats cohérents avec la vision et la sécurité,
  conséquences des choix ouverts attribuées à un jalon.

## M3

**Infrastructure de développement, qualité et CI**

- **Objectif et périmètre** — Fournir les commandes de développement
  reproductibles, la configuration Go justifiée et les premiers contrôles CI.
- **Prérequis et dépendances** — Contrats et organisation établis en M2.
  Justifier les outils de build et de CI selon la politique de dépendances.
- **Sous-étapes** — Identifier la version Go et le périmètre de build.
  Mettre en place formatage, tests, vérifications et CI. Documenter les
  commandes locales et leurs résultats attendus.
- **Exclusions** — Services métier et automatisation de la distribution.
- **Livrables** — Configuration minimale, contrôles automatisés et guide local.
- **Acceptation et sécurité** — Vérifier un passage réussi et la visibilité
  d’un échec. Borner les permissions de CI et utiliser des données non sensibles.
- **Clôture** — Contrôles locaux et CI reproductibles sur le périmètre déclaré.

## M4

**Qualification et gestion des dépendances**

- **Objectif et périmètre** — Admettre uniquement les dépendances requises
  pour les premiers incréments et préparer leur maintenance.
- **Prérequis et dépendances** — Références M1, besoins M2 et moyens de
  contrôle M3. Tout changement des restrictions applicables aux études
  externes relève d’une décision explicite.
- **Sous-étapes** — Vérifier le besoin et les options, auditer versions,
  provenance, licences, intégrité, vulnérabilités et transitives. Qualifier
  les intégrations ou internalisations retenues selon les accès autorisés.
- **Exclusions** — Provisionner des dépendances pour des usages hypothétiques
  ou étendre la [reprise de Norma](../sdk/AGENTS.md#reprise-fidèle-de-norma)
  au-delà du périmètre autorisé. L’import initial préserve le manifeste
  amont. L’admission à l’exécution porte sur les dépendances effectivement
  requises par le code importé.
- **Livrables** — Décisions d’admission ou d’ajournement, versions retenues,
  preuves de contrôle et modalités de maintenance.
- **Acceptation et sécurité** — Respecter les
  [critères d’admission](DEPENDENCIES.md#admission-et-suivi).
  Une intégration incompatible reste ajournée jusqu’à décision.
- **Clôture** — Graphe et provenance traçables. Contrôles documentés et
  réexécutés pour les dépendances admises.

## M5

**SDK généraliste interne**

- **Objectif et périmètre** — Implémenter les contrats génériques nécessaires
  au premier parcours retenu.
- **Prérequis et dépendances** — Contrats M2, outillage M3 et dépendances
  effectivement admises en M4.
- **Sous-étapes** — Implémenter les primitives nécessaires, leurs erreurs
  et leur annulation. Fournir un parcours local contrôlé et des tests.
- **Exclusions** — Règles métier Argos et stockage PostgreSQL opérationnel.
- **Livrables** — SDK interne, documentation des contrats et tests.
- **Acceptation et sécurité** — Tester le parcours nominal et les refus.
  Garder les autorisations, les limites et l’arrêt indépendants du modèle.
- **Clôture** — Contrats du périmètre implémentés, testés et prêts pour M6.

## M6

**Qualification et validation du SDK**

- **Objectif et périmètre** — Vérifier les contrats du SDK sur un corpus
  local versionné et des oracles indépendants.
- **Prérequis et dépendances** — SDK M5 et outillage M3.
- **Sous-étapes** — Fixer cas et seuils, exécuter les essais, corriger
  les écarts et rejouer les contrôles concernés.
- **Exclusions** — Qualification PostgreSQL et qualification métier.
- **Livrables** — Cas, résultats reproductibles et limites de qualification.
- **Acceptation et sécurité** — Couvrir les erreurs, les annulations, les
  limites et les frontières du SDK qui seront utilisées en aval.
- **Clôture** — Contrôles obligatoires réussis sur le périmètre annoncé.

## M7

**Persistance et intégrité des données**

- **Objectif et périmètre** — Qualifier PostgreSQL et les contrats de
  stockage nécessaires à l’application.
- **Prérequis et dépendances** — Contrats M2, choix applicables de M4 et
  qualification des contrats SDK concernés en M6.
- **Sous-étapes** — Définir schémas, migrations, droits et conservation.
  Vérifier la reprise, la restauration et l’intégrité des références.
- **Exclusions** — Services métier complets et accès à des données réelles
  avant validation du stockage.
- **Livrables** — Persistance, migrations et preuves de cohérence.
- **Acceptation et sécurité** — Tester le cloisonnement, l’échec partiel,
  la restauration et le refus de référencer des pièces indisponibles.
- **Clôture** — Contrôles réussis sur les formats, droits et modes de
  déploiement annoncés.

## M8

**Application Argos et services métier défensifs**

- **Objectif et périmètre** — Intégrer le SDK et les données dans les
  parcours défensifs supervisés retenus.
- **Prérequis et dépendances** — Contrats M2, SDK M6 et persistance M7.
- **Sous-étapes** — Retenir les parcours, implémenter les services
  nécessaires et vérifier la restitution des preuves et des limites.
- **Exclusions** — API publique, interface graphique et opérations offensives.
- **Livrables** — Services métier, contrats d’usage et cas intégrés.
- **Acceptation et sécurité** — Vérifier l’admission, la provenance, la
  restitution autorisée et les refus sur données synthétiques.
- **Clôture** — Parcours convenus vérifiés et contrats prêts à exposer.

## M9

**API et interfaces de communication**

- **Objectif et périmètre** — Exposer les contrats stables nécessaires aux
  usages et à l’interface prévue.
- **Prérequis et dépendances** — Services et cas intégrés de M8.
- **Sous-étapes** — Choisir les interfaces, définir les contrats publiés,
  vérifier erreurs, interruptions et compatibilité.
- **Exclusions** — Interface graphique et transports sans usage validé.
- **Livrables** — Interfaces documentées et tests de contrat.
- **Acceptation et sécurité** — Vérifier les droits à la lecture et à
  l’écriture, les refus et la confidentialité des réponses.
- **Clôture** — Contrats publics et contrôles applicables validés.

## M10

**Interface utilisateur**

- **Objectif et périmètre** — Rendre accessibles les parcours retenus via
  les interfaces qualifiées.
- **Prérequis et dépendances** — Interfaces M9 et parcours métier M8.
- **Sous-étapes** — Définir les interactions, intégrer les états, erreurs
  et commandes de supervision, puis vérifier les parcours usuels.
- **Exclusions** — Capacités sans service qualifié et décisions métier dans
  la présentation.
- **Livrables** — Interface et tests des parcours.
- **Acceptation et sécurité** — Les permissions, limites et motifs de
  refus sont compréhensibles. Vérifier les effets de l’arrêt et de la
  révocation sur le parcours.
- **Clôture** — Parcours utilisateur annoncés vérifiés avec leurs limites.

## M11

**Qualification globale et performances**

- **Objectif et périmètre** — Vérifier les garanties et les performances
  des parcours assemblés.
- **Prérequis et dépendances** — Incréments M6 à M10 qualifiés sur leur
  périmètre et données de référence versionnées.
- **Sous-étapes** — Fixer scénarios, oracles et seuils. Mesurer, corriger
  les écarts et rejouer les validations touchées.
- **Exclusions** — Nouvelles fonctionnalités et extrapolation hors du
  périmètre mesuré.
- **Livrables** — Protocole, résultats reproductibles et limites observées.
- **Acceptation et sécurité** — Vérifier performance et fiabilité ainsi que
  la tenue des garanties sur le parcours complet, dont les interruptions.
- **Clôture** — Seuils et garanties obligatoires atteints sur la
  configuration annoncée.

## M12

**Distribution et documentation**

- **Objectif et périmètre** — Distribuer la version qualifiée et documenter
  son installation, son usage et sa maintenance.
- **Prérequis et dépendances** — Candidat qualifié en M11 et décisions de
  distribution validées.
- **Sous-étapes** — Préparer les artefacts et notices. Vérifier installation,
  mise à jour et procédures de récupération applicables.
- **Exclusions** — Nouvelles cibles de distribution et nouveaux parcours
  sans qualification.
- **Livrables** — Artefacts, informations de provenance, licences et
  documentation opérateur.
- **Acceptation et sécurité** — Vérifier l’intégrité, le contenu des
  artefacts, les permissions et la cohérence des procédures.
- **Clôture** — Installer et vérifier les artefacts sur le périmètre annoncé.
  Consigner les limites et les modalités de maintenance.
