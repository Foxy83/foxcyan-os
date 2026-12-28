package fabrique

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Fiche : tout ce qui décrit une application. Elle est rangée dedans, et relue par sa coquille.
type Fiche struct {
	Id          string   `json:"id"` // fr.pseudo.projet
	Titre       string   `json:"titre"`
	Url         string   `json:"url"` // vide : le site est dans l'application
	Version     string   `json:"version"`
	Code        uint32   `json:"code"` // numéro qui monte à chaque version
	Dev         string   `json:"dev"`
	Description string   `json:"description"`
	Fond        string   `json:"fond"` // #rrggbb
	Orientation string   `json:"orientation"`
	Plein       bool     `json:"plein"`
	Dedans      bool     `json:"dedans"` // les liens vers d'autres sites restent dans l'application
	Permissions []string `json:"permissions"`
	Largeur     int      `json:"largeur"`
	Hauteur     int      `json:"hauteur"`
	Profil      string   `json:"profil,omitempty"` // connexion partagée avec d'autres applications
}

// Entree : un fichier du site, lu au dernier moment.
type Entree struct {
	Nom string
	Lis func() ([]byte, error)
}

var reId = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*){1,7}$`)
var reVersion = regexp.MustCompile(`^\d{1,5}(\.\d{1,5}){0,3}$`)
var mots = map[string]bool{"abstract": true, "assert": true, "boolean": true, "break": true, "byte": true, "case": true, "catch": true, "char": true, "class": true, "const": true, "continue": true, "default": true, "do": true, "double": true, "else": true, "enum": true, "extends": true, "false": true, "final": true, "finally": true, "float": true, "for": true, "goto": true, "if": true, "implements": true, "import": true, "in": true, "instanceof": true, "int": true, "interface": true, "long": true, "native": true, "new": true, "null": true, "package": true, "private": true, "protected": true, "public": true, "return": true, "short": true, "static": true, "strictfp": true, "super": true, "switch": true, "synchronized": true, "this": true, "throw": true, "throws": true, "transient": true, "true": true, "try": true, "void": true, "volatile": true, "while": true}

// Verifie complète la fiche et refuse ce qui donnerait une application cassée.
func (f *Fiche) Verifie() error {
	net := func(s string, n int) string {
		s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
			if r < 32 || r == 127 {
				return ' '
			}
			return r
		}, s)), " ")
		if r := []rune(s); len(r) > n {
			s = string(r[:n])
		}
		return s
	}
	f.Titre, f.Dev, f.Description = net(f.Titre, 40), net(f.Dev, 60), net(f.Description, 200)
	if f.Titre == "" {
		return errors.New("Donne un nom à ton application.")
	}
	if f.Url != "" {
		u, err := url.Parse(strings.TrimSpace(f.Url))
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
			return errors.New("L’adresse du site doit commencer par https://")
		}
		f.Url = u.String()
	}
	f.Id = strings.ToLower(strings.TrimSpace(f.Id))
	if !reId.MatchString(f.Id) || len(f.Id) > 100 {
		return errors.New("L’identifiant doit ressembler à fr.pseudo.monappli : des lettres sans accent, des chiffres et des points.")
	}
	for _, m := range strings.Split(f.Id, ".") {
		if mots[m] {
			return errors.New("Android réserve le mot « " + m + " » : choisis un autre identifiant.")
		}
	}
	if f.Version == "" {
		f.Version = "1.0.0"
	}
	if !reVersion.MatchString(f.Version) {
		return errors.New("La version s’écrit avec des chiffres et des points, par exemple 1.0.0")
	}
	if f.Code == 0 {
		f.Code = 1
	}
	if f.Code > 2100000000 {
		return errors.New("Le numéro de version est trop grand.")
	}
	if !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(f.Fond) {
		f.Fond = "#02070a"
	}
	if f.Largeur < 320 || f.Largeur > 4000 {
		f.Largeur = 1200
	}
	if f.Hauteur < 320 || f.Hauteur > 4000 {
		f.Hauteur = 800
	}
	return nil
}

func lisCouleur(s string) color.NRGBA {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func image0(b []byte) (image.Image, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || c.Width < 16 || c.Height < 16 || c.Width > 8192 || c.Height > 8192 {
		return nil, errors.New("L’icône doit être une image PNG, JPEG ou GIF.")
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	return im, err
}

// opaque : l'image remplit-elle ses quatre coins ?
func opaque(im image.Image) bool {
	b := im.Bounds()
	for _, p := range [][2]int{{b.Min.X, b.Min.Y}, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, {b.Max.X - 1, b.Max.Y - 1}} {
		if _, _, _, a := im.At(p[0], p[1]).RGBA(); a < 0xf000 {
			return false
		}
	}
	return true
}

// Icone met une image dans un carré PNG transparent.
func Icone(b []byte, cote int) ([]byte, error) {
	im, err := image0(b)
	if err != nil {
		return nil, err
	}
	return carre(im, cote, 1, color.NRGBA{}), nil
}

// carre centre l'image dans un carré de « cote » pixels, dont elle occupe la part demandée.
func carre(im image.Image, cote int, part float64, fond color.NRGBA) []byte {
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	m := float64(max(w, h)) / (float64(cote) * part)
	dx, dy := (float64(cote)-float64(w)/m)/2, (float64(cote)-float64(h)/m)/2
	o := image.NewNRGBA(image.Rect(0, 0, cote, cote))
	for y := range cote {
		for x := range cote { // moyenne des pixels couverts
			x0, x1 := int((float64(x)-dx)*m+1e6)-1e6, int((float64(x+1)-dx)*m+1e6)-1e6
			y0, y1 := int((float64(y)-dy)*m+1e6)-1e6, int((float64(y+1)-dy)*m+1e6)-1e6
			x1, y1 = max(x1, x0+1), max(y1, y0+1)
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
			} else if fond.A > 0 {
				o.SetNRGBA(x, y, fond)
			}
		}
	}
	var z bytes.Buffer
	(&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&z, o)
	return z.Bytes()
}

// NomFichier : le nom de l'application, sans rien qui gêne un système.
func NomFichier(s string) string {
	var o strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == '-' || r == '_' || r == '.':
			o.WriteRune(r)
		case strings.ContainsRune("àâäÀÂÄ", r):
			o.WriteByte('a')
		case strings.ContainsRune("éèêëÉÈÊË", r):
			o.WriteByte('e')
		case strings.ContainsRune("îïÎÏ", r):
			o.WriteByte('i')
		case strings.ContainsRune("ôöÔÖ", r):
			o.WriteByte('o')
		case strings.ContainsRune("ùûüÙÛÜ", r):
			o.WriteByte('u')
		case strings.ContainsRune("çÇ", r):
			o.WriteByte('c')
		case o.Len() > 0 && !strings.HasSuffix(o.String(), "-"):
			o.WriteByte('-')
		}
	}
	n := strings.Trim(o.String(), "-.")
	if n == "" {
		n = "application"
	}
	return n
}
