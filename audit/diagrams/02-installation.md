# Installateur et effets sur le poste

[Sommaire des vues](README.md)

```mermaid
flowchart TD
  S["install.sh"] --> D["Docker par défaut"]
  S --> L["Local"]
  D --> C["Contrôle Docker et Compose"]
  C -.-> P["Docker absent et accord sous Linux"]
  P --> Q["Script distant ou APT et groupe docker"]
  C --> E["Préparer .env, jeton et socket"]
  E --> B["Construire quatre images"]
  B --> U["Démarrer les services Compose"]
  L --> DB["PostgreSQL existant par défaut"]
  L -.-> PG["PostgreSQL Docker en option"]
  PG -.-> P
  DB --> J["Remplacer config.json"]
  PG --> J
  J --> V["Vérifier Go"]
  V -.-> F["npm présent, dépendances et build statique"]
  F --> H["Remplacer les ressources UI et compiler avec UI"]
  V -.-> K["npm absent, compiler sans UI"]
  H --> R["Lancer ARTEX"]
  K --> R
```

Voir [provisionnement](../../ARTEX/install.sh#L104), [Compose](../../ARTEX/install.sh#L313) et [mode local](../../ARTEX/install.sh#L343). Le mode local suppose Go disponible. Si npm est détecté, le script désactive les scripts automatiques de l’installation puis appelle explicitement [build:static](../../ARTEX/web/package.json). Il remplace le répertoire de sortie de l’interface. Les deux modes enchaînent sur un démarrage si les étapes réussissent.

Le provisionnement peut modifier les paquets et les groupes de l’hôte. Voir A01-F05, A02-F029, R20 et R24. Une compilation Go seule ne traverse pas cet installateur.
