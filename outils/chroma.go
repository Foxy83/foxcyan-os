package main

// Lumières : tout le matériel d'un coup, dans une seule couleur (#00FFFF d'origine) ou avec un effet.
// Windows : service Chroma officiel (Synapse). Linux : OpenRazer et OpenRGB, s'ils sont là.
import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type rgb [3]float64
type reglageC struct {
	Effet   string  `json:"effet"`
	Couleur string  `json:"couleur"`
	Vitesse float64 `json:"vitesse"`
	Lum     float64 `json:"lum"`
	On      bool    `json:"on"`
	Intro   bool    `json:"intro"` // le chargement qui remplit le clavier à l'ouverture de la session
	monte   float64 // avancement du chargement en cours, 0 : aucun
}

// durée du chargement : la lumière traverse le matériel, tout s'éclaire, puis l'effet choisi prend la suite
const dureeIntro = 2.6

var ch struct {
	sync.Mutex
	r    reglageC
	va   bool
	app  []M
	stop chan struct{}
	chg  bool
	voir time.Time // chargement demandé depuis l'appli ou à l'ouverture de la session
}

func fichierC() string {
	d, _ := os.UserConfigDir()
	if d == "" {
		return ""
	}
	return filepath.Join(d, dossierFx, "chroma.json")
}
func litC() reglageC {
	r := reglageC{Effet: "statique", Couleur: "#00ffff", Vitesse: 1, Lum: 1, On: true, Intro: true}
	if b, e := os.ReadFile(fichierC()); e == nil {
		json.Unmarshal(b, &r)
	}
	return r
}
func couleur(s string) rgb {
	v, e := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if e != nil {
		v = 0x00ffff
	}
	return rgb{float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255)}
}
func teinte(h float64) rgb {
	h = math.Mod(h, 1) * 6
	x := 255 * (1 - math.Abs(math.Mod(h, 2)-1))
	return []rgb{{255, x, 0}, {x, 255, 0}, {0, 255, x}, {0, x, 255}, {x, 0, 255}, {255, 0, x}}[int(h)%6]
}

// couleur d'une lumière placée à p (0 à 1) à l'instant t
func (r reglageC) a(p, t float64) rgb {
	if r.monte > 0 {
		return r.charge(p)
	}
	c := couleur(r.Couleur)
	k := r.Lum
	t *= r.Vitesse
	switch r.Effet {
	case "eteint":
		k = 0
	case "respire":
		k *= 0.08 + 0.92*(0.5-0.5*math.Cos(t*2))
	case "vague":
		k *= 0.12 + 0.88*math.Pow(0.5+0.5*math.Sin((p*1.5-t*0.5)*2*math.Pi), 2)
	case "spectre":
		c = teinte(t * 0.12)
	case "arc":
		c = teinte(p + t*0.2)
	}
	return rgb{c[0] * k, c[1] * k, c[2] * k}
}
func (r reglageC) charge(p float64) rgb {
	c, k := couleur(r.Couleur), 0.0
	if r.Effet == "eteint" || r.Effet == "spectre" || r.Effet == "arc" {
		c = couleur("#00ffff")
	}
	if tete := r.monte / 0.8 * 1.08; r.monte < 0.8 {
		if p <= tete {
			k = 0.3 + 0.7*math.Exp(-(tete-p)*9) // la tête brille, la partie remplie reste douce
		} else {
			k = 0.02
		}
	} else {
		k = 1 - 0.7*math.Abs(math.Cos((r.monte-0.8)/0.2*math.Pi)) // tout s'allume d'un coup
	}
	k *= max(0.3, r.Lum)
	return rgb{c[0] * k, c[1] * k, c[2] * k}
}
func (r reglageC) fixe() bool { return r.Effet == "statique" || r.Effet == "eteint" }

