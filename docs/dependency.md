1. Décision par dépendance
Composant	Stratégie	Justification
creack/pty	🟢 Copie interne	Bibliothèque spécialisée et périmètre limité
hinshun/vt10x	🟢 Copie interne	Ancienneté de la révision et maîtrise de la maintenance
golang.org/x/net	🔵 Dépendance officielle	Bibliothèque officielle Go, maintenance complexe
gopkg.in/yaml.v3	🔵 Dépendance externe	Privilégier le successeur officiel maintenu après validation de compatibilité
Norma	🟢 SDK interne généraliste	Maîtrise du code et indépendance technique
2. Organisation du dépôt Argos
Chemin	Contenu
cmd/	Points d'entrée
internal/	Application Argos
sdk/	SDK généraliste interne
third_party/pty/	Sources internalisées
third_party/vt10x/	Sources internalisées
docs/research/	Recherche existante
docs/audits/	Audits de sécurité
go.mod	Dépendances externes épinglées
go.sum	Empreintes des dépendances
go.work	Coordination des modules