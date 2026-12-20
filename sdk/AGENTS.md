# Développer le SDK Argos

Appliquer les [consignes du dépôt][argos] à tout changement dans ce module.

- Utiliser [Norma v0.4.14 à `d582d87d153a9d64ce5a810997317730b1f49561`][norma]
  comme référence de la reprise actuelle. Préserver l’identité de module
  `github.com/Autumn-27/norma` et la [licence Apache-2.0][licence].
- Comparer chaque import depuis la racine du module amont. Vérifier les
  chemins correspondants sous `sdk/`, les modes et l’identité des blobs.
  Le [rapport de reprise][baseline] consigne les preuves et les limites de
  la qualification actuelle.
- Lorsque les vérifications sont autorisées, compiler et exécuter les tests
  d’origine depuis `sdk/` en isolation. Garder les manifestes en lecture
  seule et limiter le réseau aux fixtures requises. Vérifier les résultats
  aux points d’entrée publics et comparer les comportements observés à
  ceux établis par le code et les tests épinglés.
- Pour toute adaptation ultérieure, vérifier les non-régressions du contrat
  touché, notamment la compatibilité des formats, les erreurs, l’annulation
  et les résultats partiels. Documenter les API Go exportées et les
  invariants utiles dans les changements Argos.

[argos]: ../AGENTS.md
[norma]: https://github.com/BaaRai/Norma/tree/d582d87d153a9d64ce5a810997317730b1f49561
[licence]: LICENSE
[baseline]: ../docs/audits/SDK_NORMA_V0_4_14_BASELINE.md
