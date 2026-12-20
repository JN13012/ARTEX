# Développer le SDK Argos

Les [consignes du dépôt](../AGENTS.md) s’appliquent à ce module. Le SDK
porte les contrats généralistes et reste indépendant des packages métier
Argos, de PostgreSQL et des politiques d’autorisation de l’application.
Une réponse du modèle reste une donnée non fiable. Les effets restent soumis
aux contrôles indépendants des [exigences de sécurité](../docs/SECURITY.md).

## Reprise fidèle de Norma

- Internaliser progressivement [Norma v0.4.14 à
  `d582d87d153a9d64ce5a810997317730b1f49561`][norma]. La première reprise
  couvre `LICENSE`, `go.mod`, `go.sum` et tout `llm/`, tests compris.
  Conserver l’identité de module `github.com/Autumn-27/norma`, la
  [licence Apache-2.0][licence] et les attributions d’origine.
- Lire l’arbre et les blobs épinglés via l’intégration GitHub en lecture
  seule. Vérifier automatiquement les chemins relatifs à `sdk/`, les modes
  Git, l’identité des blobs et l’égalité octet pour octet. Importer les
  sources et tests sans réimplémentation, renommage, reformatage, optimisation
  ni modification fonctionnelle. Examiner les fichiers indexés et vérifier
  que le diff avec les originaux est vide sur le périmètre repris.
- Conserver la provenance et les résultats de qualification suivant la
  [politique de dépendances](../docs/DEPENDENCIES.md#code-interne-code-internalisé-et-modules-externes).
  Retrouver les implémentations remplacées dans l’historique Git et conserver
  les rapports de qualification antérieurs à titre historique.
- Revoir le code, les tests et les dépendances avant exécution. Consigner les
  anomalies et les risques bloquants dans la documentation Argos. Les
  correctifs futurs et leurs tests relèvent de commits distincts.
- Les [études existantes][etudes], notamment celles fondées sur
  [Norma v0.4.12 à `6f8b270a424f028cd4657b6a91dd92277b13163b`][historique],
  orientent vers les sources et les preuves. Utiliser le [comparatif Git
  épinglé][comparaison] pour vérifier les écarts qui touchent les fichiers
  étudiés. Pour établir un comportement, examiner d’abord le code et les
  tests originaux, puis les manifestes, la configuration, la documentation
  officielle et les analyses Argos selon le besoin.

## Contrats et vérification

- Après revue, compiler depuis `sdk/` et exécuter les tests originaux
  applicables dans un environnement isolé, sans secrets ni fournisseur réel.
  Autoriser uniquement les fixtures nécessaires, sans exécuter d’outils contre
  des cibles. Consigner les commandes, les résultats et les cas omis.
- Pour les changements ultérieurs, documenter les garanties des API et des
  formats, dont la compatibilité, l’annulation, les erreurs et les résultats
  partiels. Exercer les points d’entrée usuels et les frontières affectées.
  Pour les tests de flux, distinguer la fin de consommation de la confirmation
  d’une réponse complète.

## Commentaires et documentation des changements Argos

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
