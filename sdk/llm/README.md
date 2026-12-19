# Contrats LLM — SDK-01 et SDK-02

L’[adaptateur Chat Completions](openaichat/README.md) implémente `Provider`
pour les conversations textuelles, notamment avec Ollama local.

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

## Assemblage incrémental — SDK-02

`Assemble(ctx, provider.Stream(ctx, req), visit)` construit une `Response`
à partir d’une invocation. Le visiteur est facultatif. Il reçoit chaque
événement de contenu accepté, après copie des fragments par l’assembleur.
Il peut renvoyer `false` pour arrêter la lecture. Le résultat inclut alors
le dernier événement accepté et l’usage observé. `Consume` continue de
définir la priorité des annulations et erreurs de lecture, la confirmation
de fin et la fusion des usages cumulatifs.

| Événement | Règle d’assemblage |
| --- | --- |
| `Block` | Occupe un index avec un bloc entier immuable. Le document JSON d’origine, y compris les extensions des types connus, reste disponible via `Content.JSON`. |
| `Delta` de texte ou de raisonnement | Ouvre un index libre ou ajoute les octets au bloc de même type. La vérification UTF-8 intervient après concaténation. Un fragment vide peut ouvrir un bloc vide. |
| `ToolCallStart` et `Delta` d’arguments | Le début occupe un index et fournit l’ID et le nom. Chaque fragment rejoint l’appel commencé au même index. La finalisation vérifie l’UTF-8 et la syntaxe JSON. Une valeur JSON explicite `null` est valide. |
| `Usage` et `ModelEnd` | `Consume` traite ces événements. La réponse reprend l’usage cumulatif et le motif d’arrêt observé, y compris lorsque la confirmation est ensuite invalidée. |

Les blocs sont rendus par index croissant. Le producteur associe les index
à l’ordre logique de la réponse. Les index `uint64` peuvent être espacés et
arriver dans le désordre. Chaque index observé occupe une entrée de table,
même à la valeur maximale. Un second début, un second bloc entier, une
collision entre forme entière et fragmentée, un changement de type ou des
arguments avant leur début interrompent l’assemblage avec une erreur qui
identifie l’index. Le visiteur ne reçoit que le préfixe accepté. Les deltas
sont ajoutés dans l’ordre reçu, y compris deux fragments identiques. Le
contrat ne fournit aucun identifiant de fragment pour reconnaître une
retransmission. L’identification d’un appel fragmenté repose sur l’index.

La réponse est complète si `ModelEnd` annonce `complete`, si l’itérateur
se termine proprement et si tous les blocs sont représentables. En cas
d’argument manquant ou invalide, d’UTF-8 invalide ou de JSON trop imbriqué
pour former un bloc, l’assembleur conserve les octets dans un bloc opaque
`stream_partial`. Son objet `data` contient `index`, `kind` d’origine,
`bytes` en Base64 standard et, pour un appel, `id` et `name`.
Un flux annoncé complet qui produit un tel bloc devient `interrupted` avec
une erreur. Les autres issues conservent leur statut et leur erreur de
lecture éventuelle, notamment `token_limit` et `incomplete`. En l’absence
de signal de fin par bloc, un fragment syntaxiquement valide peut former
un bloc même si la réponse entière est partielle. L’issue de la réponse
reste l’indicateur de complétude. Toute proposition d’appel reste une
donnée non fiable.

Un flux entièrement vide rend `unconfirmed`, `ErrUnconfirmed` et un
message nil. Une fin complète sans contenu rend un message assistant avec
une liste vide. Les autres réponses contiennent un message dès qu’un bloc a
été accepté. Un arrêt volontaire conserve le statut de lecture
`consumer_stopped`. `Response.Validate` conserve le contrat synchrone de
`Provider.Complete`. Pour un arrêt volontaire après `Assemble`, consulter
directement `Outcome.Status`.

L’état d’assemblage appartient à une invocation et vit en mémoire. Chaque
résultat possède sa liste de contenu et ses compteurs. Les blocs entiers
peuvent partager leur représentation interne immuable. Les accesseurs
`Content.JSON` et `Content.Data` renvoient des copies. Les invocations
peuvent être concurrentes avec des flux indépendants et des visiteurs
adaptés. L’appel et le visiteur avancent sur la même goroutine. Le
producteur doit coopérer avec l’annulation pendant la lecture. La mémoire
dépend du nombre de blocs et des octets acceptés. Les limites de volume et
de durée relèvent du producteur et de l’appelant.

### Comparaison avec Norma v0.4.14

L’[étude Argos, section Accumulation][etude-acc] a localisé les chemins
d’assemblage, l’indexation des signatures et les témoins d’échos et de
restitution opaque. La lecture de la révision épinglée et du [comparatif
v0.4.12–v0.4.14][comparaison] confirme que l’accumulateur est inchangé entre
ces versions. Les modifications de `types.go` et `provider.go` concernent
la clé de cache et la configuration des fournisseurs, hors assemblage.

| Observation dans Norma | Décision Argos |
| --- | --- |
| Le texte et le thinking sont tamponnés par catégorie. Les arguments suivent le dernier appel ouvert. Les signatures d’appel peuvent être routées à part par index. | Un tampon par index permet l’entrelacement des fragments. Les extensions de bloc, dont les éventuelles signatures, se transmettent dans un `Block` entier. [Accumulateur][acc], [types][types], [événements][provider], [témoin signature][signature] |
| `Message` finalise les données disponibles et remplace les arguments absents ou invalides par `{}`. Le test Responses assemble une réponse sans événement `SEMessageStop`. | Conserver les octets en cas de bloc non représentable et utiliser la confirmation explicite de SDK-01 pour rendre une réponse complète. [Accumulateur][acc], [témoin Responses][responses-test] |
| Le traitement des blocs opaques porte explicitement sur le thinking masqué. `MergeEcho` prend le maximum pour l’entrée et le cache et additionne les sorties. | Conserver l’objet entier de tout bloc opaque et réutiliser les instantanés cumulatifs de SDK-01, y compris pour la sortie. [Témoin opaque][opaque], [types][types], [témoins d’écho][echo] |

Les témoins Norma ont été lus statiquement. Le test de signature à un appel
ne démontre pas l’isolation de deux appels entrelacés. Les tests Argos font
cette vérification sur un flux normalisé en mémoire. Ils vérifient aussi
l’équivalence de différentes fragmentations et la préservation des octets
incomplets. L’implémentation utilise la bibliothèque standard Go.

SDK-02 a été validé depuis `sdk/` avec Go 1.27.5 et `GOPROXY=off`, avec
le workspace puis avec `GOWORK=off`. Le formatage, la compilation, les
tests, le détecteur de courses et `go vet` passent. La couverture globale
passe de 97,8 % sur le commit SDK-01 à 97,5 % après assemblage dans les deux
modes. Le fuzzing de la fragmentation a exécuté 28 287 cas sur un budget
de 10 secondes.

## Référence et arbitrages

Pour SDK-01, la [section LLM de l’étude Argos][etude] a servi à localiser les projections,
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
[etude-acc]: ../../docs/research/references/artex/03_NORMA_SDK/NORMA_SDK.md#accumulation-signatures-et-différences-streamcomplete
[comparaison]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...d582d87d153a9d64ce5a810997317730b1f49561
[types]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go
[provider]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/provider.go
[acc]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/accumulate.go
[cache]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/prompt_cache_key_test.go
[opaque]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/anthropic_redacted_thinking_test.go
[signature]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_thought_signature_test.go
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
