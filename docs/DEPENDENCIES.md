# Argos — Dépendances

La bibliothèque standard Go est le premier choix lorsqu’elle couvre le
besoin. Un ajout répond à un usage identifié et apporte un bénéfice qui
justifie son coût de maintenance. La popularité et l’origine d’un composant
ne suffisent pas à établir sa fiabilité.

## Stratégies de cadrage

| Composant | Stratégie retenue ou envisagée | Motif et qualification attendue |
| --- | --- | --- |
| `creack/pty` | Internalisation envisagée après audit | Périmètre spécialisé. Vérifier le besoin, le support des plateformes, les droits et la charge de maintenance. |
| `hinshun/vt10x` | Internalisation envisagée après audit | L’ancienneté de la révision précédemment étudiée motive l’examen de la maintenance. Vérifier l’utilité, la compatibilité, les limites et le suivi amont avant décision. |
| `golang.org/x/net` | Dépendance amont si le besoin est confirmé | Maintenir l’accès aux corrections amont d’un ensemble réseau complexe. Restreindre l’usage aux packages nécessaires et qualifier la version choisie. |
| `gopkg.in/yaml.v3` | Évaluer le successeur officiel maintenu | Vérifier le statut amont, la nécessité de YAML et la compatibilité des données et des comportements avant de choisir un module. |
| Norma | Sources internalisées progressivement dans le SDK généraliste | Épingler la révision, préserver le module et les fichiers d’origine, puis qualifier les contrats et leurs limites sur le [périmètre autorisé](../sdk/AGENTS.md#reprise-fidèle-de-norma). |

Les versions et les chemins d’intégration restent ouverts. La mention d’une
version dans un corpus historique ne constitue pas une approbation. M0
formalise les stratégies. La qualification des références relève de
[M1](ROADMAP.md#m1) et l’admission des dépendances de [M4](ROADMAP.md#m4).

## Code interne, code internalisé et modules externes

- Le code interne est conçu, testé et maintenu dans Argos.
- Le code tiers internalisé conserve une provenance et une licence tierces.
  L’import initial identifie la révision exacte et préserve les sources,
  tests, licences et attributions. Vérifier l’intégrité de cet état et
  consigner son périmètre. Isoler les adaptations dans des commits
  ultérieurs et maintenir le relevé des écarts et des correctifs amont.
- Les modules externes restent suivis en amont. Déclarer les modules directs
  et consigner le graphe résolu et ses changements, y compris les modules
  transitifs, sources de remplacement et contraintes de plateforme.
  Versionner `go.mod` et les empreintes `go.sum` applicables lorsque les
  modules seront créés. Traiter séparément la provenance et le coût de
  maintenance des outils de build et de CI.

## Admission et suivi

1. Consigner le besoin, les solutions examinées, le périmètre utilisé,
   la révision ou version exacte, la source et le responsable du suivi.
2. Examiner licences et obligations d’attribution sur le périmètre direct
   et transitif. Vérifier l’intégrité des sources par rapport aux références
   et empreintes attendues. Examiner la maintenance, les avis de sécurité
   et l’exposition effective aux vulnérabilités connues.
3. Vérifier le comportement attendu et les erreurs aux points
   d’intégration. Couvrir les entrées pertinentes, les plateformes
   annoncées, la compatibilité avec les données existantes et les
   [contrôles de sécurité](SECURITY.md) concernés.
4. Admettre une dépendance quand les critères applicables sont vérifiés,
   la provenance traçable et le suivi attribué. Consigner les limites et
   garder une décision ouverte lorsque la preuve est insuffisante.

Pour chaque mise à jour, examiner le diff de résolution ou des sources
internalisées, les licences, la compatibilité, les avis de sécurité et les
tests de non-régression avant adoption. Réexaminer les signalements entre
mises à jour et maintenir une procédure de correction, de retour à une
version qualifiée ou de retrait selon le risque. Retirer les modules sans
usage après vérification des références et des tests affectés.
