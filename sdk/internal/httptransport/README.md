# Transport HTTP · SDK-04 et SDK-05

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
de l’appelant, le budget de relance lorsqu’il s’applique et les limites
réseau de son transport. Il n’a pas de minuteur d’inactivité en lecture.
L’attente avant écriture ou l’écriture d’une requête de flux relèvent
aussi du contexte,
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
principale ni annulation n’a déjà été observée.

## Politique de relance

`Config.Retry` active la politique du SDK. Un pointeur nul ou
`MaxAttempts: 1` désactive les relances et le budget associé. `New` copie
les réglages. Une valeur négative ou un délai initial supérieur au plafond
rend `ErrConfig`.

| Réglage | Défaut si activé | Portée et justification |
| --- | --- | --- |
| `MaxAttempts` | 2 | Un appel initial et une relance au plus. Une tentative compte un appel à `RoundTrip`. Le défaut suit la recommandation HTTP de s’arrêter après l’échec d’une relance automatique. [RFC 9110 §9.2.2][idempotence] |
| `InitialDelay` | 500 ms | Base du premier délai, pour laisser passer une interruption brève. |
| `MaxBackoff` | 8 s | Plafond du doublement exponentiel. Le jitter choisit uniformément entre la moitié arrondie à la nanoseconde supérieure et la totalité du palier pour désynchroniser les appels concurrents. |
| `Budget` | 2 min | Échéance unique pour une requête éligible, depuis le premier échange jusqu’à la fin de la lecture ou du consommateur, attentes comprises. Même ordre de grandeur que `BufferedTimeout`. L’échéance du parent ou celle de `Read` s’applique si elle est plus courte. |

`Request.Retry` et la reconstruction du corps sont contrôlés séparément.
`RetryIdempotent`, le mode par défaut, permet le rejeu de GET, HEAD, PUT,
DELETE, OPTIONS et TRACE selon leurs sémantiques HTTP. `RetryNever` le
refuse pour cet appel. `RetryReplaySafe` exige que l’appelant garantisse
la sûreté et l’autorisation du rejeu même si le serveur a déjà appliqué
l’opération. Pour un POST, cela peut résulter d’un contrat de déduplication
côté service et d’une clé stable. Le SDK exige cette autorisation même en
présence d’une clé. Une erreur d’établissement laisse le traitement côté
serveur incertain, y compris derrière une passerelle.
[RFC 9110 §9.2.2][idempotence]

Un corps présent exige une reconstruction. `Request.GetBody` doit rendre
un lecteur indépendant sur les mêmes octets. À défaut, le SDK sait
reconstruire les lecteurs reconnus par `http.NewRequestWithContext`
(`*bytes.Buffer`, `*bytes.Reader` et `*strings.Reader`). Garder les données
sous-jacentes immuables pendant l’échange. Les options de la requête sont
recopiées pour chaque tentative. Chaque corps effectivement transmis est
fermé par le `RoundTripper` selon son contrat. Si l’annulation intervient
après reconstruction et avant transmission, le SDK ferme le nouveau corps.
Un résultat nul ou une erreur de reconstruction rend `ErrRequest` sans
exposer l’erreur d’origine. La fabrique doit rendre la main rapidement.
[NewRequestWithContext][request] · [RoundTripper][roundtrip]

| Signal | Décision et motif |
| --- | --- |
| 408 | Admissible. Le serveur signale une requête incomplète dans son délai. Les conditions de rejeu restent applicables. [RFC 9110 §15.5.9][status-408] |
| 429 | Admissible. La limitation de débit peut se lever après l’attente indiquée par le serveur. [RFC 6585 §4][status-429] |
| 502, 504 | Admissibles. La passerelle signale une réponse amont invalide ou tardive. Une exécution en amont reste possible. [RFC 9110 §15.6][status-5xx] |
| 503 | Admissible. Le serveur signale une indisponibilité temporaire, par exemple une surcharge ou une maintenance. [RFC 9110 §15.6.4][status-503] |
| Autres statuts, dont 500 et les redirections | Arrêt. Un 500 générique peut signaler une panne persistante et ne donne aucun indice de récupération. |
| Erreurs avant les en-têtes | Admissibles pour une fin prématurée, un délai réseau local, un DNS temporaire ou expiré hors nom absent, une connexion refusée, réinitialisée, interrompue, ou une écriture sur une connexion rompue. |
| Annulation, échéance atteinte, TLS invalide, validation locale, échec de lecture du corps à envoyer, limite de taille ou erreur inconnue | Arrêt. |
| Lecture ou fermeture d’une réponse 2xx, résultat du consommateur | Arrêt après l’acceptation d’une réponse, y compris si aucun octet n’a encore été livré. Le consommateur n’est invoqué qu’une fois au plus. `Read` rend son résultat complet ou une erreur seule. |

`Retry-After` est pris en compte sur un statut admissible. Le SDK interprète
les chiffres décimaux ASCII comme un délai en secondes et les dates HTTP
par rapport à la réception. Une date passée donne zéro. Une valeur absente,
invalide ou multiple laisse jouer le backoff. Un délai numérique hors
capacité est traité comme supérieur au budget. Le délai planifié est le
maximum du backoff avec jitter et du minimum serveur. Si ce délai atteint
ou dépasse le temps disponible, le SDK rend la dernière erreur de
l’échange immédiatement. Le SDK ferme le corps rejeté avant toute attente
et cesse de relancer si cette fermeture échoue. Il conserve uniquement le
délai validé pour prendre sa décision. L’épuisement des tentatives rend
la dernière erreur de l’échange. Une annulation ou une échéance effective
pendant l’attente rend la sentinelle du contexte.
[RFC 9110 §5.6.7][http-date] · [RFC 9110 §10.2.3][retry-after] · [ParseTime][parse-time]

