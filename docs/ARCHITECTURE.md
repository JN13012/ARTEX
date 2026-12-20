# Argos — Architecture

## Décisions de cadrage

| Décision | Conséquence |
| --- | --- |
| Go et monorepo | Une base commune de développement, de tests et de documentation. Le découpage en modules Go reste ouvert. |
| Monolithe modulaire | Des responsabilités et interfaces explicites au sein d’une application, avec un découpage guidé par les usages et les frontières de confiance. |
| SDK agentique généraliste interne | Les contrats génériques restent indépendants des règles de cybersécurité propres à Argos. Le socle est constitué par [reprise fidèle et progressive de Norma](../sdk/AGENTS.md#reprise-fidèle-de-norma). |
| PostgreSQL | Persistance principale. La version, les schémas, les migrations et le stockage des pièces restent à définir. |
| Local-first | Priorité aux traitements et au stockage locaux. Chaque flux externe éventuel dépend de sa propre décision d’autorisation. |

La conception doit préserver les [garanties de sécurité](SECURITY.md)
indépendamment des choix de modèles et de bibliothèques. Les décisions
d’intégration suivent la [politique de dépendances](DEPENDENCIES.md).

## Choix ouverts

Le [jalon M2](ROADMAP.md#m2) délimitera les responsabilités, les autorités
sur les états, les interfaces et les frontières de confiance. La version
Go, l’arborescence et le découpage en modules seront fixés au moment où
leurs contraintes auront été établies. Les choix de fournisseurs de
modèles, d’interface, de configuration, de stockage des pièces et
d’exploitation restent ouverts aux jalons concernés.

## Historique

La [revue M2 de l’ancien socle](M2_ARCHITECTURE_REVIEW.md) reste consultable
pour ses preuves et ses questions de conception. Les arbitrages de cette
revue portent sur l’architecture antérieure. La
[référence Git avant réinitialisation](https://github.com/JN13012/argos/blob/8a0670c1634810f726172fc17c284e9286621a70/docs/ARCHITECTURE.md)
conserve la description complète de cette architecture.

Le [manifeste R5.4](../scripts/research/r5_4.json) est une donnée historique
des registres ARTEX maintenue à son chemin de référence. Les commandes de
maintenance décrites dans ces registres concernent le socle antérieur.
