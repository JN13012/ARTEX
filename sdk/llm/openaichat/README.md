# SDK-06A · Chat Completions

Le package `openaichat` implémente [`llm.Provider`](../README.md) pour un
échange textuel avec un endpoint compatible OpenAI Chat Completions. Le
choix du protocole tient au package, celui de la destination à `BaseURL`
et celui du modèle à `Model`. Le même adaptateur convient à une instance
Ollama locale et aux services compatibles avec ce sous-ensemble.

## Configuration et requêtes

```go
p, err := openaichat.New(openaichat.Config{
    BaseURL:      "http://127.0.0.1:11434/v1",
    Model:        localModel,
    IncludeUsage: true,
})
```

`localModel` désigne un modèle disponible sur l’instance Ollama choisie.
L’adaptateur ajoute `/chat/completions` à la racine d’API fournie.
`APIKey` est facultatif. Une valeur renseigne l’en-tête `Authorization`
avec un jeton Bearer, sur HTTPS ou sur une destination loopback HTTP.
Ollama local accepte la requête sans en-tête d’authentification.
L’adaptateur utilise exclusivement la destination, le modèle et la clé
fournis par l’appelant. [Endpoint Ollama][ollama-chat]

| Fonctionnalité | Contrat |
| --- | --- |
| Historique | Un message filaire par message SDK, dans l’ordre reçu. Les rôles `system`, `user` et `assistant` sont conservés. Les blocs de texte d’un message sont concaténés dans l’ordre. Une liste de blocs vide produit `""`. Le contenu nil d’un assistant produit `null`. Un message système ou utilisateur nécessite un contenu. |
| Température | `Request.Temperature` accepte les valeurs finies de 0 à 2. Un pointeur nil omet le champ. Un zéro explicite est transmis. |
| Plafond de génération | `Request.MaxOutputTokens` accepte un entier positif. Un pointeur nil omet le champ. `Config.TokenLimitField` sélectionne `max_tokens` par défaut, ou `max_completion_tokens`. |
| Arrêt | Jusqu’à quatre séquences non vides. Une liste nil omet `stop`. Une liste vide explicite transmet `[]`. La référence OpenAI exige au moins une entrée quand une liste est fournie. |
| Modes | `Complete` demande du JSON. `Stream` demande du SSE et démarre à la première itération. Un itérateur sert à une consommation unique. |
| Usage | `IncludeUsage` ajoute `stream_options.include_usage` en streaming. Les compteurs reçus sont pris en charge dans les deux modes, indépendamment de cette option. |
| Périmètre | Un seul choix à l’index 0, texte uniquement. Les déclarations d’outils, le rôle outil et les blocs hors texte sont refusés avant l’envoi. Les réponses proposant un appel ou contenant de l’audio sont rejetées explicitement. |

Les pointeurs nil représentent une valeur absente ou nulle dans le contrat
SDK. L’adaptateur omet ces paramètres de génération sur le fil. Ollama
documente les deux noms de plafond et la priorité de `max_completion_tokens`
s’ils coexistent. L’adaptateur en émet au plus un. OpenAI déprécie
`max_tokens` et certains modèles imposent `max_completion_tokens`.
La prise en charge effective de `temperature`, de `stop` et du plafond
dépend du moteur et du modèle. La sélection du champ reste explicite.
[Requête OpenAI][openai-create] · [Compatibilité Ollama][ollama-compat]

## Résultats et fin du flux

`Complete` interprète une enveloppe JSON bornée. Un choix avec un message
assistant, le motif `stop` et un texte absent ou nul donne un tour complet
sans bloc. Une chaîne vide donne un bloc vide. Une liste de choix vide, un
choix sans motif ou un `stop` sans message donne une réponse incomplète.
La lecture HTTP tamponnée exige un corps entier. Un JSON tronqué ou une
lecture inachevée donnent une erreur. Les champs typés valides, par
exemple le texte quand le champ d’usage est invalide, peuvent accompagner
une erreur de projection.

Le décodeur [SDK-03](../../internal/sse/README.md) distribue les trames
SSE complètes. L’adaptateur émet `llm.Delta` à l’index 0 pour chaque
chaîne reçue, y compris une chaîne vide. Une trame de rôle seule et un
contenu nul ne créent aucun bloc. `llm.Assemble` (SDK-02) agrège les
fragments et conserve le texte et l’usage déjà livrés. Les compteurs
`prompt_tokens`, `completion_tokens` et
`prompt_tokens_details.cached_tokens` deviennent des instantanés
cumulatifs. Les échos et la trame d’usage finale avec `choices: []`
suivent la fusion de [SDK-01](../README.md). Un compteur absent ou nul
reste inconnu, y compris le compteur d’écriture cache. Le total fourni
par le serveur n’est pas utilisé pour déduire des compteurs manquants.
[Événements OpenAI][openai-stream] · [Option d’usage][openai-create]

| Preuve observée | Résultat |
| --- | --- |
| `finish_reason` non vide, trame `[DONE]` distribuée, puis clôture de la consommation sans erreur | Un seul `ModelEnd`, émis après les compteurs éventuels. L’adaptateur ferme le corps dès `[DONE]`. |
| EOF propre avant `[DONE]`, ou `[DONE]` avec motif absent | `unconfirmed`, `llm.ErrUnconfirmed`. |
| Erreur d’E/S, de fermeture ou de protocole | `interrupted`. Une erreur d’E/S déjà lue dans le même tampon que `[DONE]` invalide aussi la confirmation. |
| Contexte annulé ou échéance atteinte | `canceled`. `errors.Is` reconnaît les erreurs de contexte. |
| Le consommateur arrête l’itération | Corps fermé immédiatement et `consumer_stopped` via `llm.Consume` ou `llm.Assemble` lorsque le visiteur rend `false`. |

