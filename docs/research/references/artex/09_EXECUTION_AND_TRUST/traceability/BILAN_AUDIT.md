# Bilan de l’audit statique 09 — Execution & Trust

Référence Argos `6f992e5be5ce81cadf5fb94840f7919144f51f4f`. Sources primaires
[ARTEX `becc47a`](https://github.com/JN13012/ARTEX/tree/becc47a58fa8859274a9fcd5cd9e599173f5445b)
et [Norma F `6f8b270`](https://github.com/BaaRai/Norma/tree/6f8b270a424f028cd4657b6a91dd92277b13163b),
consultées via l’intégration GitHub en lecture seule. La conclusion porte
sur les voies de contrôle des traitements supervisés, en localisation exacte
dans le [canonique](../EXECUTION_AND_TRUST.md). Les arbres de production et
les comportements déployés sont des populations plus larges.

## Couverture de production

L1 C pour l’inventaire des deux arbres Git épinglés, retournés sans
troncature par le connecteur. ARTEX compte 1 382 entrées dont 1 251 blobs.
Norma compte 256 entrées dont 232 blobs. Dans Norma, les populations
natives de repérage sont `permission/` et `hook/` (deux fichiers chacun,
dont un de test), `transcript/` (trois, dont un de test) et `noaadapter/`
(31, dont 17 de test). Ces comptages établissent la présence des fichiers.

L’unité de couverture sémantique ci-dessous est le contrat par voie.
L2/L3 P sur les routes et raccordements hôtes à l’échelle des familles.
La lecture de passages et le repérage par familles de chemins ne ferment
pas le dénominateur de tous les appelants, backends et configurations.
Les anciens ratios de fichiers ciblés décrivaient une liste de lectures
construite pour l’audit. Ils sont remplacés par les dispositions par voie.

| Famille | Voies et variantes vérifiées dans le code | Réserves de couverture |
| --- | --- | --- |
| Décision d’accès | SDK, garde complète et ciblée, attente simple ou combinée, révocation opérateur par tâche ou conversation et revalidation avant une nouvelle connexion contrôlée. | Raccordement exhaustif des appels directs et imbriqués du 06. Connexions déjà ouvertes et révocation distribuée. |
| Isolation et transport | Sonde de démarrage, garde de fichiers, mode dégradé et variante Linux avec baisse de privilèges. WebFetch contrôlé et surcouche réseau optionnelle avec modes de surveillance et d’application, préconditions IPv6 et traitement des connexions établies. | Effectivité sur chaque déploiement et couverture dynamique de toutes les sorties. |
| Confidentialité et copies | Jeton HTTP versionné, revalidation SSE, jeton du proxy navigateur et revalidation de commande, sélection SQL contre rendu Lessons mis en cache. Inspection du parcours changement de catégorie, du montage du bloc côté agents, des routes et du paquet d’archivage, du transcript et du magasin NOA. | Autorisations OS et du stockage distant au déploiement, propagation à toutes les copies ou projections actives, récupération des données déjà transmises. |
| Arrêt et reprise | Signal simple, pause et annulation opérateur, reprise conditionnelle, nettoyage logique ou physique et perte du claim. Arrêt des routines et barrière de suppression, échéance Norma, reprise du transcript et restauration multi-magasins. | Terminaison des processus descendants, arrêt des backends externes et vérification de l’état effectif après interruption. |
| Intégrité et preuve | Écriture dans le magasin adressé par contenu, transaction de liaison, mise à jour de la version, contrôle d’accès contextuel de l’API, détail et téléchargement du corps, collecte. | Durabilité sous pannes et concurrence réelle. Tous les chemins d’export et droits de stockage en exploitation. |

## Assertions lues

L4 P. L’unité comptée est la fonction de test nommée, indépendamment du
nombre de sous-cas. La sélection bornée ci-dessous contient **34 fonctions
dans 18 fichiers**, dont les assertions indiquées ont été lues. Le
dénominateur de tous les oracles pertinents reste inconnu.

| Source épinglée | Fonctions lues | Observation attendue dans la fixture |
| --- | ---: | --- |
| [Norma — permissions](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/permission/permission_test.go#L13-L58) | 6 | Priorité d’interdiction, lecture seule et refus du mode plan, autorisation d’édition prévue par le mode, callback de décision, résolution d’une règle par nom. |
| [ARTEX — démarrage et statut](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/isolation_test.go#L26-L121) | 3 | Décision selon résultat et plateforme, état réservé à l’opérateur authentifié, refus de la sonde sans baisse de privilèges. Le test de décision injecte le résultat de la sonde. |
| [ARTEX — workspace](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/symlink_confinement_test.go#L169-L268) | 2 | Refus des chemins extérieurs dans les fixtures de listing et lecture, absence du contenu extérieur dans le refus de lecture, réussite des chemins internes. |
| [ARTEX — enveloppe](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/agent/untrusted_boundary_test.go#L9-L64) | 3 | Valeurs du réglage, défaut depuis un environnement sans réglage, présence de l’option en lecture structurelle dans quatre sources. |
| ARTEX — Lessons, [portée](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/lessons_test.go#L96-L215) et [retrait](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/lessons_test.go#L504-L623) | 2 | Visibilité liée à la société ou à son absence, retrait et reconfirmation à la nouvelle sélection PostgreSQL. |
| [Norma — annulation et échéance](https://github.com/BaaRai/Norma/blob/6f8b270a424f028cd4657b6a91dd92277b13163b/harness/timeout_settle_test.go#L38-L105) | 2 | Clôture et second appel du modèle après échéance d’un outil simulé. Annulation parent sans clôture ni second appel. |
| [ARTEX — changement de cible](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/retarget_test.go#L12-L97) | 1 | La fixture PostgreSQL observe la mise à jour des données et des intents ouverts. Elle ne lance pas un worker dont elle vérifierait la terminaison. |
| [ARTEX — journal d’archivage](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_archive_package_test.go#L150-L186) | 1 | Le retour arrière à partir du journal reconstitue les deux chemins de fichiers du scénario interrompu. |
| [ARTEX — preuves](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/evidence/store_test.go#L82-L228) | 2 | Liaison répétée, partage et lecture du corps, contrôle des versions, et absence de constat ou nœud partiel pour quatre échecs injectés. Dépend de `ARTEX_PG_DSN`. |

Les lectures supplémentaires de clôture ajoutent les assertions suivantes.

| Source épinglée | Fonctions lues | Observation attendue dans la fixture |
| --- | ---: | --- |
| [ARTEX — révocation stockée](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/target_pins_test.go#L379-L412) | 1 | Un autre périmètre ne modifie pas la ligne. Le second retrait conserve son horodatage et les nouvelles décisions excluent la ligne révoquée. |
| [ARTEX — révocation au transport](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/intercept/target_dial_pg_test.go#L110-L128) | 1 | Retrait entre la vérification d’appel et la connexion. La nouvelle connexion est refusée et le substitut de dial enregistre zéro appel. |
| [ARTEX — version de session et flux](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/auth_epoch_test.go#L52-L149) · [Flux de logs](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/auth_epoch_test.go#L277-L309) | 2 | Refus de l’ancien jeton après succès et conservation en cas d’échec de sauvegarde. Un flux de logs déjà ouvert s’arrête après changement de version et émission d’un événement. |
| [ARTEX — proxy navigateur](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/sharedbrowser_test.go#L278-L371) | 1 | Un jeton valide ouvre la connexion de la fixture. La tentative de nouvelle connexion avec le jeton révoqué est refusée. |
| [ARTEX — perte du claim](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/claim_heartbeat_test.go#L16-L102) | 1 | Renouvellement du bail, annulation du contexte obsolète après reprise du claim et conservation du nouveau claim. |
| [ARTEX — nettoyage des intents](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/db/intent_control_test.go#L61-L285) | 2 | Conservation de la comptabilité sans double compte après nouvelle tentative, et conservation des sorties partagées. |
| [ARTEX — arrêt et quiescence](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_delete_barrier_test.go#L186-L229) · [Attente](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_delete_barrier_test.go#L244-L289) | 2 | Arrêt d’une routine enregistrée et retrait de l’état du moteur. L’attente du serveur exige la fin du chat et celle de l’opération moteur simulée. |
| [ARTEX — pause et échéance](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/task_pause_deadline_test.go#L14-L78) | 1 | L’admission après une pause décale l’échéance persistée et son miroir en mémoire. |
| [ARTEX — sonde Linux](https://github.com/JN13012/ARTEX/blob/becc47a58fa8859274a9fcd5cd9e599173f5445b/server/isolation_root_linux_test.go#L15-L63) | 1 | Succès attendu d’une sonde avec baisse de privilèges et shim dans la fixture root. Le volet base de données exige `ARTEX_PG_DSN`. |

L5 NE. La sélection et l’exécution des tests en CI, les résultats sur un hôte
réel et la résistance générale aux entrées non fiables restent sans
qualification par cet audit.

## Comparaison au canonique antérieur

Le [document historique Argos V1](https://github.com/JN13012/argos/blob/e28b135aeecbfc5b948efdd1457e7e5f4816ee68/docs/research/references/artex/EXECUTION_AND_TRUST.md)
et la [base Argos de comparaison](https://github.com/JN13012/argos/blob/6f992e5be5ce81cadf5fb94840f7919144f51f4f/docs/research/references/artex/09_EXECUTION_AND_TRUST/EXECUTION_AND_TRUST.md)
conservent la provenance, les licences, la revue historique des backends et
les propositions V1. La cohérence actuelle avec Argos se lit dans ses
[exigences de sécurité](../../../../../SECURITY.md) et son
[architecture](../../../../../ARCHITECTURE.md).

| Contrat antérieur | Vérification de conservation et précision apportée |
| --- | --- |
| Appel SDK, hooks et contrôles hôtes | §1 conserve la distinction entre schéma, refus et autorité métier. Le remplacement de paramètres est décrit dans l’ordre réel. Le post-hook précise quel résultat il reçoit. Le détail étendu du registre et de CoreTool reste dans l’étude 03. |
| Compositions locales et isolation | §1–2 conservent le caractère conditionnel du contrôle selon la voie. Le résultat de démarrage distingue succès, échec bloquant et état dégradé. Les contrôles OS, fichiers et réseau ont chacun une portée propre. |
| Skills, connecteurs et contenu non fiable | §3 conserve les préconditions de visibilité, le moment de la découverte, la réactivation depuis l’historique, l’exclusion du rôle auto et la fermeture. L’étude 07 reste la référence pour les métriques et le chargement documentaire. Le canonique précise l’autorité de chaque voie de lecture Lessons. |
| Reprise et effets indéterminés | §4 conserve la portée conversationnelle de la réparation de paires. Le cycle opérateur, le signal simple et l’état persistant sont décrits séparément, de même que les écritures successives de restauration. |
| Liaison, intégrité, rapport et collecte | §5 conserve la différence entre les octets, la référence et la valeur probante. Les conditions de version, la séparation entre transaction et fichiers et le cas d’un blob orphelin sont explicites. |

## Rapprochement avec les études voisines

| Repère | Disposition de clôture |
| --- | --- |
| [02 Q-06](../../02_COMPONENTS/COMPONENTS.md#q-06) et [03 intégration hôte](../../03_NORMA_SDK/NORMA_SDK_INTEGRATION.md) | Le §1 conserve la distinction SDK/hôte et l’ordre des contrôles sur l’entrée. Le §3 distingue la transition persistée et la décision sur une nouvelle connexion. L’exhaustivité des variantes d’appels demeure partielle. |
| [02 Q-07](../../02_COMPONENTS/COMPONENTS.md#q-07) et [04 contrôles de cycle](../../04_AGENT_ARCHITECTURE/AGENT_ARCHITECTURE.md#controle) | Les §2–4 distinguent le démarrage dégradé, l’arrêt coopératif, le règlement durable et la fin des routines enregistrées. Les fixtures lues portent sur des processus et substituts précis. La terminaison des backends externes et descendants reste à qualifier. |
| [02 Q-08](../../02_COMPONENTS/COMPONENTS.md#q-08) | Le §2 distingue le contrôle de connexion et la surcouche optionnelle. Les propriétés observées dans le script gardent leurs conditions d’activation. Les constatations sur la cadence appartiennent à leur composant propriétaire dans le 02. |
| [08 Lecture et usage](../../08_MEMORY_AND_LESSONS/MEMORY_AND_LESSONS.md#lecture-et-usage) et [02 Q-14](../../02_COMPONENTS/COMPONENTS.md#q-14) | Le §3 établit la différence entre le changement de catégorie écrit par le Manager, la nouvelle sélection SQL et les blocs conservés dans le Worker et le Planner. Les archives de tâche, les transcripts et NOA ont des voies de stockage distinctes. La révocation globale de toutes les copies demeure sans preuve de bout en bout. |
| [02 AX-EVIDENCE](../../02_COMPONENTS/COMPONENTS.md#ax-evidence) et [AX-VERIFY](../../02_COMPONENTS/COMPONENTS.md#ax-verify) | Le §5 conserve la différence entre contrôle de l’intégrité du corps, version de référence et verdict métier. Le 02 garde les détails de l’identité du snapshot et des états d’évaluation. La durabilité et la collecte à l’échelle du déploiement restent à qualifier. |

## Clôture documentaire statique

L’étude est clôturée à portée documentaire statique pour les contrats et
variantes établis dans le canonique. L’audit caractérise les points d’application,
l’état persistant et les branches d’échec observées. Les réserves de
couverture exhaustive, d’efficacité sur hôte, d’arrêt des backends externes
et de propagation aux copies actives restent explicites. Le niveau L5 reste NE.
Les qualifications antérieures et les crédits cumulatifs gardent leur portée.
