// MyBuild compile un projet MyGit sur l'ordinateur de l'utilisateur.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const version = "1.0.0"

//go:embed ui
var ui embed.FS

var (
	verrou  sync.Mutex
	travail *Travail
)

func nouveau(d Depot) *Travail {
	x := make([]byte, 5)
	rand.Read(x)
	p := filepath.Join(donnees(), "projets", hex.EncodeToString(x))
	return &Travail{Depot: d, Etat: "prepare", Etape: "Lecture du projet", dossier: p, racine: filepath.Join(p, "code"), Recettes: []Recette{}, Fichiers: []Fichier{}}
}

// menage retire les anciens projets : seul le résultat, dans Téléchargements, reste.
func menage() {
	l, _ := os.ReadDir(filepath.Join(donnees(), "projets"))
	for _, e := range l {
		if i, err := e.Info(); err == nil && time.Since(i.ModTime()) > 48*time.Hour {
			enleve(filepath.Join(donnees(), "projets", e.Name()))
		}
	}
}
func enleve(p string) { // le cache de Go est en lecture seule
	filepath.Walk(p, func(c string, i os.FileInfo, err error) error {
		if err == nil && i.IsDir() {
			os.Chmod(c, 0o755)
		}
		return nil
	})
	os.RemoveAll(p)
}

