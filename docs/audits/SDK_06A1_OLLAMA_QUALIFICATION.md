# SDK-06A.1 — Qualification Ollama

Rapport historique du SDK Argos à la révision
`930fd7ca8bb166f929a40c700552bf32ddd8b36c`. La procédure et les résultats
s’appliquent à cette révision. La reprise de Norma fait l’objet de son
[propre rapport de qualification](SDK_NORMA_V0_4_14_BASELINE.md).

## 1. Banc vérifié

Campagne du 20 décembre 2026 sur la branche `test/sdk-06a1-ollama-integration` du dépôt `JN13012/argos`, à partir de `df025e6dc61e775d2f806ceeac85cc901e7ac5b5`. L’arbre de départ était propre.

| Élément | Observation |
| --- | --- |
| Client | WSL2 Linux amd64, réseau mirrored, 16 CPU logiques, Go 1.27.5, CGO actif |
| Serveur | Ollama Windows 0.40.11, API locale `http://127.0.0.1:11434`, racine Chat Completions `/v1` |
| Modèle | `qwen3.5:9b`, famille `qwen35`, poids GGUF Q4_K_M |
| Digest indiqué par `/api/tags` | `6488c96fa5faab64bb65cbd30d4289e20e6130ef535a93ef9a49f42eda893ea7` |
| Contexte | 4 096 tokens alloués selon `/api/ps`. Le catalogue annonce 262 144 tokens pour le modèle. |
| GPU | NVIDIA GeForce RTX 4060 Laptop, 8 188 Mio de VRAM |
| RAM disponible avant essai | Environ 12 Gio sur 15 Gio visibles dans WSL. Windows a fourni séparément une lecture de 4,13 Gio libres sur 31,25 Gio pendant la campagne. |

Le banc a utilisé le modèle déjà installé, sans clé, proxy ni redirection. La campagne a conservé le Modelfile et les réglages permanents d’Ollama et de WSL. Les inférences sont restées sur `127.0.0.1:11434`.

## 2. Méthode et reproduction

Depuis `sdk/`, avec le serveur local démarré et le digest correspondant :

```bash
ARGOS_TEST_OLLAMA=1 GOPROXY=off GOSUMDB=off go test -count=1 -v -timeout=15m \
  -run '^TestOllamaIntegration$' ./llm/openaichat
```

