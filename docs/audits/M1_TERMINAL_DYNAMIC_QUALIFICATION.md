# M1 — Qualification dynamique des dépendances terminal

## Périmètre et provenance

Qualification indépendante des suites amont sur WSL2, le 19 décembre 2026. Base Argos propre `4e72fe2f6d20bbad14fe0f06e74042ba4d781df3`, branche `feat/m1-terminal-dependencies`, dépôt `JN13012/argos`. Le patch local `Argos-M1-import.patch` présente le SHA-256 attendu `cdc1d86d859a770c79059b9007cd2948bfd5bd902150e076bc7320bb5aefe0c0`.

| Module | Révision amont | Arbre Git recalculé | Fichiers |
| --- | --- | --- | ---: |
| creack/pty v1.1.24 | edfbf75025b0ba4ee17c19f52d9b600fad80a787 | 68dea11519c95e9c1c8719b01d3f78b7f7db7179 | 65 |
| hinshun/vt10x | 5011da428d0284a8c86b954d5ca9e4c4f9886975 | 1f4eccecde24c7a071354307474a89f80ded6a72 | 18 |

Les deux arbres recalculés, modes compris, correspondent aux références publiées consignées dans [l’audit statique](M1_TERMINAL_DEPENDENCIES.md). La vérification locale couvre 83 fichiers tiers. Les deux fichiers supplémentaires sont l’enveloppe Argos. La correspondance avec l’amont repose sur les références déjà épinglées, sans nouvelle consultation distante.

## Environnement et reproduction

Ubuntu 26.04.1 LTS, noyau WSL2 `6.18.58.1-microsoft-standard-WSL2`, linux/amd64, Go 1.27.5, CGO activé, GCC 15.2.0. SHA-256 de `/usr/local/go1.27.5/bin/go` : `309fc42328fbde1e2e57f9f464c0114f7c2a87cd9096c054ea7fb258894168c9`. UID 1000, aucune capacité effective, seccomp actif, devpts local. Le namespace réseau expose uniquement la boucle locale dans `/proc/net/dev`, sans route IPv4. Les tests emploient leurs données synthétiques amont. L’environnement hérité a été vidé. Les deux caches de compilation ont démarré vides. Aucun workflow, script amont ou exemple interactif lancé.

Depuis un répertoire privé créé par `mktemp -d` (désigné par `R`), les commandes de provenance étaient les suivantes.

```bash
patch=/mnt/c/Users/Cyber/Downloads/Argos-M1-import.patch
sha256sum "$patch"
git init -q --template=
git apply --check "$patch"
git apply --index "$patch"
git write-tree --prefix=third_party/pty/
git write-tree --prefix=third_party/vt10x/
```

Après examen des fichiers de tests (PTY locaux, délais, lectures, nettoyage, analyse de texte et couleurs), chaque module a été vérifié séparément depuis `$R/third_party/$m`, avec `m=pty` puis `m=vt10x`. Le shell lancé par `env -i` reçoit le chemin du répertoire temporaire, `HOME=$R/lab`, `PATH=/usr/local/go1.27.5/bin:/usr/bin:/bin`, `GOENV=off GOTELEMETRY=off GOWORK=off GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=1 GOMAXPROCS=2`. Il définit `GOCACHE=$R/lab/$m` et applique `ulimit -c 0`, `ulimit -n 512` et `ulimit -t 120`. Chaque commande passe par GNU time (`-f '%e %M %x'`) et `timeout -k 3 120`. Les fichiers JSON des campagnes servent au comptage, en excluant les événements de package.

```bash
go build ./...
go test -json -count=1 -timeout=20s ./...
go test -race -json -count=1 -timeout=20s ./...
go test -json -count=10 -timeout=30s ./...
go test -cover -count=1 -timeout=20s ./...
go vet ./...
go list -m all
go list -deps -test -f '{{if .Module}}{{.Module.Path}}{{else if .Standard}}std{{else}}{{.ImportPath}}{{end}}' ./...
```

## Résultats mesurés

La durée murale et le pic RSS de GNU time incluent la chaîne Go et ses processus. Le pic RSS ne mesure pas leur mémoire cumulée. La première compilation emploie le cache froid de chaque module. Les contrôles suivants réutilisent ce cache dans l’ordre indiqué.

