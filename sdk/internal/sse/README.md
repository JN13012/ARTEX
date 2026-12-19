# SDK-03 · Décodage SSE

`sdk/internal/sse` lit un `io.Reader` à la demande. `Next` rend au plus
un événement par appel. Il sépare le format SSE des événements normalisés
[LLM](../../llm/README.md) utilisés par SDK-01 et SDK-02.
Le contenu de `Data` reste une chaîne à interpréter par l’appelant.

## Contrat

- LF, CRLF et CR terminent une ligne, y compris si le lecteur fragmente
  les séparateurs. Un seul BOM initial est retiré. Le décodage UTF-8
  remplace les séquences mal formées selon l’[algorithme WHATWG][utf8].
- Une ligne vide distribue la trame si au moins un champ `data` a été lu.
  Les valeurs sont jointes par LF, y compris les valeurs vides. Les
  commentaires et champs inconnus sont ignorés. Après le premier deux-points,
  seul un éventuel espace ASCII initial est retiré. Sans nom ou avec un nom
  vide, le type vaut `message`. Le nom est remis à zéro à chaque ligne vide.
- Le dernier `id` valide persiste entre les trames et est exposé dans
  `Event.ID`. Une valeur vide l’efface, un NUL invalide le champ. Un bloc
  sans `data` peut aussi définir l’ID du prochain événement. `Retry()`
  expose la dernière valeur valide lue, même hors d’une trame distribuée,
  sous forme de chiffres ASCII en millisecondes. Elle conserve les zéros
  initiaux et évite un plafond de conversion entier. Le décodage reste
  indépendant de toute politique de reconnexion.
- Une fin normale rend `io.EOF` et écarte la trame sans ligne vide finale.
  Si une lecture rend des octets avec une erreur, les trames complètes dans
  ces octets sont rendues avant l’erreur. Une erreur de lecture ou un
  dépassement écarte la trame en cours. `errors.Is(err, sse.ErrLimit)`
  identifie les dépassements. Les lectures répétées sans progrès s’arrêtent
  avec `io.ErrNoProgress`. Après une erreur, `Next` rend la même erreur sans
  relire la source.
- Les chaînes retournées sont immuables et restent valides après les lectures
  suivantes. Un appelant sérialise les accès à un décodeur. Des instances
  indépendantes peuvent lire en parallèle des sources indépendantes. Le
  décodeur fonctionne sans goroutine. La fermeture de la source et
  l’interruption d’une lecture bloquée relèvent de l’appelant et du lecteur.
  Le [transport HTTP du SDK](../httptransport/README.md) fournit un lecteur
  utilisable dans son consommateur de flux et ferme le corps à sa sortie.

## Limites mémoire

Par défaut, une ligne peut contenir 256 Kio d’octets bruts, BOM initial
compris et fin de ligne exclue. Les données assemblées peuvent contenir
1 Mio d’UTF-8 décodé, séparateurs LF compris. Le premier plafond couvre
aussi les commentaires, les champs inconnus et les métadonnées. Le second
borne l’agrégation de nombreuses lignes courtes. Ces valeurs laissent
de la place aux grandes valeurs et permettent à l’appelant de définir
des budgets plus serrés ou plus larges via `Limits`. Un champ de limite
non positif sélectionne sa valeur par défaut.

Le tampon de lecture de `bufio` est normalement de 4 Kio et peut réutiliser
un lecteur déjà tamponné fourni en entrée. Les deux plafonds bornent les
longueurs utiles. La mémoire de travail est de l’ordre de leur somme,
avec la capacité de croissance des tampons, plusieurs champs bornés par
la longueur de ligne et l’expansion UTF-8 temporaire pouvant atteindre
trois fois la longueur de la valeur. Les événements conservés par
l’appelant et les allocations du lecteur fourni relèvent de leurs propres
budgets.

## Sources et arbitrages

La [spécification WHATWG][whatwg] gouverne le découpage, les champs, le
décodage et la distribution. L’[étude Argos sur le transport LLM][etude]
a guidé la lecture de Norma et a relevé la distinction entre tampon,
clôture SSE et fin de réponse LLM. Le [comparatif épinglé][comparaison]
et les deux versions de `llm/sse.go` montrent le même décodeur entre
v0.4.12 et v0.4.14.

Norma encapsule la lecture incrémentale dans un petit décodeur interne.
[Son code v0.4.14][norma] lit jusqu’à LF, agrège les valeurs, ignore les
commentaires et les champs inconnus, puis propage les erreurs d’E/S hors
EOF. Il laisse le type vide par défaut, retire tous les espaces autour du
nom et tous les LF finaux des données. Il peut distribuer une trame
nommée sans `data` ou restituer à EOF des lignes déjà agrégées sans
séparateur final, en perdant un éventuel fragment de ligne de fin de flux.
Son tampon de 64 Kio ne fixe aucun plafond de ligne
ou de trame. Argos conserve la séparation des responsabilités et suit les
règles WHATWG détaillées ci-dessus pour préserver les espaces, les lignes
vides, les limites d’événement et les métadonnées.

Les tests Norma consultés exercent indirectement des trames nommées pour
la projection Responses et des trames sans nom pour le flux Chat.
Leurs assertions portent sur la projection du texte, des appels et de
l’usage, ou sur la conservation d’une signature de pensée. Les tests Argos
exercent le format lui-même avec des lecteurs synthétiques.
[Test Responses][responses] · [Test Chat][chat]

## Validation

Avec Go 1.27.5 et `GOPROXY=off`, le formatage, la compilation, les tests,
le détecteur de courses et `go vet` passent en workspace et avec
`GOWORK=off`. Le profil de couverture de `llm` est identique à la référence
SDK-02 (97,5 %). `internal/sse` atteint 100,0 % et le SDK 98,1 % au total.
Le fuzzing sur lecteurs synthétiques n’a signalé aucun échec sur deux
campagnes de 15 secondes, soit 200 971 exécutions en workspace et
203 103 avec `GOWORK=off`.

[whatwg]: https://html.spec.whatwg.org/multipage/server-sent-events.html#parsing-an-event-stream
[utf8]: https://encoding.spec.whatwg.org/#utf-8-decoder
[etude]: ../../../docs/research/references/artex/03_NORMA_SDK/NORMA_SDK.md#fournisseurs-llm-projections-et-transport
[comparaison]: https://github.com/BaaRai/Norma/compare/6f8b270a424f028cd4657b6a91dd92277b13163b...d582d87d153a9d64ce5a810997317730b1f49561
[norma]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/sse.go
[responses]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_responses_test.go
[chat]: https://github.com/BaaRai/Norma/blob/d582d87d153a9d64ce5a810997317730b1f49561/llm/openai_thought_signature_test.go
