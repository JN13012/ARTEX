# SDK-04 · Transport HTTP

Le package interne `sdk/internal/httptransport` fournit les échanges HTTP
communs aux futurs adaptateurs. Il utilise un `http.RoundTripper` et garde le
[format SSE](../sse/README.md), les [événements et l’assemblage LLM](../../llm/README.md)
et l’interprétation du contenu dans leurs couches respectives.

## Contrat et propriété des ressources

- `New(Config)` construit un transport réutilisable en concurrence. Un
  `RoundTripper` injecté doit être adapté à la concurrence et coopérer avec le
  contexte. Sa configuration réseau appartient à son propriétaire.
  `CloseIdleConnections` laisse les échanges en cours se terminer et demande
  la fermeture des connexions inactives si le transport la prend en charge.
- `Request` porte une méthode (GET par défaut), une URL absolue HTTP ou HTTPS,
  des en-têtes Go copiés avant envoi et un corps `io.Reader` facultatif. Les
  URL avec identifiants intégrés ou fragment sont refusées. L’appelant garde
  son corps en cas de refus avant l’échange. Dès l’appel à `RoundTrip`, ce
  dernier ferme le corps de requête s’il est fermable, éventuellement de
  façon asynchrone. Les lecteurs de requête doivent respecter le contrat
  d’E/S de Go. Le contexte ne peut pas interrompre un lecteur arbitraire
  bloqué dans son propre code.
- `Read(ctx, req)` rend le statut, une copie des en-têtes et le corps complet
  d’une réponse 2xx. En cas d’échec, aucun préfixe n’est rendu. La lecture
  accepte exactement le plafond et peut lire un octet de plus pour établir
  le dépassement. Le plafond porte sur les octets livrés par Go, après
  décompression automatique si celle-ci est active. La capacité allouée
  par `io.ReadAll` peut dépasser la longueur utile. La longueur annoncée
  n’est jamais utilisée pour dimensionner cette allocation.
- `Stream(ctx, req, consume)` présente le statut, une copie des en-têtes et un
  `io.Reader` à un consommateur synchrone. Le consommateur lit en série et
  peut transmettre ce lecteur à `sse.NewDecoder`. Il décide quand arrêter
  et rend toute erreur de lecture ou d’interprétation qu’il veut propager.
  Le lecteur expire au retour du consommateur. Les limites de trame, de
  volume cumulé et de mémoire retenue par le consommateur s’appliquent dans
  les couches qui lisent et interprètent les données.
- Les deux modes libèrent le contexte de l’échange et ferment le corps.
  Cela couvre aussi le refus du statut, le dépassement, l’arrêt volontaire
  et l’erreur du consommateur. Après EOF et fermeture, Go peut réutiliser la
  connexion. Sur un arrêt anticipé, le SDK ne vide pas le corps et laisse
  le transport gérer la connexion. Les en-têtes rendus sont ceux que Go
  expose à la réception de la réponse, hors trailers.

Le contrôle de longueur vérifie le corps accessible après le cadrage HTTP de
Go. Il accepte une longueur inconnue et traite HEAD et 204 comme des réponses
sans corps. Un EOF avant la longueur connue conserve `io.ErrUnexpectedEOF`.
Un surplus exposé par le transport est signalé comme erreur de lecture.
Lorsque le cadrage HTTP masque des octets ou qu’une réponse sans longueur
s’achève proprement à EOF, le SDK ne peut pas déduire une troncature
applicative. [RoundTripper][roundtrip] · [Response][response] · [io][io]

## Délais

| Réglage | Défaut | Portée et justification |
| --- | --- | --- |
| `DialTimeout` | 30 s | Budget standard de Go pour l’établissement d’une connexion. |
| `TLSHandshakeTimeout` | 10 s | Budget standard de Go pour la négociation TLS. |
| `ResponseHeaderTimeout` | 60 s | À partir de l’envoi complet de la requête. Autorise le calcul initial avant les en-têtes sans prolonger l’attente indéfiniment. |
| `BufferedTimeout` | 2 min | Échange et lecture complète par `Read`. Cette marge couvre la génération et le transfert tout en bornant la durée d’une lecture classique. |
| `MaxResponseBytes` | 8 Mio | Budget par réponse complète, ajustable selon la taille attendue et la concurrence. |

Un zéro choisit le défaut et une valeur négative est refusée. Le contexte
parent conserve toute échéance plus courte. `Stream` utilise le contexte
de l’appelant pour la durée totale et hérite des limites réseau de son
transport. Il n’a pas de minuteur d’inactivité en lecture. L’attente avant
écriture ou l’écriture d’une requête de flux relèvent aussi du contexte,
puisque le délai d’en-têtes commence après l’envoi. Avec `net/http`, annuler
ce contexte interrompt une lecture réseau en cours. Un transport injecté
ou un consommateur bloqué doit coopérer avec l’annulation.
[NewRequestWithContext][request] · [Transport][transport] · [Dialer][dialer] · [WithTimeout][timeout]

## Sécurité et erreurs

