# ATROX — Registre priorisé

**R23 — A02 reste ouvert.** [P2-A](A02_MALWARE/P2-A/REPORT.md) soumise au pilote. P2-B attend sa validation. [Plan de travail](roadmap.md) · [Index des preuves et décisions](findings_for_review.md)

Ce registre est la source unique des priorités et des états. Il reprend R01–R23 et ajoute R24–R33 pour couvrir les sujets restés sans suivi dédié. Les références A01 et A02 renvoient aux rapports d’origine. Une même preuve peut concerner plusieurs contrôles.

**Comment lire les priorités.** Dans chaque groupe, suivre l’ordre des lignes. P0 désigne une condition de qualification ou de confinement. P1 à P3 ordonnent le traitement selon l’exposition prévue sur une installation locale neuve. Ces priorités proposées sont distinctes de la criticité technique des rapports. Toute option P2 utilisée pendant A07 exige son contrôle avant l’essai. Si sa désactivation ou son isolement est incertain, remonter ce point en P0 pour cet essai.

Les échéances indiquent quand instruire le sujet. Conserver le code initial pendant A07. Regrouper les correctifs en A08 puis vérifier en A09. Un critère de sortie décrit le résultat attendu, sans présumer qu’il est déjà satisfait.

## P0 — Avant les essais concernés

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R23** | Couverture insuffisante | En cours | P2-B/C après validation, P3 et P4 | [P1](A02_MALWARE/P1/COVERAGE.csv) · [P2-A](A02_MALWARE/P2-A/COVERAGE.csv) | 253 candidats traités, cumul 543/2 520 à D3 ou plus (21,55 %). Instruire les 1 977 D2, les six alertes incertaines et les huit hors lot. Documenter les limites antivirus et statuer sur les risques restants. |
| **R20** | Poste et anciens lanceurs | À vérifier | Dès maintenant | A01-F01 · A02-F015 | Utiliser un profil isolé. Écarter la venv et les chemins Argos hérités, vérifier les extensions et MCP effectifs du poste sans les activer ni supprimer de fichiers. |
| **R24** | Installateur, hooks et build | À vérifier | A03–A04 | A01-F05 · A01-F06 · A01-F03 | Inventorier scripts, hooks, téléchargements et versions. Séparer le provisionnement privilégié. Prévoir un environnement de build jetable sans secrets ni accès au moteur réel. |
| **R25** | Runner et accès à l’hôte | À vérifier | A04 | A01-F08 · A02-F026 | Cartographier socket du moteur, montages et privilèges. Démontrer que les essais restent confinés au moteur et au stockage jetables. |
| **R04** | Base neuve et reprise | À vérifier | Avant A07 | A01-F15 | Identifier contexte, projet, volume pgdata et éventuelle base externe. Prouver la création d’un stockage dédié neuf. Tester séparément la reprise avec données synthétiques, sans effacer l’existant. |
| **R31** | Bases et comptes employés par les tests | À vérifier | Avant A07 | A02-F023 | Réserver une instance sans données préexistantes, isoler les droits de maintenance, exclure tout repli sur la configuration du poste et contrôler règles, comptes et événements après interruption. |
| **R32** | Effets des bancs sur le poste, le réseau et les journaux | À vérifier | Avant A07 | A02-F024 · A02-F025 · A02-F026 · A02-F028 | Séparer les essais privilégiés, imposer un checkout et des espaces PID et réseau jetables, DNS sans relais et services témoins. Exclure les données réelles des sorties et vérifier les ressources résiduelles. |
| **R33** | Trajet de reprise WebFetch | À vérifier | A06 puis avant essai concerné | A02-F027 | Identifier les routes à capture obligatoire. Avec témoins isolés, vérifier les décisions après panne de proxy et changement de politique. Aucun transfert sans autorisation du trajet et aucune perte de trace silencieuse. |
| **R06** | Exposition du panneau | À vérifier | A04 puis A07 | A01-F08 | Vérifier publications 8787/8788, redirections et accès depuis chaque réseau. Seuls les clients prévus doivent atteindre le panneau. |
| **R02** | Droits de maintenance et compte admin | À vérifier | A05–A07 | A01-F07 · A01-F08 | Séparer tâche, runner et panneau. Vérifier que la tâche ne détient ni droits PostgreSQL de maintenance, ni secret admin, ni contrôle du moteur. Contrôler la révocation après reset et redémarrage sur compte fictif. |
| **R03** | Séparation mission et administration | À vérifier | A06–A07 | A01-F02 · A02-F002 · A02-F013 | Séparer les navigateurs et les sessions. Vérifier qu’un contenu externe ne peut ni autoriser une opération admin ni faire agir une tâche sous l’identité de l’opérateur. |

