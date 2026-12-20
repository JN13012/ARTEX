# SDK — Reprise initiale de Norma v0.4.14

## 1. Provenance et intégrité

La branche `feat/norma-faithful-baseline` part de
`930fd7ca8bb166f929a40c700552bf32ddd8b36c`. La reprise en
`66baceae93c3b79c0254aec375a69978150fbab0` contient **36 fichiers** sous
`sdk/`. Elle inclut `LICENSE`, `go.mod`, `go.sum` et les **33 fichiers**
de `llm/`, dont **20 fichiers de test**. Le tag annoté v0.4.14 est résolu
par l’intégration GitHub au commit
`d582d87d153a9d64ce5a810997317730b1f49561`. L’identité
`github.com/Autumn-27/norma` et le copyright Autumn-27 sous Apache-2.0
proviennent des fichiers originaux. L’arbre racine épinglé a été lu en entier
et ne contient aucun fichier `NOTICE` à la racine. [Arbre amont épinglé][norma]
· [Licence importée](../../sdk/LICENSE)

Le contrôle automatisé a comparé l’inventaire et les modes du commit amont
aux fichiers copiés, à l’index puis au commit Argos. Les 36 fichiers sont des
blobs `100644`. Pour chacun, les octets décodés de GitHub ont été contrôlés
par taille et par identifiant de blob Git, puis comparés octet pour octet et
par SHA-256 aux octets locaux et indexés. Les comparaisons sont sans écart.
Le diff de `llm/` avec la copie de référence renvoyait également un résultat
vide. Les empreintes Git permettent de refaire le contrôle via
`git rev-parse HEAD:sdk/llm` et
`git ls-tree HEAD:sdk LICENSE go.mod go.sum llm`.

| Chemin relatif à `sdk/` | Objet Git amont et Argos |
| --- | --- |
| `LICENSE` | `52e2373e0ab621b7ca99ef3e26bec7eb2e70897c` |
| `go.mod` | `5e21647df8c3043b831880537114c92ff8896f7a` |
| `go.sum` | `ddda3a8ad86a011cdb807e6a4554d6a6a404a664` |
| Arbre `llm/` | `34ac73611b3788c8033143955daa76dbbf746b8f` |

Les 27 chemins de l’ancienne implémentation ont été retirés de la branche
après comparaison de leur arbre au commit de départ et sur la branche
`test/sdk-06a1-ollama-integration`, qui pointe sur le même commit. Le
manifeste et les sommes de contrôle ont été remplacés par leurs originaux
Norma. Les branches SDK antérieures et le
[rapport Ollama](SDK_06A1_OLLAMA_QUALIFICATION.md) portent les preuves
historiques du précédent SDK.

## 2. Contrats et dépendances observés

| Sources | Rôle et comportements |
| --- | --- |
| [`provider.go`](../../sdk/llm/provider.go), [`types.go`](../../sdk/llm/types.go) | `NewProvider` sélectionne un adaptateur HTTP. `Stream` expose un itérateur d’événements et `Complete` exécute une requête JSON distincte. Les types représentent les rôles, le texte, le raisonnement, les appels et résultats d’outils, les compteurs d’usage et les options de requête. Le raisonnement Anthropic signé peut avoir un champ `thinking` vide qui reste présent en JSON. |
| [`anthropic.go`](../../sdk/llm/anthropic.go) | Messages API. Le prompt système peut porter un point de cache. Le rejeu réordonne les blocs de raisonnement lorsque celui-ci est activé, supprime ces blocs sinon, retire les signatures Gemini et fusionne les messages adjacents de même rôle. L’usage d’entrée normalisé inclut les lectures et écritures de cache. |
| [`openai.go`](../../sdk/llm/openai.go) | Chat Completions. Traduit les messages par rôle, sélectionne la clé du plafond, lit plusieurs variantes de raisonnement et conserve les signatures d’appel Gemini pour le rejeu. Traduit le refus en texte. Relance certaines réponses vides, tant qu’aucun événement de contenu n’a été livré. |
| [`openai_responses.go`](../../sdk/llm/openai_responses.go) | Responses API. Projette le texte et les échanges d’outils en items, transmet l’historique à chaque appel et envoie `store: false`. Le rejeu omet les blocs de raisonnement. La lecture normalise les événements nommés, les sorties et les compteurs d’usage. |
| [`retry.go`](../../sdk/llm/retry.go), [`ratelimit.go`](../../sdk/llm/ratelimit.go), [`readbody.go`](../../sdk/llm/readbody.go), [`sse.go`](../../sdk/llm/sse.go) | Transport POST, relances d’établissement sur erreurs réseau et statuts retenus, attente annulable et seaux à jetons partagés par instance. Lecture JSON réussie bornée à 64 Mio et texte d’erreur HTTP à 1 Mio. Décodage incrémental des événements SSE nommés ou anonymes. |
| [`accumulate.go`](../../sdk/llm/accumulate.go), [`boundary.go`](../../sdk/llm/boundary.go) | Assemble les fragments en réponse et consolide les échos des compteurs d’entrée. L’appelant peut projeter le jeu de messages après la dernière frontière de compaction et éliminer les blocs d’outils orphelins par identifiant. Les adaptateurs reçoivent les messages préparés par l’appelant. |
| [`skillmsg.go`](../../sdk/llm/skillmsg.go), [`todomsg.go`](../../sdk/llm/todomsg.go) | Fabrique et reconnaît des rappels textuels dans des messages utilisateur. Les helpers sérialisent le nom, le chemin fourni par l’appelant et le corps d’une skill. |

