# ATROX — Feuille de route de l’audit

[Reprise du pilotage](AUDIT_STATUS.md) · [Diagrammes](diagrams/README.md)

### Bilan du 20 décembre 2026

La revue des origines déclarées du scénario standard est terminée avec réserves selon le critère du pilote. Ne pas reprendre les sources reconnues sans changement ou anomalie. Les preuves historiques ci-dessous conservent leur périmètre.

| Étape restante | Critère de sortie |
|---|---|
| S04 · Poste | Confirmer moteur dédié, ressources accessibles, ports locaux et état vierge. |
| Construction isolée | Comparer entrées réellement résolues et images au registre. Élucider toute nouvelle origine. |
| Ouverture puis essai | Observer processus, écritures et sorties sans tâche puis sur application de test. Vérifier les deux avis Python selon les usages et l’arrêt des services. |
| [R27 · CI/CD](diagrams/05-ci-cd.md) | Revue statique faite. Vérifier droits, flux du bot, contrôles des tags et registres uniquement avant activation. |
| Options | REA et Ghidra à qualifier uniquement si retenus. |

**Décision en cours · A02 reste NON QUALIFIÉ.** P1 validée et [P2-A](A02_MALWARE/P2-A/REPORT.md) acceptée pour sa couverture ciblée. [P2-B intégrant S01](A02_MALWARE/P2-B/REPORT.md) réalisée. [A03 P1 / S02-A](A03_DEPENDENCIES/P1_GO/REPORT.md) retenue comme inventaire statique. [FV1-Go proposé en attente](A03_DEPENDENCIES/P1_GO/GO_READINESS.md), aucune compilation autorisée. [Aucune exécution autorisée](A02_MALWARE/P2-B/READINESS.md). Aucun malware confirmé à ce stade.

[Registre unique · 35 actions et 66 constats](findings.md) · [Rapport A02 P1](A02_MALWARE/P1/REPORT.md)

