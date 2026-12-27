package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"foxcyan/mybuild/fabrique"
)

// Une adresse web devient une application.

func deDonnees(s string) ([]byte, error) {
	_, b, ok := strings.Cut(s, ";base64,")
	if !ok || !strings.HasPrefix(s, "data:image/") {
		return nil, errors.New("Choisis une icône.")
	}
	return base64.StdEncoding.DecodeString(b)
}

func (t *Travail) appli(ctx context.Context, f fabrique.Fiche, icone string, cibles []string) {
	t.termine(ctx, func() error {
		ic, err := deDonnees(icone)
		if err != nil {
			return err
		}
		if err := f.Verifie(); err != nil {
			return err
		}
		petite, err := fabrique.Icone(ic, 128)
		if err != nil {
			return err
		}
		t.fiche, t.icone = &f, "data:image/png;base64,"+base64.StdEncoding.EncodeToString(petite)
		t.dis("› " + f.Titre + " " + f.Version + ", " + f.Url)
		for _, c := range cibles {
			t.etape("Assemblage pour " + nomsCibles[c])
			if err := t.assemble(f, nil, ic, c); err != nil {
				return err
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
		return nil
	})
}

var nomsCibles = map[string]string{"windows": "Windows", "linux": "Linux", "android": "Android"}

// assemble fabrique et range l'application pour un système.
func (t *Travail) assemble(f fabrique.Fiche, site []fabrique.Entree, ic []byte, cible string) error {
	n := fabrique.NomFichier(f.Titre)
	d := filepath.Join(t.dossier, "sortie")
	os.MkdirAll(d, 0o755)
	met := func(nom string, b []byte) (string, error) {
		p := filepath.Join(d, nom)
		return p, os.WriteFile(p, b, 0o755)
	}
	var l []string
	aj := func(nom string, b []byte, err error) error {
		if err == nil {
			var p string
			if p, err = met(nom, b); err == nil {
				l = append(l, p)
			}
		}
		return err
	}
	var err error
	switch cible {
	case "android":
		k, e := cleAndroid(f.Dev)
		if e != nil {
			return e
		}
		b, e := fabrique.Android(f, site, ic, k)
		err = aj(n+".apk", b, e)
	case "windows":
		b, e := fabrique.Windows(coqWin, f, site, ic)
		err = aj(n+".exe", b, e)
	case "linux":
		prog, deb, tgz, e := fabrique.Linux(coqLin, f, site, ic)
		err = aj(n+"-linux.tar.gz", tgz, e)
		if err == nil {
			err = aj(n+"-linux.deb", deb, nil)
		}
		if err == nil && runtime.GOOS == "linux" {
			err = aj(n, prog, nil)
		}
	default:
		err = errors.New("Choisis au moins un système.")
	}
	if err != nil {
		return err
	}
	_, err = t.range_(l, cible)
	return err
}

var reBalise = regexp.MustCompile(`(?is)<(meta|link)\b[^>]*>`)
var reNoir = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// regarde lit la page d'accueil d'un site pour remplir la fiche : nom, couleur, icône.
func regarde(a string) (map[string]string, error) {
	u, err := url.Parse(a)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, errors.New("L’adresse du site doit commencer par https://")
	}
	c := &http.Client{Timeout: 15 * time.Second}
	lit := func(a string, max int64) ([]byte, *url.URL, error) {
		q, err := http.NewRequest("GET", a, nil)
		if err != nil {
			return nil, nil, err
		}
		q.Header.Set("User-Agent", "Mozilla/5.0 (compatible; MyBuild/"+version+")")
		r, err := c.Do(q)
		if err != nil {
			return nil, nil, errors.New("Ce site ne répond pas.")
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(r.Body, max))
		if r.StatusCode >= 400 {
			return b, r.Request.URL, errors.New("Ce site a répondu " + r.Status + ".")
		}
		return b, r.Request.URL, nil
	}
	b, fin, err := lit(a, 2<<20)
	if fin == nil {
		return nil, err
	}
	h := string(b)
	o := map[string]string{"url": fin.String(), "titre": "", "couleur": "", "description": "", "icone": ""}
	if m := reTitre.FindStringSubmatch(h); m != nil {
		o["titre"] = strings.Join(strings.Fields(html.UnescapeString(m[1])), " ")
	}
	att := func(b, n string) string {
		if m := regexp.MustCompile(`(?i)\b` + n + `\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`).FindStringSubmatch(b); m != nil {
			return html.UnescapeString(m[1] + m[2] + m[3])
		}
		return ""
	}
	type ic struct {
		t int
		u string
	}
	l := []ic{{0, "/favicon.png"}, {0, "/favicon.ico"}}
	for _, b := range reBalise.FindAllString(h, 400) {
		n, c, rel := strings.ToLower(att(b, "name")+att(b, "property")), att(b, "content"), strings.ToLower(att(b, "rel"))
		if n == "theme-color" && reNoir.MatchString(c) {
			o["couleur"] = c
		}
		if c != "" && (n == "og:site_name" || n == "application-name" || n == "apple-mobile-web-app-title") {
			o["titre"] = c
		}
		if n == "description" {
			o["description"] = c
		}
		if strings.Contains(rel, "icon") && !strings.Contains(rel, "mask") && att(b, "href") != "" {
			t, _ := strconv.Atoi(strings.SplitN(strings.ToLower(att(b, "sizes")), "x", 2)[0])
			if strings.Contains(rel, "apple") && t == 0 {
				t = 170
			}
			l = append(l, ic{t, att(b, "href")})
		}
	}
	slices.SortStableFunc(l, func(a, b ic) int { return b.t - a.t })
	for i, x := range l {
		p, err := fin.Parse(x.u)
		if err != nil || i > 5 {
			continue
		}
		if b, _, err := lit(p.String(), 4<<20); err == nil && len(b) > 60 {
			t := http.DetectContentType(b)
			if bytes.Contains(b[:min(len(b), 600)], []byte("<svg")) {
				t = "image/svg+xml"
			}
			if strings.HasPrefix(t, "image/") {
				o["icone"] = "data:" + t + ";base64," + base64.StdEncoding.EncodeToString(b)
				break
			}
		}
	}
	return o, nil
}