func chroma(d Demande) M {
	ch.Lock()
	defer ch.Unlock()
	if d.K == "met" {
		ch.r = reglageC{Effet: d.Effet, Couleur: d.Couleur, Vitesse: min(4, max(0.2, d.Vitesse)), Lum: min(1, max(0, d.Lum)), On: d.On, Intro: d.Intro}
		b, _ := json.Marshal(ch.r)
		if f := fichierC(); f != "" && len(d.L) == 0 { // « essai » : montré sans être gardé
			os.MkdirAll(filepath.Dir(f), 0755)
			os.WriteFile(f, b, 0644)
			demarreC(ch.r.On)
		}
		ch.chg = true
		if !ch.va {
			lance()
		}
	} else if ch.r.Effet == "" {
		ch.r = litC()
	}
	if d.K == "charge" { // « Voir » : le chargement tout de suite
		ch.voir = time.Now()
		if ch.r.On && !ch.va {
			lance()
		}
	}
	return M{"reglage": ch.r, "appareils": vide(ch.app), "va": ch.va}
}

type pont interface {
	appareils() []M
	pose(r reglageC, t float64) error
	ferme()
}

func lance() {
	ch.va = true
	ch.stop = make(chan struct{})
	go func() {
		var ps []pont
		essai := time.Time{}
		t0 := time.Now()
		sig := time.Time{}
		for {
			if service && occupeC() {
				for _, p := range ps {
					p.ferme()
				}
				ps = nil
				for occupeC() {
					time.Sleep(time.Second)
				}
				ch.Lock()
				ch.r, ch.chg, ch.voir = litC(), true, time.Time{}
				ch.Unlock()
				essai = time.Time{}
			} else if !service && time.Since(sig) > 2*time.Second {
				sig = time.Now()
				os.MkdirAll(filepath.Dir(signalC()), 0755)
				os.WriteFile(signalC(), nil, 0644)
			}
			ch.Lock()
			r, chg := ch.r, ch.chg
			ch.chg = false
			if !ch.voir.IsZero() && len(ps) > 0 {
				if time.Since(ch.voir) > 20*time.Second { // demandé avant que le matériel réponde
					ch.voir = time.Now()
				}
				if r.monte = time.Since(ch.voir).Seconds() / dureeIntro; r.monte >= 1 {
					r.monte, ch.voir, chg = 0, time.Time{}, true
				} else {
					r.monte = max(r.monte, 0.001)
				}
			}
			ch.Unlock()
			if !r.On {
				for _, p := range ps {
					p.ferme()
				}
				ch.Lock()
				ch.va, ch.app = false, nil
				ch.Unlock()
				return
			}
			if len(ps) == 0 && time.Since(essai) > 15*time.Second {
				ps = ponts()
				essai = time.Now()
				chg = true
				l := []M{}
				for _, p := range ps {
					l = append(l, p.appareils()...)
				}
				ch.Lock()
				if !ch.voir.IsZero() {
					ch.voir = time.Now()
				}
				ch.app = l
				ch.Unlock()
			}
			if chg || r.monte > 0 || !r.fixe() || time.Since(t0).Milliseconds()%2000 < 80 {
				var k []pont
				for _, p := range ps {
					if p.pose(r, time.Since(t0).Seconds()) == nil {
						k = append(k, p)
					} else {
						p.ferme()
					}
				}
				ps = k
			}
			time.Sleep(66 * time.Millisecond)
		}
	}()
}

// L'appli MyChroma ouverte a la main sur les lumières : elle le signale, et le service attend qu'elle ait fini.
func signalC() string { return strings.TrimSuffix(fichierC(), ".json") + ".ouvert" }
func occupeC() bool {
	i, e := os.Stat(signalC())
	return e == nil && time.Since(i.ModTime()) < 5*time.Second
}

var service bool

func chromaService() {
	service = true
	r := litC()
	if !r.On {
		return
	}
	ch.Lock()
	ch.r, ch.chg = r, true
	if r.Intro {
		ch.voir = time.Now()
	}
	lance()
	ch.Unlock()
	if chromaUneFois(r) {
		time.Sleep(20 * time.Second)
		return
	}
	select {}
}

