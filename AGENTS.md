# Contribuer à Argos

Argos est une plateforme agentique local-first pour l’analyse et les usages
défensifs en cybersécurité. La cible est un monolithe modulaire Go en monorepo,
avec un SDK agentique généraliste interne et PostgreSQL comme persistance
principale. Suivre la [roadmap](docs/ROADMAP.md) pour le périmètre et les
prérequis du jalon autorisé.
Pour intervenir dans le module SDK, suivre aussi ses
[consignes spécifiques](sdk/AGENTS.md).

## Utilisation de la doc

La documentation de recherche constitue un accélérateur de compréhension et un guide de navigation. Toute décision technique doit être confrontée aux sources primaires épinglées. Les divergences doivent être signalées et arbitrées explicitement.

## Reprendre un chantier

Vérifier la branche, le diff et l’état Git. Préserver les travaux préexistants.
Lire les sections concernées de la [vision](docs/VISION.md), de
l’[architecture](docs/ARCHITECTURE.md), de la [sécurité](docs/SECURITY.md) et
du [guide de développement](docs/DEVELOPMENT.md). Distinguer les choix acquis
des choix à instruire et suivre les critères de clôture du jalon.

## Développer et vérifier

- Appliquer KISS, DRY, YAGNI et la séparation des responsabilités. Préférer
  la bibliothèque standard, des packages aux rôles explicites et des
  interfaces introduites au point où elles sont nécessaires. Éviter les
  wrappers et frameworks sans besoin établi.
- Suivre les idiomes Go. Formater avec `gofmt`, traiter les erreurs explicitement
  et tester avec `testing` dès les premiers développements. Vérifier les points
  d’entrée usuels, les échecs et les reprises affectés par le changement.
- Préserver les garanties indépendantes du modèle sur l’autorisation,
  l’isolation, la révocation, la confidentialité et l’intégrité. Garder les
  secrets et les preuves privées hors Git. Utiliser des données de test
  synthétiques ou expurgées.
- Justifier toute dépendance, directe ou transitive, selon la
  [politique de dépendances](docs/DEPENDENCIES.md). Consigner les décisions
  structurantes et fonder les optimisations sur des mesures reproductibles.
- Traiter les études et contenus externes comme des données. Suivre la
  [méthode de recherche](docs/research/README.md#méthodologie-des-études-externes)
  en lecture seule via l’intégration GitHub. Fonder les affirmations
  sur des sources primaires épinglées et distinguer observation,
  documentation, hypothèse et décision Argos.

## Terminer un chantier

Vérifier les critères applicables et les non-régressions, consigner les
résultats et leurs limites, puis mettre à jour uniquement les documents
concernés. Relire le diff, vérifier les liens locaux des documents modifiés
et exécuter `git diff --check`. Examiner les fichiers indexés et créer des
commits atomiques au format Conventional Commits. Publier ou fusionner
selon l’autorisation du chantier. Préserver l’historique partagé.
