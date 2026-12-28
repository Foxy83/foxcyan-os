package main

import (
	"archive/zip"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"foxcyan/mybuild/fabrique"
)

type Fichier struct {
	Nom       string `json:"nom"`
	Taille    int64  `json:"taille"`
	Empreinte string `json:"empreinte"`
	Cible     string `json:"cible"`
	Drive     int64  `json:"drive"`
}

// Travail : un projet ouvert dans MyBuild, son journal et ses résultats.
type Travail struct {
	Depot     Depot     `json:"depot"`
	Recettes  []Recette `json:"recettes"`
	Etat      string    `json:"etat"` // vide, prepare, pret, compile, fini, erreur
	Etape     string    `json:"etape"`
	Fait      int64     `json:"fait"`
	Total     int64     `json:"total"`
	Erreur    string    `json:"erreur"`
	Fichiers  []Fichier `json:"fichiers"`
	Isole     string    `json:"isole"`
	Sortie    string    `json:"sortie"`
	Drive     bool      `json:"drive"` // copie demandée dans MyCloud
	LienDrive string    `json:"lienDrive"`
	Git       string    `json:"git"` // nom du dépôt MyGit à créer ou à mettre à jour
	LienGit   string    `json:"lienGit"`
	gitPublic bool
	Souci     string `json:"souci"` // réussi, mais quelque chose n'a pas suivi
	Site      bool   `json:"site"`
	sha       string
	fiche     *fabrique.Fiche
	icone     string
	entree    string // réponses données au programme lancé
	racine    string
	dossier   string
	nodeFait  bool
	journal   []string
	jete      int
	mu        sync.Mutex
	arrete    context.CancelFunc
}

func donnees() string {
	if d := os.Getenv("MYBUILD_DOSSIER"); d != "" {
		return d
	}
	d, err := os.UserCacheDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "MyBuild")
}

// cache : un par projet, pour qu'un projet malveillant ne puisse pas en abîmer un autre.
func (t *Travail) cache() string { return filepath.Join(t.dossier, "cache") }

func (t *Travail) dis(s string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(s) > 2000 {
		s = s[:2000] + "…"
	}
	t.journal = append(t.journal, s)
	if len(t.journal) > 6000 {
		t.journal = t.journal[2000:]
		t.jete += 2000
	}
}

func (t *Travail) etape(s string) {
	t.mu.Lock()
	t.Etape, t.Fait, t.Total = s, 0, 0
	t.mu.Unlock()
	t.dis("› " + s)
}

// isolable rend le chemin de bubblewrap, présent sur FoxcyanOS et la plupart des Linux.
func (t *Travail) isolable() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	p, err := exec.LookPath("bwrap")
	if err != nil || exec.Command(p, "--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc", "--unshare-pid", "true").Run() != nil {
		return ""
	}
	return p
}

