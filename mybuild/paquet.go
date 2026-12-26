package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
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
	im, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return icone
	}
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	m := max(w, h)
	o := image.NewNRGBA(image.Rect(0, 0, cote, cote))
	for y := range cote {
		for x := range cote { // moyenne des pixels couverts, l'image centrée dans un carré
			x0, x1 := x*m/cote-(m-w)/2, max((x+1)*m/cote, x*m/cote+1)-(m-w)/2
			y0, y1 := y*m/cote-(m-h)/2, max((y+1)*m/cote, y*m/cote+1)-(m-h)/2
			var r, g, bl, a, n uint64
			for v := y0; v < y1; v++ {
				for u := x0; u < x1; u++ {
					n++
					if u >= 0 && v >= 0 && u < w && v < h {
						c := color.NRGBA64Model.Convert(im.At(b.Min.X+u, b.Min.Y+v)).(color.NRGBA64)
						r, g, bl, a = r+uint64(c.R)*uint64(c.A), g+uint64(c.G)*uint64(c.A), bl+uint64(c.B)*uint64(c.A), a+uint64(c.A)
					}
				}
			}
			if a > 0 {
				o.SetNRGBA(x, y, color.NRGBA{uint8(r / a >> 8), uint8(g / a >> 8), uint8(bl / a >> 8), uint8(a / n >> 8)})
			}
		}
	}
	var z bytes.Buffer
	(&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&z, o)
	return z.Bytes()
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
	titre := t.titre(site)
	nom := apprete(t.Depot.Nom, "application")
	id := strings.ToLower(t.Depot.Proprio + "." + t.Depot.Nom)
	t.dis(fmt.Sprintf("%d fichiers, titre « %s »", len(l), titre))
	but := filepath.Join(t.dossier, "sortie", nom)
	if cible == "android" {
		but += ".apk"
		if err := faitAPK(but, l, titre, paquetAndroid(t.Depot.Proprio, t.Depot.Nom), logo(site, 192)); err != nil {
			return nil, err
		}
		return t.range_([]string{but}, cible)
	}
	c := coqLin
	if cible == "windows" {
		c = coqWin
		but += ".exe"
	}
	g, err := gzip.NewReader(bytes.NewReader(c))
	if err != nil {
		return nil, err
	}
	prog, err := io.ReadAll(g)
	if err != nil {
		return nil, err
	}
	if cible == "windows" {
		mettreIcone(prog, logo(site, 256))
	}
	f, err := os.OpenFile(but, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err := f.Write(prog); err != nil {
		return nil, err
	}
	z := zip.NewWriter(f)
	z.SetOffset(int64(len(prog)))
	meta, _ := json.Marshal(map[string]string{"id": id, "titre": titre, "fait": time.Now().UTC().Format(time.RFC3339)})
	w, err := z.Create("mybuild.json")
	if err != nil {
		return nil, err
	}
	w.Write(meta)
	w, _ = z.Create("icone.png")
	w.Write(logo(site, 256))
	for n, p := range l {
		w, err := z.Create("www/" + n)
		if err != nil {
			return nil, err
		}
		s, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		_, err = io.Copy(w, s)
		s.Close()
		if err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, errors.New("Le disque est plein.")
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	return t.range_([]string{but}, cible)
}

// mettreIcone remplace l'image réservée dans la coquille Windows. La place est fixe : les octets en trop
// après la fin d'un PNG sont ignorés.
var marque = []byte("MYBUILD-ICONE-RESERVEE")

func mettreIcone(prog, png []byte) {
	i := bytes.Index(prog, marque)
	if i < 0 {
		return
	}
	// la marque est dans un bloc « tEXt » : le PNG commence 8 (signature) + 25 (IHDR) + 8 octets avant
	d := i - 41
	n := int(binary.LittleEndian.Uint32(prog[i+len(marque):]))
	if d < 0 || len(png) > n || !bytes.HasPrefix(prog[d:], []byte("\x89PNG")) {
		return
	}
	clear(prog[d : d+n])
	copy(prog[d:], png)
}