/* ---- OpenRGB : cartes mères, mémoire, ventilateurs, claviers de toutes marques ---- */
type openrgb struct {
	c    net.Conn
	n    []int
	noms []string
	pos  [][]float64 // place de chaque lumière, de gauche (0) à droite (1)
}

func (o *openrgb) env(dev, cmd uint32, d []byte) error {
	h := make([]byte, 16, 16+len(d))
	copy(h, "ORGB")
	binary.LittleEndian.PutUint32(h[4:], dev)
	binary.LittleEndian.PutUint32(h[8:], cmd)
	binary.LittleEndian.PutUint32(h[12:], uint32(len(d)))
	o.c.SetDeadline(time.Now().Add(3 * time.Second))
	_, e := o.c.Write(append(h, d...))
	return e
}
func (o *openrgb) lit(cmd uint32) ([]byte, error) {
	for {
		h := make([]byte, 16)
		if _, e := io.ReadFull(o.c, h); e != nil {
			return nil, e
		}
		n := binary.LittleEndian.Uint32(h[12:])
		if string(h[:4]) != "ORGB" || n > 4<<20 {
			return nil, fmt.Errorf("réponse illisible")
		}
		b := make([]byte, n)
		if _, e := io.ReadFull(o.c, b); e != nil {
			return nil, e
		}
		if binary.LittleEndian.Uint32(h[8:]) == cmd {
			return b, nil
		}
	}
}

type lecture struct {
	b []byte
	i int
}

func (l *lecture) u16() int { v := binary.LittleEndian.Uint16(l.b[l.i:]); l.i += 2; return int(v) }
func (l *lecture) u32() int { v := binary.LittleEndian.Uint32(l.b[l.i:]); l.i += 4; return int(v) }
func (l *lecture) s() string {
	n := l.u16()
	v := string(bytes.TrimRight(l.b[l.i:l.i+n], "\x00"))
	l.i += n
	return v
}
func fiche1(b []byte) (nom string, n int, pos []float64, err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("fiche illisible")
		}
	}()
	l := &lecture{b, 8}
	nom = l.s()
	for i := 0; i < 4; i++ {
		l.s()
	}
	m := l.u16()
	l.u32()
	for ; m > 0; m-- {
		l.s()
		l.i += 9 * 4
		l.i += 4 * l.u16()
	}
	for z := l.u16(); z > 0; z-- {
		l.s()
		l.i += 12
		k := l.u32()
		q := make([]float64, k)
		for i := range q {
			q[i] = (float64(i) + 0.5) / float64(max(1, k))
		}
		if m := l.u16(); m >= 8 { // plan des touches : lignes, colonnes, numéro de chaque lumière
			h, w := l.u32(), l.u32()
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					if v := l.u32(); v < k {
						q[v] = (float64(x) + 0.5) / float64(w)
					}
				}
			}
		} else {
			l.i += m
		}
		n += k
		pos = append(pos, q...)
	}
	return
}
func ouvreRGB() pont {
	c, e := net.DialTimeout("tcp", "127.0.0.1:6742", 700*time.Millisecond)
	if e != nil {
		return nil
	}
	o := &openrgb{c: c}
	if o.env(0, 50, []byte("Foxcyan\x00")) != nil || o.env(0, 0, nil) != nil {
		c.Close()
		return nil
	}
	b, e := o.lit(0)
	if e != nil || len(b) < 4 {
		c.Close()
		return nil
	}
	for i := 0; i < int(binary.LittleEndian.Uint32(b)) && i < 64; i++ {
		n, k, q := "", 0, []float64(nil)
		if o.env(uint32(i), 1, nil) == nil {
			if x, e := o.lit(1); e == nil {
				n, k, q, _ = fiche1(x)
			}
		}
		o.n, o.noms, o.pos = append(o.n, k), append(o.noms, n), append(o.pos, q)
		o.env(uint32(i), 1100, nil)
	}
	return o
}
func (o *openrgb) appareils() (l []M) {
	for i, n := range o.noms {
		l = append(l, M{"nom": n, "n": o.n[i], "par": "OpenRGB"})
	}
	return
}
func (o *openrgb) pose(r reglageC, t float64) error {
	for i, n := range o.n {
		if n == 0 {
			continue
		}
		d := make([]byte, 6+4*n)
		binary.LittleEndian.PutUint32(d, uint32(len(d)))
		binary.LittleEndian.PutUint16(d[4:], uint16(n))
		for k := 0; k < n; k++ {
			p := float64(k) / float64(n)
			if len(o.pos[i]) == n {
				p = o.pos[i][k]
			}
			c := r.a(p, t)
			d[6+4*k], d[7+4*k], d[8+4*k] = byte(c[0]), byte(c[1]), byte(c[2])
		}
		if e := o.env(uint32(i), 1050, d); e != nil {
			return e
		}
	}
	return nil
}
func (o *openrgb) ferme() { o.c.Close() }

