# Argos — Développement

Le développement suit les incréments de la [roadmap](ROADMAP.md). Les
[consignes de contribution](../AGENTS.md) cadrent la reprise d’une session
et les conventions Git.

## Conventions Go

- Donner à chaque package une responsabilité claire. Introduire une interface
  lorsqu’un appelant a besoin d’un contrat et limiter les API exportées.
- Préférer les types et la bibliothèque standard Go lorsqu’ils répondent au
  besoin. Justifier les ajouts suivant la [politique de dépendances](DEPENDENCIES.md).
- Formater avec `gofmt`. Propager les erreurs avec le contexte utile, sans
  exposer de secrets. Propager l’annulation et les échéances aux opérations
  qui en dépendent.
- Documenter les contrats exportés et les invariants dont la lecture du
  code ne suffit pas à comprendre les conséquences.

## Tests et qualification

Les premiers incréments Go introduisent leurs tests avec `testing` et
exécutent `go test ./...` dès que le module concerné existe. Exercer le
point d’entrée habituel, les cas limites, les échecs partiels et les
régressions spécifiques. Pour les accès concurrents, ajouter des cas et des
contrôles adaptés aux plateformes prises en charge.

Distinguer tests déterministes, intégration et essais nécessitant un
environnement particulier. Décrire les données d’essai, le résultat
attendu, le résultat observé et les limites. Utiliser des données
synthétiques ou expurgées. Prévoir des oracles indépendants des résultats
produits par le système. Les seuils de performance se fondent sur un
protocole reproductible et des mesures.

La version de Go, la CI, les vérifications reproductibles et les règles
de publication d’artefacts seront définies dans les jalons prévus.

## Validation d’un incrément

1. Vérifier le périmètre et les critères de réussite du jalon.
2. Exécuter les contrôles du changement et les cas de non-régression.
   Lorsqu’un contrat évolue, couvrir les anciens enregistrements,
   l’interruption, les nouvelles tentatives et la cohérence des états
   dans la mesure où ils s’appliquent.
3. Vérifier les [garanties de sécurité](SECURITY.md) aux frontières
   touchées, y compris les refus et les erreurs. Chaque garantie annoncée
   doit avoir une preuve adaptée.
4. Mettre à jour les documents touchés et consigner les résultats, les
   limites et les contrôles omis. Vérifier les liens locaux.
5. Relire le diff et les fichiers indexés, puis vérifier leur propreté
   et leur périmètre avant chaque commit.
