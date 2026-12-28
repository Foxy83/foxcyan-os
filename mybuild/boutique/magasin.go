package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"foxcyan/mybuild/fabrique"
)

var reId = regexp.MustCompile(`^[A-Za-z0-9_-]{2,40}$`)

// Paquet : ce qu'il faut télécharger pour installer un jeu ou une application.
type Paquet struct {
	Id, Titre, Version, Auteur, Image, Couleur, Emoji, Cat string
	Url, Sha, Format, Exe, Present                         string
	Taille                                                 int64
	Site, Phrase                                           string // application web : une fenêtre faite sur place
	Appli                                                  bool   // une application, pas un jeu
	Ancienne                                               bool   // choisie dans les versions précédentes
}

// Installe : un jeu ou une application posé sur cet ordinateur.
type Installe struct {
	Id      string    `json:"id"`
	Titre   string    `json:"titre"`
	Version string    `json:"version"`
	Sha     string    `json:"sha"`
	Dossier string    `json:"dossier"`
	Exe     string    `json:"exe"` // depuis le dossier
	Taille  int64     `json:"taille"`
	Le      time.Time `json:"le"`
	Auteur  string    `json:"auteur"`
	Image   string    `json:"image"`
	Couleur string    `json:"couleur"`
	Emoji   string    `json:"emoji"`
	Appli   bool      `json:"appli,omitempty"`   // une application, pas un jeu
	Externe bool      `json:"externe,omitempty"` // un dossier choisi par la personne : jamais mis à jour ni effacé
	Perso   bool      `json:"perso,omitempty"`   // un programme à elle, absent du magasin
	Fige    bool      `json:"fige,omitempty"`    // une version choisie : pas de mise à jour toute seule
	Vise    string    `json:"vise,omitempty"`    // empreinte de la version à installer, si elle est plus récente
}
type Reglages struct {
	Lieu       string `json:"lieu"`
	Auto       bool   `json:"auto"`
	Raccourcis bool   `json:"raccourcis"`
	SansMenu   bool   `json:"sansMenu"` // « Ajoute Arcade à ton menu » : refusé une fois pour toutes
}
type Temps struct {
	Secondes int64     `json:"secondes"`
	Dernier  time.Time `json:"dernier"`
}

var etat = struct {
	sync.Mutex
	Installes map[string]*Installe `json:"installes"`
	Temps     map[string]*Temps    `json:"temps"`
	Reglages  Reglages             `json:"reglages"`
	File      []*Tache             `json:"file"`
}{Installes: map[string]*Installe{}, Temps: map[string]*Temps{}, Reglages: Reglages{Auto: true, Raccourcis: true}}

func lisEtat() {
	if b, err := os.ReadFile(filepath.Join(dossier(), "etat.json")); err == nil {
		json.Unmarshal(b, &etat)
	}
	if etat.Installes == nil {
		etat.Installes = map[string]*Installe{}
	}
	if etat.Temps == nil {
		etat.Temps = map[string]*Temps{}
	}
	magasin.l = etat.File
	for _, t := range magasin.l {
		t.Etat, t.Vitesse = "attend", 0
	}
	magasin.suite()
}

// garde écrit l'état. À appeler avec le verrou.
func garde() {
	b, _ := json.Marshal(&struct {
		Installes map[string]*Installe `json:"installes"`
		Temps     map[string]*Temps    `json:"temps"`
		Reglages  Reglages             `json:"reglages"`
		File      []*Tache             `json:"file"`
	}{etat.Installes, etat.Temps, etat.Reglages, etat.File})
	p := filepath.Join(dossier(), "etat.json")
	if os.WriteFile(p+".neuf", b, 0o600) == nil {
		os.Rename(p+".neuf", p)
	}
}
func gardeReglages(r Reglages) {
	etat.Lock()
	defer etat.Unlock()
	if r.Lieu != "" && !slices.ContainsFunc(lieux(), func(l Lieu) bool { return l.Chemin == r.Lieu }) {
		r.Lieu = etat.Reglages.Lieu
	}
	etat.Reglages = r
	garde()
}

// Tache : un téléchargement, puis une installation.
type Tache struct {
	Id      string `json:"id"`
	Titre   string `json:"titre"`
	Lieu    string `json:"lieu"`
	Pause   bool   `json:"pause"`
	Etat    string `json:"etat"` // attend, telecharge, installe, erreur
	Erreur  string `json:"erreur"`
	Fait    int64  `json:"fait"`
	Total   int64  `json:"total"`
	Vitesse int64  `json:"vitesse"`
	Maj     bool   `json:"maj"`
	Image   string `json:"image"`
	Appli   bool   `json:"appli,omitempty"`
	Version string `json:"version,omitempty"` // une version choisie, sinon la dernière
	stop    context.CancelFunc
}
type file struct {
	sync.Mutex
	l     []*Tache
	cours *Tache
	fini  bool
}

