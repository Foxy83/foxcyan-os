package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// soi : la mise à jour d'Arcade lui-même. Dans FoxcyanOS, c'est la mise à jour du système qui s'en charge.
var soi struct {
	sync.Mutex
	etat        string // vide, cherche, telecharge, pret, jour, erreur
	neuve, dit  string
	fait, total int64
	quand       time.Time
	force       bool // au démarrage : la page attend la fin, puis Arcade se relance tout seul
}

var moiMeme, _ = os.Executable() // retenu avant tout changement de nom

func soiPossible() bool {
	return moiMeme != "" && !strings.HasPrefix(moiMeme, "/usr/") && !existe(filepath.Join(filepath.Dir(moiMeme), ".foxcyan"))
}
func ficMarque() string { return filepath.Join(dossier(), "maj-tentee") }

// demarreSoi cherche une nouvelle version à chaque ouverture, l'installe et relance. Sans connexion, Arcade s'ouvre comme d'habitude.
func demarreSoi(forcer bool) {
	if !soiPossible() {
		return
	}
	os.Remove(moiMeme + ".ancien")
	if b, _ := os.ReadFile(ficMarque()); strings.TrimSpace(string(b)) != "" && plusRecent(string(b), version) {
		forcer = false // la dernière relance n'a rien changé : ne pas tourner en rond
	}
	soi.Lock()
	soi.force = forcer
	soi.Unlock()
	pret := chercheSoi()
	soi.Lock()
	f := soi.force
	soi.force = false
	soi.Unlock()
	if pret && f && !occupe() {
		relance()
	}
	for !pret {
		time.Sleep(3 * time.Hour)
		pret = chercheSoi()
	}
}

// chercheSoi : vrai si une nouvelle version vient d'être posée. Elle sert à la prochaine ouverture.
func chercheSoi() bool {
	soi.Lock()
	if soi.etat == "cherche" || soi.etat == "telecharge" || soi.etat == "pret" {
		p := soi.etat == "pret"
		soi.Unlock()
		return p
	}
	soi.etat, soi.dit = "cherche", ""
	soi.Unlock()
	n, err := poseSoi()
	soi.Lock()
	defer soi.Unlock()
	soi.quand = time.Now()
	switch {
	case err != nil:
		soi.etat, soi.dit = "erreur", err.Error()
	case n == "":
		soi.etat = "jour"
	default:
		soi.etat, soi.neuve = "pret", n
	}
	return soi.etat == "pret"
}
func poseSoi() (string, error) {
	catLu.Lock()
	catLu.le = time.Time{} // toujours la liste fraîche
	catLu.Unlock()
	c, err := litCatalogue()
	if err != nil {
		return "", err
	}
	for _, a := range c.Applis {
		if a.Id != strings.ToLower(nomAppli()) || !plusRecent(a.Version, version) {
			continue
		}
		p, err := a.paquet()
		if err != nil || p.Format != "programme" || !sur(p.Url) || len(p.Sha) != 64 {
			return "", errors.New("La nouvelle version n’est pas prête pour ce système.")
		}
		soi.Lock()
		soi.etat, soi.neuve, soi.total = "telecharge", a.Version, p.Taille
		soi.Unlock()
		f := filepath.Join(dossier(), "neuf.part")
		if err := telecharge(context.Background(), p, f, func(n, _ int64) { soi.Lock(); soi.fait = n; soi.Unlock() }); err != nil {
			return "", err
		}
		defer os.Remove(f)
		if err := echange(f, moiMeme); err != nil {
			return "", err
		}
		os.WriteFile(ficMarque(), []byte(a.Version), 0o600)
		return a.Version, nil
	}
	return "", nil
}

// echange met un programme neuf à la place d'un autre, même s'il est ouvert. En cas de souci, l'ancien revient.
func echange(neuf, but string) error {
	rate := errors.New("Impossible d’écrire dans " + filepath.Dir(but) + ".")
	b, err := os.ReadFile(neuf)
	if err != nil {
		return rate
	}
	if os.WriteFile(but+".neuf", b, 0o755) != nil {
		os.Remove(but + ".neuf")
		return rate
	}
	os.Remove(but + ".ancien")
	if os.Rename(but, but+".ancien") != nil {
		os.Remove(but + ".neuf")
		return rate
	}
	if os.Rename(but+".neuf", but) != nil {
		os.Rename(but+".ancien", but)
		os.Remove(but + ".neuf")
		return rate
	}
	os.Remove(but + ".ancien") // sur Windows il reste tant que le programme est ouvert : effacé la fois d'après
	return nil
}

// ---- les applications installées sans passer par Arcade : il voit quand elles sont en retard

var dehors = struct {
	sync.Mutex
	perimees map[string]string // identifiant : version actuelle, si on la connaît
	sommes   map[string]string
}{perimees: map[string]string{}, sommes: map[string]string{}}

var reVersion = regexp.MustCompile(`version: "([0-9.]+)"`)

// retard dit si une application présente est plus vieille que celle du catalogue.
func retard(p *Paquet) (string, bool) {
	if runtime.GOOS != "windows" || p.Present == "" {
		return "", false // dans FoxcyanOS, le système s'en occupe
	}
	x := dejaLa(p.Present)
	if x == "" {
		return "", false
	}
	switch p.Format {
	case "installeur":
		b, _ := os.ReadFile(filepath.Join(filepath.Dir(x), p.Id, "content", "maj.sys.mjs"))
		if m := reVersion.FindSubmatch(b); m != nil {
			return string(m[1]), plusRecent(p.Version, string(m[1]))
		}
	case "programme":
		i, err := os.Stat(x)
		if err != nil {
			return "", false
		}
		k := x + i.ModTime().String()
		dehors.Lock()
		s := dehors.sommes[k]
		dehors.Unlock()
		if s == "" {
			f, err := os.Open(x)
			if err != nil {
				return "", false
			}
			h := sha256.New()
			io.Copy(h, f)
			f.Close()
			s = hex.EncodeToString(h.Sum(nil))
			dehors.Lock()
			dehors.sommes[k] = s
			dehors.Unlock()
		}
		return "", s != p.Sha
	}
	return "", false
}

// repereDehors note les retards. Un simple programme se remplace tout seul ; une application avec installeur attend un clic.
func repereDehors(c *Catalogue) {
	m := map[string]string{}
	var seules []string
	for _, a := range c.Applis {
		etat.Lock()
		i := etat.Installes[a.Id]
		etat.Unlock()
		if i != nil || a.Id == strings.ToLower(nomAppli()) {
			continue
		}
		if p, err := a.paquet(); err == nil {
			if v, oui := retard(p); oui {
				if m[a.Id] = v; p.Format == "programme" {
					seules = append(seules, a.Id)
				}
			}
		}
	}
	dehors.Lock()
	dehors.perimees = m
	dehors.Unlock()
	etat.Lock()
	auto := etat.Reglages.Auto
	etat.Unlock()
	if auto {
		for _, id := range seules {
			go magasin.ajoute(id, "", "")
		}
	}
}
