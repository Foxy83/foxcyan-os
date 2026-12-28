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

	"foxcyan/mybuild/fabrique"
)

// Compte : le lien avec un Foxcyan ID. Le mot de passe n'est jamais demandé ici : la personne confirme un code dans son
// navigateur, et MyBuild reçoit un jeton qu'elle peut retirer depuis MyGit.
type Compte struct {
	Jeton  string `json:"jeton,omitempty"`
	Pseudo string `json:"pseudo"`
	Nom    string `json:"nom"`
	Avatar string `json:"avatar"`
}

var compte struct {
	sync.Mutex
	c    Compte
	code string // affiché pendant la connexion
	stop context.CancelFunc
	err  string
}

func reglages() string {
	d, err := os.UserConfigDir()
	if x := os.Getenv("MYBUILD_DOSSIER"); x != "" || err != nil {
		d = x
	}
	return filepath.Join(d, "MyBuild")
}

func lisCompte() {
	b, err := os.ReadFile(filepath.Join(reglages(), "compte"))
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
	p := filepath.Join(reglages(), "compte")
	if c.Jeton == "" {
		os.Remove(p)
		return
	}
	b, _ := json.Marshal(c)
	if b, err := fermeSecret(b); err == nil {
		os.MkdirAll(filepath.Dir(p), 0o700)
		os.WriteFile(p, b, 0o600)
	}
}
func jeton() string {
	compte.Lock()
	defer compte.Unlock()
	return compte.c.Jeton
}

var errDelie = errors.New("Reconnecte MyBuild à ton Foxcyan ID.")

// demande parle à MyGit au nom de la personne connectée.
func demande(ctx context.Context, methode, quoi string, corps io.Reader, taille int64) (*http.Response, error) {
	q, err := http.NewRequestWithContext(ctx, methode, base+"/appli.php?a="+quoi, corps)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", "MyBuild/"+version)
	q.Header.Set("X-MyBuild", version)
	q.Header.Set("X-MyBuild-Jeton", jeton())
	if taille > 0 {
		q.ContentLength = taille
	}
	r, err := client.Do(q)
	if err != nil {
		return nil, errors.New("MyGit ne répond pas. Vérifie ta connexion.")
	}
	if r.StatusCode != 200 {
		defer r.Body.Close()
		var j struct{ Message, Quoi string }
		json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&j)
		if j.Quoi == "delie" {
			gardeCompte(Compte{})
			return nil, errDelie
		}
		if j.Message == "" {
			j.Message = "MyGit a répondu " + r.Status + "."
		}
		return nil, errors.New(j.Message)
	}
	return r, nil
}
func mygit(quoi string, d, o any) error {
	b, _ := json.Marshal(d)
	ctx, stop := context.WithTimeout(context.Background(), 45*time.Second)
	defer stop()
	r, err := demande(ctx, "POST", quoi, bytes.NewReader(b), 0)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(o) != nil {
		return errors.New("Réponse illisible de MyGit.")
	}
	return nil
}

// connecte ouvre la page de confirmation, puis attend la réponse.
func connecte() error {
	var d struct{ Code, Secret, Url string }
	n, _ := os.Hostname()
	if n == "" {
		n = "Ordinateur"
	}
	if err := mygit("demande", map[string]string{"nom": n}, &d); err != nil {
		return err
	}
	if !strings.HasPrefix(d.Url, base+"/") {
		return errors.New("Réponse inattendue de MyGit.")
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
			var r struct{ Etat, Jeton string }
			if err := mygit("attend", map[string]string{"secret": d.Secret}, &r); err != nil {
				if strings.Contains(err.Error(), "expiré") {
					fin(err.Error())
					return
				}
				continue
			}
			if r.Etat == "relie" {
				gardeCompte(Compte{Jeton: r.Jeton})
				majCompte()
				fin("")
				return
			}
		}
	}()
	return nil
}

// majCompte relit le nom et l'image de la personne.
func majCompte() {
	var m struct{ Pseudo, Nom, Avatar string }
	if jeton() == "" || mygit("moi", nil, &m) != nil {
		return
	}
	c := Compte{Jeton: jeton(), Pseudo: m.Pseudo, Nom: m.Nom}
	if u, err := url.Parse(m.Avatar); err == nil && u.Scheme == "https" && (u.Host == "foxcyan.fr" || strings.HasSuffix(u.Host, ".foxcyan.fr")) {
		if r, err := client.Get(m.Avatar); err == nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 600000))
			r.Body.Close()
			if t := http.DetectContentType(b); r.StatusCode == 200 && strings.HasPrefix(t, "image/") && len(b) < 600000 {
				c.Avatar = "data:" + t + ";base64," + base64.StdEncoding.EncodeToString(b)
			}
		}
	}
	gardeCompte(c)
}

// cleAndroid : la clé qui signe les APK. Avec un compte, c'est la même partout, gardée dans MyCloud.
func cleAndroid(dev string) ([]byte, error) {
	p := filepath.Join(reglages(), "android.pem")
	ici, _ := os.ReadFile(p)
	if jeton() != "" {
		var r struct{ Cle string }
		if err := mygit("cle", map[string]string{}, &r); err != nil {
			return nil, errors.New("Ta clé de signature est dans MyCloud, et MyGit ne répond pas : " + err.Error())
		}
		if r.Cle == "" {
			if len(ici) == 0 {
				k, err := fabrique.NouvelleCle(dev, nil)
				if err != nil {
					return nil, err
				}
				ici = k
			}
			if err := mygit("cle", map[string]string{"cle": string(ici)}, &r); err != nil {
				return nil, err
			}
		}
		if r.Cle != string(ici) && len(ici) > 0 && !existe(p+".avant") {
			os.WriteFile(p+".avant", ici, 0o600)
		}
		os.MkdirAll(filepath.Dir(p), 0o700)
		os.WriteFile(p, []byte(r.Cle), 0o600)
		return []byte(r.Cle), nil
	}
	if len(ici) > 0 {
		return ici, nil
	}
	k, err := fabrique.NouvelleCle(dev, nil)
	if err != nil {
		return nil, err
	}
	os.MkdirAll(filepath.Dir(p), 0o700)
	return k, os.WriteFile(p, k, 0o600)
}

