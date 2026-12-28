// Arcade : les jeux de PowerUp et les applications Foxcyan, dans un seul magasin.
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"foxcyan/mybuild/fenetre"
)

var (
	version = "1.0.0"
	essai   = "" // « oui » dans la version d'essai : les adresses viennent de l'environnement
)

//go:embed ui
var ui embed.FS

//go:embed icone-arcade.png
var icArcade []byte

func nomAppli() string { return "Arcade" }
func idAppli() string  { return "fr.foxcyan." + nomAppli() }
func icone() []byte {
	return icArcade
}

var basePowerup, baseApps = "https://powerup.foxcyan.fr", "https://apps.foxcyan.fr"

func main() {
	args := os.Args[1:]
	if essai == "oui" {
		if x := os.Getenv("BOUTIQUE_POWERUP"); x != "" {
			basePowerup = x
		}
		if x := os.Getenv("BOUTIQUE_APPS"); x != "" {
			baseApps = x
		}
	}
	lance := ""
	if len(args) > 0 {
		switch args[0] {
		case "--version":
			fmt.Println(nomAppli() + " " + version)
			return
		case "--fenetre": // la fenêtre d'un jeu en ligne : --fenetre adresse titre
			if len(args) < 3 || !strings.HasPrefix(args[1], "http://127.0.0.1:") {
				os.Exit(2)
			}
			os.Exit(fenetreJeu(args[1]+"#"+os.Getenv("BOUTIQUE_PARTIE"), args[2]))
		case "--lance":
			if len(args) > 1 {
				lance = args[1]
			}
		default:
			if u, err := url.Parse(args[0]); err == nil && (u.Scheme == "arcade" || u.Scheme == "myapps") {
				lance = strings.Trim(u.Opaque+u.Host+u.Path, "/")
			}
		}
	}
	if lance != "" && !reId.MatchString(lance) {
		lance = ""
	}
	os.MkdirAll(dossier(), 0o700)
	if autre(lance) { // déjà ouvert : il passe devant, ou lance ce qu'on lui demande
		return
	}
	e, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	x := make([]byte, 24)
	rand.Read(x)
	jeton, hote := hex.EncodeToString(x), e.Addr().String()
	os.WriteFile(filepath.Join(dossier(), "ouvert"), []byte(hote+" "+jeton), 0o600)
	defer os.Remove(filepath.Join(dossier(), "ouvert"))
	adressePage = "http://" + hote + "/#" + jeton
	lisEtat()
	lisCompte()
	go majCompte()
	go demarreSoi(lance == "")
	var dernier atomic.Int64
	dernier.Store(time.Now().Add(2 * time.Minute).Unix())
	go http.Serve(e, service(jeton, hote, func() { dernier.Store(time.Now().Add(90 * time.Second).Unix()) }))
	u := adressePage
	if lance != "" {
		u += "," + lance
	}
	if os.Getenv("BOUTIQUE_MUET") != "" {
		fmt.Println(u)
	} else if fenetre.Ouvre(u, fenetre.Options{Titre: nomAppli(), Id: idAppli(), Icone: icone(), Largeur: 1280, Hauteur: 820, Donnees: filepath.Join(dossier(), "fenetre")}) == nil {
		finit()
		os.Remove(filepath.Join(dossier(), "ouvert"))
		os.Exit(0)
	} else {
		secours(u)
	}
	for {
		time.Sleep(5 * time.Second)
		if !occupe() && time.Now().Unix() > dernier.Load() {
			os.Remove(filepath.Join(dossier(), "ouvert"))
			return
		}
	}
}

var adressePage string

// finit : la fenêtre est fermée. Les téléchargements s'arrêtent et reprendront ; un jeu en cours, lui, continue et son temps est compté.
func finit() {
	ferme.Store(true)
	magasin.stoppe()
	for {
		parties.Lock()
		n := len(parties.m)
		parties.Unlock()
		if n == 0 {
			break
		}
		time.Sleep(time.Second)
		select {
		case <-rouvre: // on relance Arcade pendant une partie
			ferme.Store(false)
			magasin.Lock()
			magasin.fini = false
			magasin.Unlock()
			magasin.suite()
			if fenetre.Ouvre(adressePage, fenetre.Options{Titre: nomAppli(), Id: idAppli(), Icone: icone(), Largeur: 1280, Hauteur: 820, Donnees: filepath.Join(dossier(), "fenetre")}) != nil {
				secours(adressePage)
			}
			ferme.Store(true)
			magasin.stoppe()
		default:
		}
	}
	envois.Wait()
}

var rouvre = make(chan bool, 1)
var ferme atomic.Bool

func autre(lance string) bool {
	b, err := os.ReadFile(filepath.Join(dossier(), "ouvert"))
	p := strings.Fields(string(b))
	if err != nil || len(p) != 2 || !strings.HasPrefix(p[0], "127.0.0.1:") {
		return false
	}
	c := &http.Client{Timeout: 3 * time.Second}
	d, _ := json.Marshal(map[string]string{"id": lance})
	q, err := http.NewRequest("POST", "http://"+p[0]+"/api/devant", bytes.NewReader(d))
	if err != nil {
		return false
	}
	q.Header.Set("X-Boutique", p[1])
	r, err := c.Do(q)
	if err != nil {
		return false
	}
	r.Body.Close()
	if r.StatusCode == 200 {
		devant(nomAppli())
		return true
	}
	return false
}

func fenetreJeu(u, titre string) int {
	if err := fenetre.Ouvre(u, fenetre.Options{Titre: titre, Id: idAppli(), Icone: icone(), Largeur: 1280, Hauteur: 760, Donnees: filepath.Join(dossier(), "fenetre-jeu")}); err != nil {
		secours(u)
		return 3
	}
	return 0
}