## P1 — À traiter en premier lors du durcissement

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R10** | Jeton du runner dans la sonde | Défaut à traiter | A04/A07 | A02-F004 · A01-F08 | Vérifier les variantes Compose. Aucun jeton dans les arguments observables, sonde toujours authentifiée et commandes de tâches protégées. |
| **R16** | Secret initial et clé de signature | À vérifier | A04/A05/A07 | A02-F010 · A02-F011 | Limiter la remise du secret et prouver son invalidation. Exclure la clé durable du panneau du banc et des journaux partagés. |
| **R19** | Environnement des processus enfants | À vérifier | A06/A07 | A02-F014 | Pour chaque lanceur SDK et ARTEX, vérifier les variables transmises aux tâches, shells et MCP. Seules les données nécessaires doivent être accessibles. |
| **R18** | Skills après compaction | À vérifier | A06/A07 | A02-F013 | Vérifier droits et version de la skill après reprise. Une consigne révoquée reste exclue et le texte réinjecté ne confère aucune permission. |
| **R14** | Historique, corps LLM et archives | À vérifier | A05/A07 | A02-F008 · A02-F020 | Distinguer transcriptions, compteurs, corps bruts et archives. Vérifier rétention, droits, export explicite et effacement sur chaque support, y compris S3 si activé. |
| **R15** | Fournisseur et télémétrie | À vérifier | A05/A07 | A02-F009 · A02-F018 | Vérifier séparément le choix du modèle, les replis et le collecteur de traces. Prouver les destinations et contenus autorisés avec des marqueurs fictifs. |
| **R09** | Réponse brute du test LLM | Défaut à traiter | A05/A07 | A02-F003 | Tester un fournisseur factice. Aucun marqueur confidentiel dans la console, le flux, les journaux ou la base après le test. |
| **R01** | Interprétation shell du .env | Défaut à traiter | A05/A07 | A01-F07 | Limiter la lecture aux paramètres nécessaires. Vérifier en A09 que les valeurs restent des données ou sont refusées, y compris avant annulation du reset. |
| **R21** | Sauvegardes PostgreSQL et données | Défaut à traiter | A05/A07 | A02-F021 · A01-F07 | Tester permissions privées, confidentialité, rotation et restauration du dump et de l’archive optionnelle sur stockage jetable, indépendamment de R01. |
| **R05** | Découverte MCP et révocation | À vérifier | A06/A07 | A01-F13 | Vérifier les entrées réelles et profils runner. Aucune découverte des entrées désactivées. Réexaminer les changements de commande, adresse, droits ou secrets. |
| **R26** | SDK autonome et terminaux | À vérifier | A03/A05 | A01-F04 · A01-F14 · A02-F019 | Séparer versions Go, caches et dépendances. Vérifier la résolution de ripgrep sans installation implicite et maintenir la réserve M1 sur VT10X face aux flux non fiables. |

## P2 — Avant activation de la fonction concernée

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R07** | Clé ScopeSentry | Défaut à traiter | A05/A07 | A02-F001 · A01-F13 | Avec clé fictive, exclure toute réutilisation après changement de destination. Vérifier que la désactivation bloque aussi liste et synchronisation. |
| **R08** | Extension et onglet capturé | À vérifier | A06/A07 | A02-F002 · A01-F02 | Isoler le profil, exclure les origines étrangères, interdire le transfert d’une file vers une autre destination et vérifier la suppression du jeton. |
| **R11** | Cookies de session des scripts | Défaut à traiter | A06/A07 | A02-F005 | Vérifier identité TLS et origine à chaque transfert. Utiliser uniquement des cookies fictifs, sans secret dans les arguments ni les scripts. |
| **R22** | Réseau privilégié et journaux DNS | À vérifier | A04/A07 | A02-F022 · A01-F08 | Vérifier les règles résiduelles après arrêt et erreur, le filtrage réel et la rétention DNS. Ne pas activer sur le poste réel. |
| **R12** | Commandes et approbations Telegram | À vérifier | A06/A07 | A02-F006 · A01-F15 | Contrôler la révocation des utilisateurs et conversations, la séparation des tâches et l’indépendance des approbations. |
| **R13** | Notifications SMTP | Défaut à traiter | A05/A07 | A02-F007 | Avec un relais factice sans TLS, vérifier le refus de tout envoi sensible, y compris sur le chemin de test. |
| **R17** | Relecture distante des rapports | À vérifier | A06/A07 | A02-F012 | Vérifier l’expurgation du message complet et le refus de transfert vers un évaluateur non approuvé. |
| **R27** | CI, bot et publication | À vérifier | Avant activation | A01-F09 · A01-F10 · A01-F11 | Maintenir les workflows importés inactifs. Vérifier séparément permissions des PR, données du bot, destinations, tags, artefacts et droits de publication. |
| **R28** | Mises à jour et contrôle de version | À vérifier | A03/A07 | A01-F12 · A02-F017 | Distinguer requête facultative de version et mise à jour. Vérifier le consentement et la provenance de toute nouvelle révision avant admission. |

## P3 — Non-régression et documentation

| ID | Sujet | État | Revue | Preuves | Critère de sortie |
|---|---|---|---|---|---|
| **R29** | Contenus encodés documentés | À suivre | A02/A09 | A02-F016 | Conserver la provenance et les conditions d’activation du test et de la session optionnelle. Réexaminer tout changement de contenu ou de déclencheur. |
| **R30** | README historique | À suivre | A08/A09 | A01-F16 | Aligner la documentation sur le SDK racine, la copie ARTEX et les limites de qualification sans altérer les sources importées. |

## Historique des décisions

| Date | Périmètre | Décision | Référence |
|---|---|---|---|
| 2026-12-20 | R01–R06 | Reprise du registre initial, contrôles et hypothèses conservés. | `6d520ee` |
| 2026-12-20 | R07–R23 | Intégration du suivi A02 P1. Aucune correction engagée. | `4829ad0` |
| 2026-12-20 | R01–R30 | Classement initial et rattachement des 38 constats. Aucun risque accepté, aucune clôture technique. | [État avant réorganisation](https://github.com/JN13012/ATROX/tree/4829ad089c1ae0cc57b631f3378cf500be5065c9/audit) |
| 2026-12-20 | R23, R25, R31–R33 | Sur `ffefc12`, [P2-A](A02_MALWARE/P2-A/FINDINGS.md) documente les effets des bancs et la reprise WebFetch. R23 reste ouvert. Aucune admission ni correction. | [Différentiel](A02_MALWARE/P2-A/DIFFERENTIAL.csv) |

Pour chaque changement, mettre à jour la ligne du point et ajouter une décision datée avec ID, révision, preuve expurgée et motif. Distinguer « corrigé » de « revalidé ». Une acceptation de risque exige une décision du pilote et une date de réexamen.
