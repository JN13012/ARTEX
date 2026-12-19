# ARGOS — Development

**Version :** V2 — M2 Architecture Design  
**Statut :** conventions de développement du dossier M2 clôturé. Outillage à vérifier dans les incréments qui l’introduisent.

Ce document définit la méthode de développement d'Argos. Il complète l'[architecture](ARCHITECTURE.md), les [exigences de sécurité](SECURITY.md) et les [consignes de contribution](../AGENTS.md). Les priorités et les livrables sont définis dans la [roadmap](ROADMAP.md).

## 1. Principes de développement

- **KISS :** privilégier la solution la plus simple qui satisfait le besoin et les garanties attendues.
- **DRY :** mutualiser les responsabilités réellement communes, sans introduire d'abstraction artificielle.
- **YAGNI :** ajouter un composant, une dépendance ou une configuration lorsqu'un besoin concret le justifie.
- **Separation of Concerns :** distinguer la logique métier, les interfaces, la persistance et les contrôles de sécurité.
- Réutiliser les fonctionnalités natives de LangChain et LangGraph lorsqu'elles répondent au besoin ; préférer le Python natif lorsqu'il suffit.
- Construire par incréments durables vers l'architecture cible. Ne pas créer de composants temporaires destinés à être systématiquement remplacés.

Le niveau de formalisation, de documentation et de tests doit rester proportionné au changement et à ses risques.

## 2. Environnement de développement

| Sujet | Solution retenue ou envisagée |
| --- | --- |
| Backend | Python |
| Gestion des dépendances Python | uv |
| Déclaration du projet | `pyproject.toml` |
| Versions résolues | `uv.lock`, versionné |
| Environnement Python | `.venv/`, hors Git |
| Modèles locaux | Ollama |
| Base de données | PostgreSQL |
| Frontend | React, TypeScript et Vite |
| Configuration | TOML, variables d'environnement, Pydantic Settings |

Confirmer la version Python, les versions compatibles des bibliothèques et les commandes d’installation dans les incréments qui introduisent ces dépendances. C01 fixe Python à la série 3.13 et utilise le point d'entrée `argos chat`.

Privilégier un environnement local reproductible. Les chemins propres à une machine, les secrets et les données de travail restent hors du dépôt. Les configurations d'exemple ne contiennent aucune donnée privée. Le mode de distribution et le gestionnaire de paquets frontend seront définis lorsqu'ils seront nécessaires.

## 3. Conventions de code

### Python

- Utiliser des noms explicites, en anglais, et respecter les conventions Python : `snake_case` pour les fonctions et variables, `PascalCase` pour les classes.
- Annoter les interfaces publiques et les structures de données significatives. Utiliser Pydantic pour les contrats qui nécessitent une validation.
- Préférer des fonctions et modules cohérents à une multiplication de classes, de wrappers et de couches intermédiaires.
- Traiter les erreurs explicitement. Ne pas masquer les exceptions ni présenter une opération incomplète comme réussie.
- Utiliser Ruff pour le linting et le formatage. Évaluer le besoin d’un vérificateur de types statique avec le socle Python.

### Frontend

- Utiliser TypeScript et des composants React réutilisables lorsque cela évite une duplication réelle.
- Séparer la présentation des appels API et des règles métier. Le backend reste l'autorité pour les données et les permissions.
- Prévoir les états de chargement, d'erreur et d'absence de données ainsi que l'accessibilité de l'interface.

Les conventions et outils frontend détaillés seront ajoutés lors de son introduction.

## 4. Dépendances et ressources

Déclarer les dépendances directes dans `pyproject.toml`, conserver le fichier de verrouillage et examiner les modifications des dépendances lors des mises à jour.

Une nouvelle dépendance doit répondre à un besoin identifié. Vérifier sa provenance, sa licence, sa maintenance et les vulnérabilités connues pertinentes. Ne pas installer les composants facultatifs par anticipation : Deep Agents et pgvector restent conditionnés à un besoin démontré.