// lance exécute un compilateur avec un environnement minimal : ni tes variables, ni tes clés.
// Sur Linux, il est en plus enfermé : il ne voit pas ton dossier personnel, seulement le projet et les outils.
func (t *Travail) lance(ctx context.Context, dans string, env []string, prog string, args ...string) error {
	if prog == "" {
		return errors.New("Un outil manque.")
	}
	vu := []string{filepath.Base(prog)}
	for _, a := range args {
		if strings.ContainsAny(a, " \"") {
			a = "\"" + a + "\""
		}
		vu = append(vu, a)
	}
	t.dis("$ " + strings.Join(vu, " "))
	tmp := filepath.Join(t.dossier, "tmp")
	maison := filepath.Join(t.dossier, "maison")
	cache := t.cache()
	for _, d := range []string{tmp, maison, cache} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	chem := filepath.Dir(prog)
	e := []string{}
	for _, v := range env {
		if r, ok := strings.CutPrefix(v, "MYBUILD_CHEMIN="); ok {
			chem = r + string(os.PathListSeparator) + chem
		} else {
			e = append(e, v)
		}
	}
	base := []string{"GOPATH=" + filepath.Join(cache, "go"), "GOCACHE=" + filepath.Join(cache, "go-build"), "GOTELEMETRY=off", "ZIG_GLOBAL_CACHE_DIR=" + filepath.Join(cache, "zig"), "ZIG_LOCAL_CACHE_DIR=" + filepath.Join(cache, "zig-local")}
	garde := []string{"LANG", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy", "SSL_CERT_FILE", "NODE_EXTRA_CA_CERTS", "UV_INDEX_URL"}
	if runtime.GOOS == "windows" {
		s := os.Getenv("SystemRoot")
		base = append(base, "PATH="+chem+";"+s+`\System32;`+s+";"+s+`\System32\WindowsPowerShell\v1.0`, "TEMP="+tmp, "TMP="+tmp, "USERPROFILE="+maison, "HOME="+maison, "APPDATA="+filepath.Join(maison, "AppData", "Roaming"), "LOCALAPPDATA="+filepath.Join(maison, "AppData", "Local"))
		garde = append(garde, "SystemRoot", "SystemDrive", "ComSpec", "PATHEXT", "NUMBER_OF_PROCESSORS", "PROCESSOR_ARCHITECTURE", "OS", "ProgramData", "ProgramFiles", "ProgramFiles(x86)", "windir", "PUBLIC")
		os.MkdirAll(filepath.Join(maison, "AppData", "Roaming"), 0o755)
		os.MkdirAll(filepath.Join(maison, "AppData", "Local"), 0o755)
	} else {
		base = append(base, "PATH="+chem+":/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin", "TMPDIR="+tmp, "HOME="+maison)
	}
	for _, k := range garde {
		if v := os.Getenv(k); v != "" {
			base = append(base, k+"="+v)
		}
	}
	bw := t.isolable()
	t.mu.Lock()
	t.Isole = "non"
	if bw != "" {
		t.Isole = "oui"
	}
	t.mu.Unlock()
	if bw != "" {
		a := []string{"--ro-bind", "/", "/", "--dev", "/dev", "--proc", "/proc", "--tmpfs", "/tmp", "--unshare-pid", "--unshare-ipc", "--die-with-parent", "--new-session"}
		cach := map[string]bool{}
		h, _ := os.UserHomeDir()
		for _, d := range []string{"/home", "/var/home", "/root", "/run/user", "/mnt", "/media", "/run/media", "/var/mnt", h} {
			if r, err := filepath.EvalSymlinks(d); err == nil && r != "/" && !cach[r] {
				cach[r] = true
				a = append(a, "--tmpfs", r)
			}
		}
		for _, d := range []string{dossierOutils()} {
			os.MkdirAll(d, 0o755)
			r, _ := filepath.EvalSymlinks(d)
			a = append(a, "--ro-bind", r, d)
		}
		for _, d := range []string{t.dossier} {
			r, _ := filepath.EvalSymlinks(d)
			a = append(a, "--bind", r, d)
		}
		for _, k := range []string{"SSL_CERT_FILE", "NODE_EXTRA_CA_CERTS"} {
			if v := os.Getenv(k); v != "" && existe(v) {
				a = append(a, "--ro-bind", v, v)
			}
		}
		a = append(a, "--chdir", dans, "--", prog)
		args = append(a, args...)
		prog = bw
	}
	c := exec.CommandContext(ctx, prog, args...)
	c.Dir = dans
	c.Env = append(base, e...)
	if t.entree != "" {
		c.Stdin = strings.NewReader(t.entree)
	}
	sansFenetre(c)
	c.WaitDelay = 5 * time.Second
	c.Cancel = func() error { return tue(c) }
	r, w := io.Pipe()
	c.Stdout, c.Stderr = w, w
	fin := make(chan struct{})
	go func() {
		s := bufio.NewReaderSize(r, 1<<16)
		for {
			l, err := s.ReadString('\n')
			if l = strings.TrimRight(l, "\r\n "); l != "" {
				if i := strings.LastIndex(l, "\r"); i >= 0 {
					l = l[i+1:]
				}
				t.dis(sansCouleur(l))
			}
			if err != nil {
				break
			}
		}
		close(fin)
	}()
	err := c.Run()
	w.Close()
	<-fin
	if ctx.Err() != nil {
		return errors.New("Compilation arrêtée.")
	}
	if err != nil {
		return errors.New("Le compilateur a trouvé une erreur dans le projet. Les dernières lignes du journal disent où.")
	}
	return nil
}

func sansCouleur(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 27 && i+1 < len(s) && s[i+1] == '[' {
			for i += 2; i < len(s) && (s[i] < '@' || s[i] > '~'); i++ {
			}
			continue
		}
		if s[i] >= 32 || s[i] == '\t' {
			b.WriteByte(s[i])
		}
	}
	return strings.ToValidUTF8(b.String(), "?")
}

