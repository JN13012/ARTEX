# FV1-Go · Avis soumis au pilote

**Ne pas autoriser aujourd’hui la compilation sur le WSL habituel de l’opérateur.** Une première compilation du seul backend paraît envisageable après qualification des entrées et démonstration du confinement. Le risque concret vient des droits et des outils utilisés pour acquérir et construire. Aucun comportement malveillant déclenché par la compilation ordinaire d’une bibliothèque de A n’a été démontré. Les éléments manquants empêchent d’en déduire une garantie.

[Rapport](REPORT.md) · [13 constats](FINDINGS.md) · [Contextes](GO_BUILD_CONTEXTS.csv) · [Registre](../../findings.md)

## 1. Peut-on envisager le backend seul dans le WSL habituel ?

**Non en l’état.** Le profil, les chemins Windows accessibles, les assistants d’authentification, les outils et les caches n’ont pas été qualifiés. Conserver la proposition S01 de préparer un témoin dans une VM Linux jetable sans intégration au poste. Un succès ultérieur en VM ne vaudrait pas accord pour WSL. Une décision visant WSL exige les preuves propres à cet environnement. Aucun essai autorisé ici, même en VM.

## 2. Quelles conditions réunir ?

- Fixer l’arbre ATROX du [rapport](REPORT.md#base), le seul point d’entrée cmd/artex, Linux et architecture explicitée, les 46 fichiers incorporables et une destination neuve. Conserver le code complet. Construire depuis une copie autonome propre, sans interface embarquée, scripts, options de publication ni données privées.
- Distinguer une acquisition autorisée, limitée aux origines validées, d’une construction hors réseau. Protéger la phase d’acquisition elle-même avec une chaîne initiale attestée et à jour, les sommes et la vérification indépendante des provenances. Aucun repli implicite. Ne reprendre aucun cache du poste.
- Pour la future construction, proposer Go local corrigé et vérifié (1.26.12 ou 1.27.5 à réévaluer), `GOTOOLCHAIN=local`, `GOWORK=off`, `GOENV=off`, `GOPROXY=off`, `CGO_ENABLED=0`, mode module en lecture seule, sans marquage VCS, avec trimpath. Ne pas désactiver le contrôle des sommes. Aucune option héritée, commande GOAUTH, programme de cache, configuration VCS ou chaîne native non admise. Paramètres de processus seulement, sans écriture de configuration persistante.
- Sources et manifestes protégés, entrées prévalidées, compte sans privilèges, caches et temporaires dédiés, quotas et journalisation privée. Aucune clé, agent, socket Docker, montage du poste ou accès au profil de l’opérateur. Pour WSL, inclure interop Windows, PATH importé, volumes Windows, accès réseau à l’hôte et intégrations Desktop dans les preuves à produire. Refuser ce contexte si la séparation ne peut être démontrée.

## 3. Quelles dépendances sont dangereuses à compiler ?

Aucune des 86 exigences de A n’a fourni de preuve directe d’exécution sur le poste pendant un build ordinaire. Les sources transitives manquent pour conclure. Une toolchain vulnérable, un outil fourni par l’environnement, une entrée de lien non fiable ou un compilateur externe constituent des dangers concrets sous conditions. Les avis de [F002 et F003](FINDINGS.md) touchent certaines anciennes versions de Go, y compris au stade de l’acquisition. Le panneau Docker ajoute l’exécution de binaires de tiers. L’installateur peut également démarrer l’application.

## 4. Quels risques relèvent de l’exécution ?

Les effets observés de PTY, VT10X, WebFetch, de la recherche de ripgrep, du traitement HTML de x/net, du chargement YAML et des clients LLM nécessitent un appel ou un chargement du programme. GO-2026-6860 concerne notamment html.Parse dans S/W avec v0.55.0. A demande v0.64.0. Les cinq avis stdlib du plancher A sont conditionnés au traitement de données réseau, qui peut aussi se produire dans un outil connecté. Les tests ont leurs propres effets sur données, processus et réseau. L’absence de l’interface en mode stub est fonctionnelle.

## 5. Le SDK externe est-il suffisamment qualifié ?

**Non.** Le remplacement BaaRai/Norma v0.4.14 est explicite. L’arbre Norma projeté et les h1 correspondent, ainsi que les deux paires PTY et VT10X. Restent l’authentification de l’artefact effectivement obtenu, la résolution de ses dépendances et la qualification propre à chaque usage. La copie interne ne participe pas au témoin.

## 6. Les sommes suffisent-elles ?

**Non.** Elles couvrent les exigences déclarées, sans imposer la totalité du graphe, la confiance initiale dans les sources, les exécutables, les images ou les répertoires remplacés. Vérifier les contenus réels et leur provenance, la cohérence avec la base de sommes et les caches d’entrée. Ne pas régénérer les manifestes pour obtenir artificiellement un résultat conforme.

## 7. Quels blocages techniques sont démontrés ?

Deux cas circonscrits, le workspace actif pour la cible locale A et embedui sans export. Une toolchain locale sous le minimum applicable avec sélection automatique interdite serait également incompatible. Sa présence n’est pas démontrée. Aucun blocage général démontré sur le témoin autonome. Sa réussite demeure inconnue.

## 8. Quels contrôles demandent une résolution isolée ?

Après autorisation séparée, relever la sélection module par module avec remplacements, versions Go minimales, éventuels retraits, paquets et fichiers choisis selon cible et tags. Identifier les véritables transitives et les entrées natives ou embarquées. Comparer les sources obtenues aux h1 et origines, compléter licences, maintenance, alertes et analyse de l’accessibilité des symboles. Distinguer les graphes de A, S, W et H. Pour FV1-Go limiter la décision aux entrées effectivement consommées par A. Une analyse du binaire lui-même et des effets réels de compilation ne sera possible qu’après un build autorisé.

## 9. Que reste-t-il avant FV1-Go ?

Valider le périmètre A03 P1, autoriser séparément l’acquisition et la résolution isolées, lever R34 sur le témoin avec R20/R24/R26, apporter les preuves de séparation S04 et réexaminer les avis au jour de la décision. Prévoir un arrêt sur erreur, changement de manifeste, demande réseau imprévue, outil inconnu ou écriture hors périmètre. Soumettre ensuite le scénario exact au pilote pour S05, sans lancement. Après autorisation seulement, comparer entrées et sorties, versions intégrées, hachage du résultat, processus et communications. FV2 demeure une autre décision.

## 10. Que peut-on reporter à A08 ?

Le durcissement des scripts, destinations et archives, les mises à niveau sans exposition active, la stratégie YAML, les améliorations de terminal, de journalisation et de nettoyage des bancs peuvent attendre si ces usages restent effectivement confinés ou inactifs. Toute exposition non maîtrisée doit être réexaminée avant son activation. Les preuves d’intégrité, une chaîne corrigée et la séparation du poste restent préalables.

**Après FV1 et FV2 seulement**, instruire séparément l’éventuel raccordement interne, l’identité du module principal et le replace global, les remplacements PTY/VT10X, le minimum Go, le choix commun de x/net, les imports, les copies Docker dont REA et les tests de non-régression. Maintenir les composants d’origine jusque-là. A02 et ses investigations différées restent ouverts.