func (t *Travail) prepare(f func() error) {
	err := os.MkdirAll(t.racine, 0o755)
	if err == nil {
		err = f()
	}
	var r []Recette
	if err == nil {
		if r = detecte(t.racine); len(r) == 0 {
			err = errors.New("Je n’ai rien trouvé à compiler dans ce projet. MyBuild reconnaît Go, Rust, C, C++, CMake, .NET, Python, Node.js, les sites avec une page index.html et les projets Android.")
			if s := lisTexte(filepath.Join(t.racine, "manifest.json"), 100000); strings.Contains(s, "manifest_version") {
				err = errors.New("Ce projet est une extension de navigateur : elle se compile directement sur sa page MyGit, onglet « Compiler extension ».")
			}
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if err != nil {
		t.Etat, t.Erreur = "erreur", err.Error()
		return
	}
	t.Etat, t.Etape, t.Recettes = "pret", "", r
}

func main() {
	args := os.Args[1:]
	if x := os.Getenv("MYBUILD_MYGIT"); x != "" { // pour les essais
		base = strings.TrimRight(x, "/")
	}
	if len(args) > 0 && args[0] == "--compile" {
		os.Exit(enLigne(args[1:]))
	}
	lien := ""
	if len(args) > 0 {
		if args[0] == "--version" {
			fmt.Println("MyBuild " + version)
			return
		}
		if d, err := lisLien(args[0]); err == nil {
			lien = d.Adresse
			if d.Branche != "" {
				lien += "/tree/" + d.Branche
			}
		}
	}
	os.MkdirAll(donnees(), 0o755)
	go menage()
	e, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	x := make([]byte, 24)
	rand.Read(x)
	jeton, hote := hex.EncodeToString(x), e.Addr().String()
	u := "http://" + hote + "/#" + jeton
	if lien != "" {
		u += "," + lien
	}
	if os.Getenv("MYBUILD_MUET") != "" {
		fmt.Println(u)
	} else {
		ouvre(u)
	}
	var dernier atomic.Int64
	dernier.Store(time.Now().Add(2 * time.Minute).Unix())
	go func() { // plus de page et rien en cours : MyBuild se ferme
		for {
			time.Sleep(5 * time.Second)
			verrou.Lock()
			t := travail
			verrou.Unlock()
			occupe := false
			if t != nil {
				t.mu.Lock()
				occupe = t.Etat == "compile" || t.Etat == "prepare"
				t.mu.Unlock()
			}
			if !occupe && time.Now().Unix() > dernier.Load() {
				os.Exit(0)
			}
		}
	}()
	http.Serve(e, service(jeton, hote, func() { dernier.Store(time.Now().Add(90 * time.Second).Unix()) }))
}

// service : l'interface. Elle ne répond qu'à cet ordinateur, et seulement à la page qui connaît le jeton.
func service(jeton, hote string, vu func()) http.Handler {
	dit := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	rate := func(w http.ResponseWriter, s string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]string{"message": s})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != hote {
			http.Error(w, "", 421)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			n, g := strings.TrimPrefix(r.URL.Path, "/"), "text/html; charset=utf-8"
			switch n {
			case "":
				n = "index.html"
			case "ui.css":
				g = "text/css; charset=utf-8"
			case "ui.js":
				g = "text/javascript; charset=utf-8"
			case "icone.png":
				w.Header().Set("Content-Type", "image/png")
				w.Write(icone)
				return
			default:
				http.NotFound(w, r)
				return
			}
			b, _ := ui.ReadFile("ui/" + n)
			w.Header().Set("Content-Type", g)
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; form-action 'none'; base-uri 'none'; frame-ancestors 'none'")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Write(b)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-MyBuild")), []byte(jeton)) != 1 {
			http.Error(w, "", 403)
			return
		}
		vu()
		verrou.Lock()
		t := travail
		verrou.Unlock()
		var q struct {
			Lien, Recette string
			Cibles        []string
			De            int
		}
		a := strings.TrimPrefix(r.URL.Path, "/api/")
		if a != "zip" && r.Method == "POST" {
			if json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&q) != nil {
				rate(w, "Demande illisible.")
				return
			}
		}
		if r.Method != "POST" {
			http.Error(w, "", 405)
			return
		}
		occupe := func() bool {
			if t == nil {
				return false
			}
			t.mu.Lock()
			defer t.mu.Unlock()
			return t.Etat == "compile" || t.Etat == "prepare"
		}
		switch a {
		case "etat":
			o := map[string]any{"version": version, "systeme": ici, "menu": menuFait(), "sortie": filepath.Join(telechargements(), "MyBuild")}
			if t == nil {
				o["travail"] = nil
				dit(w, o)
				return
			}
			t.mu.Lock()
			o["travail"] = t
			i := max(0, min(q.De-t.jete, len(t.journal)))
			o["lignes"], o["suite"] = t.journal[i:], t.jete+len(t.journal)
			b, _ := json.Marshal(o)
			t.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.Write(b)
		case "ouvre", "zip":
			if occupe() {
				rate(w, "Une compilation est déjà en cours.")
				return
			}
			var n *Travail
			if a == "ouvre" {
				d, err := lisLien(q.Lien)
				if err != nil {
					rate(w, err.Error())
					return
				}
				n = nouveau(d)
				go n.prepare(func() error { return prendsDepot(context.Background(), &n.Depot, n.racine) })
			} else {
				b, err := io.ReadAll(io.LimitReader(r.Body, maxZip+1))
				if err != nil || len(b) > maxZip {
					rate(w, "Ce ZIP est trop gros, 600 Mo au plus.")
					return
				}
				n = nouveau(Depot{Proprio: "local", Nom: apprete(strings.TrimSuffix(filepath.Base(r.URL.Query().Get("nom")), ".zip"), "projet"), Branche: "fichier ZIP"})
				go n.prepare(func() error { return deballe(bytes.NewReader(b), int64(len(b)), n.racine, true) })
			}
			verrou.Lock()
			travail = n
			verrou.Unlock()
			if t != nil {
				go enleve(t.dossier)
			}
			dit(w, true)
		case "plan": // ce qui va être lancé et téléchargé, montré avant d'accepter
			type o struct {
				Nom, Source string
				Taille      int
			}
			l := []o{}
			for _, x := range t.recette(q.Recette).Outils {
				if chemin(x) == "" {
					l = append(l, o{outils[x].Nom, outils[x].Source, outils[x].Taille})
				}
			}
			dit(w, map[string]any{"outils": l, "isole": t != nil && t.isolable() != ""})
		case "compile":
			c := t.recette(q.Recette)
			if c.ID == "" || len(q.Cibles) == 0 || slices.ContainsFunc(q.Cibles, func(x string) bool { return !slices.Contains(c.Cibles, x) }) {
				rate(w, "Choisis au moins un système.")
				return
			}
			if occupe() {
				rate(w, "Une compilation est déjà en cours.")
				return
			}
			ctx, stop := context.WithTimeout(context.Background(), 2*time.Hour)
			t.mu.Lock()
			t.Etat, t.Erreur, t.Fichiers, t.arrete, t.nodeFait = "compile", "", []Fichier{}, stop, false
			t.mu.Unlock()
			go func() { defer stop(); t.construit(ctx, c, q.Cibles) }()
			dit(w, true)
		case "arrete":
			if t != nil && t.arrete != nil {
				t.arrete()
			}
			dit(w, true)
		case "dossier":
			if t != nil && t.Sortie != "" {
				ouvre(t.Sortie)
			}
			dit(w, true)
		case "menu":
			if err := menu(); err != nil {
				rate(w, "Impossible d’ajouter MyBuild au menu : "+err.Error())
				return
			}
			dit(w, true)
		case "vide":
			os.RemoveAll(dossierOutils())
			dit(w, true)
		case "quitte":
			if t != nil && t.arrete != nil {
				t.arrete()
			}
			dit(w, true)
			go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
		default:
			http.NotFound(w, r)
		}
	})
}

