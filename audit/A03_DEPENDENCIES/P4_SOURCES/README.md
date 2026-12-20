# Provenance des dépendances ARTEX

20 décembre 2026 · [Sources figées 81d8b125](https://github.com/JN13012/ATROX/tree/81d8b125f87424c2a9a7299e8b65700db88cfeda/ATROX) · [Registre](../../findings.md) · [Avis WSL](../../AUDIT_STATUS.md#decision-wsl)

**Bilan.** Aucune divergence d’empreinte démontrée dans les comparaisons abouties. Les 12 archives des six outils du panneau correspondent aux empreintes publiées par les dépôts GitHub indiqués. Des entrées restent vérifiées uniquement au niveau du nom, de la version ou du registre. Cette revue ne donne aucun feu vert d’installation.

## Où chercher

Les chemins des CSV partent de `ATROX/`. Une ligne représente une occurrence par contexte. Les mêmes versions peuvent être présentes plusieurs fois. Ne pas additionner ces tableaux pour compter les logiciels installés.

| Inventaire | Périmètre et preuves |
|---|---|
| [GO.csv](GO.csv) | 86 exigences de l’application et 82 du banc Helm. 161 références GitHub retrouvées. Quatre sources modernc documentées via Go Packages. Trois résultats repris de P1. |
| [NPM_DIRECT.csv](NPM_DIRECT.csv) | 38 dépendances directes web, deux optionnelles (REA et scripts API), trois installations globales Playwright. Référence GitHub retrouvée pour 37 des 43 entrées. |
| [NPM.csv](NPM.csv) | Les 880 emplacements des trois verrous, dont 674 web, 181 REA et 25 scripts API. Inclut les 40 dépendances directes des verrous. |
| [PYTHON.csv](PYTHON.csv) | 92 exigences pip et 21 entrées externes supplémentaires de lecture du verrou uv, recouvrements compris. |
| [BUILD.csv](BUILD.csv) | 166 lignes de recettes, images, outils, paquets système, données et CI. La colonne preuve distingue références déclarées et contrôles externes. |

## Installation standard

**Go.** Recherche du tag ou du préfixe de commit des pseudo-versions auprès du dépôt associé. REF_GITHUB identifie l’objet renvoyé (un tag annoté peut différer du commit). Les chemins hors github.com ont été rapprochés des dépôts candidats. Une référence concordante ne valide pas à elle seule une redirection de domaine ni le contenu du module distribué. Les 79 références GitHub du backend, les quatre modernc et les trois acquis couvrent ses 86 exigences. Les 82 références restantes concernent Helm. Les fiches de [sqlite](https://pkg.go.dev/modernc.org/sqlite@v1.64.0), [libc](https://pkg.go.dev/modernc.org/libc@v1.80.1), [mathutil](https://pkg.go.dev/modernc.org/mathutil@v1.7.1) et [memory](https://pkg.go.dev/modernc.org/memory) indiquent GitLab cznic. Pour memory, fiche projet consultée, tag GitLab non contrôlé. Reprise de [P1](../P1_GO/REPORT.md) et [P3](../P3_PROVENANCE.md) pour le remplacement Norma, PTY et VT10X. Aucun nouveau contrôle interne du SDK. Les sommes seules et le graphe candidat restent dans [l’inventaire Go P1](../P1_GO/GO_DEPENDENCIES.csv).

**Python.** Comparaison des chaînes SHA-256 intégrales des verrous et du worker avec les publications PyPI ou GitHub indiquées, sans télécharger les paquets. SHA_COMPLETS signifie que chaque valeur attendue a été retrouvée dans les métadonnées publiques, sans exiger que le registre ne propose aucune autre archive. 2 538 occurrences retrouvées sur 2 557, pour 83 des 84 lignes avec empreintes. Cela inclut les 99 valeurs de blastdns sur la publication Black Lantern Security et les acquis BBOT et Meteorjson. Les 19 restantes concernent exclusivement torch CPU, option JEPA. Les huit versions du [pip général](../../../ATROX/Dockerfile#L177-L185) sont sans empreinte imposée (FICHE). Les [deux avis précédents](../P2_EXTERNAL/REPORT.md) restent à prendre en compte.

**npm.** Lecture des clés packages hors racine. 874 URL HTTPS sur registry.npmjs.org avec chemin correspondant au nom installé et intégrité SHA-512 déclarée. Les six autres sont intégrées dans le paquet web oxide-wasm32-wasi. Les empreintes complètes restent dans les verrous [web](../../../ATROX/web/package-lock.json), [REA](../../../ATROX/sandbox/rea/package-lock.json) et [API](../../../ATROX/skills/api-recon/scripts/package-lock.json). Les métadonnées directes du registre npm étaient inaccessibles. Le tableau direct rapproche les tags des projets candidats des versions demandées. Il ne prouve ni le compte publiant sur npm ni l’identité des tarballs. Un seul marqueur hasInstallScript, Frida dans REA. La recette REA ignore les scripts du cycle npm ci. Les installations globales Playwright restent séparées.

**Images et outils.** Les 15 FROM externes des sept recettes ont un digest déclaré, dont dix sur les quatre recettes principales. Le frontend Dockerfile par tag, les 69 mentions APT/APK et les images optionnelles restent distincts. Aucune couche téléchargée. Comparaison des champs digest des actifs GitHub aux SHA des recettes pour les six distributions du panneau, les deux archives Frida et le JAR JADX optionnels. Les tags sqlmap et nuclei-templates ont été résolus jusqu’au commit attendu. Les 16 références d’actions CI ont été retrouvées par SHA dans les dépôts indiqués. Les workflows importés sont imbriqués dans ATROX. Les quatre révisions Git des listes optionnelles ont été retrouvées. Les sources de données incluses sont déclarées par le projet.

## Exceptions à traiter en priorité

1. **Panneau et worker.** Recouper les archives Node et Android, les bases et les paquets système obtenus. Vérifier les origines réellement choisies par les installations secondaires de BBOT et Chromium. Voir [diagramme](../../diagrams/02-installation.md). Contrôler les huit paquets pip non verrouillés au niveau des artefacts.
2. **npm.** Prioriser les six références directes sans tag confirmé : les trois paquets @types, babel-plugin-react-compiler, cmdk et radix-ui. Contrôler les publications et les empreintes des tarballs sur un accès au registre. L’absence de tag retrouvé ne démontre pas une substitution.
3. **JEPA seulement.** 19 empreintes torch 2.15.0+cpu concordent entre les deux verrous locaux. La comparaison indépendante à l’index PyTorch CPU reste ouverte. REGISTRE décrit la source du verrou uv, pas un second contrôle indépendant. L’URL des poids est fournie au moment de l’opération.

## Limites et entretien

Périmètre : dépendances déclarées des deux modules applicatifs et de test Go, trois verrous npm, verrous Python, recettes et principales entrées Compose, CI, Helm et scripts associés. Les fichiers acquis dynamiquement, dépôts système effectifs, caches, miroirs, plugins et sources introduites par la configuration utilisateur ne peuvent pas être énumérés intégralement ici. [Appels au démarrage](../../diagrams/04-demarrage.md) suivis séparément. Aucune compilation ou exécution.

Sur changement, comparer les lignes par manifeste, nom et version. Actualiser les seules références modifiées et les exceptions. Dans les verrous, distinguer la somme attendue du résultat sur les octets reçus. Un écart confirmé doit être enregistré avec le contexte dans R24 ou R34.