// dossier : les réglages, la liste de ce qui est installé et la connexion.
func dossier() string {
	d, err := os.UserConfigDir()
	if runtime.GOOS == "windows" {
		d, err = os.Getenv("LOCALAPPDATA"), nil
	}
	if x := os.Getenv("BOUTIQUE_DOSSIER"); essai == "oui" && x != "" {
		return filepath.Join(x, nomAppli())
	}
	if err != nil || d == "" {
		d = os.TempDir()
	}
	return filepath.Join(d, "Foxcyan", nomAppli())
}

type demandeUI struct {
	Id, Op, Texte, Lien, Lieu, Version string
	Note, Score                        int64
	Code, Titre                        string
	Data                               json.RawMessage
	Reglages                           *Reglages
	Nom                                string
	Etagere                            int64
}

// service : l'interface. Elle ne répond qu'à cet ordinateur, et seulement à la page qui connaît le jeton.
func service(jeton, hote string, vu func()) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dit := func(v any) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(v)
		}
		rate := func(err error) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		}
		if r.Host != hote {
			http.Error(w, "", 421)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			n := strings.TrimPrefix(r.URL.Path, "/")
			if n == "" {
				n = "index.html"
			}
			g := map[string]string{".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".png": "image/png", ".svg": "image/svg+xml", ".woff2": "font/woff2"}[filepath.Ext(n)]
			b, err := ui.ReadFile("ui/" + n)
			if n == "icone.png" {
				b, err = icone(), nil
			}
			if err != nil || g == "" {
				http.NotFound(w, r)
				return
			}
			if n == "index.html" {
				b = bytes.ReplaceAll(b, []byte("@NOM@"), []byte(nomAppli()))
			}
			w.Header().Set("Content-Type", g)
			w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data: "+basePowerup+" "+baseApps+" https://account.foxcyan.fr; connect-src 'self'; frame-src "+basePowerup+"; form-action 'none'; base-uri 'none'; frame-ancestors 'none'")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Write(b)
			return
		}
		if r.Method != "POST" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Boutique")), []byte(jeton)) != 1 {
			http.Error(w, "", 403)
			return
		}
		vu()
		var q demandeUI
		if json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&q) != nil {
			rate(fmt.Errorf("Demande illisible."))
			return
		}
		if q.Id != "" && !reId.MatchString(q.Id) {
			rate(fmt.Errorf("Demande illisible."))
			return
		}
		o, err := repond(strings.TrimPrefix(r.URL.Path, "/api/"), &q)
		if err != nil {
			rate(err)
			return
		}
		if o == nil {
			o = true
		}
		dit(o)
	})
}

func repond(a string, q *demandeUI) (any, error) {
	switch a {
	case "etat":
		return etatUI(), nil
	case "devant":
		if q.Id != "" {
			return nil, lance(q.Id)
		}
		if ferme.Load() {
			select {
			case rouvre <- true:
			default:
			}
		}
		if fenetre.Devant != nil {
			fenetre.Devant()
		}
		return nil, nil
	case "va":
		if u, err := url.Parse(q.Lien); err == nil && u.Scheme == "https" && (u.Host == "foxcyan.fr" || strings.HasSuffix(u.Host, ".foxcyan.fr")) {
			ouvre(q.Lien)
			return nil, nil
		}
		return nil, fmt.Errorf("Ce lien ne vient pas de Foxcyan.")
	case "catalogue":
		return catalogueJeux()
	case "applis":
		return catalogueApplis()
	case "fiche", "biblio":
		return relaieLu(a, map[string]any{"pub": q.Id}, a+q.Id)
	case "range", "note":
		return relaie(a, map[string]any{"pub": q.Id, "op": q.Op, "note": q.Note, "texte": q.Texte})
	case "etagere":
		return relaie(a, map[string]any{"pub": q.Id, "op": q.Op, "nom": q.Nom, "etagere": q.Etagere})
	case "partie":
		return partieUI(q.Id)
	case "partie_lis":
		return partieLis(q.Id), nil
	case "partie_garde":
		return nil, partieGarde(q.Id, q.Data)
	case "score":
		return relaie("score", map[string]any{"pub": q.Id, "score": q.Score})
	case "trophee":
		return relaie("trophee", map[string]any{"pub": q.Id, "code": q.Code, "titre": q.Titre})
	case "connecte":
		return nil, connecte()
	case "annule_code":
		annuleCode()
		return nil, nil
	case "deconnecte":
		go relaieAvec(jetonCompte(), "delie", nil)
		gardeCompte(Compte{})
		return nil, nil
	case "installe":
		return nil, magasin.ajoute(q.Id, q.Lieu, q.Version)
	case "pause":
		magasin.pause(q.Id)
		return nil, nil
	case "reprend":
		magasin.reprend(q.Id)
		return nil, nil
	case "annule":
		magasin.annule(q.Id)
		return nil, nil
	case "retire":
		return nil, retire(q.Id)
	case "lance":
		return nil, lance(q.Id)
	case "arrete":
		return nil, arrete(q.Id)
	case "relie":
		return relie(q.Id, q.Op == "appli")
	case "dossier":
		return nil, montreDossier(q.Id)
	case "raccourci":
		return nil, raccourciBureau(q.Id)
	case "lieux":
		return lieux(), nil
	case "reglages":
		if q.Reglages != nil {
			gardeReglages(*q.Reglages)
		}
		return nil, nil
	case "menu":
		return nil, installeSoi()
	case "cherche": // le bouton « Rechercher des mises à jour »
		chercheSoi()
		catalogueJeux()
		_, err := catalogueApplis()
		return nil, err
	case "relance":
		return nil, relance()
	}
	return nil, fmt.Errorf("Demande inconnue.")
}
