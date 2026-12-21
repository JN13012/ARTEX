# ARTEX · Reprise du pilotage

**Point de reprise du 20 décembre 2026** · [Base avant consolidation](https://github.com/JN13012/ATROX/tree/f72d8e5eff3ba2c994bc08342084da3a8604edb1) · branche de travail initiale `feat/norma-faithful-baseline`. Les rapports conservent leurs révisions propres. Vérifier tout écart de code avant de réutiliser un verdict.

**Prochaine décision du pilote** — examiner [A03 P1 / S02-A](A03_DEPENDENCIES/P1_GO/GO_READINESS.md) et délimiter le complément Go sur R34. FV1-Go en attente pour la compilation du seul backend dans le WSL habituel. FV2 en attente pour le lancement. Aucun feu vert implicite pour les tests, les images ou l’usage opérationnel.

## Mémoire du chantier

| Travail | Acquis réutilisable | Limite |
|---|---|---|
| [M1 statique](../docs/audits/M1_TERMINAL_DEPENDENCIES.md) et [essais WSL2](../docs/audits/M1_TERMINAL_DYNAMIC_QUALIFICATION.md) | PTY et VT10X déjà examinés, suites nominales exécutées | Vérifier le cycle de vie PTY avant admission. VT10X reste suspendu sur flux non fiables. |
| [Norma initial](../docs/audits/SDK_NORMA_V0_4_14_BASELINE.md) | 36 fichiers dont 33 sous llm, comparaison et essais ciblés | Le SDK a été étendu depuis. Voir A02 pour la couverture et [A03](A03_DEPENDENCIES/P1_GO/REPORT.md) pour les six sommes concordantes, distinctes de la validation des archives distribuées. |
| [A00](A00_PROVENANCE/P2/REPORT.md) et [A01](A01_EXECUTION_SURFACE/P1/REPORT.md) | Import conforme, 105 surfaces recensées | Réserves A01 maintenues. L’installateur est déjà étudié dans A01-F05 et C03–C05. |
| [A02 P2-B / S01](A02_MALWARE/P2-B/REPORT.md) | 1 110 sur 2 520 fichiers applicatifs à D3 ou plus, lectures souvent ciblées | A02 non qualifié. Les 1 410 D2 et les alertes restantes relèvent de R23. |
| [A03 P1](A03_DEPENDENCIES/P1_GO/REPORT.md) | Analyse statique des contextes Go | Graphe effectif et archives restant à confirmer. npm, Python et A04 restent ouverts. |

## Règles de reprise

1. Lire la [feuille de route](roadmap.md) pour les phases et le [registre](findings.md) pour les priorités, statuts et décisions. Les 63 constats d’A01 à A03 alimentent 35 actions. Les références M1 gardent leurs identifiants historiques.
2. Pour chaque décision, identifier l’opération, le milieu, la révision, le déclencheur, les droits et l’effet. Distinguer risque observé, hypothèse et preuve manquante. Une contrainte de lancement ne bloque la compilation que si le chemin correspondant est démontré.
3. Pour R34, partir du contexte A de la [matrice Go](A03_DEPENDENCIES/P1_GO/GO_BUILD_CONTEXTS.csv). Distinguer le problème du workspace, les versions sélectionnées, les archives et les outils susceptibles d’être lancés. Reprendre les preuves sur les 46 fichiers incorporés. Préciser ce qui reste impossible à conclure statiquement et les conditions du prochain contrôle. Faire trancher séparément les conditions d’isolation du WSL et des essais A07.
4. Reporter le raccordement du SDK interne après FV1 et FV2. Conserver les sources et les rapports gelés. Reporter le durcissement à A08. Toute évolution des conditions d’essai doit être consignée dans le registre.
5. À chaque clôture, mettre à jour ensemble les décisions du registre, la phase de la feuille de route, les [schémas concernés](diagrams/README.md) et la prochaine décision ici. Contrôler les liens, les conflits Git, les identifiants et le diff avant publication.

## Message à transmettre au nouveau pilote

> Reprends le pilotage ARTEX à partir de ce document. Confirme la branche, le HEAD et les écarts depuis les références des rapports. Lis les décisions en vigueur et les preuves liées à R34. Rends un avis motivé sur A03 P1, puis propose le périmètre minimal restant pour FV1-Go et les critères de sortie. Distingue les dépendances déclarées, celles sélectionnées et les comportements réellement déclenchables. Signale les divergences au lieu de recommencer les audits validés. Pour cette reprise, reste en lecture seule, sans installation, téléchargement de dépendances, compilation, test, lancement ni changement de configuration.
