# Identité ATROX et dépendances Go

Inventaire des manifestes à partir de la révision `81d8b125f87424c2a9a7299e8b65700db88cfeda` de `JN13012/ATROX`. Le renommage touche les titres, le logo, les métadonnées, les libellés de l’interface et de l’extension, les traductions et la documentation courante. Les manifestes Go et npm gardent leurs versions et exigences. Seul le nom du paquet web privé devient `atrox-web`.

## Modules et modes de résolution

| Manifeste | Identité | Version Go déclarée | Exigences déclarées |
| --- | --- | --- | --- |
| [go.work](../go.work) | Workspace racine | 1.27.5 | Un seul module dans `use`, `./sdk`. Deux remplacements locaux. |
| [sdk/go.mod](../sdk/go.mod) | `github.com/Autumn-27/norma` | 1.26.3 | Quatre exigences directes. Voir le détail ci-dessous. |
| [third_party/pty/go.mod](../third_party/pty/go.mod) | `github.com/creack/pty` | 1.18 | Aucune. |
| [third_party/vt10x/go.mod](../third_party/vt10x/go.mod) | `github.com/hinshun/vt10x` | 1.14 | Aucune. |
| [ATROX/go.mod](../ATROX/go.mod) | `github.com/Autumn-27/artex` | 1.26.11 | 86 exigences, dont 30 sans marqueur `// indirect`. Remplacement de Norma, détaillé ci-dessous. |
| [chartcheck/go.mod](../ATROX/deploy/helm/test/chartcheck/go.mod) | `chartcheck` | 1.26.0 | 82 exigences, dont 5 sans marqueur `// indirect`. Kubernetes et YAML en direct. Aucun remplacement. |

Les nombres décrivent les manifestes. Le graphe sélectionné dépend du contexte, des métadonnées des dépendances et des remplacements actifs. Les inventaires exhaustifs des exigences directes et indirectes figurent dans les manifestes liés ci-dessus.

```mermaid
flowchart TD
    W["go.work · Go 1.27.5"] -->|use| SDK["sdk/ · github.com/Autumn-27/norma"]
    SDK -->|workspace| P["third_party/pty · copie locale"]
    SDK -->|workspace| V["third_party/vt10x · copie locale"]
    SDK -->|"GOWORK=off"| EP["creack/pty · v1.1.24"]
    SDK -->|"GOWORK=off"| EV["hinshun/vt10x · 5011da428d02"]
    SDK -->|dans les deux modes| NET["golang.org/x/net · v0.55.0"]
    SDK -->|dans les deux modes| YAML["gopkg.in/yaml.v3 · v3.0.1"]
    APP["ATROX/ · module applicatif autonome"] -->|"replace de Norma"| NORMA["BaaRai/Norma · v0.4.14"]
    APP -->|exigences terminal indirectes| EP
    APP -->|exigences terminal indirectes| EV
    APP -->|autres exigences| EXTA["Modules externes · ATROX/go.mod"]
    H["chartcheck · module autonome"] -->|exigences| EXTH["Modules externes · Kubernetes, YAML"]
```

- **SDK dans le workspace.** Les imports `github.com/creack/pty` dans [pty_unix.go](../sdk/tool/pty_unix.go) et `github.com/hinshun/vt10x` dans [shell_session.go](../sdk/tool/shell_session.go) utilisent les copies locales via `go.work`. Les versions déclarées restent respectivement `v1.1.24` et `v0.0.0-20220301184237-5011da428d02`. Le SDK dépend encore de `golang.org/x/net v0.55.0` pour HTML et de `gopkg.in/yaml.v3 v3.0.1` pour YAML. [sdk/go.sum](../sdk/go.sum) contient aussi `gopkg.in/check.v1`, qui n’est pas une exigence directe. Le contenu des caches conditionne la résolution complète hors réseau.
- **SDK hors workspace.** Avec `GOWORK=off`, dans une copie du seul dossier `sdk/` ou depuis un consommateur dont le workspace ne reprend pas ces remplacements, PTY et VT10X redeviennent des modules externes aux versions déclarées. Copier `third_party/` seul ne suffit pas. Go a besoin des artefacts externes dans son cache ou d’une source de modules accessible selon la politique du contexte.
- **Application et chartcheck.** Go détecte le workspace parent même depuis leurs sous-répertoires et refuse leurs cibles locales, car ils sont absents de `use`. En contexte autonome, l’application requiert `github.com/Autumn-27/norma v0.4.11` et le remplace par `github.com/BaaRai/Norma v0.4.14`. Elle ne charge donc pas `sdk/`. Elle déclare PTY et VT10X comme exigences indirectes sans remplacements locaux, et `golang.org/x/net v0.64.0`, distinct de la version du SDK. Les contextes Docker autonomes suivent le manifeste de l’application, comme le détaille [l’audit A03](../audit/A03_DEPENDENCIES/P1_GO/REPORT.md). `chartcheck` utilise son propre manifeste sans dépendance déclarée au SDK ni à l’application.