`go.mod` fixe Go 1.26.3 et déclare `creack/pty` v1.1.24,
`hinshun/vt10x` au commit `5011da428d02`, `golang.org/x/net` v0.55.0
et `gopkg.in/yaml.v3` v3.0.1. Le graphe effectif
`go list -mod=readonly -deps -test` de la reprise n’a résolu aucun package
tiers hors du module principal. Ces quatre entrées sont conservées parce
que le manifeste complet fait partie de la copie fidèle. Leur qualification
reste à instruire lorsqu’un incrément les utilise.

## 3. Revue statique et limites d’exploitation

La revue des entrées Go, des imports, des sorties et des fixtures a relevé
un seul chemin d’émission réseau dans le paquet, le client HTTP utilisé par
`doStream`. Aucun indice de porte dérobée n’a été relevé dans ce périmètre.
Les chemins examinés ne lancent ni commande, ni outil, ni télémétrie
autonome. Les rappels Todo contiennent une consigne de discrétion destinée
au modèle. Celle-ci est envoyée si l’appelant choisit d’inclure le rappel.
La chaîne et les balises de rappel restent des données de prompt.

| Constat | Conséquence pour Argos |
| --- | --- |
| **Destination et secrets.** URL et clé peuvent provenir de l’environnement. Le client par défaut hérite des proxys d’environnement et de la politique de redirection de Go. Le paquet accepte une base HTTP et le client par défaut n’installe aucun contrôle de redirection propre à Argos. En Go 1.27.5, l’en-tête Anthropic `x-api-key` est absent de la liste des en-têtes filtrés lors d’une redirection entre domaines. [Configuration](../../sdk/llm/provider.go#L185) · [En-têtes Anthropic](../../sdk/llm/anthropic.go#L115) · [Documentation Go](https://pkg.go.dev/net/http#Client) | Bloquant pour l’émission de prompts ou de clés réels tant que l’hôte ne contrôle pas les destinations, les redirections, les proxys et la configuration effective. |
| **Erreurs contenant des données distantes.** Les statuts HTTP d’erreur propagent jusqu’à 1 Mio de corps. Les erreurs de décodage peuvent inclure un extrait du JSON. Une erreur de configuration du proxy peut inclure son URL telle que fournie. [Transport](../../sdk/llm/retry.go#L47) · [Décodage](../../sdk/llm/openai.go#L475) · [Proxy](../../sdk/llm/provider.go#L251) | Bloquant pour l’enregistrement brut des erreurs de production. Les journaux doivent protéger les secrets et les données de conversation. |
| **Flux sans plafond.** Le tampon initial de 64 Kio du lecteur SSE ne borne ni la ligne ni l’événement. L’accumulateur ne limite pas la taille totale du contenu. Le client intégré n’a pas de délai global et dépend de l’échéance du contexte pour borner la lecture. [Lecteur SSE](../../sdk/llm/sse.go#L17) · [Accumulateur](../../sdk/llm/accumulate.go#L31) · [Client](../../sdk/llm/provider.go#L245) | Bloquant pour des fournisseurs non fiables tant que la taille des données et la durée du flux ne sont pas bornées. Les bornes des corps JSON ne protègent pas le streaming. |
| **Fin de flux ambiguë.** Chat Completions sort de la boucle sur EOF ou `[DONE]` et produit le même événement d’arrêt. Anthropic sort sur EOF sans vérifier l’arrêt protocolaire. Responses émet un delta de message pour `completed` ou `incomplete` sans `SEMessageStop`. Une trame JSON invalide est ignorée dans les trois adaptateurs. [Chat Completions](../../sdk/llm/openai.go#L345) · [Anthropic](../../sdk/llm/anthropic.go#L126) · [Responses](../../sdk/llm/openai_responses.go#L230) | Bloquant pour un consommateur qui déduit l’achèvement d’un tour du seul arrêt de l’itération ou de `SEMessageStop`. Un tour partiel pourrait être présenté comme complet. |
| **Arguments d’outils entrelacés.** Chat Completions transmet l’index pour le début d’appel et la signature, puis l’omet pour les fragments d’arguments. Responses et Anthropic n’en transmettent pas pour ces fragments non plus. L’accumulateur rattache chaque fragment au dernier appel ouvert. Un JSON invalide obtenu à l’assemblage est remplacé par `{}`. [Adaptateur Chat Completions](../../sdk/llm/openai.go#L598) · [Accumulateur](../../sdk/llm/accumulate.go#L59) | Bloquant pour tout dispatch fondé directement sur les appels reconstruits. L’autorisation, la validation des paramètres et le traitement des fragments incomplets restent des contrôles de l’hôte. |
| **Rejeu et provenance.** Chat Completions rejoue les signatures Gemini vers tout endpoint compatible et conserve le raisonnement déjà présent dans l’historique avec `Thinking: "disabled"`. Les marqueurs de skills et Todo sont détectés sur le texte. [Projection Chat Completions](../../sdk/llm/openai.go#L91) · [Options](../../sdk/llm/openai.go#L249) · [Détection de skill](../../sdk/llm/skillmsg.go#L52) · [Détection Todo](../../sdk/llm/todomsg.go#L30) | Contrôler quelles données peuvent suivre un changement de fournisseur et conserver une provenance indépendante du texte pour les messages qui portent des instructions. |
| **Relances et quota.** Le seau compte l’appel par établissement et les nouvelles requêtes pour réponse vide reprennent ce chemin. Les relances HTTP internes échappent au compteur, peuvent renvoyer le prompt après un résultat distant incertain et ignorent `Retry-After`. Le calcul exponentiel peut déborder pour un nombre très élevé de tentatives configuré par l’appelant. [Relances](../../sdk/llm/retry.go#L21) · [Réponse vide](../../sdk/llm/openai.go#L388) | Le budget et les quotas effectifs doivent être établis au niveau hôte avant usage réel. Les tests d’origine valident les réglages nominaux et les réponses synthétiques considérées. |

Ces constats proviennent du code et ne sont pas des incidents reproduits.
Deux pistes d’optimisation restent à mesurer avant tout changement :
l’allocation de nouvelles tranches même avec un historique déjà apparié
dans `PairToolBlocks` et la concaténation répétée des blocs textuels
dans `Message.Text`. [Appariement](../../sdk/llm/boundary.go#L113)
· [Projection texte](../../sdk/llm/types.go#L142)

## 4. Qualification isolée

Go 1.27.5, Linux amd64 sous WSL2. Bubblewrap a monté le SDK et le workspace en
lecture seule, démarré avec un environnement vidé et des caches temporaires
et isolé le réseau. La seule interface visible était `lo`, sans route
externe. Les tests HTTP utilisaient les serveurs `httptest` d’origine sur
cette interface. L’environnement ne contenait ni secret, ni fournisseur
réel. La résolution distante et le changement automatique de toolchain
étaient désactivés avec `GOPROXY=off`, `GOSUMDB=off`, `GOTOOLCHAIN=local`
et `GOENV=off`.

| Contrôle | Résultat |
| --- | --- |
| Construction avec `go build -mod=readonly ./...` | Réussie avec `GOWORK=off` et avec le workspace du dépôt. |
| `go test -mod=readonly -json -count=1 -cover -timeout=90s ./...` | 87 tests principaux et 5 sous-tests réussis, aucun échec ni saut. Couverture d’instructions de 76,1 %. |
| Workspace, `go test -mod=readonly -count=1 -timeout=90s ./...` | Réussi. |
| `go vet -mod=readonly ./...` | Réussi en mode module. |
| `CGO_ENABLED=1 go test -mod=readonly -race -count=1 -timeout=90s ./...` | Réussi en mode module, sans alerte du détecteur sur la suite exercée. |

Les tests exercent les trois adaptateurs sur des fixtures, l’assemblage, le
rejeu des signatures et du raisonnement, les échos d’usage, l’appariement
après compaction, les plafonds et les relances. Ils ne qualifient ni
l’interopérabilité avec un fournisseur réel, ni les protections réseau
d’Argos, ni les comportements de charge. La revue n’inclut pas les packages
Norma hors du périmètre ni un balayage `govulncheck`. Le minimum Go 1.26.3
du manifeste n’a pas été exécuté. Les correctifs de la toolchain utilisée
sont documentés par Go. [Historique des versions Go](https://go.dev/doc/devel/release#go1.27.5)
· [Base officielle des avis Go](https://go.dev/doc/security/vuln/database)

[norma]: https://github.com/BaaRai/Norma/tree/d582d87d153a9d64ce5a810997317730b1f49561
