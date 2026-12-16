# Contribuer à Argos V2

### Contexte du projet

Argos est un projet personnel de recherche et développement réalisé dans le cadre d'un MSc en informatique, spécialisé en cybersécurité à Epitech.

Le projet vise à étudier les architectures agentiques et leurs applications à la cybersécurité dans un cadre pédagogique, expérimental et professionnel.

Les expérimentations sont réalisées sur des environnements locaux, des laboratoires CTF, des applications volontairement vulnérables ou des systèmes faisant l'objet d'une autorisation explicite.

Les objectifs sont l'apprentissage, la recherche, la validation technique et le développement de compétences en intelligence artificielle et cybersécurité.

- **KISS.** Choisir la solution la plus simple qui satisfait le besoin.
- **DRY.** Éviter les duplications et réutiliser les composants existants
  lorsqu’ils répondent au besoin.
- **YAGNI.** Développer uniquement ce qui répond à un besoin identifié.
- **Separation of Concerns.** Délimiter les responsabilités et leurs interfaces.
- Privilégier les fonctionnalités natives des frameworks lorsqu’elles
  répondent au besoin. Employer le Python natif lorsqu’il est plus simple.
  Éviter la sur-ingénierie, les abstractions prématurées et les wrappers inutiles.
- Justifier toute nouvelle dépendance et toute décision d’architecture
  significative.
- Construire par incréments durables vers l’architecture cible, sans
  implémentations temporaires de type MVP.

Préserver les garanties indépendantes d’autorisation, d’isolation, de
révocation, de confidentialité et d’intégrité décrites dans
[Sécurité](docs/SECURITY.md).

### Reprise du travail

Vérifier l’état du dépôt et le périmètre du jalon avant toute modification. Suivre cet ordre de consultation.

1. [Vision produit](docs/VISION.md).
2. [Architecture](docs/ARCHITECTURE.md).
3. [Sécurité](docs/SECURITY.md).
4. [Roadmap](docs/ROADMAP.md).
5. [Guide de développement](docs/DEVELOPMENT.md).
6. [Études pertinentes dans `docs/research/`](docs/research/README.md).

Les études externes éclairent la conception. Les décisions validées pour Argos figurent dans les documents principaux.

Suivre la [politique de consultation sélective ARTEX](docs/research/references/artex/README.md#consultation-des-études-et-registres) selon le mandat. Limiter les lectures de registres volumineux aux entrées utiles et garder les sorties programmatiques bornées.

Toute consultation d’un dépôt externe pour la recherche passe exclusivement
par l’intégration GitHub distante en lecture seule. Le clonage, le
téléchargement et l’extraction locale de sources, l’installation d’outillage
ou de dépendances pour leur analyse, la compilation, l’exécution du code,
des scripts ou des tests, ainsi que le téléchargement et le lancement
d’images Docker associées sont interdits. Les agents ne peuvent accorder
aucune exception. La maintenance d’Argos et la consultation des documents
historiques assainis restent autorisées. Voir la
[méthodologie de recherche](docs/research/README.md#méthodologie-des-études-externes).

Après sa publication autorisée, appliquer la [méthode P0–P5](docs/research/methodology/METHODOLOGIE_P0_P5.md)
et utiliser les [modèles de mandats et de remises](docs/research/methodology/MODELES_MANDATS_ET_REMISES.md).
Pour une mission de recherche, le mandat de phase borne les entrées autorisées
et préserve l’indépendance des voies en P1 et de la validation intrinsèque en P4-I.

Garder la documentation concise et synchronisée avec le code. Examiner le diff
et vérifier les modifications avant chaque commit. Faire des commits atomiques
au format Conventional Commits et suivre le guide de développement.
