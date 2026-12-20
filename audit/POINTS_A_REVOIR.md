# ATROX — Points à revoir

Le fichier central à ce nom était absent au début d’A02 P1. Les entrées antérieures restent à intégrer. Le [registre initial R01–R06](findings_for_review.md) est conservé intégralement et reste applicable, ainsi que les [16 constats A01](A01_EXECUTION_SURFACE/P1/FINDINGS.md). Les lignes suivantes renvoient à ces sujets sans les recréer.

## A02 P1 — 20 décembre 2026

Tous les points sont ouverts à la validation du pilote sur `0b0a4e80573f454c6245f9467544b0d5db359847`. Les identifiants Fxxx ci-dessous désignent les [constats A02-Fxxx](A02_MALWARE/P1/FINDINGS.md). Aucune correction engagée. Les critères décrivent la clôture attendue après décision du pilote. Les changements éventuels relèvent d’A08 et leur revalidation d’A09.

| ID | Preuve et relation | Vérification prévue et critère de clôture |
|---|---|---|
| R07 | F001, complément R05 et A01-F13 | A05–A07. Une source désactivée ne communique plus, y compris via la synchronisation. Une autre destination ne reçoit jamais la clé précédente. |
| R08 | F002, complément R03 et A01-F02 | A06–A07. Le profil de test exclut les origines étrangères, aucune file ne change de destinataire, aucun jeton de session opérateur ne subsiste. |
| R09 | F003 | A05–A07. Aucun marqueur confidentiel renvoyé par le modèle factice dans la console, les journaux, le flux ou la base après test. |
| R10 | F004, complément A01-F08 | A04/A07. Aucun argument observable ne contient le jeton du runner et la sonde reste authentifiée. |
| R11 | F005, complément R03 | A06–A07. Aucun secret réel dans les scripts ou arguments. Vérification du pair et de l’origine à chaque transfert de données de test. |
| R12 | F006, complément A01-F15 | A06–A07. Vérifier la révocation d’un chat ou utilisateur, le cloisonnement des tâches et l’indépendance des approbations. |
| R13 | F007 | A05/A07. Bloquer les données SMTP sensibles quand le transport sécurisé est indisponible. |
| R14 | F008 et F020, complément R04 | A05/A07. Cartographier séparément historique, compteurs, corps bruts et archives. Vérifier droits, export explicite et effacement de chaque copie. |
| R15 | F009 et F018 | A05/A07. Vérifier séparément l’accord sur le fournisseur et le collecteur, les replis et le contenu exportable avec données factices. |
| R16 | F010 et F011, complément R02/R06 | A04/A05/A07. Restreindre la remise du secret initial, vérifier son invalidation et écarter la clé de signature durable du banc. |
| R17 | F012 | A06/A07. Aucun rapport privé vers un juge non approuvé. Vérifier l’expurgation du message complet. |
| R18 | F013, complément R03 | A06/A07. Après compaction ou reprise, aucune consigne révoquée ni autorisation induite par du texte importé. |
| R19 | F014, complément R05 | A06/A07. Vérifier par lanceur que seules les variables nécessaires atteignent un enfant et que les autres données privées sont inaccessibles. |
| R20 | F015 | Avant A07. Confirmer l’exclusion de l’ancien environnement local et des chemins externes. Aucun nettoyage automatique. |
| R21 | F021, complément R01 | A05/A07. Contrôler confidentialité, rotation et restauration des sauvegardes indépendamment de la lecture du fichier de configuration. |
| R22 | F022, complément A01-F08 | A04/A07. Vérifier les règles résiduelles après erreur ou arrêt, le mode de filtrage effectif et la rétention des journaux DNS. |
| R23 | [Couverture P1](A02_MALWARE/P1/COVERAGE.csv) | A02 P2 proposée. Qualifier les candidats D2 restants et compléter les chaînes à fort impact avant toute décision d’admission. |

F016 et F017 restent des contrôles de non-régression. Pour F019, conserver A01-F14 et les réserves M1 sur les terminaux. Pour chaque évolution, ajouter date, ID, état, révision, preuve expurgée et décision.