La première génération observée utilise `openaichat.New`, son transport réseau standard et `llm.Assemble`. La [suite réutilisable](https://github.com/JN13012/argos/blob/930fd7ca8bb166f929a40c700552bf32ddd8b36c/sdk/llm/openaichat/ollama_integration_test.go) utilise les entrées publiques `Complete` et `Stream`. Elle injecte un transport HTTP réel qui compte les échanges et fermetures et observe les réponses de la même invocation. Les contrats [SDK-01/02](https://github.com/JN13012/argos/blob/930fd7ca8bb166f929a40c700552bf32ddd8b36c/sdk/llm/README.md), le décodeur [SDK-03](https://github.com/JN13012/argos/blob/930fd7ca8bb166f929a40c700552bf32ddd8b36c/sdk/internal/sse/README.md), le transport et la politique [SDK-04/05](https://github.com/JN13012/argos/blob/930fd7ca8bb166f929a40c700552bf32ddd8b36c/sdk/internal/httptransport/README.md) et l’[adaptateur SDK-06A](https://github.com/JN13012/argos/blob/930fd7ca8bb166f929a40c700552bf32ddd8b36c/sdk/llm/openaichat/README.md) restent dans le parcours. La lecture de contrôle des trames Ollama inspecte directement les lignes SSE et les sépare à la ligne vide.

Les appels se font en série, à température 0, avec un délai de 90 s par échange. Les oracles fonctionnels portent sur le statut, le contenu attendu de la réponse synthétique et la syntaxe JSON. La comparaison exacte du texte est réservée à sa projection depuis le corps HTTP de la même invocation. Les appels HTTP directs servent au préflight, à la mesure auxiliaire et à la comparaison du contrôle du raisonnement. Seuls des compteurs, tailles, motifs et temps sont conservés dans le rapport.

## 3. Résultats fonctionnels et streaming

| Cas | Complete | Stream |
| --- | --- | --- |
| Question courte, une réponse d’un chiffre | Conforme | Conforme |
| Français et accents | Conforme | Conforme |
| Anglais, phrase courte | Conforme | Conforme |
| Instruction système | Conforme | Conforme |
| Historique de trois messages, réponse JSON demandée par le texte | JSON valide à 1 024, `stop` à 1 021 tokens | JSON valide à 1 024, `stop` à 1 021 tokens |
| Arrêt volontaire au premier texte non vide | Sans objet | `consumer_stopped`, texte partiel conservé, corps fermé |
| Annulation par contexte | `canceled` après émission du POST, une tentative | `canceled` après le premier texte visible, texte partiel conservé, corps fermé |

La trame de fin porte `finish_reason`. Avec `include_usage: true`, Ollama enchaîne une trame d’usage à `choices: []` et `[DONE]`. Le SDK ferme le corps avant de publier son unique `ModelEnd`. Pour la question courte nominale à chaud, les indices de trames observés sont 138 pour `stop`, 139 pour l’usage et 140 pour `[DONE]`. L’assemblage restitue exactement les fragments texte de ce même flux. Le décompte des deltas SDK égale celui des champs `content`, chaînes vides comprises. La confirmation maintient les exigences de la fixture SDK-06A sur le motif et `[DONE]`. Les fixtures hors ligne couvrent les troncatures de transport, fins non confirmées et échecs HTTP sans relance.

## 4. Raisonnement et plafonds

`message.reasoning` est distinct de `message.content` en Complete. En streaming, les fragments de raisonnement arrivent dans `delta.reasoning`, avec un champ `content` souvent vide. Dans le flux court de référence, 136 trames portaient du raisonnement et 137 trames un champ `content`. Un lecteur des événements SDK peut ainsi recevoir des deltas texte vides avant le premier texte visible. Leur concaténation conserve le texte final seul. Ce comportement suit le contrat de projection textuelle de l’adaptateur et les extensions de raisonnement restent hors des blocs SDK. Un delta vide peut déclencher le visiteur. Les tests d’arrêt et la mesure du premier texte attendent un fragment non vide.

Les instantanés `prompt_tokens` et `completion_tokens` correspondent aux compteurs SDK. Le cache d’entrée est un sous-ensemble du prompt. Le total Ollama est vérifié comme somme entrée et sortie. Le SDK laisse inconnu le compteur d’écriture cache. Le total agrégé de sortie comprend le raisonnement. Aucune ventilation `completion_tokens_details.reasoning_tokens` n’a été observée sur la réponse courte. Les octets de raisonnement et le nombre de fragments ne donnent pas sa ventilation en tokens.

Le modèle annonce `thinking.values = [false, true]` et `default = true` dans `/api/show`. Dans le protocole Chat Completions, Ollama documente `reasoning_effort: "none"` pour demander `false` à un modèle contrôlé par booléen. La comparaison directe emploie ce champ pour une requête locale, sans extension de l’API du SDK. [Compatibilité Ollama](https://docs.ollama.com/api/openai-compatibility) · [Contrôles du modèle](https://docs.ollama.com/capabilities/thinking)

Sur quatre appels HTTP directs à chaud, la question et la température sont identiques. Les coûts observés varient avec le contrôle du raisonnement.

| Mode | Raisonnement | Entrée / sortie (tokens) | Durée totale | Premier texte visible |
| --- | --- | ---: | ---: | ---: |
| Complete | Défaut | 24 / 161 | 4,416 s | À réception du JSON |
| Complete | `none` | 26 / 2 | 0,374 s | À réception du JSON |
| Stream | Défaut | 24 / 161 | 4,452 s | 4,425 s |
| Stream | `none` | 26 / 2 | 0,224 s | 0,167 s |

Avec `none`, aucun champ de raisonnement n’a été observé et la réponse visible attendue est conservée. L’écart de 159 tokens en sortie mesure l’effet global du paramètre sur ces requêtes, avec des entrées différentes de deux tokens.

Les plafonds 32 et 128 utilisent la question courte dont la sortie de référence coûte 161 tokens. Le plafond 512 utilise le cas historique et JSON dont la sortie de référence coûte 1 021 tokens. Chaque requête transmet une seule des deux clés. Le premier passage a aussi exercé `max_tokens` à 32, 128 et 512 avec une demande d’énumération des entiers de 1 à 1 000. Dans les deux modes, chaque génération a renvoyé exactement le plafond demandé, `length` et zéro octet visible.

| Clé et plafond | Complete — sortie, motif, octets visibles | Stream — sortie, motif, octets visibles |
| --- | --- | --- |
| `max_tokens` 32 | 32, `length`, 0 | 32, `length`, 0 |
| `max_tokens` 128 | 128, `length`, 0 | 128, `length`, 0 |
| `max_tokens` 512 | 512, `length`, 0 | 512, `length`, 0 |
| `max_completion_tokens` 32 | 161, `stop`, 1 | 161, `stop`, 1 |
| `max_completion_tokens` 128 | 161, `stop`, 1 | 161, `stop`, 1 |
| `max_completion_tokens` 512 | 1 021, `stop`, 25 | 1 021, `stop`, 25 |

La suite associe `length` à `token_limit` et vérifie le plafond effectif à partir de l’usage. Avec `max_tokens`, le raisonnement épuise les trois budgets de la matrice avant le premier texte visible. Avec `max_completion_tokens`, le serveur répond au-delà du budget demandé et indique une fin de tour.

Une comparaison HTTP locale minimale emploie la même question courte et change uniquement le nom du champ de plafond. Avec `max_tokens: 32`, Ollama rapporte `length`, 32 tokens de sortie et aucun texte visible. Avec `max_completion_tokens: 32`, le même serveur rapporte `stop`, 161 tokens de sortie et la réponse visible. La documentation actuelle annonce les deux champs. La divergence se reproduit sans le SDK. [Référence Chat Completions](https://docs.ollama.com/api/openai-chat-completions)

## 5. Performances et ressources

Le premier flux observé démarre sans runner chargé selon `/api/ps`. Durée de bout en bout de **20,00 s**, premier texte visible à **19,97 s**, 24 tokens d’entrée et 161 de sortie. Le premier fragment SSE n’a pas été chronométré sur ce premier appel. Le serveur rapporte ensuite 5 506 859 006 octets résidents, intégralement attribués à `size_vram`, et un contexte de 4 096 tokens. La commande Windows `ollama ps` affiche également `100% GPU`, un contexte de 4 096 et le moteur `llamacpp`. Ces valeurs décrivent le placement du modèle. La proportion effective du temps de calcul CPU/GPU est ND.

Sur la question courte à chaud, chaque série comporte trois répétitions par mode en alternance, avec 24 tokens d’entrée, dont 20 de cache, et 161 tokens de sortie à chaque appel.

| Mesure | Série de reprise, valeurs et médiane | Suite finale, valeurs et médiane |
| --- | --- | --- |
| Complete, temps total | 4,477 / 10,307 / 10,253 s · **10,253 s** | 4,179 / 4,165 / 4,166 s · **4,166 s** |
| Stream, temps total | 10,072 / 10,303 / 9,648 s · **10,072 s** | 4,178 / 4,179 / 4,238 s · **4,179 s** |
| Stream, première trame SSE | 101 / 140 / 132 ms · **132 ms** | 95 / 99 / 98 ms · **98 ms** |
| Stream, premier texte visible | 10,009 / 10,235 / 9,620 s · **10,009 s** | 4,152 / 4,152 / 4,212 s · **4,152 s** |

Le flux rend les trames disponibles bien avant le texte destiné à l’utilisateur. Sur cet échantillon, la latence du texte en streaming est proche du temps total. La durée varie sur le poste, y compris d’une répétition chaude à l’autre.

Le relevé `nvidia-smi` toutes les 200 ms pendant le premier appel indique 267 Mio et 0 % avant, un maximum de 6 655 Mio et 86 % pendant, puis 6 655 Mio immédiatement après, avec le modèle encore chargé. Ce compteur couvre l’ensemble du GPU. Au fil des séries suivantes, la carte a atteint 7 908 Mio et 100 % d’activité échantillonnée avec des requêtes séquentielles. À la fin de la suite intégrale, le GPU utilisait 6 646 Mio avec le modèle encore chargé. Le working set Windows mesuré durant la suite était d’environ 65–66 Mio pour le serveur Ollama et 1,61 Gio lors d’un relevé du processus enfant `llama-server`. Le working set inclut des pages potentiellement partagées. Les pics RAM du runner et la VRAM attribuable à chaque processus sont ND.

Trois appels auxiliaires à `/api/chat` avec la même question, `stream: false`, `think: true`, `options.temperature: 0` et `options.num_predict: 512` donnent chacun 24 tokens d’entrée et 161 de sortie. Les durées de génération `eval_duration` sont 4,315 / 5,207 / 18,032 s. Le débit `eval_count / eval_duration` vaut 37,31 / 30,92 / 8,93 tokens/s, médiane **30,92 tokens/s**. Cette série native distingue la génération du temps écoulé de bout en bout mesuré dans Chat Completions. [Métriques Ollama](https://docs.ollama.com/api/usage)

## 6. Anomalies, limites et validation

L’essai conversationnel initial avec historique et JSON plafonné à 512 tokens a donné `length` dans les deux modes, 57 tokens d’entrée et 512 de sortie, sans texte visible. Le SDK a publié `token_limit` dans les deux cas, avec un `ModelEnd` confirmé en streaming. Le même cas à 1 024 tokens restitue l’objet JSON attendu dans les deux modes. La cause observée se situe dans l’épuisement du budget de génération du modèle. La reproduction utilise le scénario identique à 512 du sous-test `Limits/max_tokens/512`.

Le premier passage a dépassé le délai d’en-têtes de 75 s dans `Complete` pour `max_completion_tokens: 32` avec l’énumération de 1 à 1 000. La campagne exploratoire a été arrêtée au début du cas Stream correspondant. La matrice finale remplace cette énumération par les deux sollicitations bornées citées plus haut. La comparaison HTTP minimale situe l’écart dans le traitement de la clé par Ollama 0.40.11. La fixture de sérialisation vérifie l’émission exclusive de la clé sélectionnée. L’adaptateur projette le motif et l’usage effectivement reçus.

`gofmt`, `go build ./...`, `go test -count=1 ./...`, `go test -race -count=1 ./...`, `go test -cover -count=1 ./...` et `go vet ./...` passent en workspace et avec `GOWORK=off`. Le téléchargement de dépendances était désactivé avec `GOPROXY=off` et `GOSUMDB=off`. La couverture d’instructions reste à 97,7 % pour le SDK, 97,5 % pour LLM, 100 % pour SSE, 99,6 % pour HTTP et 95,3 % pour l’adaptateur. Le test Ollama exige une activation explicite. Le périmètre couvre une version serveur, un modèle, un digest et des essais séquentiels, sans généralisation à d’autres moteurs ni mesure sous charge.

## 7. Verdict

**Qualification avec réserve pour Ollama 0.40.11 et le digest Qwen épinglé, en conversation textuelle avec `max_tokens`.** Les deux modes ont passé les cas de conversation, de compteur et de fin de génération évalués avec cette clé. L’arrêt du consommateur, l’annulation par contexte, la conservation du texte partiel et la fermeture du corps ont été vérifiés.

La suite d’intégration intégrale compte 29 cas réussis et 6 non conformes. Les six échecs signalent les dépassements de `max_completion_tokens` aux trois plafonds dans les deux modes. Ils restent visibles dans la suite activée. La reproduction indépendante établit une incompatibilité du serveur testé. Le chantier livre les tests et la documentation de qualification, avec le contrat de confirmation SDK-06A vérifié en l’état.