Le SDK possède la boucle de relance applicative. Les appelants et
`RoundTripper` injectés doivent éviter d’ajouter une deuxième boucle. Pour
les appels éligibles, le SDK garde la fabrique de corps dans sa boucle
et laisse `http.Request.GetBody` vide côté réseau. Le mode `RetryNever`
retire aussi cette fabrique de la requête transmise pour empêcher la
reconstruction d’un corps consommé. Go conserve ses propres
reprises transparentes, par exemple sur des connexions réutilisées ou
lorsque HTTP/2 signale qu’un flux n’a pas été traité. En HTTP/1.1, Go peut
traiter `Idempotency-Key` et `X-Idempotency-Key` comme des signaux de rejeu
pour des requêtes dont il peut rejouer le corps. L’appelant réserve donc
ces en-têtes aux services qui honorent leur contrat. La limite
`MaxAttempts` porte sur les appels SDK à `RoundTrip`. Le nombre d’envois
effectifs, y compris ceux des intermédiaires, a un autre périmètre.
[Transport][transport] · [Transport Go][transport-source] · [RFC 9113 §8.7][h2-retry]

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
| [Politique de relance][retry], [configuration][retry-config] et [test 503][retry-test] | Norma v0.4.14 relance son POST à l’établissement sur toute erreur du client sous contexte actif ou sur les statuts 408, 429, 500, 502, 503 et 504. Le défaut autorise trois relances avec un backoff de 500 ms à 8 s, remplaçable par un intervalle fixe. Le code à cette révision ignore `Retry-After`. Le test 503 vérifie deux envois pour une relance configurée. Chat peut imbriquer cette boucle avec celle des réponses sémantiquement vides, couverte par ses propres tests. Argos garde la frontière d’établissement, le plafond exponentiel et l’attente annulable. Il ajoute un budget global, du jitter, `Retry-After` et des conditions explicites de rejeu. [Boucle Chat][empty-retry] · [Tests Chat][empty-test] |

## Validation

Les tests utilisent des transports simulés et des serveurs `httptest` sur
loopback. Ils couvrent notamment l’intégration SSE, la libération des corps
à EOF, en cas d’arrêt, d’erreur de décodage ou d’annulation, le refus des
redirections, la vérification d’un certificat, la réutilisation et les
lectures concurrentes.

À la clôture de SDK-04, le formatage, la compilation, les tests, le détecteur
de courses, la couverture et `go vet` passent avec Go 1.27.5 et `GOPROXY=off`,
en workspace et avec `GOWORK=off`. Le SDK passe de 98,1 % à 98,6 % des
instructions couvertes. Le transport et SSE atteignent 100,0 % et `llm`
reste à 97,5 %. Les profils de couverture de SSE et `llm` sont identiques
à ceux du commit de départ dans les deux modes. Les tests réseau locaux et
d’annulation ont aussi réussi vingt exécutions consécutives.

Les tests SDK-05 utilisent des transports simulés et l’horloge de
`testing/synctest` pour exercer les délais et l’annulation. Le scénario
SSE enchaîne un 503 et un flux interrompu après un événement complet.
Il vérifie un seul appel au consommateur et une seule livraison.
[Horloge simulée Go][synctest]

Depuis `sdk/`, le formatage, `go build`, `go test`, `go test -race`,
`go test -cover` et `go vet` passent avec Go 1.27.5 et `GOPROXY=off`,
en workspace et avec `GOWORK=off`. Le SDK passe de 98,6 % à 98,7 %
des instructions couvertes. Le transport passe de 100,0 % à 99,6 %
avec le nouveau code. Les profils de SSE (100,0 %) et de `llm`
(97,5 %) sont identiques à ceux du commit de départ. Les tests de
relance et les tests réseau locaux passent aussi vingt fois dans
chacun des deux modes.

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
[retry-config]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/provider.go#L126-L198
[retry-test]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/retry_config_test.go#L12-L82
[empty-retry]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai.go#L299-L390
[empty-test]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_empty_retry_test.go#L17-L110
[idempotence]: https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2
[http-date]: https://www.rfc-editor.org/rfc/rfc9110.html#section-5.6.7
[retry-after]: https://www.rfc-editor.org/rfc/rfc9110.html#section-10.2.3
[status-408]: https://www.rfc-editor.org/rfc/rfc9110.html#section-15.5.9
[status-429]: https://www.rfc-editor.org/rfc/rfc6585.html#section-4
[status-5xx]: https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6
[status-503]: https://www.rfc-editor.org/rfc/rfc9110.html#section-15.6.4
[h2-retry]: https://www.rfc-editor.org/rfc/rfc9113.html#section-8.7
[parse-time]: https://pkg.go.dev/net/http#ParseTime
[transport-source]: https://go.dev/src/net/http/transport.go
[synctest]: https://pkg.go.dev/testing/synctest