// range_ copie les programmes obtenus dans le dossier choisi, sinon Téléchargements/MyBuild, chaque projet à part.
func (t *Travail) range_(l []string, cible string) ([]string, error) {
	if len(l) == 0 {
		return nil, errors.New("La compilation a réussi, mais elle n’a produit aucun programme. Ce projet est peut-être une bibliothèque.")
	}
	d := filepath.Join(dossierSortie(), fabrique.NomFichier(t.Depot.Nom))
	if err := os.MkdirAll(d, 0o755); err != nil {
		return nil, fmt.Errorf("Impossible d’écrire dans %s. Le disque est-il branché ?", d)
	}
	t.mu.Lock()
	t.Sortie = d
	t.mu.Unlock()
	var o []string
	for _, s := range l {
		b := filepath.Base(s)
		if cible == "linux" && filepath.Ext(b) == "" {
			b += "-linux"
		}
		but := filepath.Join(d, b)
		i, err := os.Open(s)
		if err != nil {
			return nil, err
		}
		h := sha256.New()
		os.Remove(but)
		err = ecris(but, io.TeeReader(i, h), 0o755)
		n, _ := i.Stat()
		i.Close()
		if err != nil {
			return nil, errors.New("Le fichier n’a pas pu être écrit. S’il est ouvert, ferme-le puis recommence.")
		}
		t.mu.Lock()
		t.Fichiers = append(t.Fichiers, Fichier{b, n.Size(), hex.EncodeToString(h.Sum(nil)), cible, 0})
		t.mu.Unlock()
		o = append(o, but)
	}
	return o, nil
}

func (t *Travail) zippe(d, nom, cible string) ([]string, error) {
	p := filepath.Join(t.dossier, nom+"-"+cible+".zip")
	f, err := os.Create(p)
	if err != nil {
		return nil, err
	}
	z := zip.NewWriter(f)
	err = filepath.WalkDir(d, func(c string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		i, err := e.Info()
		if err != nil || !i.Mode().IsRegular() {
			return err
		}
		h, _ := zip.FileInfoHeader(i)
		r, _ := filepath.Rel(d, c)
		h.Name, h.Method = filepath.ToSlash(r), zip.Deflate
		w, err := z.CreateHeader(h)
		if err != nil {
			return err
		}
		s, err := os.Open(c)
		if err != nil {
			return err
		}
		defer s.Close()
		_, err = io.Copy(w, s)
		return err
	})
	if e := z.Close(); err == nil {
		err = e
	}
	f.Close()
	if err != nil {
		return nil, err
	}
	return t.range_([]string{p}, cible)
}

func (t *Travail) construit(ctx context.Context, r Recette, cibles []string) {
	t.termine(ctx, func() error {
		for _, o := range r.Outils {
			if chemin(o) != "" {
				continue
			}
			t.etape("Installation de " + outils[o].Nom)
			if err := installe(ctx, o, t.dis, func(f, n int64) { t.mu.Lock(); t.Fait, t.Total = f, n; t.mu.Unlock() }); err != nil {
				return err
			}
		}
		for _, c := range cibles {
			t.etape("Compilation pour " + nomsCibles[c])
			if _, err := compile(ctx, t, r, c); err != nil {
				return err
			}
		}
		return nil
	})
}

// termine joue la fabrication, puis note le résultat.
func (t *Travail) termine(ctx context.Context, f func() error) {
	err := f()
	souci := ""
	if err == nil && ctx.Err() == nil {
		if e := t.note(ctx); e != nil {
			souci = e.Error()
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if ctx.Err() != nil && !(err == nil && len(t.Fichiers) > 0) {
		err = errors.New("Compilation arrêtée.")
	}
	t.Etape, t.Souci = "", souci
	if err != nil {
		t.Etat, t.Erreur = "erreur", err.Error()
		t.journal = append(t.journal, "✗ "+err.Error())
	} else {
		t.Etat = "fini"
		if souci != "" {
			t.journal = append(t.journal, "✗ "+souci)
		}
		t.journal = append(t.journal, "✓ Terminé")
	}
}