Les ressources externes, modèles et corpus volumineux ne sont pas copiés dans Git. Leur configuration et leur disponibilité sont vérifiables. La procédure d'installation doit être reproductible ; les ressources privées ne sont jamais publiées.

Les études de dépôts externes suivent la [méthodologie de recherche](research/README.md#méthodologie-des-études-externes). L’accès aux sources de ces études se fait exclusivement via l’intégration GitHub distante en lecture seule.

## 5. Tests et qualification

Utiliser pytest pour les tests Python. Introduire les tests avec les fonctionnalités qu'ils vérifient, sans dupliquer les mêmes assertions dans plusieurs suites sans raison.

| Niveau | Objectif |
| --- | --- |
| Unitaires | Vérifier les règles, transformations et fonctions isolées. |
| Intégration | Vérifier les contrats entre composants et la persistance avec PostgreSQL. |
| End-to-end | Vérifier les parcours utilisateurs effectivement disponibles. |
| Sécurité | Vérifier les garanties applicables définies dans SECURITY.md. |
| Performance | Mesurer les coûts et les régressions lorsque le besoin le justifie. |

Les tests courants doivent être reproductibles, indépendants des fournisseurs cloud et fondés sur des données synthétiques ou expurgées. Les vérifications des primitives du socle utilisent des documents locaux, des données synthétiques et des fonctions sans effets externes. Le [dossier M2](M2_ARCHITECTURE_REVIEW.md#vérifications-intégrées-aux-incréments) indique les contrôles à intégrer aux incréments concernés. Pour chaque essai, préparer avant exécution un résultat attendu indépendant, les limites d’environnement, les critères d’acceptation et la conséquence d’un échec. Conserver les versions, la configuration expurgée et les résultats effectivement observés. Distinguer une primitive absente, un essai non exécuté, un résultat inconclusif et un échec.

Les essais avec un modèle réel sont séparés des tests déterministes ; leurs conditions et leurs limites sont documentées.

Les contrôles de sécurité portent notamment sur la séparation des sessions, les prompt injections, le Memory Poisoning, les accès non autorisés, la confidentialité, l'intégrité et la reprise. Seuls les contrôles effectivement exécutés et réussis valident le périmètre annoncé. Tous les contrôles obligatoires de ce périmètre doivent passer avant validation.

### Évaluation continue

La [stratégie d'évaluation de l'architecture](ARCHITECTURE.md#8-qualification-et-décisions-ouvertes) définit les métriques et les informations à consigner. Les évaluations suivent le cycle de développement.

| Étape | Vérification |
| --- | --- |
| Incrément de développement | Ajouter ou adapter les tests associés à la capacité. Vérifier ses choix technologiques et ses garanties, puis consigner les résultats et les limites. |
| CI | Exécuter les vérifications automatisées pertinentes et détecter les régressions. |
| Évaluations périodiques | Réévaluer la qualité des analyses et les performances sur un périmètre documenté. |
| Releases | Valider l'ensemble des capacités annoncées sur la version à publier et consigner les limites connues. |

### Outillage d'évaluation

| Outil | Décision |
| --- | --- |
| pytest | Retenu pour les tests Python. |
| pytest-cov | À qualifier pour la mesure de couverture du code. |
| Ruff | Retenu pour le linting et le formatage. |
| GitHub Actions | Retenu pour la CI. |
| Vitest et Playwright | À qualifier lors du développement frontend. |
| LangSmith | Facultatif, sous réserve des exigences de confidentialité et de télémétrie de l'architecture. |
| Scripts Python spécifiques | Selon les besoins que les outils existants ne couvrent pas. |

Privilégier l'outillage existant. Un Benchmark Engine propriétaire nécessiterait un besoin démontré.

### Vérification du socle Python

Une fois l'environnement Python configuré et les dépendances installées :

```bash
uv sync --locked
uv run --locked ruff check src tests
uv run --locked ruff format --check src tests
uv run --locked pytest
```

La CI exécute ces contrôles déterministes. Les tests de conversation utilisent le client Ollama avec un transport HTTP simulé. Pour l'essai avec un vrai modèle, relever la version du serveur et le modèle utilisés, puis vérifier le résultat de la conversion, le rappel au tour suivant et l'affichage progressif. [Parcours local C01](../README.md#conversation-locale-c01)

La qualification C01 a utilisé Ollama 0.40.24 sur CPU, en boucle locale et en mode sans cloud, avec `qwen2.5:1.5b` Q4_K_M (digest `65ec06548149b04c096a120e4a6da9d4017ea809c91734ea5631e89f96ddc57b`). Le CLI a affiché 8 220 secondes après le retour effectif de l’outil au modèle et a rappelé cette valeur au tour suivant. Un relais d'essai local a confirmé l’affichage avant la fin du flux et la sortie 130 sur SIGINT pendant un tour.

Pour une modification documentaire seule, vérifier les liens concernés, relire le diff et exécuter `git diff --check`. Il n'est pas nécessaire de lancer une suite de tests sans rapport avec le changement, sous réserve qu'aucun contrat de code ou de sécurité ne soit affecté.

## 6. Workflow Git

- `main` : branche stable d'Argos V2.
- `archive/argos-v1` et tags d'archive : références historiques à préserver.
- Branches de travail temporaires : `feat/`, `fix/`, `refactor/`, `docs/` selon le chantier.

Avant de travailler, vérifier `git status --short`, lire les documents du périmètre et préserver les modifications existantes. Créer une branche dédiée pour un chantier significatif. Limiter les modifications à l'objectif validé.

Effectuer des commits atomiques, lisibles et conformes à Conventional Commits (`feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore:`). Examiner les fichiers indexés et vérifier l'absence de secrets, de données privées ou d'artefacts volumineux avant publication.

Exemples :

```text
docs: define development conventions
test(storage): cover checkpoint restoration
fix(config): validate invalid settings
```

Publier et fusionner dans le cadre autorisé par le chantier, après les vérifications pertinentes. Ne pas réécrire l'historique partagé, effectuer de force-push ou supprimer des références utiles sans décision explicite.

## 7. Intégration continue

La CI GitHub Actions de C01 exécute les contrôles de qualité, les tests déterministes et le démarrage du CLI sous Python 3.13. Les essais avec Ollama sont exécutés séparément sur un poste équipé.

Les dépendances de CI doivent être maîtrisées, les permissions minimales et les données de test non sensibles. La CI rend visibles les échecs et les contrôles non exécutés. Les essais nécessitant un modèle réel, un environnement local particulier ou une revue humaine restent identifiés séparément, avec leur résultat propre.

Les procédures de build, de distribution et de publication seront ajoutées lorsque ces fonctionnalités existeront. Ne pas anticiper une infrastructure de déploiement sans besoin identifié.

## 8. Documentation et validation d'un incrément

Chaque incrément doit avoir un objectif identifiable, un périmètre et des critères de validation définis avant les vérifications, en fonction des risques et capacités concernés. Les changements importants d'architecture sont justifiés dans `ARCHITECTURE.md` ou dans une décision dédiée si sa complexité le nécessite.

Avant de déclarer un incrément terminé :

1. Vérifier que le changement répond au besoin et préserve les garanties applicables.
2. Exécuter les contrôles applicables, vérifier les critères obligatoires et consigner les résultats, les limites et les vérifications non réalisées. Restreindre les capacités annoncées au périmètre effectivement validé.
3. Vérifier les changements d’autorité ou de format sur les lectures, la reprise, la suppression et les anciens enregistrements applicables. Pour un parcours intégré, exercer le point d’entrée habituel et les interruptions pertinentes.
4. Mettre à jour uniquement les documents concernés et la roadmap si un jalon évolue.
5. Relire le diff, vérifier les fichiers indexés et l'état Git.

La documentation décrit les capacités effectivement disponibles et distingue les choix retenus, les hypothèses et les garanties qualifiées. Éviter les rapports répétitifs et les sous-jalons sans livrable utile.

## Références

- [Consignes de contribution](../AGENTS.md)
- [Vision produit](VISION.md)
- [Architecture cible](ARCHITECTURE.md)
- [Sécurité](SECURITY.md)
- [Roadmap](ROADMAP.md)
