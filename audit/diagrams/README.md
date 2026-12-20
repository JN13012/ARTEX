# Cartographie de l’audit ATROX

[Retour au pilotage](../AUDIT_STATUS.md) · [Registre](../findings.md) · [56 chaînes S01](../A02_MALWARE/P2-B/EXECUTION_CHAINS.csv)

Ces vues Mermaid décrivent le code à la révision [f72d8e5](https://github.com/JN13012/ATROX/tree/f72d8e5eff3ba2c994bc08342084da3a8604edb1). Chaque fichier Markdown contient le schéma modifiable et ses sources. Les flèches représentent des relations statiques. Les pointillés indiquent une condition ou une sélection à confirmer.

| Vue | Couverture actuelle | Prochain complément |
|---|---|---|
| [01 · Modules Go](01-go.md) | Sélection par contexte, C07–C08 | A03 · graphe résolu, provenance des archives et comparaison des versions |
| [02 · Installateur](02-installation.md) | Deux choix et provisionnement, C03–C05 | A03 · scripts npm, entrées Python et téléchargements indirects |
| [03 · Docker](03-docker.md) | Compose principal et quatre recettes | A04 · autres variantes, couches, téléchargements, montages et permissions |
| [04 · Démarrage](04-demarrage.md) | Points d’entrée et effets conditionnels | A05–A06 · destinations réseau, données transmises, secrets et limites des outils |

## Entretien

Pour chaque nouvelle relation, préciser le déclencheur, la source, l’effet et la réserve éventuelle. Relier les nouvelles preuves au registre existant. En cas de changement de version, réviser la vue concernée et indiquer son nouveau commit. Les inventaires CSV conservent le détail. Aucun de ces schémas ne constitue une observation dynamique ou une autorisation.