`stop` devient `complete/end_turn` quand les preuves requises sont
réunies. Le protocole regroupe dans `stop` l’arrêt naturel et l’arrêt sur
séquence. `length` devient `token_limit/token_limit`.
`content_filter` et un refus textuel deviennent `incomplete/filtered`.
Le texte du refus est distinct du contenu assistant projeté.
Un motif `tool_calls` ou `function_call` sans appel projetable devient
`incomplete/tool_call`. Un motif non reconnu donne `incomplete` sans
motif normalisé. Les champs additionnels tels que l’identifiant,
l’obfuscation ou les extensions de raisonnement sont ignorés.
[Motifs et champs OpenAI][openai-stream]

## Transport et confidentialité

[SDK-04 et SDK-05](../../internal/httptransport/README.md) fournissent les
délais, la gestion du corps HTTP, la vérification TLS et la politique de
rejeu. Le délai par échange est de deux minutes par défaut et s’ajuste
avec `Timeout` ou un contexte plus court. `MaxResponseBytes` borne le
corps synchrone à 8 Mio par défaut. SDK-03 borne chaque ligne et trame
SSE. Le délai du contexte s’applique à la lecture du flux. Le consommateur
gère son budget de conservation du texte et doit rendre la main à son
visiteur pour que l’itération reprenne.

Chaque invocation utilise un POST avec `RetryNever`. Le transport ne
reconstruit pas le corps et ne suit aucune redirection. Aucun proxy
d’environnement, second endpoint ou mécanisme de découverte n’est activé.
Les reprises internes de connexions Go sont décrites dans le contrat
SDK-05. Les requêtes et réponses sont traitées comme données. Le package
ne les journalise pas et ne renvoie ni contenu distant ni clé dans ses
erreurs. Un refus HTTP expose le code numérique via `HTTPStatusError`.
Un objet d’erreur dans une réponse 2xx, ou un événement SSE `error`,
produit `ErrProvider`. L’adaptateur coopère avec le contexte et ferme les
corps à la sortie, y compris sur erreur ou arrêt du consommateur. Les
garanties de rétention côté fournisseur relèvent du service configuré.

## Références et décisions

L’[étude Argos sur les projections LLM][etude] a servi à localiser les
frontières entre adaptation, assemblage, usage et transport. Elle a
aussi orienté les vérifications sur les réponses vides, les fins de flux
et le comptage des tentatives. Les sources Norma ont été vérifiées en
lecture seule à la révision v0.4.14 et confrontées au [comparatif Git
épinglé][norma-diff]. Le package utilise la bibliothèque standard et les
packages du SDK.

| Source primaire Norma v0.4.14 | Décision Argos |
| --- | --- |
| [Types génériques][norma-types] et [contrat fournisseur][norma-provider] | Norma modélise le système à part et propose des formats et destinations de secours. Argos conserve l’historique à rôles ordonnés de SDK-01 et requiert un endpoint et un modèle explicites. |
| [Projection Chat][norma-build] et [lecture JSON][norma-sync] | Les deux adaptateurs sélectionnent la clé du plafond. Norma projette entre autres les appels et certaines extensions de raisonnement. Le lot Argos expose le texte et l’usage, et conserve les compteurs facultatifs. |
| [Lecture SSE][norma-stream] et [tests de réponses vides][norma-empty] | Norma clôture sur EOF ou `[DONE]` et peut rejouer une réponse sémantiquement vide. Argos exige un motif et `[DONE]`, signale les trames invalides et conserve les données déjà livrées sur interruption. Un POST vide ou en échec ne provoque aucune relance SDK. |
| [Établissement et relance][norma-retry] et [diagnostics Chat][norma-sync] | Norma peut inclure le diagnostic distant. Argos garde des erreurs stables et le statut HTTP numérique. |

## Qualification

Les fixtures synthétiques testent la sérialisation, la projection
JSON/SSE, l’équivalence d’un résultat Ollama compatible dans les deux
modes, Unicode fragmenté au niveau du lecteur, les fins de flux,
l’usage, les erreurs, les annulations et la concurrence. La configuration
Ollama est exercée avec un transport factice dans la suite courante.
La [qualification SDK-06A.1](../../../docs/audits/SDK_06A1_OLLAMA_QUALIFICATION.md)
décrit la suite locale à activation explicite et les résultats pour le
couple Ollama et Qwen vérifié.

Avec Go 1.27.5 et `GOPROXY=off`, le formatage, la compilation, les tests,
le détecteur de courses, la couverture et `go vet` passent en workspace
et avec `GOWORK=off`. Le nouveau package atteint 95,3 % de couverture
d’instructions. Le SDK passe de 98,7 % à 97,7 %. Les packages `llm`,
`internal/sse` et `internal/httptransport` restent respectivement à
97,5 %, 100 % et 99,6 %.

[openai-create]: https://developers.openai.com/api/reference/resources/chat/subresources/completions/methods/create
[openai-stream]: https://developers.openai.com/api/reference/resources/chat/subresources/completions/streaming-events
[ollama-compat]: https://docs.ollama.com/api/openai-compatibility
[ollama-chat]: https://docs.ollama.com/api/openai-chat-completions
[etude]: ../../../docs/research/references/artex/03_NORMA_SDK/NORMA_SDK.md#fournisseurs-llm-projections-et-transport
[norma-diff]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...d582d87d153a9d64ce5a810997317730b1f49561
[norma-types]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/types.go
[norma-provider]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/provider.go#L175-L239
[norma-build]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai.go#L249-L299
[norma-sync]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai.go#L411-L522
[norma-stream]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai.go#L316-L409
[norma-empty]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_empty_retry_test.go#L17-L110
[norma-retry]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/retry.go#L21-L62
