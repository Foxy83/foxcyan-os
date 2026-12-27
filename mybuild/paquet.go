package main

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"html"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"foxcyan/mybuild/fabrique"
)

//go:embed coquille/coquille.exe.gz
var coqWin []byte

//go:embed coquille/coquille-linux.gz
var coqLin []byte

//go:embed icone.png
var icone []byte

var reTitre = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func (t *Travail) titre(site string) string {
	if m := reTitre.FindStringSubmatch(lisTexte(filepath.Join(site, "index.html"), 60000)); m != nil {
		s := strings.Join(strings.Fields(html.UnescapeString(m[1])), " ")
		if r := []rune(s); s != "" && len(r) <= 40 {
			return s
		}
	}
	return t.Depot.Nom
}

// logo cherche l'icône du projet et la met en PNG carré.
func logo(site string, cote int) []byte {
	src := icone
	for _, n := range []string{"icon-512.png", "icon.png", "logo512.png", "logo.png", "icon-192.png", "logo192.png", "apple-touch-icon.png", "favicon.png", "assets/icon.png", "assets/logo.png", "images/logo.png", "img/logo.png", "assets/img/logo.png", "icons/icon-512x512.png"} {
		if b, err := os.ReadFile(filepath.Join(site, filepath.FromSlash(n))); err == nil && len(b) < 8<<20 {
			if c, _, err := image.DecodeConfig(bytes.NewReader(b)); err == nil && c.Width >= 48 && c.Height >= 48 && c.Width <= 4096 && c.Height <= 4096 {
				src = b
				break
			}
		}
	}
	b, err := fabrique.Icone(src, cote)
	if err != nil {
		return icone
	}
	return b
}

var interdits = map[string]bool{"node_modules": true, ".git": true, ".github": true, ".vscode": true, ".idea": true}

// fichiersSite liste les fichiers à mettre dans l'application, sans les dossiers cachés ni les secrets.
func fichiersSite(site string) (map[string]string, error) {
	l := map[string]string{}
	var tot int64
	err := filepath.WalkDir(site, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != site && (interdits[e.Name()] || strings.HasPrefix(e.Name(), ".")) {
			if e.IsDir() && e.Name() != ".well-known" {
				return filepath.SkipDir
			}
			return nil
		}
		if e.Type().IsRegular() {
			i, err := e.Info()
			if err != nil {
				return err
			}
			if tot += i.Size(); tot > 1<<30 {
				return errors.New("Ce site est trop gros pour devenir une application, 1 Go au plus.")
			}
			r, _ := filepath.Rel(site, p)
			l[filepath.ToSlash(r)] = p
		}
		return nil
	})
	return l, err
}

func (t *Travail) emballe(site, cible string) ([]string, error) {
	l, err := fichiersSite(site)
	if err != nil {
		return nil, err
	}
	if l["index.html"] == "" {
		return nil, errors.New("Il manque la page index.html.")
	}
	f := fabrique.Fiche{Id: paquetAndroid(t.Depot.Proprio, t.Depot.Nom), Titre: t.titre(site), Dev: t.Depot.Proprio, Code: uint32(time.Now().Unix() / 60), Version: time.Now().Format("2006.1.2")}
	if err := f.Verifie(); err != nil {
		return nil, err
	}
	t.dis(fmt.Sprintf("%d fichiers, titre « %s »", len(l), f.Titre))
	noms := make([]string, 0, len(l))
	for n := range l {
		noms = append(noms, n)
	}
	slices.Sort(noms)
	var e []fabrique.Entree
	for _, n := range noms {
		p := l[n]
		e = append(e, fabrique.Entree{Nom: n, Lis: func() ([]byte, error) { return os.ReadFile(p) }})
	}
	// le fichier garde le nom du dépôt
	return nil, t.assemble(f, e, logo(site, 512), cible)
}

func paquetAndroid(a, b string) string {
	f := func(s string) string {
		var o strings.Builder
		for _, r := range strings.ToLower(s) {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				o.WriteRune(r)
			} else {
				o.WriteByte('_')
			}
		}
		s = o.String()
		if len(s) > 36 {
			s = s[:36]
		}
		return "a" + s // jamais un chiffre ni un mot réservé en premier
	}
	return "fr.foxcyan.application." + f(a) + "." + f(b)
}
