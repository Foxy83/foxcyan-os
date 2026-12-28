package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// relie : la personne montre un dossier qu'elle a déjà. Avec un identifiant, c'est un jeu ou une application du magasin ; sans, c'est un programme à elle.
// Le dossier est choisi dans la fenêtre du système, jamais envoyé par la page.
func relie(id string, appli bool) (any, error) {
	d, err := choisitDossier("Choisis le dossier où il est installé")
	if err != nil || d == "" {
		return map[string]any{"annule": true}, err
	}
	d = filepath.Clean(d)
	if h, _ := os.UserHomeDir(); d == h || filepath.Dir(d) == d {
		return nil, errors.New("Choisis le dossier du programme lui-même.")
	}
	etat.Lock()
	for _, x := range etat.Installes {
		if x.Dossier == d {
			etat.Unlock()
			return nil, errors.New(x.Titre + " est déjà dans Arcade, avec ce dossier.")
		}
	}
	if id != "" && etat.Installes[id] != nil {
		etat.Unlock()
		return nil, errors.New("Il est déjà installé.")
	}
	etat.Unlock()
	i, p := &Installe{Dossier: d, Le: time.Now().UTC(), Externe: true, Appli: appli}, &Paquet{Appli: appli}
	exe := ""
	if id == "" {
		h := sha256.Sum256([]byte(d))
		i.Id, i.Titre, i.Perso, i.Emoji = "p-"+hex.EncodeToString(h[:8]), filepath.Base(d), true, map[bool]string{true: "🧩", false: "🎮"}[appli]
		p.Cat = map[bool]string{false: "Game"}[appli]
	} else {
		if p, err = trouve(id, ""); err != nil {
			return nil, err
		}
		if p.Site != "" {
			return nil, errors.New("Cette application est en ligne : installe-la, elle est toute petite.")
		}
		i.Id, i.Titre, i.Auteur, i.Image, i.Couleur, i.Emoji, i.Appli = p.Id, p.Titre, p.Auteur, p.Image, p.Couleur, p.Emoji, p.Appli
		if p.Exe != "" && existe(filepath.Join(d, filepath.FromSlash(p.Exe))) {
			exe = p.Exe
		}
		// un dossier posé par Arcade, retrouvé après une réinstallation : il redevient géré, avec ses mises à jour
		if b, err := os.ReadFile(filepath.Join(d, ".foxcyan")); err == nil {
			if l := strings.Split(string(b), "\n"); len(l) > 2 && l[0] == nomAppli() && l[1] == id {
				i.Externe, i.Version = false, l[2]
				if i.Version == p.Version {
					i.Sha = p.empreinte()
				}
			}
		}
	}
	if exe == "" {
		if exe = programme(d); exe == "" {
			return nil, errors.New("Je n’ai trouvé aucun programme à lancer dans ce dossier.")
		}
	}
	i.Exe, i.Taille, p.Id, p.Titre, p.Phrase = filepath.ToSlash(exe), poids(d), i.Id, i.Titre, i.Titre
	etat.Lock()
	etat.Installes[i.Id] = i
	garde()
	rac := etat.Reglages.Raccourcis || i.Appli
	etat.Unlock()
	if rac {
		menuPour(i, p)
	}
	return map[string]any{"id": i.Id, "titre": i.Titre, "exe": filepath.Base(exe)}, nil
}
