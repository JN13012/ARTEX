# ATROX — Feuille de route de l’audit

**Décision en cours · A02 reste NON QUALIFIÉ.** P1 validée. [P2-A](A02_MALWARE/P2-A/REPORT.md) acceptée pour ses 253 examens ciblés. P2-B autorisée en statique. [Conditions par opération](findings.md#décision-de-passage-après-p2-a). Aucun malware confirmé à ce stade. Aucune autorisation de démarrer ARTEX sur le poste réel.

[Registre unique · 33 actions et 44 constats](findings.md) · [Rapport A02 P1](A02_MALWARE/P1/REPORT.md)

## Ordre des travaux

| Lot | État au 20 décembre 2026 | Objectif de sortie |
|---|---|---|
| A00 · Provenance | PASS · [P2](A00_PROVENANCE/P2/REPORT.md) | 2 187 fichiers identiques dans les quatre vues. Conserver la limite sur la méthode et la date de copie. |
| A01 · Exécution | Validé avec réserves · [P1](A01_EXECUTION_SURFACE/P1/REPORT.md) | 105 surfaces et 16 constats. Réserves suivies dans le registre. |
| A02 · Malware et binaires | **En cours · NON QUALIFIÉ** | Justifier la couverture, lever ou documenter les doutes puis soumettre le verdict au pilote. |
| A03 · Dépendances | À venir | Inventaire direct et transitif, SBOM, provenance, versions, alertes et exceptions. |
| A04 · Docker | À venir | Vérifier images, digests, couches, services, sondes, moteur et droits. Évaluer toute image alternative séparément avant substitution. |
| A05 · Code | À venir | Examiner authentification, autorisations, secrets, données et journaux. |
| A06 · Agent IA | À venir | Vérifier limites des outils, délégations, MCP, navigateur, compaction et séparation administrative. |
| A07 · Essais isolés | En attente des contrôles préalables | Observer le comportement d’origine en VM jetable. Consigner les scénarios non testés et les résultats de référence. |
| A08 · Durcissement | Après les essais | Corriger par priorité et par changement isolé. Conserver les preuves avant/après. |
| A09 · Validation | Après A08 | Contre-vérifier les critères, rejouer les essais, documenter régressions et réserves avant admission. |

## A02 — Plan de reprise proposé

Les 6 994 entrées inventoriées incluent **2 520 fichiers applicatifs**. Les trois niveaux maximaux sont exclusifs. Après P2-A, D2 seul couvre 1 977 fichiers, D3 seul 410 et D4 133. Tous ont reçu un contrôle automatisé. Les 543 fichiers D3 ou D4 (21,55 %) ont fait l’objet d’une lecture contextualisée au moins partielle. Aucun taux de lignes lues ne peut en être déduit.

| Passe | Périmètre initial | Preuve attendue |
|---|---|---|
| **P2-A** | 253 lignes du [registre P1](A02_MALWARE/P1/COVERAGE.csv) avec population `application` et triage `signal T ou GL à contextualiser` | [253 chemins](A02_MALWARE/P2-A/COVERAGE.csv) dont 231 contenant « test ». 208 D3 et 45 D4, avec [six constats supplémentaires](A02_MALWARE/P2-A/FINDINGS.md). Aucune exécution. |
| P2-B · autorisée, à lancer | 630 lignes `signal large` | Relier communications, accès administratifs et exports à leurs conditions réelles. Examiner en profondeur les effets à fort impact. |
| P2-C | 932 lignes `test ou simulation` et 415 lignes `inventaire` | Justifier les exclusions et les lectures nécessaires. Réexaminer toute classification ambiguë. |
| P3 | Contrôles complémentaires | Tracer outils, versions, règles, exclusions et résultats. P1 a utilisé Gitleaks en mode répertoire, sans historique. Sur 55 alertes P1, 41 usages documentés en P2-A, six provenances incertaines et huit alertes hors lot à reprendre hors ligne. Semgrep, YARA, ClamAV et Trivy indisponibles en P1. |
| P4 | Revue indépendante | Rapprocher preuves et conclusions, réexaminer les points sensibles et les limites. Soumettre le verdict au pilote avant A03. |

**Règle de comptage.** P1 comptait 2 230 D2 seuls. Après les 253 apports P2-A, 630 + 932 + 415 = 1 977 D2 seuls. Les 45 sources complémentaires restent au niveau P1. Conserver les groupes P1 et dédupliquer les chemins déjà approfondis. Les 55 alertes Gitleaks ne sont pas un groupe de fichiers supplémentaire. Distinguer une lecture ciblée d’une lecture intégrale. Conserver chaque passe sous un nouveau répertoire avec rapport, couverture, écarts et empreintes.

## Conditions d’essai et de clôture

1. **Maintenant** — Inspection statique en profil isolé. Préserver les pièces P1. Aucun lancement, installation de dépendances du projet ou changement du code pendant P2.
2. **Avant A07** — Examiner les prérequis P0 du registre. Utiliser une VM jetable, un moteur et un stockage dédiés, une base neuve documentée, des secrets fictifs et une session navigateur séparée. Limiter les communications aux ressources d’essai. Différer tout scénario non isolable.
3. **Après A07** — Corriger en A08 puis vérifier en A09. Si une option reste désactivée, documenter cette limite. L’absence d’activation ne prouve pas sa sécurité.