## Références externes et identifiants conservés

| Référence | Rôle |
| --- | --- |
| [BaaRai/ARTEX](https://github.com/BaaRai/ARTEX/tree/95c5cea79bcfecdaf46328d8a84e78f73ba9bf49), [Autumn-27](https://github.com/Autumn-27) | Provenance de l’application, crédit d’auteur et références historiques. [Audit d’import A00](../audit/A00_PROVENANCE/P2/REPORT.md) et [changelog amont](../ATROX/CHANGELOG.md). |
| `github.com/Autumn-27/artex`, `github.com/Autumn-27/norma` | Identités Go, imports et métadonnées de compatibilité. Le chemin en minuscules relève de Go. |
| [BaaRai/Norma v0.4.14](https://github.com/BaaRai/Norma/tree/d582d87d153a9d64ce5a810997317730b1f49561) | Origine de la reprise du SDK et cible du remplacement externe dans l’application autonome. |
| [Releases ARTEX](https://github.com/BaaRai/ARTEX/releases), `api.github.com/repos/BaaRai/ARTEX/releases/latest`, `raw.githubusercontent.com/BaaRai/ARTEX`, `ghcr.io/baarai/artex*` | Publications, bannières de mise à jour optionnelles, exemples de téléchargement, attestations et images amont. Voir [README applicatif](../ATROX/README.md), [configuration GHCR](../ATROX/docker-compose.ghcr.yml) et [vérification de mise à jour](../ATROX/server/update_check.go). Les liens communautaires, de CI et de signalement amont gardent leur destination. |
| [creack/pty et hinshun/vt10x](../third_party/README.md) | Sources amont épinglées des copies locales et modules distribués hors workspace. |
| `ARTEX_*`, `artex`, `artex_token`, `artex.locale`, `X-ARTEX-*`, `X-Keenable-Title: ARTEX`, `ARTEX-Assessment/1.0` | Compatibilité des variables, binaires, services, clés du navigateur, formats et protocoles. Le compte intégré garde le nom `ARTEX`. |
| [Licences](../ATROX/LICENSE), [licence et copyright du SDK](../sdk/LICENSE), [licences terminal](../third_party/README.md) | Textes et attributions préservés. Les rapports d’audit, anciens exemples et éléments de provenance gardent la graphie d’origine, y compris les variantes `Artex` et `artex`. |

## Vérifications et réserves

- Go 1.27.5 a lu les six manifestes sans téléchargement. `go list -mod=readonly` a confirmé le rejet des cibles `ATROX/cmd/artex` et `chartcheck` sous le workspace actif.
- Les relevés `go list -m -mod=readonly` ont utilisé un cache vide, `GOPROXY=off`, `GOVCS=*:off`, `GOENV=off` et `GOTOOLCHAIN=local`. Dans le workspace réel, la résolution complète s’est arrêtée sur les modules externes absents du cache. En mode autonome, la résolution a également demandé des modules externes, dont PTY et VT10X pour le SDK.
- Un témoin temporaire a repris `go.work` à l’identique, les deux exigences terminal du SDK et des liens vers les deux répertoires locaux réels. `go list -m -json -mod=readonly` a confirmé les chemins `Replace.Dir` et lu les deux `go.mod` locaux. Sans workspace, les deux recherches du témoin ont échoué avec `GOPROXY=off`. Le témoin confirme le mécanisme de remplacement. La vérification du graphe complet et la qualification des archives externes restent ouvertes.
- Aucune compilation Go ni exécution de l’application, du SDK ou des dépendances. Les réserves [PTY et VT10X](audits/M1_TERMINAL_DYNAMIC_QUALIFICATION.md) restent en vigueur. PTY requiert une qualification du cycle de vie des processus et des descripteurs, et VT10X reste suspendu sur flux non fiables. Les périmètres et décisions [A02, A03, FV1 et FV2](../audit/AUDIT_STATUS.md) restent applicables.
