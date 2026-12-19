# SDK-01 — Contrats LLM

## Données et JSON

`Request` porte l’historique ordonné, les schémas descriptifs, le plafond de
sortie, la température et les séquences d’arrêt. `Request.Validate` vérifie
leur structure. Les rôles `system`, `user`, `assistant` et `tool` décrivent
l’origine des messages. Le choix du modèle appartient à l’implémentation de
`Provider`. L’appelant reste responsable de l’origine et de l’admission des
messages, ainsi que de la validation des arguments et de l’autorisation des
effets. Un ID associe un résultat à un appel proposé. Cette association
ne valide ni la causalité de l’historique ni les permissions.

Un bloc est un objet JSON avec un `kind` non vide. `text` et `reasoning`
portent une chaîne `data`, qui peut être vide. `tool_call` et `tool_result`
portent les objets décrits par `ToolCall` et `ToolResult`. `arguments` et
`output` acceptent toute valeur JSON présente, y compris `null`. Un autre
`kind` peut porter des données opaques, une valeur `null` ou omettre `data`.
Chaque bloc garde la totalité de son objet, avec les membres additionnels
même lorsqu’il s’agit d’un type connu. Le décodeur rejette les clés dupliquées
dans les objets de bloc et les enveloppes d’appel et de résultat. Les valeurs
opaques restent brutes. `Content.JSON` restitue les octets reçus par le bloc.
Quand le bloc est réencodé dans un message, `encoding/json` peut modifier les
espaces et les échappements. Le format vise la conservation des valeurs et
des extensions du bloc. Les champs typés hors des blocs suivent les règles
standard de `encoding/json`, notamment pour les champs inconnus.

Dans les champs optionnels pointeurs et les compteurs d’usage, l’absence et
`null` signifient « non renseigné ». Un zéro fourni reste un zéro. Pour les
listes, une liste vide explicite reste distincte d’une liste nil. Les schémas
restent des objets JSON bruts et gardent leurs grands nombres. Le SDK vérifie
leur structure de premier niveau. L’interprétation du dialecte et la validation
des instances relèvent de l’appelant.

## Résultats et annulation

`Provider.Complete` rend une `Response` et une erreur. `Response.Validate`
contrôle la cohérence de la paire. Un échec peut rendre un message assistant
partiel et de l’usage. Un adaptateur peut conserver des arguments incomplets
dans un bloc opaque sous forme de chaîne JSON. `Provider.Stream` fournit un
itérateur à consommation unique. `Consume` livre les blocs et fragments dans
leur ordre d’arrivée et rend le résultat de la lecture avec son usage. Pour les appels entrelacés,
`ToolCallStart` et les fragments d’arguments partagent l’index du bloc. Les
fragments sont des octets qui peuvent couper Unicode ou JSON. Ils sont transmis
tels quels. Un fragment reçu dans le même tuple qu’une erreur est livré avant
le traitement de l’erreur, sous réserve d’une annulation déjà observée.

| Statut | Condition observée par `Consume` | Erreur |
| --- | --- | --- |
| `complete` | `ModelEnd` confirme la complétude, puis l’itérateur se termine proprement | `nil` |
| `token_limit` | `ModelEnd` confirme l’arrêt pour plafond de sortie | `nil` |
| `incomplete` | `ModelEnd` confirme une autre fin incomplète | `nil` |
| `interrupted` | Erreur de lecture ou événement invalide | Erreur d’origine accessible via `errors.Is`, le cas échéant |
| `canceled` | Le contexte ou une erreur du producteur signale une annulation ou une échéance | `errors.Is` reconnaît l’erreur de contexte |
| `consumer_stopped` | Le visiteur retourne `false` avant la confirmation | `nil` |
| `unconfirmed` | Fin propre sans `ModelEnd` observable | `ErrUnconfirmed` |

Le motif d’arrêt décrit l’issue du modèle et le statut décrit ce qui a été
confirmé. Une erreur ou un autre événement après `ModelEnd` invalide sa
confirmation. Une annulation observée aux frontières de lecture et du
visiteur prime sur les autres issues. Si un visiteur s’arrête sur un fragment
associé à une erreur, l’erreur de lecture prime. L’arrêt du visiteur interrompt
l’itération et laisse le producteur libérer ses ressources. L’annulation d’une
lecture bloquée dépend d’un producteur coopératif qui utilise le même contexte.

