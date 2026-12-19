# Développer le SDK Argos

Les [consignes du dépôt](../AGENTS.md) s’appliquent à ce module. Le SDK
porte les contrats généralistes et reste indépendant des packages métier
Argos, de PostgreSQL et des politiques d’autorisation de l’application.
Une réponse du modèle reste une donnée non fiable. Les effets restent soumis
aux contrôles indépendants décrits dans les [exigences de sécurité](../docs/SECURITY.md).

## Références techniques

- [Norma v0.4.14 à `d582d87d153a9d64ce5a810997317730b1f49561`][norma]
  sert de référence technique en lecture seule via l’intégration GitHub.
  Sa [licence est Apache-2.0][licence]. Toute reprise de code exige une
  décision distincte suivant la [politique de dépendances](../docs/DEPENDENCIES.md#code-interne-code-internalisé-et-modules-externes).
  Tracer le commit, les chemins repris, la licence, les attributions et les
  adaptations. Garder Norma hors des dépendances du SDK.
- Les [études existantes][etudes] guident vers les responsabilités, contrats,
  dépendances, invariants, cas limites et tests. Elles reposent notamment sur
  [Norma v0.4.12 à `6f8b270a424f028cd4657b6a91dd92277b13163b`][historique].
  Pour chaque lot, vérifier les écarts sur les fichiers concernés depuis
  cette révision. Partir du [comparatif Git épinglé][comparaison] et ouvrir
  les registres seulement pour une preuve précise.
- Pour établir un comportement, lire dans l’ordre le code original, les
  tests originaux, les manifestes et configurations, la documentation
  officielle, puis les études Argos. Distinguer comportement observé,
  assertion de test, comportement documenté, hypothèse et décision Argos.
  Signaler les divergences et arbitrer avant de reprendre un comportement.

## Conduite d’un lot

1. Vérifier la branche, le commit, les diffs, le périmètre autorisé et les
   prérequis de la [roadmap](../docs/ROADMAP.md#m5).
2. Repérer les sections utiles des études. Lire le code et les tests épinglés,
   relever les contrats et dépendances, puis auditer les invariants, erreurs,
   cas limites et frontières touchés par le lot.
3. Implémenter le périmètre autorisé selon le [guide Go](../docs/DEVELOPMENT.md).
   Définir les garanties de compatibilité des API et formats effectivement
   exposés, ainsi que l’annulation, les erreurs et les résultats partiels
   applicables. Traiter les optimisations dans des changements distincts,
   justifiés par des mesures reproductibles.
4. Compiler et tester depuis le module. Vérifier le contrat par les points
   d’entrée usuels, les tests unitaires et les non-régressions applicables.
   Signaler les anomalies bloquantes et les preuves manquantes. Les
   améliorations facultatives restent hors des critères de clôture.
5. Relire le diff et l’index, exécuter `git diff --check` et créer les commits
   atomiques prévus à la racine. Consigner les contrôles, leurs résultats et
   leurs limites dans le bilan du lot.

## Proposition pour SDK-01

Sous réserve d’autorisation et des prérequis M2 à M4 applicables, cadrer les
messages, éléments de contenu, schémas de description, requêtes, résultats
synchrones, événements de flux et contrat d’appel LLM. Ce périmètre est
testable en mémoire avec la bibliothèque standard et des fournisseurs
factices. Reporter les adaptateurs, HTTP/SSE, les reprises, l’accumulation et
les options spécifiques aux fournisseurs jusqu’au besoin correspondant.

- Lire [`types.go`][types] et les événements et l’interface dans
  [`provider.go`][provider]. Ces déclarations s’appuient sur
  `encoding/json`, `context` et `iter` chez Norma. La fabrique du même
  fichier dépend des adaptateurs et du limiteur. Lire [`accumulate.go`][acc]
  pour comprendre les contraintes du consommateur du flux.
- Partir de la [section LLM de l’étude historique][llm]. Lire les tests
  d’[usage et échos][usage], de [flux et réponse synchrone][responses] et de
  [conservation des blocs opaques][redacted] pour repérer les assertions
  transposables. Vérifier à la révision actuelle les choix de fin de flux et
  les champs propres aux fournisseurs, dont `PromptCacheKey` dans v0.4.14.
- À la clôture, exécuter `go build ./...` et `go test ./...` depuis `sdk/`.
  Couvrir les variantes de contenu retenues et les allers-retours des
  formats exposés, l’association entre appel et résultat, l’usage et le motif
  d’arrêt, ainsi que la fin nominale du flux, l’arrêt de la consommation,
  l’erreur après données partielles et l’annulation. Définir explicitement
  la différence entre une fin de consommation et une réponse complète.

[norma]: https://github.com/BaaRai/Norma/tree/d582d87d153a9d64ce5a810997317730b1f49561
[licence]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/LICENSE
[historique]: https://github.com/BaaRai/Norma/tree/6f8b270a424f028cd4657b6a91dd92277b13163b
[comparaison]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...d582d87d153a9d64ce5a810997317730b1f49561
[etudes]: ../docs/research/references/artex/README.md
[llm]: ../docs/research/references/artex/03_NORMA_SDK/NORMA_SDK.md#fournisseurs-llm-projections-et-transport
[types]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go
[provider]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/provider.go
[acc]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/accumulate.go
[usage]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/anthropic_usage_echo_test.go
[responses]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_responses_test.go
[redacted]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/anthropic_redacted_thinking_test.go