// Fait : une compilation réussie, gardée sur cet ordinateur.
type Fait struct {
	Id       string          `json:"id"`
	Depot    string          `json:"depot"` // pseudo/projet, vide pour un site ou un ZIP
	Titre    string          `json:"titre"`
	Sha      string          `json:"sha"`
	Version  string          `json:"version"`
	Le       time.Time       `json:"le"`
	Dossier  string          `json:"dossier"`
	Fichiers []Fichier       `json:"fichiers"`
	Fiche    *fabrique.Fiche `json:"fiche"`
	Icone    string          `json:"icone"`
	Git      string          `json:"git,omitempty"` // la page du dépôt MyGit
	Ici      bool            `json:"ici"`           // les fichiers sont toujours là
}

var verrouFaits sync.Mutex

func faits() []Fait {
	verrouFaits.Lock()
	defer verrouFaits.Unlock()
	l := []Fait{}
	if b, err := os.ReadFile(filepath.Join(reglages(), "historique.json")); err == nil {
		json.Unmarshal(b, &l)
	}
	for i := range l {
		l[i].Ici = len(l[i].Fichiers) > 0
		for _, f := range l[i].Fichiers {
			l[i].Ici = l[i].Ici && existe(filepath.Join(l[i].Dossier, f.Nom))
		}
	}
	return l
}
func gardeFaits(l []Fait) {
	verrouFaits.Lock()
	defer verrouFaits.Unlock()
	b, _ := json.Marshal(l[:min(len(l), 150)])
	os.MkdirAll(reglages(), 0o700)
	p := filepath.Join(reglages(), "historique.json")
	if os.WriteFile(p+".neuf", b, 0o600) == nil {
		os.Rename(p+".neuf", p)
	}
}

// note range le travail fini dans l'historique et, si demandé, dans MyCloud.
func (t *Travail) note(ctx context.Context) error {
	f := Fait{Id: filepath.Base(t.dossier), Titre: t.Depot.Nom, Sha: t.sha, Le: time.Now().UTC(), Dossier: t.Sortie, Fichiers: t.Fichiers, Fiche: t.fiche, Icone: t.icone}
	if t.Depot.Proprio != "local" && t.Depot.Proprio != "" {
		f.Depot = t.Depot.Proprio + "/" + t.Depot.Nom
	}
	if t.fiche != nil {
		f.Titre, f.Version = t.fiche.Titre, t.fiche.Version
	}
	var rate error
	if t.Git != "" && t.fiche != nil && jeton() != "" {
		if rate = t.versGit(ctx); rate != nil {
			rate = errors.New("Ton appli est prête, mais pas sur MyGit : " + rate.Error())
		}
		f.Git = t.LienGit
	}
	gardeFaits(append([]Fait{f}, faits()...))
	if jeton() == "" {
		return rate
	}
	type envoi struct {
		Nom       string `json:"nom"`
		Cible     string `json:"cible"`
		Taille    int64  `json:"taille"`
		Empreinte string `json:"empreinte"`
		Drive     int64  `json:"drive_id"`
	}
	var l []envoi
	cloudRate := false
	for i := range t.Fichiers {
		x := t.Fichiers[i]
		e := envoi{x.Nom, x.Cible, x.Taille, x.Empreinte, 0}
		if t.Drive && !cloudRate && !(x.Cible == "linux" && len(t.Fichiers) > 1 && filepath.Ext(x.Nom) == "") {
			t.etape("Copie de " + x.Nom + " dans MyCloud")
			g, err := os.Open(filepath.Join(t.Sortie, x.Nom))
			if err == nil {
				r, er := demande(ctx, "PUT", "depose&projet="+url.QueryEscape(f.Titre)+"&nom="+url.QueryEscape(x.Nom), &suivi{g, t, 0, x.Taille}, x.Taille)
				g.Close()
				if err = er; err == nil {
					var j struct {
						Drive   int64 `json:"drive_id"`
						Dossier string
						Url     string
					}
					json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&j)
					r.Body.Close()
					e.Drive = j.Drive
					t.mu.Lock()
					t.Fichiers[i].Drive, t.LienDrive = j.Drive, j.Url
					t.mu.Unlock()
					t.dis("✓ Dans MyCloud : " + j.Dossier + " / " + x.Nom)
				}
			}
			if err != nil {
				cloudRate, rate = true, err
			}
		}
		l = append(l, e)
	}
	d := map[string]any{"depot": f.Depot, "sha": f.Sha, "titre": f.Titre, "version": f.Version, "fichiers": l}
	if t.fiche != nil {
		d["fiche"] = map[string]any{"fiche": t.fiche, "icone": t.icone, "git": f.Git}
	}
	var o any
	if err := mygit("note", d, &o); err != nil && rate == nil {
		rate = err
	}
	return rate
}

type suivi struct {
	io.Reader
	t   *Travail
	n   int64
	tot int64
}

func (s *suivi) Read(b []byte) (int, error) {
	n, err := s.Reader.Read(b)
	s.n += int64(n)
	s.t.mu.Lock()
	s.t.Fait, s.t.Total = s.n, s.tot
	s.t.mu.Unlock()
	return n, err
}
