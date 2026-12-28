package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type partie struct {
	c      *exec.Cmd
	depuis time.Time
}

var parties = struct {
	sync.Mutex
	m   map[string]*partie
	dit struct {
		N     int    `json:"n"`
		Texte string `json:"texte"`
	}
}{m: map[string]*partie{}}
var envois sync.WaitGroup

func enPartie(id string) bool { parties.Lock(); defer parties.Unlock(); return parties.m[id] != nil }
func annonce(s string) {
	parties.Lock()
	parties.dit.N++
	parties.dit.Texte = s
	parties.Unlock()
}

// lance ouvre un jeu ou une application, installé ou en ligne, et compte le temps passé dessus.
func lance(id string) error {
	if enPartie(id) {
		return errors.New("C’est déjà ouvert.")
	}
	etat.Lock()
	i := etat.Installes[id]
	etat.Unlock()
	if i == nil {
		if !estAppli(id) {
			return lanceWeb(id)
		}
		if c, err := litCatalogue(); err == nil {
			for _, a := range c.Applis {
				if a.Id == id {
					for _, x := range []string{func() string {
						if p, err := a.paquet(); err == nil {
							return p.Present
						}
						return ""
					}(), func() string {
						if a.Linux != nil {
							return a.Linux.Present
						}
						return ""
					}()} {
						if p := dejaLa(x); x != "" && p != "" {
							return ouvreLa(p)
						}
					}
				}
			}
		}
		return errors.New("Cette application n’est pas installée.")
	}
	exe := filepath.Join(i.Dossier, filepath.FromSlash(i.Exe))
	if !existe(exe) {
		return errors.New("Il manque des fichiers à " + i.Titre + ". Installe-le de nouveau.")
	}
	magasin.Lock()
	t := magasin.cours
	magasin.Unlock()
	if t != nil && t.Id == id {
		return errors.New(i.Titre + " est en train de se mettre à jour.")
	}
	if i.Perso && !i.Appli { // un jeu à elle, avec ses propres fichiers : on compte juste le temps
		c := exec.Command(exe)
		c.Dir = filepath.Dir(exe)
		return suis(id, i.Titre, c, "")
	}
	if i.Appli { // une application vit sa vie, sans lien avec le magasin
		c := exec.Command(exe)
		c.Dir = i.Dossier
		detache(c)
		if err := c.Start(); err != nil {
			return errors.New(i.Titre + " ne se lance pas.")
		}
		go c.Wait()
		return nil
	}
	pont := filepath.Join(dossier(), "pont-"+id)
	os.Remove(pont)
	c, err := commandeJeu(i, exe, pont)
	if err != nil {
		return err
	}
	return suis(id, i.Titre, c, pont)
}

func suis(id, titre string, c *exec.Cmd, pont string) error {
	detache(c)
	if err := c.Start(); err != nil {
		return errors.New(titre + " ne se lance pas sur cet ordinateur.")
	}
	d := time.Now()
	parties.Lock()
	parties.m[id] = &partie{c, d}
	parties.Unlock()
	note(id, 0, true)
	fini := make(chan bool)
	if pont != "" {
		go ecoute(id, pont, fini)
	}
	envois.Add(1)
	go func() {
		defer envois.Done()
		err := c.Wait()
		close(fini)
		n := time.Since(d)
		parties.Lock()
		delete(parties.m, id)
		parties.Unlock()
		if n < 4*time.Second && err != nil {
			annonce(titre + " s’est fermé tout de suite. S’il recommence, installe-le de nouveau.")
		}
		note(id, int64(n.Seconds()), false)
	}()
	return nil
}

func arrete(id string) error {
	parties.Lock()
	p := parties.m[id]
	parties.Unlock()
	if p == nil {
		return nil
	}
	return tue(p.c)
}

// ecoute lit les scores et les succès qu'un jeu fait avec MyEngine écrit pendant la partie.
func ecoute(id, pont string, fini chan bool) {
	var de int64
	n := 0
	lis := func() {
		f, err := os.Open(pont)
		if err != nil {
			return
		}
		defer f.Close()
		f.Seek(de, io.SeekStart)
		r := bufio.NewReader(io.LimitReader(f, 1<<20))
		for {
			l, err := r.ReadString('\n')
			if err != nil { // une ligne pas encore finie sera relue
				return
			}
			de += int64(len(l))
			var d struct {
				Pu, Code, Titre string
				Score           float64
			}
			if n++; n > 2000 || len(l) > 2000 || json.Unmarshal([]byte(l), &d) != nil {
				continue
			}
			if d.Pu == "score" && d.Score > 0 {
				envoie("score", map[string]any{"pub": id, "score": int64(d.Score)})
			} else if d.Pu == "trophee" && d.Titre != "" {
				envoie("trophee", map[string]any{"pub": id, "code": d.Code, "titre": d.Titre})
			}
		}
	}
	for {
		select {
		case <-fini:
			lis()
			os.Remove(pont)
			return
		case <-time.After(time.Second):
			lis()
		}
	}
}

// note compte le temps de jeu, ici et sur le compte.
func note(id string, s int64, debut bool) {
	etat.Lock()
	t := etat.Temps[id]
	if t == nil {
		t = &Temps{}
		etat.Temps[id] = t
	}
	t.Secondes += s
	t.Dernier = time.Now().UTC()
	i := etat.Installes[id]
	perso := i != nil && i.Perso
	garde()
	etat.Unlock()
	if perso {
		return
	}
	envoie("joue", map[string]any{"pub": id, "secondes": s, "debut": debut})
}

