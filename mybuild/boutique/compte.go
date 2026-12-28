package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Compte : le lien avec un Foxcyan ID. Le mot de passe n'est jamais demandé ici : la personne confirme un code dans son navigateur.
type Compte struct {
	Jeton  string `json:"jeton,omitempty"`
	Pseudo string `json:"pseudo"`
	Nom    string `json:"nom"`
	Avatar string `json:"avatar"`
}

var compte struct {
	sync.Mutex
	c    Compte
	code string
	stop context.CancelFunc
	err  string
}

var client = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 40 * time.Second, TLSHandshakeTimeout: 20 * time.Second, IdleConnTimeout: 60 * time.Second, ForceAttemptHTTP2: true},
	CheckRedirect: func(r *http.Request, v []*http.Request) error {
		if len(v) > 5 || !sur(r.URL.String()) {
			return errors.New("redirection refusée")
		}
		return nil
	}}

// sur : seules les adresses de Foxcyan sont acceptées.
func sur(a string) bool {
	u, err := url.Parse(a)
	if err != nil {
		return false
	}
	if essai == "oui" && (strings.HasPrefix(a, basePowerup+"/") || strings.HasPrefix(a, baseApps+"/")) {
		return true
	}
	return u.Scheme == "https" && u.User == nil && (u.Host == "foxcyan.fr" || strings.HasSuffix(u.Host, ".foxcyan.fr"))
}

func lisCompte() {
	b, err := os.ReadFile(filepath.Join(dossier(), "compte"))
	if err == nil {
		if b, err = ouvreSecret(b); err == nil {
			json.Unmarshal(b, &compte.c)
		}
	}
}
func gardeCompte(c Compte) {
	compte.Lock()
	compte.c = c
	compte.Unlock()
	p := filepath.Join(dossier(), "compte")
	if c.Jeton == "" {
		os.Remove(p)
		return
	}
	b, _ := json.Marshal(c)
	if b, err := fermeSecret(b); err == nil {
		os.WriteFile(p, b, 0o600)
	}
}
func jetonCompte() string {
	compte.Lock()
	defer compte.Unlock()
	return compte.c.Jeton
}

var errReseau = errors.New("PowerUp ne répond pas. Vérifie ta connexion.")

func relaie(a string, d any) (json.RawMessage, error) { return relaieAvec(jetonCompte(), a, d) }
func relaieAvec(j, a string, d any) (json.RawMessage, error) {
	b, _ := json.Marshal(d)
	ctx, stop := context.WithTimeout(context.Background(), 45*time.Second)
	defer stop()
	q, err := http.NewRequestWithContext(ctx, "POST", basePowerup+"/studio.php?a="+a, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	q.Header.Set("Content-Type", "application/json")
	q.Header.Set("User-Agent", nomAppli()+"/"+version)
	q.Header.Set("X-PowerUp-Studio", "1")
	if j != "" {
		q.Header.Set("X-PowerUp-Jeton", j)
	}
	r, err := client.Do(q)
	if err != nil {
		return nil, errReseau
	}
	defer r.Body.Close()
	o, err := io.ReadAll(io.LimitReader(r.Body, 16<<20))
	if err != nil {
		return nil, errReseau
	}
	var m struct {
		Ok            bool
		Message, Quoi string
	}
	if json.Unmarshal(o, &m) != nil {
		return nil, errReseau
	}
	if !m.Ok {
		if m.Quoi == "delie" && j != "" {
			gardeCompte(Compte{})
		}
		if m.Message == "" {
			return nil, errReseau
		}
		return nil, errors.New(m.Message)
	}
	return o, nil
}

// relaieLu garde la dernière réponse : sans connexion, la bibliothèque et les fiches restent lisibles.
func relaieLu(a string, d any, cle string) (json.RawMessage, error) {
	o, err := relaie(a, d)
	p := filepath.Join(dossier(), "cache", cle+".json")
	if err == nil {
		os.MkdirAll(filepath.Dir(p), 0o700)
		os.WriteFile(p, o, 0o600)
		return o, nil
	}
	if errors.Is(err, errReseau) {
		if b, e := os.ReadFile(p); e == nil {
			return b, nil
		}
	}
	return nil, err
}

func connecte() error {
	n, _ := os.Hostname()
	if n == "" {
		n = "Ordinateur"
	}
	b, err := relaieAvec("", "demande", map[string]string{"nom": n, "appli": "Arcade"})
	if err != nil {
		return err
	}
	var d struct{ Code, Secret, Url string }
	if json.Unmarshal(b, &d) != nil || !strings.HasPrefix(d.Url, basePowerup+"/") {
		return errReseau
	}
	ctx, stop := context.WithTimeout(context.Background(), 15*time.Minute)
	compte.Lock()
	if compte.stop != nil {
		compte.stop()
	}
	compte.code, compte.err, compte.stop = d.Code, "", stop
	compte.Unlock()
	ouvre(d.Url)
	go func() {
		defer stop()
		fin := func(e string) {
			compte.Lock()
			if compte.code == d.Code {
				compte.code, compte.err = "", e
			}
			compte.Unlock()
		}
		for {
			select {
			case <-ctx.Done():
				fin("")
				return
			case <-time.After(2 * time.Second):
			}
			b, err := relaieAvec("", "attend", map[string]string{"secret": d.Secret})
			if err != nil {
				if !errors.Is(err, errReseau) {
					fin("La demande a été refusée ou a expiré.")
					return
				}
				continue
			}
			var r struct{ Etat, Jeton string }
			if json.Unmarshal(b, &r) == nil && r.Etat == "relie" {
				gardeCompte(Compte{Jeton: r.Jeton})
				majCompte()
				fin("")
				envoieAttente()
				return
			}
		}
	}()
	return nil
}
func annuleCode() {
	compte.Lock()
	if compte.stop != nil {
		compte.stop()
	}
	compte.code = ""
	compte.Unlock()
}

// majCompte relit le nom et l'image de la personne.
func majCompte() {
	j := jetonCompte()
	if j == "" {
		return
	}
	b, err := relaie("moi", nil)
	if err != nil {
		return
	}
	var m struct{ Pseudo, Nom, Avatar string }
	json.Unmarshal(b, &m)
	c := Compte{Jeton: j, Pseudo: m.Pseudo, Nom: m.Nom}
	if sur(m.Avatar) {
		if r, err := client.Get(m.Avatar); err == nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 600000))
			r.Body.Close()
			if t := http.DetectContentType(b); r.StatusCode == 200 && strings.HasPrefix(t, "image/") && len(b) < 600000 {
				c.Avatar = "data:" + t + ";base64," + base64.StdEncoding.EncodeToString(b)
			}
		}
	}
	if jetonCompte() == j {
		gardeCompte(c)
	}
}
