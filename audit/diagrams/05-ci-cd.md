# R27 · CI et publication GitHub Actions

20 décembre 2026 · [Registre](../findings.md) · [Sommaire](README.md)

**Revue statique terminée sur les cinq fichiers importés. Activation non qualifiée.** Les arbres complets de [main](https://github.com/JN13012/ATROX/tree/81d8b125f87424c2a9a7299e8b65700db88cfeda) et de la [branche d’audit](https://github.com/JN13012/ATROX/tree/2b974d02983e6b8e5547df0331a3f3049bd766ce) contiennent les mêmes cinq fichiers, tous hors de [l’emplacement reconnu par GitHub](https://docs.github.com/en/actions/concepts/workflows-and-actions/workflows). Aucun workflow versionné actif à ces deux révisions. Une compilation ou ouverture locale ne les déclenche pas.

```mermaid
flowchart TD
  A["Deux branches vérifiées"] --> B["Aucun workflow à la racine dans .github/workflows"]
  C["Fichiers importés inactifs"] -.-> D["Si déplacés et adaptés"]
  D --> E["CI et tests sur code proposé"]
  D --> F["Bot avec clé API"] --> G["DeepSeek"] --> H["Commentaires ou labels GitHub"]
  D --> I["Publication sur tag v*"] --> J["GitHub Releases et GHCR"]
  I -.-> K["Docker Hub si activé"]
```

## Preuves et décisions

Complément aux [constats A01-F09 à F11](../A01_EXECUTION_SURFACE/P1/FINDINGS.md#L85-L114) et au [registre P4](../A03_DEPENDENCIES/P4_SOURCES/BUILD.csv). Les 48 appels uses des trois fichiers ARTEX désignent 16 actions distinctes par SHA complet. Ces épingles ne couvrent pas les téléchargements effectués par les scripts.

- [CI](../../ATROX/.github/workflows/ci.yml) — push sur main, PR et lancement manuel. Tests du code du dépôt, scripts, npm ci, PostgreSQL par tag. Helm, kubeconform et uv avec contrôle SHA-256. Plusieurs jobs héritent des permissions par défaut. Avant activation, imposer la lecture seule par défaut, isoler les contributions non approuvées et éviter les secrets. Aucun déploiement de serveur identifié.
- [Bot](../../ATROX/.github/workflows/bot.yml) et [script](../../ATROX/.github/scripts/bot.sh#L277-L293) — issues, commentaires et PR. Sans clé DeepSeek, le script sort. Avec clé, il peut envoyer titres, textes et jusqu’à 4 000 octets de diff avant troncature du message. Il peut commenter et étiqueter. La règle de propriétaire cite BaaRai. Conserver désactivé. Ne jamais associer le script modifiable par une PR aux secrets et aux droits d’écriture.
- [Publication](../../ATROX/.github/workflows/release.yml#L84-L154) — archives, SHA-256, SBOM, attestations. Sur tag v*, publication GitHub et images. [Images auxiliaires](../../ATROX/.github/workflows/release.yml#L173-L213) vers ghcr.io/baarai, indépendamment du propriétaire du fork. [Image principale](../../ATROX/.github/workflows/release.yml#L225-L261) vers le dépôt courant et éventuellement Docker Hub. La destination codée en dur ne prouve aucun droit ni transfert réussi. Le mode manuel conserve des droits et peut produire des attestations. Aucun contrôle explicite du succès de ci.yml dans release.yml. Vérifier propriétaire, tags protégés, approbations et droits avant toute activation.
- [Tests PTY](../../third_party/pty/.github/workflows/test.yml) et [compilation croisée](../../third_party/pty/.github/workflows/crosscompile.yml) — trois appels par tag v4, branche master. Conserver ces copies tierces inactives.

## Historique et limites

97 identifiants distincts renvoyés par [l’API des exécutions](https://api.github.com/repos/JN13012/ATROX/actions/runs) sur cinq pages. 92 pour [pentest-validation.yml](https://github.com/JN13012/ATROX/blob/23713be0c2b2e2530879488e113adb4f87fac4bc/.github/workflows/pentest-validation.yml), cinq pour [python.yml](https://github.com/JN13012/ATROX/blob/8a0670c1634810f726172fc17c284e9286621a70/.github/workflows/python.yml). Dernière définition de chaque série consultée. Aucun des cinq chemins importés dans ces résultats. Les anciennes révisions, journaux, artefacts, intégrations externes, secrets, règles de protection et permissions effectives ne sont pas certifiés par ce contrôle. Aucun workflow lancé ni réglage modifié.
