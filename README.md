# Argos

Argos est un projet de plateforme agentique local-first pour l’analyse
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
- [ARTEX][artex] est une référence amont distincte. Le dépôt contient
  actuellement une reprise de Norma uniquement.

## Contenu et état

- [sdk/][sdk] contient le paquet Go `llm/` de Norma, ses 20 fichiers de test,
  ses manifestes et sa [licence][licence]. La compilation et les tests sur
  des réponses simulées ont été vérifiés en environnement isolé. L’usage
  avec un fournisseur réel et les protections de l’application restent
  à qualifier. Le dépôt contient uniquement ce socle SDK côté applicatif.
- [docs/audits/][audits] contient le [rapport de reprise][baseline] et les
  rapports concernant `creack/pty` et `hinshun/vt10x`. Ces deux versions
  figurent dans le manifeste Norma repris. Leur intégration opérationnelle
  reste à qualifier.
- [docs/SECURITY.md][securite] décrit les garanties de sécurité attendues.

Les contributions suivent les [consignes du dépôt][argos] et celles du
[SDK][sdk-agents].

[norma]: https://github.com/BaaRai/Norma/tree/d582d87d153a9d64ce5a810997317730b1f49561
[artex]: https://github.com/BaaRai/ARTEX
[sdk]: sdk/
[licence]: sdk/LICENSE
[audits]: docs/audits/
[baseline]: docs/audits/SDK_NORMA_V0_4_14_BASELINE.md
[securite]: docs/SECURITY.md
[argos]: AGENTS.md
[sdk-agents]: sdk/AGENTS.md
