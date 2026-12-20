# A03 · Provenance et exceptions

20 décembre 2026 · [Sources ATROX 81d8b125](https://github.com/JN13012/ATROX/tree/81d8b125f87424c2a9a7299e8b65700db88cfeda) · [Registre](../findings.md)

Décision du propriétaire : vérifier l’identité des distributions reconnues et réserver la lecture approfondie aux substitutions, écarts, sources opaques ou inattendues. Un dépôt tiers identifié ne constitue pas un indice de malveillance. Réexaminer si version, provenance ou empreinte change.

## Contrôles de provenance

| Source | Comparaison | Décision |
|---|---|---|
| [BBOT 3.1.0](https://pypi.org/project/bbot/3.1.0/#files) | [Projet Black Lantern Security](https://github.com/blacklanternsecurity/bbot/tree/beca7d2fadeae998acb23b6c5c375f42acceb316). Les deux SHA-256 du [verrou](../../ATROX/requirements-bbot.lock) correspondent intégralement au wheel et à la source publiés sur PyPI. PyPI indique une absence d’attestation pour ces deux fichiers. | Provenance acceptée au niveau registre. Aucun audit interne supplémentaire. |
| [meteorjson 3.13.0](https://pypi.org/project/meteorjson/3.13.0/#files) et [meteorjson-orjson 0.1.0](https://pypi.org/project/meteorjson-orjson/#files) | Les trois SHA-256 du [second verrou](../../ATROX/requirements-bbot-meteorjson.lock) figurent sur PyPI. Les attestations affichées renvoient à [Trail of Bits](https://github.com/trailofbits/meteorjson/tree/bdfa9aea7d3fc5b83f776465f6f19f447631c641). | Le remplacement de orjson via .pth est déclaré et attribué. Pas d’écart relevé. |
| [Registre web](../../ATROX/web/package-lock.json) | 668 URL sur 668 commencent par https://registry.npmjs.org/ suivi du nom installé et de /-/. Six entrées intégrées sans URL. | Aucune redirection explicite vers une autre source dans ces champs. Identité de chaque éditeur non établie par ce test. |
| [Module Go](../../ATROX/go.mod#L100) | Un seul replace. La source BaaRai/Norma diffère du chemin logique Autumn-27/norma. | Exception examinée ci-dessous. |

Contrôles sur métadonnées publiques, sans installation ni calcul sur des octets téléchargés. Les empreintes BBOT et Meteorjson ne s’étendent pas aux installations secondaires. Les verrous pip examinés ne contiennent aucune référence directe à un dépôt Git ou une URL. Les index effectifs du poste restent inconnus.

## R26 · Fork Norma

GitHub rattache [BaaRai/Norma](https://github.com/BaaRai/Norma) à [Autumn-27/Norma](https://github.com/Autumn-27/Norma/tree/96a7088466d21bd5a59fdd44e4b5bb305b711927). Le tag v0.4.14 du fork pointe sur [d582d87](https://github.com/BaaRai/Norma/commit/d582d87d153a9d64ce5a810997317730b1f49561). [Comparaison depuis l’ancêtre commun](https://github.com/BaaRai/Norma/compare/70d12d96de11030137b968e7637385fb09529109...d582d87d153a9d64ce5a810997317730b1f49561) : 60 fichiers modifiés, dont 30 hors tests. Les 60 diffs comportent autant de lignes ajoutées que l’annonce GitHub. Recherche ciblée sur les ajouts hors tests : URL, accès à l’environnement, requêtes, processus, écritures et directives Go. Aucune conclusion exhaustive sur le code inchangé ou les adresses construites dynamiquement.

- [WebSearch](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/tool/websearch.go#L113-L149) ajoute Keenable. [ARTEX](../../ATROX/agent/mainagent.go#L150-L159) transmet la configuration. Si la recherche est activée et ce fournisseur choisi, le [POST](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/tool/websearch.go#L462-L505) transmet la requête et ses paramètres à api.keenable.ai, avec clé et titre si renseignés. Le choix vide donne ddgs dans le SDK. Aucun appel Keenable au démarrage établi.
- [Fournisseurs](https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/provider.go) : les URL Anthropic et OpenAI peuvent dépendre de l’environnement. R15 suit la destination réellement retenue. La reprise directe de WebFetch reste suivie en R33 conformément à [P1](P1_GO/FINDINGS.md).
- Aucun ajout identifié dans ce filtrage ne démontre une porte dérobée. La source est un fork déclaré. Les six concordances historiques de P1 portent sur les projections locales Norma et terminaux.

## Limites

Ce tri ne certifie ni les propriétaires des transitives individuelles, ni les couches d’images, ni les téléchargements indirects à l’exécution. Si une provenance reste indéterminée, examiner uniquement la source en cause. Conserver les risques connus et les décisions d’isolation existantes. Aucun lancement WSL.
