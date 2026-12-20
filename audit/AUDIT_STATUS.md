# ATROX · Reprise du pilotage

**Point de reprise du 20 décembre 2026** · [Base avant consolidation](https://github.com/JN13012/ATROX/tree/f72d8e5eff3ba2c994bc08342084da3a8604edb1) · branche de travail initiale `feat/norma-faithful-baseline`. Les rapports conservent leurs révisions propres. Vérifier tout écart de code avant de réutiliser un verdict.

**Décision sur 81d8b125** — P1 Go retenue comme inventaire statique. [P2 externe](A03_DEPENDENCIES/P2_EXTERNAL/REPORT.md) documente les installations secondaires et les appels conditionnels. [Tri de provenance](A03_DEPENDENCIES/P3_PROVENANCE.md) : BBOT et Meteorjson écartés de la revue interne. Revue documentaire de provenance standard terminée avec réserves. R34 et S04 ouverts. FV1-Go et FV2 en attente. Aucun lancement WSL.

<a id="decision-wsl"></a>

## Décision WSL · 20 décembre 2026

**Revue statique de provenance standard terminée avec réserves. Audit global ouvert.** Arbre Git ATROX identique sur 81d8b125 et f0778e0e (7355eaaff01d1e31f79383cf7a91441fdcb0db61). Aucun indice confirmé de porte dérobée dans les chemins examinés. Les octets installés et le comportement effectif restent à vérifier.

**Avis pour un essai sur ses propres applications.** WSL envisageable avec un moteur dédié et des données jetables. Différer sur le WSL principal en l’état. La session d’audit reçoit Wsl/E_ACCESSDENIED. Le client Windows sélectionne desktop-linux, mais le canal Docker Desktop est inaccessible. Inventaire des volumes, des conteneurs et moteur actif dans Ubuntu inconnus. Aucun lancement.

1. Séparer la construction du démarrage. Employer une copie propre sans secrets, un moteur sans accès aux ressources personnelles et des images construites à partir de la révision examinée. Les deux modes d’install.sh lancent le serveur.
2. Pour l’ouverture, partir d’une base et de volumes vierges, identifiants uniques, écoute locale, sandbox required, sans exports ni MCP ajoutés. Contrôler montages, sorties et absence de reprise avant de soumettre une tâche.
3. Pour un essai, limiter les destinations à la copie de test et aux services indispensables. Employer des données fictives et un compte restreint. Si le moteur reste partagé ou les dossiers personnels accessibles, préférer une VM dédiée. [Cas REA](diagrams/03-docker.md) et [suite](roadmap.md).

- Docker : le [runner](../ATROX/docker-compose.yml#L181) a accès au moteur. R25 et [F030](A02_MALWARE/P2-B/FINDINGS.md) excluent un moteur partagé. Vérifier le socket réellement monté, les ressources existantes et l’état initial. Les ports 8787 et 8788 sont locaux par défaut. Le modèle de mot de passe réutilisable relève de R02/R24.
- Local : [install.sh](../ATROX/install.sh#L343-L410) remplace config.json avant la compilation. Le workspace parent ne sélectionne pas ARTEX. Le lancement peut nécessiter des privilèges et l’autotest intervient après des effets sur le poste. Conserver l’isolation active.
- Pour réexaminer cet avis : établir la séparation du poste et des données, l’absence de secrets hérités et de tâches persistées, la provenance des entrées atypiques et le confinement des essais. Un moteur dédié concerne la voie Docker. Voir [matrice par scénario](A02_MALWARE/P2-B/READINESS.md).
- Réutiliser M1, Norma et les quatre dépendances déjà étudiées. Réouvrir seulement sur changement de source, de version, d’usage ou preuve nouvelle. Conserver les réserves existantes.

[Provenance ARTEX · P4](A03_DEPENDENCIES/P4_SOURCES/README.md) — cinq inventaires, deux registres de contrôle et [71 chemins npm](A03_DEPENDENCIES/P4_SOURCES/NPM_ORIGINS.csv). Node et huit digests Docker recoupés, [35 empreintes npm sans seconde source](A03_DEPENDENCIES/P4_SOURCES/NPM_REVIEW.csv), provenance Recharts expliquée. Réexaminer uniquement les exceptions et changements. Les tags retrouvés ne certifient pas les artefacts distribués.

[R27 · CI/CD](diagrams/05-ci-cd.md) — revue statique effectuée. Aucun workflow à la racine sur les deux révisions. Activation à réexaminer séparément.

## Mémoire du chantier

| Travail | Acquis réutilisable | Limite |
|---|---|---|
| [M1 statique](../docs/audits/M1_TERMINAL_DEPENDENCIES.md) et [essais WSL2](../docs/audits/M1_TERMINAL_DYNAMIC_QUALIFICATION.md) | PTY et VT10X déjà examinés, suites nominales exécutées | Vérifier le cycle de vie PTY avant admission. VT10X reste suspendu sur flux non fiables. |
| [Norma initial](../docs/audits/SDK_NORMA_V0_4_14_BASELINE.md) | 36 fichiers dont 33 sous llm, comparaison et essais ciblés | Le SDK a été étendu depuis. Voir A02 pour la couverture et [A03](A03_DEPENDENCIES/P1_GO/REPORT.md) pour les six sommes concordantes, distinctes de la validation des archives distribuées. |
| [A00](A00_PROVENANCE/P2/REPORT.md) et [A01](A01_EXECUTION_SURFACE/P1/REPORT.md) | Import conforme, 105 surfaces recensées | Réserves A01 maintenues. L’installateur est déjà étudié dans A01-F05 et C03–C05. |
| [A02 P2-B / S01](A02_MALWARE/P2-B/REPORT.md) | 1 110 sur 2 520 fichiers applicatifs à D3 ou plus, lectures souvent ciblées | A02 non qualifié. Les 1 410 D2 et les alertes restantes relèvent de R23. |
| [A03 P1](A03_DEPENDENCIES/P1_GO/REPORT.md) | Analyse statique des contextes Go | Graphe effectif et archives restant à confirmer. P2 a examiné les manifestes npm et Python. Artefacts et A04 ouverts. |

## Règles de reprise

1. Lire la [feuille de route](roadmap.md) pour les phases et le [registre](findings.md) pour les priorités, statuts et décisions. Les 66 constats d’A01 à A03 alimentent 35 actions. Les références M1 gardent leurs identifiants historiques.
2. Pour chaque décision, identifier l’opération, le milieu, la révision, le déclencheur, les droits et l’effet. Distinguer risque observé, hypothèse et preuve manquante. Une contrainte de lancement ne bloque la compilation que si le chemin correspondant est démontré.
3. Pour R34, partir du contexte A de la [matrice Go](A03_DEPENDENCIES/P1_GO/GO_BUILD_CONTEXTS.csv). Distinguer le problème du workspace, les versions sélectionnées, les archives et les outils susceptibles d’être lancés. Reprendre les preuves sur les 46 fichiers incorporés. Préciser ce qui reste impossible à conclure statiquement et les conditions du prochain contrôle. Faire trancher séparément les conditions d’isolation du WSL et des essais A07.
4. Reporter le raccordement du SDK interne après FV1 et FV2. Conserver les sources et les rapports gelés. Reporter le durcissement à A08. Toute évolution des conditions d’essai doit être consignée dans le registre.
5. À chaque clôture, mettre à jour ensemble les décisions du registre, la phase de la feuille de route, les [schémas concernés](diagrams/README.md) et la prochaine décision ici. Contrôler les liens, les conflits Git, les identifiants et le diff avant publication.

## Message historique de passation avant P2

> Reprends le pilotage ATROX à partir de ce document. Confirme la branche, le HEAD et les écarts depuis les références des rapports. Lis les décisions en vigueur et les preuves liées à R34. Rends un avis motivé sur A03 P1, puis propose le périmètre minimal restant pour FV1-Go et les critères de sortie. Distingue les dépendances déclarées, celles sélectionnées et les comportements réellement déclenchables. Signale les divergences au lieu de recommencer les audits validés. Pour cette reprise, reste en lecture seule, sans installation, téléchargement de dépendances, compilation, test, lancement ni changement de configuration.