/* ---- Chroma de Razer sous Windows : service local officiel ---- */
type razer struct {
	u   string
	der time.Time
	cl  *http.Client
}

func (z *razer) env(m, u string, v any) (M, error) {
	b, _ := json.Marshal(v)
	q, _ := http.NewRequest(m, u, bytes.NewReader(b))
	q.Header.Set("Content-Type", "application/json")
	p, e := z.cl.Do(q)
	if e != nil {
		return nil, e
	}
	defer p.Body.Close()
	r := M{}
	json.NewDecoder(io.LimitReader(p.Body, 1<<16)).Decode(&r)
	return r, nil
}

var typesRazer = []string{"keyboard", "mouse", "mousepad", "headset", "keypad", "chromalink"}

func ouvreRazer() pont {
	z := &razer{cl: &http.Client{Timeout: 2 * time.Second}}
	r, e := z.env("POST", "http://localhost:54235/razer/chromasdk", M{"title": "Foxcyan Chroma", "description": "Tout le matériel aux couleurs de Foxcyan", "author": M{"name": "Foxcyan", "contact": "https://foxcyan.fr"}, "device_supported": typesRazer, "category": "application"})
	if e != nil {
		return nil
	}
	z.u, _ = r["uri"].(string)
	if !strings.HasPrefix(z.u, "http://localhost:") {
		return nil
	}
	time.Sleep(1200 * time.Millisecond) // le service refuse les premières couleurs trop tôt
	return z
}
func (z *razer) appareils() []M {
	return []M{{"nom": "Matériel Razer Chroma", "n": 0, "par": "Synapse"}}
}
func bgr(c rgb) int { return int(c[2])<<16 | int(c[1])<<8 | int(c[0]) }
func (z *razer) pose(r reglageC, t float64) error {
	if time.Since(z.der) > time.Second {
		if _, e := z.env("PUT", z.u+"/heartbeat", nil); e != nil {
			return e
		}
		z.der = time.Now()
	}
	for i, k := range typesRazer {
		v := M{"effect": "CHROMA_STATIC", "param": M{"color": bgr(r.a(float64(i)/6, t))}}
		if k == "keyboard" && (r.monte > 0 || r.Effet == "vague" || r.Effet == "arc") {
			g := make([][]int, 6)
			for y := range g {
				g[y] = make([]int, 22)
				for x := range g[y] {
					g[y][x] = bgr(r.a(float64(x)/22, t))
				}
			}
			v = M{"effect": "CHROMA_CUSTOM", "param": g}
		}
		if _, e := z.env("PUT", z.u+"/"+k, v); e != nil {
			return e
		}
	}
	return nil
}
func (z *razer) ferme() { z.env("DELETE", z.u, nil) }
