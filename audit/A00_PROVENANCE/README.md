# A00 — Provenance, intégrité et audit différentiel

La passe [P1](P1/REPORT.md) a pour verdict **PASS AVEC RÉSERVES**. Les 2 187 fichiers du disque correspondent à ARTEX au commit `95c5cea79bcfecdaf46328d8a84e78f73ba9bf49`. Les 2 186 fichiers présents dans l’index conservent leurs octets et leurs modes. L’index les place sous `argos/`, tandis que le disque les porte sous `ATROX/`. Le modèle `.env.example` est présent sur disque et absent de l’index.

| Pièce | Contenu |
|---|---|
| [Rapport](P1/REPORT.md) | Verdict, mesures, réserves et clôture |
| [Périmètre](P1/SCOPE.md) | État Git initial et délimitation de l’import |
| [Méthode](P1/METHODOLOGY.md) | Acquisition, contrôles et protocole de reproduction |
| [Provenance](P1/PROVENANCE.md) | Révision amont, preuves et historique inspecté |
| [Inventaire](P1/INVENTORY.csv) | Une ligne par chemin amont et métadonnées des trois états |
| [Différentiel](P1/DIFFERENTIAL.csv) | Écarts entre chemins Git et disque, omission et écarts d’export |
| [Couverture](P1/COVERAGE.csv) | Niveaux D0 à D4 et contrôles restants |
| [Constats](P1/FINDINGS.md) | Preuves, impacts et limites |
| [Journal](P1/COMMANDS.log) | Commandes, résultats et listes Git initiales |
| [Empreintes](P1/SHA256SUMS.txt) | SHA-256 des livrables |

Conserver P1 telle quelle après validation. Utiliser un dossier P2, P3 ou ultérieur pour une reprise de la comparaison. L’ouverture d’A01 requiert une validation explicite du pilote.