Le transport natif vérifie la chaîne de certificats et le nom du serveur en
HTTPS. HTTP en clair reste disponible pour des destinations choisies par
l’appelant. L’autorisation des destinations et des données envoyées reste
aux frontières de l’application. Le SDK utilise directement `RoundTrip`.
Il ne suit aucune redirection, y compris vers la même origine, et ne tient
aucun magasin de cookies. Le transport natif borne les en-têtes de réponse
à 1 Mio et ignore les proxies d’environnement, sauf opt-in
`ProxyFromEnvironment` qui délègue à Go. Un transport injecté est une
dépendance de confiance. Il doit appliquer les garanties réseau requises et
recevoir ses propres réglages de TLS, délais et proxy. Les options réseau
natives combinées avec cette injection sont refusées.
[Transport][transport] · [ProxyFromEnvironment][proxy] · [TLS][tls]

Un statut hors 2xx rend un `*StatusError` avec le code numérique. Le SDK ne
lit ni ne publie son corps. `errors.Is` reconnaît `ErrConfig`, `ErrRequest`,
`ErrTransport`, `ErrLimit`, `ErrRead` et `ErrClose` selon la phase.
Les annulations, échéances et fins prématurées gardent leurs sentinelles
standard lorsque l’origine les indique. Les erreurs natives ne sont pas
exposées, même dans la chaîne d’erreurs. Le package ne journalise ni URL,
ni en-tête, ni corps. Les erreurs fournies par le consommateur sont rendues
telles quelles. Une erreur de fermeture est rendue lorsqu’aucune erreur
principale ni annulation n’a déjà été observée. Le SDK n’ajoute aucune
relance. Les comportements natifs de Go sur les connexions réutilisées
restent applicables. [Transport][transport]

## Références et arbitrages

L’[étude Argos sur le transport LLM][etude] a servi à localiser l’établissement,
les lectures synchrones, la responsabilité de clôture et la frontière SSE.
Le [comparatif Git épinglé][comparaison] et les sources ont été vérifiés en
lecture seule sur GitHub. Les observations de l’étude historique sur les
lectures non bornées portent sur une révision antérieure.

| Source primaire Norma v0.4.14 | Observation et décision Argos |
| --- | --- |
| [Configuration et transport][provider] | Norma injecte un client et clone le transport standard à défaut. Son client hérite du proxy d’environnement en l’absence de proxy explicite. Argos injecte un `RoundTripper`, construit un pool natif indépendant et exige un opt-in pour hériter du proxy. |
| [Lecture complète][body] et [test de borne][body-test] | Le plafond de 64 Mio est fixe. Le test vérifie l’égalité à la borne et le premier octet en excès. Argos conserve ces deux garanties, fixe un défaut ajustable de 8 Mio et vérifie aussi la lecture après décompression et les longueurs incohérentes. |
| [Établissement HTTP][retry] et [lecture Chat][chat] | Norma accepte HTTP 200 dans une boucle avec relances, inclut jusqu’à 1 Mio de texte distant dans le diagnostic final et laisse les adaptateurs lire et fermer le corps accepté. Argos accepte les 2xx, rend un diagnostic numérique et ferme le corps à la fin de la consommation. |

## Validation

Les tests utilisent des transports simulés et des serveurs `httptest` sur
loopback. Ils couvrent notamment l’intégration SSE, la libération des corps
à EOF, en cas d’arrêt, d’erreur de décodage ou d’annulation, le refus des
redirections, la vérification d’un certificat, la réutilisation et les
lectures concurrentes.

Depuis `sdk/`, le formatage, la compilation, les tests, le détecteur de
courses, la couverture et `go vet` passent avec Go 1.27.5 et `GOPROXY=off`,
en workspace et avec `GOWORK=off`. Le SDK passe de 98,1 % à 98,6 % des
instructions couvertes. Le transport et SSE atteignent 100,0 % et `llm`
reste à 97,5 %. Les profils de couverture de SSE et `llm` sont identiques
à ceux du commit de départ dans les deux modes. Les tests réseau locaux et
d’annulation ont aussi réussi vingt exécutions consécutives.

[etude]: ../../../docs/research/references/artex/03_NORMA_SDK/NORMA_SDK.md#fournisseurs-llm-projections-et-transport
[comparaison]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...d582d87d153a9d64ce5a810997317730b1f49561
[provider]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/provider.go#L241-L267
[body]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/readbody.go
[body-test]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/readbody_test.go
[retry]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/retry.go#L21-L62
[chat]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai.go#L417-L430
[roundtrip]: https://pkg.go.dev/net/http#RoundTripper
[response]: https://pkg.go.dev/net/http#Response
[request]: https://pkg.go.dev/net/http#NewRequestWithContext
[transport]: https://pkg.go.dev/net/http#Transport
[proxy]: https://pkg.go.dev/net/http#ProxyFromEnvironment
[dialer]: https://pkg.go.dev/net#Dialer
[tls]: https://pkg.go.dev/crypto/tls#Config
[timeout]: https://pkg.go.dev/context#WithTimeout
[io]: https://pkg.go.dev/io#ErrUnexpectedEOF