// ---- envois au compte : gardés sur l'ordinateur tant que la connexion manque

type envoi struct {
	A string         `json:"a"`
	D map[string]any `json:"d"`
}

var attente sync.Mutex

func ficAttente() string { return filepath.Join(dossier(), "attente.json") }
func envoie(a string, d map[string]any) {
	envois.Add(1)
	go func() {
		defer envois.Done()
		if jetonCompte() == "" && a != "joue" {
			return
		}
		b, err := relaie(a, d)
		if errors.Is(err, errReseau) && jetonCompte() != "" {
			attente.Lock()
			var l []envoi
			if b, e := os.ReadFile(ficAttente()); e == nil {
				json.Unmarshal(b, &l)
			}
			if len(l) < 500 {
				l = append(l, envoi{a, d})
			}
			b, _ := json.Marshal(l)
			os.WriteFile(ficAttente(), b, 0o600)
			attente.Unlock()
			return
		}
		if err != nil {
			return
		}
		if a == "score" {
			annonce("Score envoyé au classement.")
		} else if a == "trophee" {
			var r struct{ Nouveau bool }
			if json.Unmarshal(b, &r); r.Nouveau {
				t, _ := d["titre"].(string)
				annonce("🏆 Succès débloqué : " + t)
			}
		}
		if a == "joue" {
			go envoieAttente()
		}
	}()
}
func envoieAttente() {
	if jetonCompte() == "" || !attente.TryLock() {
		return
	}
	defer attente.Unlock()
	var l []envoi
	b, err := os.ReadFile(ficAttente())
	if err != nil || json.Unmarshal(b, &l) != nil {
		return
	}
	for len(l) > 0 {
		if _, err := relaie(l[0].A, l[0].D); errors.Is(err, errReseau) {
			break
		}
		l = l[1:]
	}
	if len(l) == 0 {
		os.Remove(ficAttente())
		return
	}
	b, _ = json.Marshal(l)
	os.WriteFile(ficAttente(), b, 0o600)
}

// ---- jeux en ligne : une fenêtre à part, avec les parties gardées ici et sur le compte

func lanceWeb(id string) error {
	b, err := relaieLu("fiche", map[string]string{"pub": id}, "fiche"+id)
	if err != nil {
		return err
	}
	var f struct{ Jeu carteJeu }
	if json.Unmarshal(b, &f) != nil || f.Jeu.Web == "" {
		return errors.New("Installe ce jeu pour y jouer.")
	}
	moi, err := os.Executable()
	if err != nil {
		return err
	}
	u, j, _ := strings.Cut(adressePage, "#")
	c := exec.Command(moi, "--fenetre", u+"partie.html", f.Jeu.Titre)
	c.Env = append(os.Environ(), "BOUTIQUE_PARTIE="+j+","+id)
	return suis(id, f.Jeu.Titre, c, "")
}
func partieUI(id string) (any, error) {
	b, err := relaieLu("fiche", map[string]string{"pub": id}, "fiche"+id)
	if err != nil {
		return nil, err
	}
	var f struct{ Jeu carteJeu }
	if json.Unmarshal(b, &f) != nil || !strings.HasPrefix(f.Jeu.Web, basePowerup+"/") {
		return nil, errors.New("Ce jeu ne se joue pas en ligne.")
	}
	return map[string]string{"adresse": f.Jeu.Web, "titre": f.Jeu.Titre}, nil
}
func ficPartie(id string) string { return filepath.Join(dossier(), "parties", id+".json") }
func partieLis(id string) any {
	ici, _ := os.ReadFile(ficPartie(id))
	if jetonCompte() != "" {
		if b, err := relaie("partie_lis", map[string]string{"pub": id}); err == nil {
			var r struct {
				Data struct {
					Fichiers map[string]string `json:"fichiers"`
				}
			}
			if json.Unmarshal(b, &r) == nil && r.Data.Fichiers != nil {
				return map[string]any{"fichiers": r.Data.Fichiers}
			}
		}
	}
	if len(ici) > 0 {
		return json.RawMessage(ici)
	}
	return map[string]any{}
}
func partieGarde(id string, d json.RawMessage) error {
	if !json.Valid(d) || len(d) < 2 {
		return errors.New("Partie illisible.")
	}
	os.MkdirAll(filepath.Dir(ficPartie(id)), 0o700)
	os.WriteFile(ficPartie(id), d, 0o600)
	if jetonCompte() != "" {
		envoie("partie_garde", map[string]any{"pub": id, "data": d})
	}
	return nil
}
func montreDossier(id string) error {
	etat.Lock()
	i := etat.Installes[id]
	etat.Unlock()
	if i == nil {
		if d := presentes()[id]; d != "" && d != "systeme" {
			ouvre(d)
			return nil
		}
	}
	if i == nil || !existe(i.Dossier) {
		return errors.New("Ce dossier n’existe plus.")
	}
	ouvre(i.Dossier)
	return nil
}
func raccourciBureau(id string) error {
	etat.Lock()
	i := etat.Installes[id]
	etat.Unlock()
	if i == nil {
		return errors.New("Il n’est pas installé.")
	}
	return copieBureau(id, i.Titre)
}