| Module | Contrôle | Code | Durée (s) | RSS max (Kio) | Résultat |
| --- | --- | ---: | ---: | ---: | --- |
| pty | build | 0 | 8.60 | 254236 | Réussi |
| pty | unit | 0 | 9.55 | 125416 | 10/0/0 fonctions, 0/0/0 sous-tests (réussis/échoués/ignorés) |
| pty | race | 0 | 26.69 | 225356 | 10/0/0 fonctions, 0/0/0 sous-tests (réussis/échoués/ignorés) |
| pty | repeat | 0 | 2.43 | 90144 | 100/0/0 fonctions, 0/0/0 sous-tests (réussis/échoués/ignorés) |
| pty | cover | 0 | 1.21 | 92032 | 35.9% of statements |
| pty | vet | 0 | 1.74 | 103108 | Réussi |
| pty | mods | 0 | 0.01 | 12932 | Module unique, `github.com/creack/pty` |
| pty | deps | 0 | 0.16 | 22148 | 130 entrées standard, 0 module tiers direct ou transitif (tests inclus) |
| vt10x | build | 0 | 15.47 | 260700 | Réussi |
| vt10x | unit | 0 | 7.96 | 123600 | 5/0/0 fonctions, 27/0/0 sous-tests (réussis/échoués/ignorés) |
| vt10x | race | 0 | 22.71 | 232920 | 5/0/0 fonctions, 27/0/0 sous-tests (réussis/échoués/ignorés) |
| vt10x | repeat | 0 | 0.41 | 92152 | 50/0/0 fonctions, 270/0/0 sous-tests (réussis/échoués/ignorés) |
| vt10x | cover | 0 | 2.11 | 95740 | 40.1% of statements |
| vt10x | vet | 0 | 4.97 | 102216 | Réussi |
| vt10x | mods | 0 | 0.01 | 12804 | Module unique, `github.com/hinshun/vt10x` |
| vt10x | deps | 0 | 0.42 | 22904 | 133 entrées standard, 0 module tiers direct ou transitif (tests inclus) |

## Confrontation avec les constats statiques

| Constat | Qualification sur ce banc | Limite et suite défensive |
| --- | --- | --- |
| PTY-1 | Non applicable à Linux AMD64 | Le code Solaris est exclu du build. Maintenir l’exclusion du port. |
| PTY-2 | Non applicable à Linux AMD64 | La gestion des descripteurs sur z/OS requiert cette plateforme. |
| PTY-3 | Non applicable à Linux AMD64 | Les ABI Solaris et z/OS restent hors périmètre. |
| PTY-4 | Qualification complémentaire | Les tests de délai et de fermeture exercent un PTY local. Leur oracle accepte une lecture vide sans erreur. Aucune preuve de coordination entre ioctl, fermeture et réutilisation du descripteur. |
| PTY-5 | Non vérifiable par la suite | Aucun lancement d’enfant dans les tests lus. Valider séparément environnement, flux, propriété des descripteurs, arrêt et révocation des descendants avant intégration. |
| PTY-6 | Condition d’activation absente | Les scripts et workflows restent inactifs. Une éventuelle CI aura ses propres dépendances et permissions. |
| VT-1 | Qualification complémentaire | Les cas CSI ordinaires ne vérifient pas les invariants de bornes. Maintenir la suspension sur flux non fiables. |
| VT-2 | Qualification complémentaire | Les durées de la suite nominale ne mesurent aucun plafond de travail par commande. |
| VT-3 | Qualification complémentaire | Les tests de couleurs utilisent des valeurs nominales. Les quotas de palette et de cellules et le cycle de vie des grilles restent ouverts. |
| VT-4 | Non vérifiable par la suite | Le comportement d’un writer lent ou défaillant et la propagation de ses erreurs restent à qualifier. |
| VT-5 | Non vérifiable dans cet environnement applicatif | La suite vérifie du texte synthétique en mémoire. Les politiques de restitution, titre, traces et rétention exigent un point d’intégration. |
| VT-6 | Qualification complémentaire | Les lectures de cellules dans les tests n’exercent pas les contrats d’instantané, de changement et de concurrence entre consommateurs. |

**Autres observations de l’audit.** Les tests PTY portent sur ouverture, nom, réouverture, dimensions, texte, contrôles et deux scénarios d’interruption. Les échecs partiels de lancement, la réutilisation de la commande et le nettoyage du fils restent sans oracle. La double propriété du descripteur relevée sur z/OS est hors cible. Les choix de compatibilité Go, les exemples, le lint et l’attribution de l’assembleur restent des sujets documentaires.

