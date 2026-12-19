# Développer le SDK Argos

Les [consignes du dépôt](../AGENTS.md) s’appliquent à ce module. Le SDK
porte les contrats généralistes et reste indépendant des packages métier
Argos, de PostgreSQL et des politiques d’autorisation de l’application.
Une réponse du modèle reste une donnée non fiable. Les effets restent soumis
aux contrôles indépendants des [exigences de sécurité](../docs/SECURITY.md).

## Références techniques

- [Norma v0.4.14 à `d582d87d153a9d64ce5a810997317730b1f49561`][norma]
  sert de référence technique en lecture seule via l’intégration GitHub.
  Sa [licence est Apache-2.0][licence]. Toute reprise de code exige une
  décision distincte suivant la [politique de dépendances](../docs/DEPENDENCIES.md#code-interne-code-internalisé-et-modules-externes).
  Tracer le commit, les chemins repris, la licence, les attributions et les
  adaptations. Garder Norma hors des dépendances du SDK.
- Les [études existantes][etudes], notamment celles fondées sur
  [Norma v0.4.12 à `6f8b270a424f028cd4657b6a91dd92277b13163b`][historique],
  orientent vers les sources et les preuves. Utiliser le [comparatif Git
  épinglé][comparaison] pour vérifier les écarts qui touchent les fichiers
  étudiés. Pour établir un comportement, examiner d’abord le code et les
  tests originaux, puis les manifestes, la configuration, la documentation
  officielle et les analyses Argos selon le besoin.

## Contrats et vérification

- Documenter dans le README du package les garanties des API et formats
  exposés, dont la compatibilité, l’annulation, les erreurs et les résultats
  partiels applicables. Traiter les optimisations dans des changements
  distincts.
- Compiler et tester les changements Go depuis `sdk/` avec
  `go build ./...` et `go test ./...`. Exercer les points d’entrée usuels
  et les frontières affectées, avec des doubles de test ou des fixtures
  locales lorsqu’ils suffisent. Signaler les anomalies bloquantes et les
  preuves manquantes.
- Pour les [contrats LLM](llm/README.md), couvrir selon le changement les
  variantes de contenu, les allers-retours des formats, la conservation
  des blocs opaques, l’association entre appel et résultat ainsi que l’usage,
  ses échos et le motif d’arrêt. Pour les flux, distinguer la fin de
  consommation de la confirmation d’une réponse complète. Tester la fin
  nominale, l’arrêt volontaire, l’erreur après données partielles et
  l’annulation.

## Commentaires et documentation

Privilégier un code lisible, explicite et idiomatique. Documenter les API
exportées. Commenter les contrats et invariants, la propriété des données,
la durée de vie des ressources, la concurrence et l’annulation lorsque le
code seul ne suffit pas. Expliquer les cas limites non évidents et les
décisions inhabituelles.

Éviter les paraphrases du code, les commentaires décoratifs, les répétitions
des README, l’historique des modifications, les explications disproportionnées
et les commentaires générés sans valeur ajoutée. Écrire les commentaires
techniques du code en anglais et la documentation principale en français.

[norma]: https://github.com/BaaRai/Norma/tree/d582d87d153a9d64ce5a810997317730b1f49561
[licence]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/LICENSE
[historique]: https://github.com/BaaRai/Norma/tree/6f8b270a424f028cd4657b6a91dd92277b13163b
[comparaison]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...d582d87d153a9d64ce5a810997317730b1f49561
[etudes]: ../docs/research/references/artex/README.md
