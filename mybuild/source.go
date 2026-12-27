package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Depot désigne un dépôt MyGit, ou un ZIP choisi sur l'ordinateur.
type Depot struct {
	Proprio string `json:"proprio"`
	Nom     string `json:"nom"`
	Branche string `json:"branche"`
	Adresse string `json:"adresse"`
}

const maxZip, maxSortie, maxFichiers = 600 << 20, 3 << 30, 60000

var base = "https://git.foxcyan.fr"
var reNom = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
var reBranche = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,199}$`)

var client = &http.Client{Timeout: 30 * time.Minute}

// lisLien accepte https://git.foxcyan.fr/pseudo/depot (/tree/branche, .git), mybuild:pseudo/depot et pseudo/depot.
func lisLien(s string) (Depot, error) {
	d, faux := Depot{}, errors.New("Colle le lien d’un dépôt MyGit, par exemple https://git.foxcyan.fr/pseudo/projet")
	s = strings.TrimSpace(s)
	if r, ok := strings.CutPrefix(s, "mybuild:"); ok {
		s = strings.TrimLeft(r, "/")
	} else if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		b, _ := url.Parse(base)
		if err != nil || u.Scheme != b.Scheme || u.Host != b.Host || u.User != nil {
			return d, faux
		}
		s = u.Path
	} else {
		s = strings.TrimPrefix(s, "git.foxcyan.fr/")
	}
	p := strings.Split(strings.Trim(s, "/"), "/")
	if len(p) < 2 {
		return d, faux
	}
	d.Proprio, d.Nom = p[0], strings.TrimSuffix(p[1], ".git")
	if len(p) > 3 && (p[2] == "tree" || p[2] == "blob") {
		d.Branche = p[3]
	}
	if !reNom.MatchString(d.Proprio) || !reNom.MatchString(d.Nom) || (d.Branche != "" && (!reBranche.MatchString(d.Branche) || strings.Contains(d.Branche, ".."))) {
		return d, faux
	}
	d.Adresse = base + "/" + d.Proprio + "/" + d.Nom
	return d, nil
}

// prendsDepot télécharge le ZIP de la branche et le déballe dans un dossier neuf.
func prendsDepot(ctx context.Context, d *Depot, sha *string, vers string) error {
	if jeton() != "" { // avec le compte, les dépôts privés s'ouvrent aussi
		var j struct{ Branche, Sha string }
		n := d.Proprio + "/" + d.Nom
		if err := mygit("depot", map[string]string{"depot": n}, &j); err != nil && jeton() != "" {
			return err
		} else if err == nil {
			if d.Branche == "" {
				if d.Branche = j.Branche; !reBranche.MatchString(d.Branche) {
					return errors.New("Ce dépôt est vide.")
				}
			}
			if d.Branche == j.Branche {
				*sha = j.Sha
			}
			q, _ := json.Marshal(map[string]string{"depot": n, "branche": d.Branche})
			r, err := demande(ctx, "POST", "archive", bytes.NewReader(q), 0)
			if err != nil {
				return err
			}
			defer r.Body.Close()
			b, err := io.ReadAll(io.LimitReader(r.Body, maxZip+1))
			if err != nil {
				return errors.New("Le téléchargement s’est interrompu.")
			}
			if len(b) > maxZip {
				return errors.New("Ce dépôt est trop gros, 600 Mo au plus.")
			}
			return deballe(bytes.NewReader(b), int64(len(b)), vers, true)
		}
	}
	lit := func(u string, max int64) ([]byte, error) {
		q, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
		q.Header.Set("User-Agent", "MyBuild/"+version)
		r, err := client.Do(q)
		if err != nil {
			return nil, errors.New("MyGit ne répond pas. Vérifie ta connexion.")
		}
		defer r.Body.Close()
		if r.StatusCode == 404 || r.StatusCode == 403 {
			return nil, errors.New("Ce dépôt n’existe pas ou il est privé. S’il est à toi, connecte ton Foxcyan ID.")
		}
		if r.StatusCode != 200 {
			return nil, fmt.Errorf("MyGit a répondu %d.", r.StatusCode)
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, max+1))
		if err != nil {
			return nil, errors.New("Le téléchargement s’est interrompu.")
		}
		if int64(len(b)) > max {
			return nil, errors.New("Ce dépôt est trop gros, 600 Mo au plus.")
		}
		return b, nil
	}
	if d.Branche == "" {
		b, err := lit(d.Adresse+"/compiler.json", 1<<16)
		if err != nil {
			return err
		}
		var j struct {
			Branche string `json:"branche"`
			Sha     string `json:"sha"`
		}
		if json.Unmarshal(b, &j) != nil || !reBranche.MatchString(j.Branche) {
			return errors.New("Ce dépôt est vide.")
		}
		d.Branche, *sha = j.Branche, j.Sha
	}
	b, err := lit(d.Adresse+"/archive/"+url.PathEscape(d.Branche)+".zip", maxZip)
	if err != nil {
		return err
	}
	return deballe(bytes.NewReader(b), int64(len(b)), vers, true)
}

// deballe extrait un ZIP sans jamais sortir du dossier, sans lien symbolique, et retire la racine commune.
func deballe(r io.ReaderAt, n int64, vers string, racine bool) error {
	z, err := zip.NewReader(r, n)
	if err != nil {
		return errors.New("Ce ZIP est illisible.")
	}
	if len(z.File) > maxFichiers {
		return errors.New("Il y a trop de fichiers dans ce projet.")
	}
	pre := ""
	if racine && len(z.File) > 0 {
		if t, _, ok := strings.Cut(z.File[0].Name, "/"); ok {
			pre = t + "/"
			for _, f := range z.File {
				if !strings.HasPrefix(f.Name, pre) {
					pre = ""
					break
				}
			}
		}
	}
	var total int64
	for _, f := range z.File {
		nom := strings.TrimPrefix(f.Name, pre)
		if nom == "" || strings.HasSuffix(nom, "/") {
			continue
		}
		if f.Mode()&os.ModeType != 0 {
			continue
		}
		if strings.Contains(nom, "\\") || strings.Contains(nom, ":") || !filepath.IsLocal(filepath.FromSlash(nom)) || path.Clean(nom) != nom {
			return fmt.Errorf("Ce ZIP contient un chemin interdit : %q", nom)
		}
		if total += int64(f.UncompressedSize64); total > maxSortie {
			return errors.New("Ce projet est trop gros une fois déballé.")
		}
		but := filepath.Join(vers, filepath.FromSlash(nom))
		if err := os.MkdirAll(filepath.Dir(but), 0o755); err != nil {
			return err
		}
		i, err := f.Open()
		if err != nil {
			return errors.New("Ce ZIP est abîmé.")
		}
		m := os.FileMode(0o644)
		if f.Mode()&0o111 != 0 || path.Base(nom) == "gradlew" || path.Base(nom) == "configure" {
			m = 0o755
		}
		o, err := os.OpenFile(but, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, m)
		if err != nil {
			i.Close()
			return err
		}
		_, err = io.Copy(o, io.LimitReader(i, int64(f.UncompressedSize64)+1))
		i.Close()
		if e := o.Close(); err != nil || e != nil {
			return errors.New("Ce ZIP est abîmé ou le disque est plein.")
		}
	}
	return nil
}
