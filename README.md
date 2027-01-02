# FoxcyanOS

Le système Foxcyan pour PC : un bureau cyan néon, MySurf et Steam déjà prêts. [Page de FoxcyanOS](https://os.foxcyan.fr/foxcyanos)

| Dossier | Rôle |
|---|---|
| `fabrique/` | transforme la base en FoxcyanOS |
| `systeme/` | fichiers ajoutés au système : bureau, démarrage, services |
| `iso/` | l’installeur |
| `.github/workflows/` | **Système** fabrique et publie les trois éditions, **ISO** fabrique l’installeur |

Une seule ISO suffit : après l’installation, le système reconnaît la carte graphique et passe tout seul sur l’édition qui a ses pilotes (`foxcyanos` pour AMD et Intel, `foxcyanos-nvidia-open` pour les GTX 16 et RTX, `foxcyanos-nvidia` pour les GTX 750, 900 et 1000).

## Licences

FoxcyanOS est construit sur [Bazzite](https://github.com/ublue-os/bazzite) d’Universal Blue et sur Fedora Linux. Il n’est ni affilié à ces projets, ni soutenu par eux. Les scripts de ce dépôt sont sous licence Apache 2.0. Le dossier `iso/` vient du dépôt de Bazzite (révision `7f9bea072794`, licence Apache 2.0), modifié pour FoxcyanOS. MyDrop utilise le moteur de [Filee](https://github.com/KnifeLemon/Filee) (licence MIT), avec rhwp (MIT), 7-Zip (LGPL) et Pandoc (GPL) ; leurs licences sont dans `/usr/lib/foxcyanos/mydrop`. Chaque logiciel du système garde sa propre licence. Le logo et le nom Foxcyan ne sont pas couverts par ces licences.
