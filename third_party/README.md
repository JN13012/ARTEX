# Dépendances terminal de Norma

| Module | Version requise par Norma | Commit amont | Arbre Git | Fichiers | Licence |
| --- | --- | --- | --- | ---: | --- |
| [creack/pty](https://github.com/creack/pty/tree/edfbf75025b0ba4ee17c19f52d9b600fad80a787) | `v1.1.24` | `edfbf75025b0ba4ee17c19f52d9b600fad80a787` | `68dea11519c95e9c1c8719b01d3f78b7f7db7179` | 65 | [MIT](pty/LICENSE) |
| [hinshun/vt10x](https://github.com/hinshun/vt10x/tree/5011da428d0284a8c86b954d5ca9e4c4f9886975) | `v0.0.0-20220301184237-5011da428d02` | `5011da428d0284a8c86b954d5ca9e4c4f9886975` | `1f4eccecde24c7a071354307474a89f80ded6a72` | 18 | [Texte de forme MIT](vt10x/LICENSE) |

Le [workspace Go](../go.work) charge `./sdk` et résout PTY et VT10X depuis
`./third_party/pty` et `./third_party/vt10x`. Les versions requises restent
définies dans [sdk/go.mod](../sdk/go.mod). `golang.org/x/net` et
`gopkg.in/yaml.v3` restent résolus par Go Modules.

Pour vérifier la copie, récupérer via l’intégration GitHub en lecture seule
l’arbre récursif non tronqué et les blobs des commits épinglés. Depuis la
racine d’ARTEX, comparer les deux listes ci-dessous aux arbres amont en
retirant le préfixe local. Comparer les chemins, les modes, les types, les
identifiants et les octets de chaque blob (`git cat-file blob <sha>`).
Les deux inventaires doivent coïncider exactement.

```sh
git ls-tree -r HEAD:third_party/pty
git ls-tree -r HEAD:third_party/vt10x
git rev-parse HEAD:third_party/pty HEAD:third_party/vt10x
```

La comparaison à l’import donne zéro divergence sur les 83 fichiers. La
revue complémentaire a retrouvé les accès aux périphériques et le lancement
explicite de la commande de l’appelant dans PTY, ainsi que l’ioctl, les
réponses au writer fourni et la journalisation optionnelle dans VT10X.
Elle n’a relevé aucun transfert réseau, accès aux secrets ou effet de bord
inattendu à l’import des packages. Les scripts et les workflows amont
restent inactifs.

VT10X reste non qualifié sur les flux non fiables. PTY requiert une
qualification du cycle de vie des processus et des descripteurs avant
admission, avec Solaris et z/OS hors périmètre. Les réserves d’attribution
sur l’assembleur Solaris et la table graphique VT10X restent ouvertes.
Voir l’[audit statique](../docs/audits/M1_TERMINAL_DEPENDENCIES.md) et la
[qualification dynamique](../docs/audits/M1_TERMINAL_DYNAMIC_QUALIFICATION.md).
