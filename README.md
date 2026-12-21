# ARTEX

docker compose --profile backend up -d --build

Pour réutiliser les volumes d’une installation Compose existante après
un changement de nom du projet, renseigner l’ancien nom du projet dans
`ARTEX_VOLUME_PREFIX` dans le fichier `.env` à la racine.

ARTEX est un projet de plateforme agentique local-first pour l’analyse
supervisée et les usages défensifs en cybersécurité. Le projet vise à
réduire le travail répétitif et à rendre les observations, les preuves et
les limites vérifiables.

Le développement privilégie la reprise fidèle des sources amont autorisées
à une révision épinglée. Le code et les tests d’origine servent de
références, la copie est vérifiée par comparaison et les corrections sont
traitées dans des commits séparés. L’admission opérationnelle fait l’objet
d’une qualification distincte.

## Références amont

- [Norma v0.4.14][norma], épinglé à
  `d582d87d153a9d64ce5a810997317730b1f49561`, fournit le socle actuel du SDK.
- [ARTEX][artex] est repris dans [ARTEX/](ARTEX/). La [comparaison A00](audit/A00_PROVENANCE/P2/REPORT.md) établit la fidélité des 2 187 fichiers à la révision auditée.
  Les rapports archivés conservent les chemins de leurs révisions d’origine.

## Contenu et état

- [Pilotage de l’audit](audit/AUDIT_STATUS.md) · [Cartographie](audit/diagrams/README.md) · [Actions](audit/findings.md)
- [sdk/][sdk] contient la reprise de Norma, dont le paquet LLM, le moteur d’agents et les outils. La [licence][licence] est conservée. Le rapport initial et ses essais sur réponses simulées portent sur le premier lot LLM. Le module applicatif autonome sélectionne encore Norma externe. Voir la [résolution des dépendances Go](docs/DEPENDANCES_GO.md).
- [docs/audits/][audits] contient le [rapport de reprise][baseline] et les
  rapports concernant `creack/pty` et `hinshun/vt10x`. Ces deux versions
  figurent dans le manifeste Norma repris. Leur intégration opérationnelle
  reste à qualifier.
- [docs/SECURITY.md][securite] décrit les garanties de sécurité attendues.

Les contributions suivent les [consignes du dépôt][depot] et celles du
[SDK][sdk-agents].

[norma]: https://github.com/BaaRai/Norma/tree/d582d87d153a9d64ce5a810997317730b1f49561
[artex]: https://github.com/BaaRai/ARTEX/tree/95c5cea79bcfecdaf46328d8a84e78f73ba9bf49
[sdk]: sdk/
[licence]: sdk/LICENSE
[audits]: docs/audits/
[baseline]: docs/audits/SDK_NORMA_V0_4_14_BASELINE.md
[securite]: docs/SECURITY.md
[depot]: AGENTS.md
[sdk-agents]: sdk/AGENTS.md