var magasin file

func (m *file) note() { // avec m verrouillé
	etat.Lock()
	etat.File = m.l
	garde()
	etat.Unlock()
}
func (m *file) ajoute(id, lieu, v string) error {
	if id == "" {
		return errors.New("Rien à installer.")
	}
	p, err := trouve(id, v)
	if err != nil {
		return err
	}
	etat.Lock()
	i := etat.Installes[id]
	etat.Unlock()
	if i != nil && i.Externe {
		return errors.New("Ce dossier est à toi : Arcade n’y touche pas. Retire-le d’Arcade avant d’installer.")
	}
	if enPartie(id) {
		return errors.New("Ferme d’abord " + p.Titre + ".")
	}
	m.Lock()
	defer m.Unlock()
	for _, t := range m.l {
		if t.Id == id {
			if t.Etat != "telecharge" && t.Etat != "installe" {
				t.Version, t.Total = v, p.Taille
			}
			t.Pause, t.Erreur, t.Etat = false, "", "attend"
			go m.suite()
			return nil
		}
	}
	m.l = append(m.l, &Tache{Id: id, Titre: p.Titre, Lieu: lieu, Etat: "attend", Total: p.Taille, Maj: i != nil, Image: p.Image, Appli: p.Appli, Version: v})
	m.note()
	go m.suite()
	return nil
}
func (m *file) suite() {
	m.Lock()
	defer m.Unlock()
	if m.cours != nil || m.fini {
		return
	}
	for _, t := range m.l {
		if !t.Pause && t.Etat == "attend" {
			ctx, stop := context.WithCancel(context.Background())
			t.stop, t.Etat = stop, "telecharge"
			m.cours = t
			go func() {
				err := pose(ctx, t, m)
				stop()
				m.Lock()
				m.cours = nil
				if err == nil {
					m.l = slices.DeleteFunc(m.l, func(x *Tache) bool { return x == t })
				} else if errors.Is(err, context.Canceled) {
					t.Etat = "attend"
				} else {
					t.Etat, t.Erreur = "erreur", err.Error()
				}
				t.Vitesse = 0
				m.note()
				m.Unlock()
				m.suite()
			}()
			return
		}
	}
}
func (m *file) pause(id string) {
	m.Lock()
	defer m.Unlock()
	for _, t := range m.l {
		if t.Id == id && t.Etat != "installe" {
			t.Pause = true
			if t.stop != nil {
				t.stop()
			}
		}
	}
	m.note()
}
func (m *file) reprend(id string) {
	m.Lock()
	for _, t := range m.l {
		if t.Id == id && t.Etat != "installe" && t.Etat != "telecharge" {
			t.Pause, t.Erreur, t.Etat = false, "", "attend"
		}
	}
	m.note()
	m.Unlock()
	m.suite()
}
func (m *file) annule(id string) {
	m.Lock()
	defer m.Unlock()
	for _, t := range m.l {
		if t.Id == id && t.Etat != "installe" {
			if t.stop != nil {
				t.stop()
			}
			l := lieuDe(t.Lieu, t.Appli)
			m.l = slices.DeleteFunc(m.l, func(x *Tache) bool { return x == t })
			go func() {
				time.Sleep(600 * time.Millisecond)
				v, _ := filepath.Glob(filepath.Join(l, ".telecharge", id+"-*.part"))
				for _, f := range v {
					os.Remove(f)
				}
			}()
			break
		}
	}
	m.note()
}
func (m *file) stoppe() {
	m.Lock()
	m.fini = true
	t := m.cours
	if t != nil && t.stop != nil && t.Etat == "telecharge" {
		t.stop()
	}
	m.Unlock()
	for i := 0; i < 600; i++ { // une installation commencée va au bout
		m.Lock()
		c := m.cours
		m.Unlock()
		if c == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
func occupe() bool {
	magasin.Lock()
	defer magasin.Unlock()
	parties.Lock()
	defer parties.Unlock()
	return magasin.cours != nil || len(parties.m) > 0
}

// estAppli : une application Foxcyan, ou un jeu de PowerUp. Leurs identifiants ne se ressemblent pas : le catalogue des applications fait foi.
func estAppli(id string) bool {
	etat.Lock()
	i := etat.Installes[id]
	etat.Unlock()
	if i != nil {
		return i.Appli
	}
	c, err := litCatalogue()
	return err == nil && slices.ContainsFunc(c.Applis, func(a Appli) bool { return a.Id == id })
}

// trouve demande au serveur ce qu'il faut télécharger. La page ne donne qu'un identifiant : jamais une adresse.
func trouve(id, version string) (*Paquet, error) {
	if estAppli(id) {
		c, err := litCatalogue()
		if err != nil {
			return nil, err
		}
		for _, a := range c.Applis {
			if a.Id == id {
				return a.paquetDe(version)
			}
		}
		return nil, errors.New("Cette application n’est plus dans Arcade.")
	}
	b, err := relaie("fiche", map[string]string{"pub": id})
	if err != nil {
		return nil, err
	}
	var f struct{ Jeu carteJeu }
	if json.Unmarshal(b, &f) != nil {
		return nil, errReseau
	}
	return f.Jeu.paquet()
}

type carteJeu struct {
	Pub, Titre, Version, Auteur, Image, Couleur, Emoji, Web string
	Pc                                                      map[string]struct {
		Url, Sha string
		Taille   int64
	}
}

func (j carteJeu) paquet() (*Paquet, error) {
	x, ok := j.Pc[runtime.GOOS]
	if !ok {
		return nil, errors.New("Ce jeu n’a pas de version pour ce système.")
	}
	return &Paquet{Id: j.Pub, Titre: j.Titre, Version: j.Version, Auteur: j.Auteur, Image: j.Image, Couleur: j.Couleur, Emoji: j.Emoji, Url: x.Url, Sha: x.Sha, Taille: x.Taille, Format: "zip", Cat: "Game"}, nil
}

// lieuDe : le disque choisi. Les jeux et les applications y ont chacun leur dossier.
func lieuDe(l string, appli bool) string {
	if d := lieuJeux(l); !appli {
		return d
	} else {
		return filepath.Join(filepath.Dir(d), "Apps")
	}
}
func lieuJeux(l string) string {
	if l == "" {
		etat.Lock()
		l = etat.Reglages.Lieu
		etat.Unlock()
	}
	v := lieux()
	for _, x := range v {
		if x.Chemin == l {
			return x.Chemin
		}
	}
	return v[0].Chemin
}

// pose : téléchargement repris là où il s'était arrêté, empreinte vérifiée, puis installation à côté de l'ancienne version avant de la remplacer.
func pose(ctx context.Context, t *Tache, m *file) error {
	p, err := trouve(t.Id, t.Version)
	if err != nil {
		return err
	}
	etat.Lock()
	avant := etat.Installes[t.Id]
	etat.Unlock()
	lieu := lieuDe(t.Lieu, p.Appli)
	if avant != nil {
		lieu = filepath.Dir(avant.Dossier)
	}
	if err := os.MkdirAll(lieu, 0o755); err != nil {
		return errors.New("Impossible d’écrire dans " + lieu + ".")
	}
	dit := func(e string, f, tot int64) {
		m.Lock()
		if t.Etat = e; tot > 0 {
			t.Fait, t.Total = f, tot
		}
		m.Unlock()
	}
	neuf := filepath.Join(lieu, "."+t.Id+"-neuf")
	os.RemoveAll(neuf)
	defer os.RemoveAll(neuf)
	exe := ""
	if p.Site != "" {
		dit("installe", 0, 1)
		if exe, err = faisFenetre(p, neuf); err != nil {
			return err
		}
	} else {
		if !sur(p.Url) || len(p.Sha) != 64 {
			return errors.New("L’adresse de ce téléchargement n’est pas valable.")
		}
		d := filepath.Join(lieu, ".telecharge")
		os.MkdirAll(d, 0o755)
		fic := filepath.Join(d, t.Id+"-"+p.Sha[:16]+".part")
		if v, _ := filepath.Glob(filepath.Join(d, t.Id+"-*.part")); len(v) > 0 { // une version plus ancienne, commencée avant
			for _, x := range v {
				if x != fic {
					os.Remove(x)
				}
			}
		}
		if n := espace(lieu); n > 0 && n < p.Taille*2+(200<<20) {
			return fmt.Errorf("Il manque de la place : %s sont libres.", octets(n))
		}
		if err := telecharge(ctx, p, fic, func(f, v int64) {
			m.Lock()
			t.Fait, t.Total, t.Vitesse = f, p.Taille, v
			m.Unlock()
		}); err != nil {
			return err
		}
		dit("installe", p.Taille, p.Taille)
		switch p.Format {
		case "zip":
			if err := deballe(fic, neuf); err != nil {
				os.Remove(fic)
				return err
			}
			if exe = p.Exe; exe == "" || !existe(filepath.Join(neuf, filepath.FromSlash(exe))) {
				if exe = programme(neuf); exe == "" {
					return errors.New("Je n’ai trouvé aucun programme à lancer dedans.")
				}
			}
			os.Remove(fic)
		case "programme":
			os.MkdirAll(neuf, 0o755)
			exe = filepath.Base(p.Exe)
			if err := os.Rename(fic, filepath.Join(neuf, exe)); err != nil {
				return errors.New("Impossible d’écrire dans " + lieu + ".")
			}
			os.Chmod(filepath.Join(neuf, exe), 0o755)
		case "installeur":
			x := filepath.Join(d, t.Id+"-installation.exe")
			os.Remove(x)
			if err := os.Rename(fic, x); err != nil {
				return errors.New("Impossible d’écrire dans " + lieu + ".")
			}
			defer os.Remove(x)
			if err := executeInstalleur(x); err != nil {
				return errors.New("L’installation de " + p.Titre + " n’est pas allée au bout.")
			}
			return nil // l'application s'est rangée elle-même : on la reconnaît à son programme
		default:
			return errors.New("Ce format n’est pas reconnu. Mets " + nomAppli() + " à jour.")
		}
	}
	if enPartie(t.Id) {
		return errors.New("Ferme " + p.Titre + ", puis réessaie.")
	}
	os.WriteFile(filepath.Join(neuf, ".foxcyan"), []byte(nomAppli()+"\n"+p.Id+"\n"+p.Version+"\n"), 0o644)
	but := filepath.Join(lieu, nomDossier(p.Titre, p.Id))
	if avant != nil {
		but = avant.Dossier
	} else if existe(but) {
		but += " (" + p.Id + ")"
	}
	vieux := filepath.Join(lieu, "."+t.Id+"-ancien")
	os.RemoveAll(vieux)
	if existe(but) {
		if err := os.Rename(but, vieux); err != nil {
			return errors.New("Ferme " + p.Titre + ", puis réessaie.")
		}
	}
	if err := os.Rename(neuf, but); err != nil {
		os.Rename(vieux, but)
		return errors.New("Impossible d’écrire dans " + lieu + ".")
	}
	os.RemoveAll(vieux)
	i := &Installe{Id: p.Id, Titre: p.Titre, Version: p.Version, Sha: p.empreinte(), Dossier: but, Exe: filepath.ToSlash(exe), Taille: poids(but), Le: time.Now().UTC(), Auteur: p.Auteur, Image: p.Image, Couleur: p.Couleur, Emoji: p.Emoji, Appli: p.Appli, Fige: p.Ancienne}
	etat.Lock()
	etat.Installes[p.Id] = i
	garde()
	rac := etat.Reglages.Raccourcis || p.Appli
	etat.Unlock()
	if rac {
		menuPour(i, p)
	}
	if !p.Appli && jetonCompte() != "" {
		envois.Add(1)
		go func() { defer envois.Done(); relaie("range", map[string]string{"pub": p.Id, "op": "garde"}) }()
	}
	return nil
}

func (p *Paquet) empreinte() string {
	if p.Site != "" {
		h := sha256.Sum256([]byte(p.Site + "|" + p.Version + "|" + p.Titre))
		return hex.EncodeToString(h[:])
	}
	return p.Sha
}

func telecharge(ctx context.Context, p *Paquet, vers string, avance func(int64, int64)) error {
	h := sha256.New()
	var fait int64
	f, err := os.OpenFile(vers, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return errors.New("Impossible d’écrire sur ce disque.")
	}
	defer f.Close()
	if fait, err = io.Copy(h, f); err != nil || fait > p.Taille {
		f.Truncate(0)
		f.Seek(0, 0)
		h.Reset()
		fait = 0
	}
	avance(fait, 0)
	essais := 0
	for fait < p.Taille {
		if ctx.Err() != nil {
			return context.Canceled
		}
		q, _ := http.NewRequestWithContext(ctx, "GET", p.Url, nil)
		q.Header.Set("User-Agent", nomAppli()+"/"+version)
		q.Header.Set("Accept-Encoding", "identity")
		if fait > 0 {
			q.Header.Set("Range", "bytes="+strconv.FormatInt(fait, 10)+"-")
		}
		r, err := client.Do(q)
		if err == nil && r.StatusCode != 200 && r.StatusCode != 206 {
			r.Body.Close()
			if r.StatusCode == 404 || r.StatusCode == 410 {
				return errors.New("Ce fichier a changé de place. Réessaie dans un instant.")
			}
			err = errors.New("réponse")
		}
		if err == nil {
			if r.StatusCode == 200 && fait > 0 { // le serveur reprend du début
				f.Truncate(0)
				f.Seek(0, 0)
				h.Reset()
				fait = 0
			}
			b := make([]byte, 1<<18)
			t0, n0, v := time.Now(), fait, int64(0)
			for {
				n, e := r.Body.Read(b)
				if n > 0 {
					if fait+int64(n) > p.Taille {
						r.Body.Close()
						return errors.New("Le fichier reçu n’est pas celui annoncé.")
					}
					h.Write(b[:n])
					if _, err := f.Write(b[:n]); err != nil {
						r.Body.Close()
						return errors.New("Le disque est plein.")
					}
					fait += int64(n)
					essais = 0
					if d := time.Since(t0); d > 500*time.Millisecond {
						x := int64(float64(fait-n0) / d.Seconds())
						if v == 0 {
							v = x
						}
						v = (v*2 + x) / 3
						t0, n0 = time.Now(), fait
						avance(fait, v)
					}
				}
				if e != nil {
					break
				}
			}
			r.Body.Close()
			avance(fait, v)
		}
		if fait < p.Taille {
			if essais++; essais > 6 {
				return errors.New("La connexion est coupée. Le téléchargement reprendra où il en est.")
			}
			select {
			case <-ctx.Done():
				return context.Canceled
			case <-time.After(time.Duration(essais) * time.Second):
			}
		}
	}
	if hex.EncodeToString(h.Sum(nil)) != strings.ToLower(p.Sha) {
		f.Close()
		os.Remove(vers)
		return errors.New("Le fichier est arrivé abîmé. Réessaie.")
	}
	return nil
}

// deballe range le contenu d'un ZIP dans un dossier neuf. Aucun fichier ne peut sortir de ce dossier.
func deballe(zipFic, vers string) error {
	z, err := zip.OpenReader(zipFic)
	if err != nil {
		return errors.New("Ce fichier est illisible.")
	}
	defer z.Close()
	if len(z.File) > 60000 {
		return errors.New("Il y a trop de fichiers dans ce jeu.")
	}
	pre, total := "", int64(0)
	if len(z.File) > 0 {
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
	for _, f := range z.File {
		total += int64(f.UncompressedSize64)
	}
	if total > 60<<30 {
		return errors.New("Ce jeu est trop gros une fois installé.")
	}
	os.MkdirAll(vers, 0o755)
	if n := espace(vers); n > 0 && n < total+(100<<20) {
		return fmt.Errorf("Il manque de la place : ce jeu prend %s, et %s sont libres.", octets(total), octets(n))
	}
	b := make([]byte, 1<<20)
	for _, f := range z.File {
		nom := strings.TrimPrefix(f.Name, pre)
		if nom == "" || strings.HasSuffix(nom, "/") || f.Mode()&os.ModeType != 0 {
			continue
		}
		if strings.ContainsAny(nom, "\\:") || !filepath.IsLocal(filepath.FromSlash(nom)) || path.Clean(nom) != nom {
			return errors.New("Ce fichier contient un chemin interdit.")
		}
		but := filepath.Join(vers, filepath.FromSlash(nom))
		if err := os.MkdirAll(filepath.Dir(but), 0o755); err != nil {
			return errors.New("Impossible d’écrire sur ce disque.")
		}
		i, err := f.Open()
		if err != nil {
			return errors.New("Ce fichier est abîmé.")
		}
		o, err := os.OpenFile(but, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			i.Close()
			return errors.New("Impossible d’écrire sur ce disque.")
		}
		_, err = io.CopyBuffer(struct{ io.Writer }{o}, io.LimitReader(i, int64(f.UncompressedSize64)+1), b)
		i.Close()
		if e := o.Close(); err != nil || e != nil {
			return errors.New("Ce fichier est abîmé, ou le disque est plein.")
		}
		if t := tete(but); bytes.HasPrefix(t, []byte("\x7fELF")) || bytes.HasPrefix(t, []byte("#!")) {
			os.Chmod(but, 0o755)
		}
	}
	return nil
}
func tete(p string) []byte {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	b := make([]byte, 4)
	n, _ := io.ReadFull(f, b)
	return b[:n]
}

// programme cherche ce qu'il faut lancer : le plus gros programme, en laissant de côté les outils habituels.
func programme(d string) string {
	mieux, taille := "", int64(0)
	filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		r, _ := filepath.Rel(d, p)
		if e.IsDir() {
			if strings.Count(filepath.ToSlash(r), "/") > 2 {
				return filepath.SkipDir
			}
			return nil
		}
		n := strings.ToLower(e.Name())
		if runtime.GOOS == "windows" {
			if !strings.HasSuffix(n, ".exe") {
				return nil
			}
		} else if strings.Contains(n, ".so") || !bytes.HasPrefix(tete(p), []byte("\x7fELF")) {
			return nil
		}
		for _, x := range []string{"console", "crash", "unins", "redist", "setup", "helper"} {
			if strings.Contains(n, x) {
				return nil
			}
		}
		if i, err := e.Info(); err == nil && i.Size() > taille {
			mieux, taille = r, i.Size()
		}
		return nil
	})
	return mieux
}

func retire(id string) error {
	if enPartie(id) {
		return errors.New("Ferme-le d’abord.")
	}
	etat.Lock()
	i := etat.Installes[id]
	etat.Unlock()
	if i == nil {
		return errors.New("Il n’est pas installé.")
	}
	if i.Externe { // le dossier appartient à la personne : on l’oublie, sans rien effacer
		oublie(id)
		return nil
	}
	b, err := os.ReadFile(filepath.Join(i.Dossier, ".foxcyan")) // jamais un dossier qui n'est pas à nous
	if err == nil && strings.HasPrefix(string(b), nomAppli()+"\n"+id+"\n") {
		if err := os.RemoveAll(i.Dossier); err != nil {
			return errors.New("Un fichier est encore utilisé. Ferme " + i.Titre + ", puis réessaie.")
		}
	} else if existe(i.Dossier) {
		return errors.New("Ce dossier a changé : supprime-le toi-même si tu n’en veux plus.")
	}
	oublie(id)
	return nil
}
func oublie(id string) {
	enleveMenu(id)
	etat.Lock()
	delete(etat.Installes, id)
	garde()
	etat.Unlock()
}

func existe(p string) bool { _, err := os.Stat(p); return err == nil }
func poids(d string) (n int64) {
	filepath.WalkDir(d, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			if i, err := e.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return
}
func octets(n int64) string {
	if n >= 1<<30 {
		return strings.Replace(fmt.Sprintf("%.1f Go", float64(n)/(1<<30)), ".", ",", 1)
	}
	return fmt.Sprintf("%d Mo", n>>20)
}

var horsNom = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f%$` + "`" + `]+`)

func nomDossier(t, id string) string {
	t = strings.Trim(strings.Join(strings.Fields(horsNom.ReplaceAllString(t, " ")), " "), ". ")
	if r := []rune(t); len(r) > 60 {
		t = strings.TrimSpace(string(r[:60]))
	}
	if t == "" || regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)$`).MatchString(t) {
		return id
	}
	return t
}

// ---- les applications

type Appli struct {
	Id, Nom, Phrase, Texte, Cat, Icone, Version, Date, Nouveautes, Auteur, Genre, Url, Page string
	Images                                                                                  []string
	Avant                                                                                   bool
	Windows, Linux                                                                          *Fichier
	Versions                                                                                []struct { // les précédentes, encore téléchargeables
		Version, Date  string
		Windows, Linux *Fichier
	}
}
type Fichier struct {
	Url, Sha, Format, Exe, Present string
	Taille                         int64
}
type Catalogue struct{ Applis []Appli }

func (a *Appli) paquet() (*Paquet, error) {
	p := &Paquet{Appli: true, Id: a.Id, Titre: a.Nom, Version: a.Version, Auteur: a.Auteur, Image: a.Icone, Phrase: a.Phrase, Cat: map[string]string{"creer": "Development", "jeux": "Game"}[a.Cat]}
	if a.Genre == "web" {
		if !sur(a.Url) {
			return nil, errors.New("Cette application n’a pas une adresse valable.")
		}
		p.Site = a.Url
		return p, nil
	}
	x := a.Linux
	if runtime.GOOS == "windows" {
		x = a.Windows
	}
	if x == nil || x.Url == "" {
		return nil, errors.New("Cette application n’a pas de version pour ce système.")
	}
	p.Url, p.Sha, p.Format, p.Exe, p.Present, p.Taille = x.Url, x.Sha, x.Format, x.Exe, x.Present, x.Taille
	return p, nil
}

// paquetDe : la dernière version, ou une précédente si la personne l'a choisie.
func (a *Appli) paquetDe(v string) (*Paquet, error) {
	if v == "" || v == a.Version {
		return a.paquet()
	}
	for _, x := range a.Versions {
		if x.Version == v {
			b := *a
			b.Version, b.Windows, b.Linux = x.Version, x.Windows, x.Linux
			p, err := b.paquet()
			if err == nil {
				p.Ancienne = true
			}
			return p, err
		}
	}
	return nil, errors.New("Cette version n’est plus proposée.")
}

var catLu struct {
	sync.Mutex
	b  []byte
	le time.Time
}

func brutCatalogue() ([]byte, error) {
	catLu.Lock()
	defer catLu.Unlock()
	if catLu.b != nil && time.Since(catLu.le) < time.Minute {
		return catLu.b, nil
	}
	p := filepath.Join(dossier(), "cache", "catalogue.json")
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	q, _ := http.NewRequestWithContext(ctx, "GET", baseApps+"/catalogue.php", nil)
	q.Header.Set("User-Agent", nomAppli()+"/"+version)
	r, err := client.Do(q)
	if err == nil {
		defer r.Body.Close()
		b, e := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		var c Catalogue
		if e == nil && r.StatusCode == 200 && json.Unmarshal(b, &c) == nil && len(c.Applis) > 0 {
			catLu.b, catLu.le = b, time.Now()
			os.MkdirAll(filepath.Dir(p), 0o700)
			os.WriteFile(p, b, 0o600)
			return b, nil
		}
	}
	if b, e := os.ReadFile(p); e == nil {
		return b, nil
	}
	return nil, errors.New("Les applications ne répondent pas. Vérifie ta connexion.")
}
func litCatalogue() (*Catalogue, error) {
	b, err := brutCatalogue()
	if err != nil {
		return nil, err
	}
	var c Catalogue
	return &c, json.Unmarshal(b, &c)
}

type empreinteDe struct{ id, sha string }

// catalogueJeux et catalogueApplis : ce que montre le magasin.
func catalogueJeux() (any, error) {
	b, err := relaieLu("vitrine", nil, "vitrine")
	if err != nil {
		return nil, err
	}
	var v struct{ Jeux []carteJeu }
	json.Unmarshal(b, &v)
	var l []empreinteDe
	for _, j := range v.Jeux {
		if p, err := j.paquet(); err == nil {
			l = append(l, empreinteDe{j.Pub, p.Sha})
		}
	}
	repere(l, false)
	return b, nil
}
func catalogueApplis() (any, error) {
	b, err := brutCatalogue()
	if err != nil {
		return nil, err
	}
	var c Catalogue
	json.Unmarshal(b, &c)
	var l []empreinteDe
	for _, a := range c.Applis {
		if p, err := a.paquet(); err == nil {
			l = append(l, empreinteDe{a.Id, p.empreinte()})
		}
	}
	repere(l, true)
	return json.RawMessage(b), nil
}

// repere note les mises à jour, et les lance si la personne le veut.
func repere(l []empreinteDe, appli bool) {
	etat.Lock()
	var maj []string
	for _, n := range l {
		if i := etat.Installes[n.id]; i != nil && i.Appli == appli {
			if i.Vise = ""; i.Sha != n.sha && !i.Fige && !i.Externe {
				i.Vise = n.sha
				maj = append(maj, n.id)
			}
		}
	}
	auto := etat.Reglages.Auto
	garde()
	etat.Unlock()
	if auto {
		for _, id := range maj {
			if !enPartie(id) {
				go magasin.ajoute(id, "", "")
			}
		}
	}
}

// faisFenetre fabrique, sur place, le programme qui ouvre une application web dans sa propre fenêtre.
func faisFenetre(p *Paquet, d string) (string, error) {
	ic, err := imageDe(p.Image)
	if err != nil {
		return "", errors.New("L’icône de " + p.Titre + " n’est pas arrivée. Réessaie.")
	}
	f := fabrique.Fiche{Id: "fr.foxcyan.apps." + strings.ReplaceAll(p.Id, "-", "_"), Titre: p.Titre, Url: p.Site, Version: "1.0.0", Dev: "Foxcyan", Description: p.Phrase, Fond: "#02070a", Dedans: true, Profil: "foxcyan", Largeur: 1280, Hauteur: 820}
	if err := f.Verifie(); err != nil {
		return "", err
	}
	os.MkdirAll(d, 0o755)
	if runtime.GOOS == "windows" {
		b, err := fabrique.Windows(coquille, f, nil, ic)
		if err != nil {
			return "", err
		}
		return p.Titre + ".exe", os.WriteFile(filepath.Join(d, p.Titre+".exe"), b, 0o755)
	}
	b, _, _, err := fabrique.Linux(coquille, f, nil, ic)
	if err != nil {
		return "", err
	}
	return p.Titre, os.WriteFile(filepath.Join(d, p.Titre), b, 0o755)
}
func imageDe(u string) ([]byte, error) {
	if !sur(u) {
		return nil, errors.New("adresse")
	}
	r, err := client.Get(u)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, errors.New(r.Status)
	}
	return io.ReadAll(io.LimitReader(r.Body, 6<<20))
}

// menuPour ajoute au menu des applications.
func menuPour(i *Installe, p *Paquet) {
	ic := icone()
	if b, err := imageDe(p.Image); err == nil {
		if b, err = fabrique.Icone(b, 256); err == nil {
			ic = b
		}
	}
	if !p.Appli {
		moi, err := os.Executable()
		if err == nil {
			ajouteMenu(i.Id, i.Titre, "Jouer à "+i.Titre, moi, []string{"--lance", i.Id}, ic, "Game", "")
		}
		return
	}
	cl := ""
	if p.Site != "" {
		cl = "fr.foxcyan.apps." + strings.ReplaceAll(p.Id, "-", "_")
	}
	ajouteMenu(i.Id, i.Titre, p.Phrase, filepath.Join(i.Dossier, filepath.FromSlash(i.Exe)), nil, ic, p.Cat, cl)
}

// majSoi met à jour ce programme lui-même. Dans FoxcyanOS, c'est la mise à jour du système qui s'en charge.
var soi struct {
	sync.Mutex
	pret, neuve string
}

func majSoi() {
	for ; ; time.Sleep(6 * time.Hour) {
		moi, err := os.Executable()
		if err != nil || moi != cheminSoi() || existe(filepath.Join(filepath.Dir(moi), ".foxcyan")) {
			return
		}
		c, err := litCatalogue()
		if err != nil {
			continue
		}
		for _, a := range c.Applis {
			if a.Id != strings.ToLower(nomAppli()) || !plusRecent(a.Version, version) {
				continue
			}
			p, err := a.paquet()
			if err != nil || p.Format != "programme" || !sur(p.Url) || len(p.Sha) != 64 {
				continue
			}
			f := filepath.Join(dossier(), "neuf.part")
			if telecharge(context.Background(), p, f, func(int64, int64) {}) != nil {
				continue
			}
			os.Remove(moi + ".ancien")
			if os.Rename(moi, moi+".ancien") != nil {
				continue
			}
			b, err := os.ReadFile(f)
			if err == nil {
				err = os.WriteFile(moi, b, 0o755)
			}
			os.Remove(f)
			if err != nil {
				os.Remove(moi)
				os.Rename(moi+".ancien", moi)
				continue
			}
			soi.Lock()
			soi.pret = a.Version
			soi.Unlock()
			return
		}
	}
}
func plusRecent(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		n, m := 0, 0
		if i < len(x) {
			n, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			m, _ = strconv.Atoi(y[i])
		}
		if n != m {
			return n > m
		}
	}
	return false
}

func etatUI() any {
	o := map[string]any{"version": version, "systeme": runtime.GOOS}
	compte.Lock()
	o["compte"] = map[string]any{"relie": compte.c.Jeton != "", "pseudo": compte.c.Pseudo, "nom": compte.c.Nom, "avatar": compte.c.Avatar, "code": compte.code, "erreur": compte.err}
	compte.Unlock()
	magasin.Lock()
	l := make([]Tache, 0, len(magasin.l))
	for _, t := range magasin.l {
		l = append(l, *t)
	}
	magasin.Unlock()
	o["file"] = l
	parties.Lock()
	e := map[string]int64{}
	for id, p := range parties.m {
		e[id] = int64(time.Since(p.depuis).Seconds())
	}
	o["dit"] = parties.dit
	parties.Unlock()
	o["parties"] = e
	etat.Lock()
	b, _ := json.Marshal(etat.Installes)
	t, _ := json.Marshal(etat.Temps)
	o["installes"], o["temps"], o["reglages"] = json.RawMessage(b), json.RawMessage(t), etat.Reglages
	etat.Unlock()
	o["presentes"] = presentes()
	soi.Lock()
	o["neuve"] = soi.pret
	soi.Unlock()
	o["menu"] = soiInstalle()
	return o
}

// presentes : les applications déjà là sans être passées par Arcade, dans FoxcyanOS ou installées à la main.
func presentes() map[string]string {
	o := map[string]string{}
	ou := func(p string) string {
		if strings.HasSuffix(p, ".desktop") {
			return "systeme"
		}
		return filepath.Dir(p)
	}
	catLu.Lock()
	b := catLu.b
	catLu.Unlock()
	var c Catalogue
	if json.Unmarshal(b, &c) != nil {
		return o
	}
	for _, a := range c.Applis {
		if p, err := a.paquet(); err == nil && p.Present != "" && dejaLa(p.Present) != "" {
			o[a.Id] = ou(dejaLa(p.Present))
		} else if a.Linux != nil && runtime.GOOS == "linux" && a.Linux.Present != "" && dejaLa(a.Linux.Present) != "" {
			o[a.Id] = ou(dejaLa(a.Linux.Present))
		}
	}
	return o
}