[Verdict WSL et conditions de réexamen](AUDIT_STATUS.md#decision-wsl) · Ne pas répéter les contrôles M1, Norma et ses quatre dépendances à périmètre inchangé. Prochaine preuve utile pour le poste : séparation effective des accès, du moteur éventuel et de l’état persistant.

## Ordre des travaux

| Lot | État au 20 décembre 2026 | Objectif de sortie |
|---|---|---|
| A00 · Provenance | PASS · [P2](A00_PROVENANCE/P2/REPORT.md) | 2 187 fichiers identiques dans les quatre vues. Conserver la limite sur la méthode et la date de copie. |
| A01 · Exécution | Validé avec réserves · [P1](A01_EXECUTION_SURFACE/P1/REPORT.md) | 105 surfaces et 16 constats. Réserves suivies dans le registre. |
| A02 · Malware et binaires | **En cours · NON QUALIFIÉ** | Justifier la couverture, lever ou documenter les doutes puis soumettre le verdict au pilote. |
| A03 · Dépendances | En cours · P1 Go statique examinée, P2 externe ciblée | [Inventaire](A03_DEPENDENCIES/P1_GO/GO_DEPENDENCIES.csv) et [contextes](A03_DEPENDENCIES/P1_GO/GO_BUILD_CONTEXTS.csv). Compléter provenance, résolution, SBOM, avis et exceptions. Autres écosystèmes en attente. |
| A04 · Docker | À venir | Vérifier images, digests, couches, services, sondes, moteur et droits. Évaluer toute image alternative séparément avant substitution. |
| A05 · Code | À venir | Examiner authentification, autorisations, secrets, données et journaux. |
| A06 · Agent IA | À venir | Vérifier limites des outils, délégations, MCP, navigateur, compaction et séparation administrative. |
| A07 · Essais isolés | En attente des contrôles préalables | Observer le comportement d’origine en VM jetable. Consigner les scénarios non testés et les résultats de référence. |
| A08 · Durcissement | Après les essais | Corriger par priorité et par changement isolé. Conserver les preuves avant/après. |
| A09 · Validation | Après A08 | Contre-vérifier les critères, rejouer les essais, documenter régressions et réserves avant admission. |

## Vue accélérée des lots existants

Ces étapes ordonnent la préparation du premier essai. Elles ne ferment aucun lot et ne donnent aucune autorisation d’exécution. Le pilote statue séparément sur la suite statique et les éventuels essais.

| Étape | Lot et état | Condition de passage |
|---|---|---|
| S01 · Chaînes d’exécution | A02 P2-B · statique terminée | [56 chaînes](A02_MALWARE/P2-B/EXECUTION_CHAINS.csv), [expositions et risques différés](A02_MALWARE/P2-B/FINDINGS.md). Maintenir les investigations différées. |
| S02-A · Go | A03 P1 · inventaire retenu | [13 constats](A03_DEPENDENCIES/P1_GO/FINDINGS.md). R34 avant FV1-Go, R35 avant usages concernés. Résolution isolée à autoriser séparément. |
| S02 · Solde | A03 · en attente | Graphes effectifs, binaires et autres dépendances. Verrou web examiné en P2, archives non examinées. |
| S03 · Docker | A04 · non engagé | Qualifier les entrées de construction, images et variantes retenues, les montages, droits du moteur et réseaux. |
| S04 · VM | Préparation A07 · en attente | Vérifier hors du projet la séparation du poste, des profils, des réseaux, du moteur et des volumes. Prévoir retour à un état vierge et observation indépendante. |
| S05 · Compilation contrôlée | A07 · non autorisée | Autorisation sur entrées qualifiées, sortie neuve et vérification des artefacts. Séparer backend, frontend et images. Aucun démarrage. |
| S06 · Premier démarrage contrôlé | A07 · non autorisé | Autorisation distincte, état vierge démontré, secrets jetables, aucun travail actif, contrôle des effets et de l’arrêt. |

Les contrôles A05 et A06 pertinents restent préalables aux scénarios exposés. Tests, reprise sur données synthétiques et usage opérationnel sont des décisions distinctes. Les modifications de fond restent en A08 puis A09. ScopeSentry reste une intégration facultative désactivée sur base vierge, suivie par R05/R07, sans copie interne.

## A02 — Plan de reprise

Les 6 994 entrées inventoriées incluent **2 520 fichiers applicatifs**. Les trois niveaux maximaux sont exclusifs. Après P2-B, D2 seul couvre 1 410 fichiers, D3 seul 969 et D4 141. Les 1 110 fichiers à D3 ou D4 (44,05 %) incluent des lectures partielles ou structurelles ciblées sur le rôle du fichier. Aucun taux de lignes lues ne peut en être déduit.

| Passe | Périmètre initial | Preuve attendue |
|---|---|---|
| **P2-A** | 253 lignes du [registre P1](A02_MALWARE/P1/COVERAGE.csv) avec population `application` et triage `signal T ou GL à contextualiser` | [253 chemins](A02_MALWARE/P2-A/COVERAGE.csv) dont 231 contenant « test ». 208 D3 et 45 D4, avec [six constats supplémentaires](A02_MALWARE/P2-A/FINDINGS.md). Aucune exécution. |
| P2-B · réalisée | 630 lignes `signal large` | [Triage individuel](A02_MALWARE/P2-B/COVERAGE.csv), 559 D3, 8 D4, 63 D2 à reprendre. Maintenir les approfondissements métier sur communications, administration et exports. |
| P2-C | 932 lignes `test ou simulation`, 415 lignes `inventaire` et 63 D2 de P2-B | Justifier les exclusions et les lectures nécessaires. Réexaminer toute classification ambiguë. |
| P3 | Contrôles complémentaires | Tracer outils, versions, règles, exclusions et résultats. P1 a utilisé Gitleaks en mode répertoire, sans historique. Sur 55 alertes P1, 41 usages documentés en P2-A, six provenances incertaines et huit alertes hors lot à reprendre hors ligne. Semgrep, YARA, ClamAV et Trivy indisponibles en P1. |
| P4 | Revue indépendante | Rapprocher preuves et conclusions, réexaminer les points sensibles et les limites. Soumettre le verdict A02 au pilote. S02-A et la revue externe P2 restent des passes statiques. |

**Règle de comptage.** P1 comptait 2 230 D2 seuls. Après les 253 apports P2-A, 630 + 932 + 415 = 1 977 D2 seuls. Après P2-B, 1 977 − 567 = 1 410 D2 seuls. Les 45 sources complémentaires de P2-A n’ajoutent aucun crédit indépendant. Conserver les groupes P1 et dédupliquer les chemins déjà approfondis. Les 55 alertes Gitleaks ne sont pas un groupe de fichiers supplémentaire. Distinguer une lecture ciblée d’une lecture intégrale. Conserver chaque passe sous un nouveau répertoire avec rapport, couverture, écarts et empreintes.

## Conditions d’essai et de clôture

1. **Maintenant** — Inspection statique en profil isolé. Préserver les pièces P1. Aucun lancement, installation de dépendances du projet ou changement du code pendant P2. S02-A retenue comme inventaire. Solde S02 et S03 à S06 en attente. Conserver intégralement ARTEX. Aucun raccordement du SDK interne, de PTY ou de VT10X avant FV1 et FV2.
2. **Avant A07** — Examiner les prérequis P0 du registre. Utiliser une VM jetable, un moteur et un stockage dédiés, une base neuve documentée, des secrets fictifs et une session navigateur séparée. Limiter les communications aux ressources d’essai. Différer tout scénario non isolable.
3. **Après A07** — Corriger en A08 puis vérifier en A09. Si une option reste désactivée, documenter cette limite. L’absence d’activation ne prouve pas sa sécurité.


+ Scope sentry, question en suspend

<a id="suite-externe"></a>

## Suite de l’audit des appels externes

[Inventaires P4 et exceptions](A03_DEPENDENCIES/P4_SOURCES/README.md) · [Contrôles](A03_DEPENDENCIES/P4_SOURCES/CHECKS.csv) complétés. [71 chemins npm retracés](A03_DEPENDENCIES/P4_SOURCES/NPM_ORIGINS.csv). Arrêt au projet reconnu. Recharts expliqué. Réserver la comparaison des artefacts REA et Ghidra à l’activation de ces options. Ne pas répéter les contrôles d’identité acquis.

**Priorité révisée** — [Tri de provenance](A03_DEPENDENCIES/P3_PROVENANCE.md). Pour les sources reconnues, contrôler éditeur, version et empreinte disponible. Réserver l’audit interne aux écarts, forks ou origines douteuses. Les contrôles d’environnement demeurent distincts.

[Résultats au 20 décembre 2026](A03_DEPENDENCIES/P2_EXTERNAL/REPORT.md) · base 81d8b125. Conserver les rapports précédents.

| Ordre | Travail effectué | Critère restant |
|---|---|---|
| 1 · R24 | BBOT amont, Python et Playwright étudiés sur les chemins cités | Rechercher les origines secondaires inattendues. Examiner leurs scripts si une anomalie subsiste. Qualifier les deux avis avant exposition. |
| 2 · R24/R34/A04 | Verrous web et Go, recettes et images déclarées contrôlés | Après autorisation d’acquisition isolée, comparer les graphes résolus, couches, binaires et dépendances de construction aux sources approuvées. Refuser les écarts inexpliqués. |
| 3 · R04/R14/R15/R25 | Déclencheurs de démarrage revus | Après S04 et autorisations distinctes, observer hors du système testé les processus, écritures, DNS et destinations sur base vierge, puis synthétique. Vérifier les données transmises et l’arrêt. |

R23 reste ouvert en parallèle. Toute émission inexpliquée ou modification hors périmètre suspend l’essai. Conserver les preuves expurgées et statuer séparément sur le WSL habituel.