func (t *Travail) recette(id string) Recette {
	if t != nil {
		t.mu.Lock()
		defer t.mu.Unlock()
		for _, r := range t.Recettes {
			if r.ID == id {
				return r
			}
		}
	}
	return Recette{}
}

// enLigne : mybuild --compile <lien ou dossier.zip> [windows,linux,android] [recette]
func enLigne(a []string) int {
	if len(a) == 0 {
		fmt.Println("Usage : mybuild --compile <lien MyGit ou fichier.zip> [windows,linux,android] [numéro de la recette]")
		return 2
	}
	var t *Travail
	if strings.HasSuffix(a[0], ".zip") {
		t = nouveau(Depot{Proprio: "local", Nom: apprete(strings.TrimSuffix(filepath.Base(a[0]), ".zip"), "projet")})
		t.prepare(func() error {
			b, err := os.ReadFile(a[0])
			if err != nil {
				return errors.New("Ce fichier n’existe pas.")
			}
			return deballe(bytes.NewReader(b), int64(len(b)), t.racine, true)
		})
	} else {
		d, err := lisLien(a[0])
		if err != nil {
			fmt.Println(err)
			return 2
		}
		t = nouveau(d)
		t.prepare(func() error { return prendsDepot(context.Background(), &t.Depot, t.racine) })
	}
	defer enleve(t.dossier)
	if t.Etat == "erreur" {
		fmt.Println(t.Erreur)
		return 1
	}
	i := 0
	if len(a) > 2 {
		fmt.Sscan(a[2], &i)
	}
	for k, r := range t.Recettes {
		m := " "
		if k == i {
			m = "*"
		}
		fmt.Println(m, k, r.Titre, r.Cibles)
	}
	if i < 0 || i >= len(t.Recettes) {
		return 2
	}
	c := []string{runtime.GOOS}
	if len(a) > 1 {
		c = strings.Split(a[1], ",")
	}
	for _, x := range c {
		if !slices.Contains(t.Recettes[i].Cibles, x) {
			fmt.Println("Cible impossible :", x)
			return 2
		}
	}
	fin := make(chan bool)
	go func() {
		n := 0
		for {
			t.mu.Lock()
			for ; n < t.jete+len(t.journal); n++ {
				if n >= t.jete {
					fmt.Println(t.journal[n-t.jete])
				}
			}
			e := t.Etat
			t.mu.Unlock()
			if e == "fini" || e == "erreur" {
				close(fin)
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()
	t.construit(context.Background(), t.Recettes[i], c)
	<-fin
	for _, f := range t.Fichiers {
		fmt.Println(filepath.Join(t.Sortie, f.Nom), f.Taille, f.Empreinte)
	}
	if t.Etat != "fini" {
		return 1
	}
	return 0
}