Pour vt10x, les assertions nominales portent sur CSI, STR, couleurs, caractères, saut de ligne et couleur après défilement. Les écarts de traitement UTF-8 entre Parse et Write, les transitions de grille et d’écran alternatif, les tabulations après redimensionnement, l’effacement, les réponses et réinitialisations de palette ainsi que l’ioctl POSIX nécessitent des contrôles complémentaires. Le stub pour les autres OS est hors cible. La fidélité du sous-ensemble VT, la duplication des variantes, la configuration Travis et les attributions restent des réserves de conception ou de distribution. Les suites ne statuent pas sur les licences, la maintenance ni les optimisations.

**Avis de sécurité et performances.** govulncheck bloqué pour les deux modules. Aucun exécutable ni jeu de données officiel utilisable identifié localement. Une installation ou une actualisation distante contreviendrait à la contrainte hors ligne. La couverture des avis est indéterminée. Aucun benchmark original déclaré dans les fichiers Go des deux arbres. Latences métier, allocations par opération et performances sous charge : ND.

## Décision pour M1

- **creack/pty — PASS AVEC RÉSERVES** pour les parcours amont exercés sous WSL2. Avant admission, compléter sur Linux natif et vérifier le cycle de vie des processus et des descripteurs dans le contexte cible. Conserver les exclusions Solaris et z/OS.
- **hinshun/vt10x — NON QUALIFIÉ pour les flux non fiables.** Les parcours nominaux constituent une référence de fonctionnement. L’admission reste suspendue jusqu’au traitement des conditions de bornage, de concurrence et d’E/S de l’audit statique, puis à une qualification des garanties corrigées.

Aucune observation sur ce banc n’établit une défaillance propre à WSL2. Les tests ne certifient ni l’absence de comportement malveillant ni l’absence de défaut de sécurité. L’admission dans Argos relève de M4.


## Deux contrôles fonctionnels indépendants

Le premier a obtenu exactement les quatre octets attendus, une sortie enfant réussie et les dimensions 24 × 80 demandées. Ce résultat confirme le lancement nominal décrit dans PTY-5. La politique de lancement et de révocation reste à vérifier. Le second a confirmé le nombre d’octets UTF-8 consommés et la conservation du caractère accentué après agrandissement. Une première invocation a échoué avant compilation sur un nom de fichier temporaire erroné. La reprise avec le nom correct a réussi. Le contrôle final de l’extraction (`git diff --exit-code` et inventaire des fichiers non suivis sous `third_party/`) a confirmé l’intégrité des sources après les essais.

Pour reproduire, placer chaque programme hors des arbres tiers dans le répertoire temporaire, puis exécuter depuis le module correspondant, avec le même environnement et les mêmes limites que la suite, `timeout -k 3 20 go run "$R/ptycheck.go"` ou `timeout -k 3 20 go run "$R/vtcheck.go"`.

### ptycheck.go

```go
package main

import (
	"fmt"
	"github.com/creack/pty"
	"io"
	"os/exec"
)

func main() {
	c := exec.Command("/bin/echo", "M1")
	c.Env = []string{"LANG=C"}
	f, err := pty.StartWithSize(c, &pty.Winsize{Rows: 24, Cols: 80})
	if err != nil {
		panic(err)
	}
	defer f.Close()
	b := make([]byte, 4)
	_, err = io.ReadFull(f, b)
	if err != nil {
		panic(err)
	}
	if err = c.Wait(); err != nil {
		panic(err)
	}
	rows, cols, err := pty.Getsize(f)
	if err != nil || rows != 24 || cols != 80 || string(b) != "M1\r\n" {
		panic("unexpected terminal state")
	}
	fmt.Println("PASS")
}
```

### vtcheck.go

```go
package main

import (
	"fmt"
	"github.com/hinshun/vt10x"
)

func main() {
	t := vt10x.New(vt10x.WithSize(12, 4))
	b := []byte("café")
	n, err := t.Write(b)
	t.Resize(16, 6)
	t.Lock()
	defer t.Unlock()
	x, y := t.Size()
	if n != len(b) || err != nil || x != 16 || y != 6 || t.Cell(3, 0).Char != 'é' {
		panic("unexpected terminal state")
	}
	fmt.Println("PASS")
}
```