L’usage représente des instantanés cumulatifs partiels d’une invocation.
`MergeSnapshot` garde la plus grande valeur connue par compteur, y compris
pour la sortie. Les échos et les répétitions donnent ainsi le même total.
Les producteurs doivent convertir les incréments et écarter les valeurs
provisoires qui ne sont pas des compteurs. Les compteurs de cache sont des
sous-ensembles de l’entrée. Le résultat de flux garde les compteurs déjà
reçus même après une interruption. L’agrégation entre invocations et la
conciliation avec une facture relèvent de l’appelant.

## Référence et arbitrages

La [section LLM de l’étude Argos][etude] a servi à localiser les projections,
les échos et les oracles. Le [comparatif épinglé v0.4.12–v0.4.14][comparaison]
et les sources v0.4.14 ont été consultés en lecture seule sur GitHub.

| Comportement vérifié | Décision SDK-01 | Sources primaires |
| --- | --- | --- |
| Norma distingue message, contenu, schéma, requête et fournisseur. Les blocs connus suivent une forme Anthropic et v0.4.14 ajoute `PromptCacheKey` pour les projections Chat et Responses. | Conserver ces responsabilités avec un format JSON interne à Argos et des blocs opaques génériques. Laisser le routage et les options de cache aux futurs adaptateurs. | [Types][types], [interface][provider], [tests de cache][cache], [tests de rejeu][opaque] |
| Messages termine à EOF et peut recevoir `message_stop`. Chat synthétise un arrêt aussi après EOF. Responses traduit `completed` et `incomplete` en delta sans `SEMessageStop`. La projection `incomplete` hors plafond peut prendre `end_turn`. | Exiger une issue `ModelEnd` fondée sur une preuve du protocole et un retour propre de l’itérateur. Distinguer une limite de tokens et toute autre fin incomplète. | [Messages][anthropic], [Chat][chat], [Responses][responses], [tests Responses][responses-test] |
| Norma fusionne par maximum l’usage d’entrée et de cache répété et additionne les sorties. La projection Messages écarte la sortie provisoire de début de flux. | Spécifier des instantanés cumulatifs pour tous les compteurs. Garder les compteurs absents distincts du zéro. | [Types][types], [Messages][anthropic], [tests d’écho][echo] |
| L’accumulateur Norma dirige les fragments d’arguments vers le dernier appel commencé et substitue `{}` aux arguments vides ou invalides. | Fournir un index par fragment, préserver les octets et laisser l’assemblage hors de ce lot. | [Accumulateur][acc] |
| La lecture synchrone v0.4.14 borne les corps HTTP. Le manifeste amont concerne le SDK Norma entier. | Définir les contrats synchrones et les erreurs avec résultat partiel. La politique de lecture et les plafonds de transport appartiennent aux futurs adaptateurs. Le code Go du lot utilise la bibliothèque standard. | [Lecture bornée][body], [test][body-test], [manifeste][manifest], [README Norma][norma-readme], [licence][licence] |

Les tests Argos utilisent des données synthétiques et un fournisseur en
mémoire. Ils qualifient les contrats Go et JSON, y compris les issues de fin,
les échos et la conservation des données partielles. Les projections vers un
protocole fournisseur, la validité des données opaques et la fidélité des
compteurs d’un service réel demandent une qualification propre.

Depuis `sdk/`, `go build ./...`, `go test ./...`, `go test -race ./...`,
`go test -cover ./...` et `go vet ./...` ont réussi avec Go 1.27.5 et
`GOPROXY=off`, avec le workspace puis avec `GOWORK=off`. La couverture
est de 97,8 % des instructions dans les deux modes.

[etude]: ../../docs/research/references/artex/03_NORMA_SDK/NORMA_SDK.md#fournisseurs-llm-projections-et-transport
[comparaison]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...d582d87d153a9d64ce5a810997317730b1f49561
[types]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go
[provider]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/provider.go
[acc]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/accumulate.go
[cache]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/prompt_cache_key_test.go
[opaque]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/anthropic_redacted_thinking_test.go
[anthropic]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/anthropic.go
[chat]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai.go
[responses]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_responses.go
[responses-test]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_responses_test.go
[echo]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/anthropic_usage_echo_test.go
[body]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/readbody.go
[body-test]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/readbody_test.go
[manifest]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/go.mod
[norma-readme]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/README.md
[licence]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/LICENSE
