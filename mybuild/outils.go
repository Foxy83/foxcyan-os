package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Outil : un compilateur. MyBuild prend celui du système s'il y en a un, sinon il télécharge l'officiel
// dans son propre dossier, après vérification de son empreinte.
type Outil struct {
	ID, Nom, Source string
	Taille          int // Mo, à peu près
}

var outils = map[string]Outil{
	"zig":     {"zig", "Zig (compilateur C et C++)", "pypi.org", 85},
	"cmake":   {"cmake", "CMake", "pypi.org", 45},
	"ninja":   {"ninja", "Ninja", "pypi.org", 1},
	"uv":      {"uv", "uv (Python)", "pypi.org", 22},
	"go":      {"go", "Go", "go.dev", 80},
	"node":    {"node", "Node.js", "nodejs.org", 35},
	"rust":    {"rust", "Rust", "static.rust-lang.org", 180},
	"dotnet":  {"dotnet", ".NET", "builds.dotnet.microsoft.com", 220},
	"java":    {"java", "Java 17 (Eclipse Temurin)", "adoptium.net", 190},
	"android": {"android", "Outils Android", "dl.google.com", 150},
}

var pypi = map[string][2]string{"zig": {"ziglang", "0.14.1"}, "cmake": {"cmake", "3.31.6"}, "ninja": {"ninja", "1.11.1"}, "uv": {"uv", "0.7.13"}}

func ext() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func dossierOutils() string { return filepath.Join(donnees(), "outils") }

// chemin rend le programme de l'outil s'il est déjà là.
func chemin(id string) string {
	d := filepath.Join(dossierOutils(), id)
	c := map[string]string{"zig": "ziglang/zig", "cmake": "cmake/data/bin/cmake", "ninja": "programme/ninja", "uv": "programme/uv", "go": "go/bin/go", "node": "node", "rust": "cargo/bin/cargo", "dotnet": "dotnet", "java": "bin/java", "android": "cmdline-tools/latest/lib/sdkmanager-classpath.jar"}[id]
	if id == "android" {
		if p := filepath.Join(d, filepath.FromSlash(c)); existe(filepath.Join(d, ".pret")) && existe(p) {
			return p
		}
		return ""
	}
	if id == "node" && runtime.GOOS != "windows" {
		c = "bin/node"
	}
	if p := filepath.Join(d, filepath.FromSlash(c)+ext()); existe(filepath.Join(d, ".pret")) && existe(p) {
		return p
	}
	prog := map[string]string{"go": "go", "node": "node", "rust": "cargo", "dotnet": "dotnet"}[id]
	if prog == "" || os.Getenv("MYBUILD_PROPRE") != "" {
		return ""
	}
	p, err := exec.LookPath(prog)
	if err != nil {
		return ""
	}
	if maison, e := os.UserHomeDir(); runtime.GOOS != "windows" && e == nil && strings.HasPrefix(p, maison+"/") {
		return "" // caché pendant la compilation, voir isole()
	}
	if id == "rust" && runtime.GOOS == "windows" { // l'éditeur de liens de Windows peut manquer : on prend le nôtre, complet
		return ""
	}
	if id == "dotnet" {
		if b, e := exec.Command(p, "--list-sdks").Output(); e != nil || len(bytes.TrimSpace(b)) == 0 {
			return ""
		}
	}
	return p
}

func texteWeb(ctx context.Context, u string, max int64) ([]byte, error) {
	q, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	q.Header.Set("User-Agent", "MyBuild/"+version)
	r, err := client.Do(q)
	if err != nil {
		return nil, fmt.Errorf("%s ne répond pas.", q.URL.Host)
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("%s a répondu %d.", q.URL.Host, r.StatusCode)
	}
	return io.ReadAll(io.LimitReader(r.Body, max))
}

// telecharge refuse tout fichier dont l'empreinte n'est pas celle annoncée par la source officielle.
func telecharge(ctx context.Context, u, empreinte, vers string, avance func(int64, int64)) error {
	var h hash.Hash = sha256.New()
	empreinte = strings.ToLower(strings.TrimSpace(empreinte))
	if len(empreinte) == 128 {
		h = sha512.New()
	} else if len(empreinte) != 64 {
		return errors.New("L’empreinte officielle est introuvable, téléchargement annulé.")
	}
	if !strings.HasPrefix(u, "https://") {
		return errors.New("Adresse non sécurisée, téléchargement annulé.")
	}
	q, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	q.Header.Set("User-Agent", "MyBuild/"+version)
	r, err := client.Do(q)
	if err != nil {
		return fmt.Errorf("%s ne répond pas.", q.URL.Host)
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s a répondu %d.", q.URL.Host, r.StatusCode)
	}
	f, err := os.Create(vers)
	if err != nil {
		return err
	}
	var fait int64
	b := make([]byte, 1<<18)
	for {
		n, e := r.Body.Read(b)
		if n > 0 {
			h.Write(b[:n])
			if _, err := f.Write(b[:n]); err != nil {
				f.Close()
				return errors.New("Le disque est plein.")
			}
			fait += int64(n)
			avance(fait, r.ContentLength)
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			f.Close()
			return errors.New("Le téléchargement s’est interrompu.")
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != empreinte {
		os.Remove(vers)
		return errors.New("Le fichier reçu ne correspond pas à l’empreinte officielle. Il a été supprimé.")
	}
	return nil
}

func installe(ctx context.Context, id string, dis func(string), avance func(int64, int64)) error {
	if chemin(id) != "" {
		return nil
	}
	o := outils[id]
	dis("Téléchargement de " + o.Nom + " depuis " + o.Source)
	d := filepath.Join(dossierOutils(), id)
	tmp := d + ".neuf"
	os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	arc := d + ".telecharge"
	defer os.Remove(arc)
	win := runtime.GOOS == "windows"
	arch := runtime.GOARCH
	choix := func(a, b string) string {
		if win {
			return a
		}
		return b
	}
	switch id {
	case "zig", "cmake", "ninja", "uv":
		p := pypi[id]
		b, err := texteWeb(ctx, "https://pypi.org/pypi/"+p[0]+"/"+p[1]+"/json", 8<<20)
		if err != nil {
			return err
		}
		var j struct {
			Urls []struct {
				Filename, Url string
				Digests       struct{ Sha256 string }
			}
		}
		if json.Unmarshal(b, &j) != nil {
			return errors.New("Réponse illisible de pypi.org.")
		}
		m := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[arch]
		u, s, neuf := "", "", 0
		for _, f := range j.Urls {
			n := f.Filename
			if !strings.HasSuffix(n, ".whl") {
				continue
			}
			if win && strings.Contains(n, map[string]string{"amd64": "win_amd64", "arm64": "win_arm64"}[arch]) || !win && strings.Contains(n, "manylinux") && strings.Contains(n, m+".") || !win && strings.Contains(n, "manylinux") && strings.HasSuffix(n, m+".whl") {
				g := 0 // la variante la plus récente
				if m := regexp.MustCompile(`manylinux_2_(\d+)`).FindStringSubmatch(n); m != nil {
					fmt.Sscan(m[1], &g)
				}
				if u == "" || g > neuf && g <= 28 {
					u, s, neuf = f.Url, f.Digests.Sha256, g
				}
			}
		}
		if u == "" {
			return errors.New("Cet outil n’existe pas pour ton ordinateur.")
		}
		if err := telecharge(ctx, u, s, arc, avance); err != nil {
			return err
		}
		if err := ouvreZip(arc, tmp, 0); err != nil {
			return err
		}
		if id == "ninja" || id == "uv" { // le programme est rangé dans <paquet>.data/scripts, ou dans data/bin
			trouve := ""
			filepath.WalkDir(tmp, func(c string, e os.DirEntry, _ error) error {
				if e != nil && !e.IsDir() && e.Name() == id+ext() {
					trouve = c
				}
				return nil
			})
			if trouve == "" {
				return errors.New(o.Nom + " est introuvable dans le paquet.")
			}
			os.MkdirAll(filepath.Join(tmp, "programme"), 0o755)
			if err := os.Rename(trouve, filepath.Join(tmp, "programme", id+ext())); err != nil {
				return err
			}
		}
	case "go":
		b, err := texteWeb(ctx, "https://go.dev/dl/?mode=json", 1<<20)
		if err != nil {
			return err
		}
		var j []struct {
			Stable bool
			Files  []struct{ Filename, Os, Arch, Sha256, Kind string }
		}
		if json.Unmarshal(b, &j) != nil {
			return errors.New("Réponse illisible de go.dev.")
		}
		nom, s := "", ""
		for _, v := range j {
			for _, f := range v.Files {
				if v.Stable && nom == "" && f.Os == runtime.GOOS && f.Arch == arch && f.Kind == "archive" {
					nom, s = f.Filename, f.Sha256
				}
			}
		}
		if nom == "" || strings.ContainsAny(nom, "/\\") {
			return errors.New("Go n’existe pas pour ton ordinateur.")
		}
		if err := telecharge(ctx, "https://go.dev/dl/"+nom, s, arc, avance); err != nil {
			return err
		}
		if err := ouvreArchive(arc, nom, tmp, 0); err != nil {
			return err
		}
	case "node":
		b, err := texteWeb(ctx, "https://nodejs.org/dist/index.json", 8<<20)
		if err != nil {
			return err
		}
		var j []struct {
			Version string
			Lts     any
		}
		if json.Unmarshal(b, &j) != nil {
			return errors.New("Réponse illisible de nodejs.org.")
		}
		v := ""
		for _, x := range j {
			if n, ok := x.Lts.(string); ok && n != "" {
				v = x.Version
				break
			}
		}
		if v == "" || strings.ContainsAny(v, "/\\") {
			return errors.New("Version de Node.js introuvable.")
		}
		a := map[string]string{"amd64": "x64", "arm64": "arm64"}[arch]
		nom := "node-" + v + "-" + choix("win-"+a+".zip", "linux-"+a+".tar.gz")
		l, err := texteWeb(ctx, "https://nodejs.org/dist/"+v+"/SHASUMS256.txt", 1<<20)
		if err != nil {
			return err
		}
		s := ""
		for _, x := range strings.Split(string(l), "\n") {
			if c := strings.Fields(x); len(c) == 2 && c[1] == nom {
				s = c[0]
			}
		}
		if err := telecharge(ctx, "https://nodejs.org/dist/"+v+"/"+nom, s, arc, avance); err != nil {
			return err
		}
		if err := ouvreArchive(arc, nom, tmp, 1); err != nil {
			return err
		}
	case "java":
		a := map[string]string{"amd64": "x64", "arm64": "aarch64"}[arch]
		b, err := texteWeb(ctx, "https://api.adoptium.net/v3/assets/latest/17/hotspot?image_type=jdk&vendor=eclipse&os="+choix("windows", "linux")+"&architecture="+a, 4<<20)
		if err != nil {
			return err
		}
		var j []struct {
			Binary struct {
				Package struct{ Name, Link, Checksum string }
			}
		}
		if json.Unmarshal(b, &j) != nil || len(j) == 0 {
			return errors.New("Java n’existe pas pour ton ordinateur.")
		}
		p := j[0].Binary.Package
		if err := telecharge(ctx, p.Link, p.Checksum, arc, avance); err != nil {
			return err
		}
		if err := ouvreArchive(arc, p.Name, tmp, 1); err != nil {
			return err
		}
	case "android": // version et empreintes affichées sur developer.android.com/studio
		n, s := "linux", "2d2d50857e4eb553af5a6dc3ad507a17adf43d115264b1afc116f95c92e5e258"
		if win {
			n, s = "win", "4d6931209eebb1bfb7c7e8b240a6a3cb3ab24479ea294f3539429574b1eec862"
		}
		if err := telecharge(ctx, "https://dl.google.com/android/repository/commandlinetools-"+n+"-11076708_latest.zip", s, arc, avance); err != nil {
			return err
		}
		if err := ouvreZip(arc, filepath.Join(tmp, "cmdline-tools", "latest"), 1); err != nil {
			return err
		}
	case "rust":
		t := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[arch] + choix("-pc-windows-gnu", "-unknown-linux-gnu")
		if win && arch == "arm64" {
			return errors.New("Rust n’est pas encore pris en charge sur cet ordinateur.")
		}
		u := "https://static.rust-lang.org/rustup/dist/" + t + "/rustup-init" + ext()
		l, err := texteWeb(ctx, u+".sha256", 4096)
		if err != nil {
			return err
		}
		c := strings.Fields(string(l))
		if len(c) == 0 {
			return errors.New("L’empreinte de Rust est introuvable.")
		}
		ini := filepath.Join(tmp, "rustup-init"+ext())
		if err := telecharge(ctx, u, c[0], ini, avance); err != nil {
			return err
		}
		os.Chmod(ini, 0o755)
		// Rust garde des chemins absolus : il s'installe directement à sa place définitive.
		os.RemoveAll(d)
		os.MkdirAll(d, 0o755)
		dis("Installation de Rust dans le dossier de MyBuild, 1 à 3 minutes")
		p := exec.CommandContext(ctx, ini, "-y", "--no-modify-path", "--profile", "minimal", "--default-host", t)
		p.Env = append(os.Environ(), "CARGO_HOME="+filepath.Join(d, "cargo"), "RUSTUP_HOME="+filepath.Join(d, "rustup"), "RUSTUP_INIT_SKIP_PATH_CHECK=yes")
		sansFenetre(p)
		if b, err := p.CombinedOutput(); err != nil {
			os.RemoveAll(d)
			return fmt.Errorf("Rust ne s’est pas installé : %s", derniere(string(b)))
		}
		return os.WriteFile(filepath.Join(d, ".pret"), nil, 0o644)
	case "dotnet":
		b, err := texteWeb(ctx, "https://builds.dotnet.microsoft.com/dotnet/release-metadata/releases-index.json", 1<<20)
		if err != nil {
			return err
		}
		var j struct {
			R []struct {
				Phase string `json:"support-phase"`
				Type  string `json:"release-type"`
				Url   string `json:"releases.json"`
			} `json:"releases-index"`
		}
		if json.Unmarshal(b, &j) != nil {
			return errors.New("Réponse illisible pour .NET.")
		}
		u := ""
		for _, x := range j.R {
			if x.Phase == "active" && x.Type == "lts" && u == "" {
				u = x.Url
			}
		}
		if !strings.HasPrefix(u, "https://builds.dotnet.microsoft.com/") {
			return errors.New("Version de .NET introuvable.")
		}
		if b, err = texteWeb(ctx, u, 40<<20); err != nil {
			return err
		}
		var k struct {
			Releases []struct {
				Sdk struct {
					Files []struct{ Name, Rid, Url, Hash string }
				}
			}
		}
		if json.Unmarshal(b, &k) != nil || len(k.Releases) == 0 {
			return errors.New("Réponse illisible pour .NET.")
		}
		rid := choix("win-", "linux-") + map[string]string{"amd64": "x64", "arm64": "arm64"}[arch]
		nom, s := "", ""
		u = ""
		for _, f := range k.Releases[0].Sdk.Files {
			if f.Rid == rid && (strings.HasSuffix(f.Name, ".zip") || strings.HasSuffix(f.Name, ".tar.gz")) {
				nom, u, s = f.Name, f.Url, f.Hash
			}
		}
		if err := telecharge(ctx, u, s, arc, avance); err != nil {
			return err
		}
		if err := ouvreArchive(arc, nom, tmp, 0); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(tmp, ".pret"), nil, 0o644); err != nil {
		return err
	}
	os.RemoveAll(d)
	if err := os.Rename(tmp, d); err != nil {
		return err
	}
	if chemin(id) == "" {
		return errors.New(o.Nom + " est téléchargé mais ne se trouve pas à sa place.")
	}
	return nil
}

func ouvreArchive(f, nom, vers string, retire int) error {
	if strings.HasSuffix(nom, ".zip") {
		return ouvreZip(f, vers, retire)
	}
	i, err := os.Open(f)
	if err != nil {
		return err
	}
	defer i.Close()
	g, err := gzip.NewReader(i)
	if err != nil {
		return errors.New("Archive illisible.")
	}
	t := tar.NewReader(g)
	for {
		h, err := t.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return errors.New("Archive abîmée.")
		}
		n := coupe(h.Name, retire)
		if n == "" {
			continue
		}
		but := filepath.Join(vers, filepath.FromSlash(n))
		switch h.Typeflag {
		case tar.TypeReg:
			if err := ecris(but, t, os.FileMode(h.Mode)&0o755|0o600); err != nil {
				return err
			}
		case tar.TypeSymlink: // Node.js en a trois, vers son propre dossier
			if filepath.IsLocal(filepath.Join(filepath.Dir(filepath.FromSlash(n)), filepath.FromSlash(h.Linkname))) {
				os.MkdirAll(filepath.Dir(but), 0o755)
				os.Symlink(h.Linkname, but)
			}
		}
	}
}

func ouvreZip(f, vers string, retire int) error {
	z, err := zip.OpenReader(f)
	if err != nil {
		return errors.New("Archive illisible.")
	}
	defer z.Close()
	for _, e := range z.File {
		n := coupe(e.Name, retire)
		if n == "" || strings.HasSuffix(e.Name, "/") || e.Mode()&os.ModeSymlink != 0 {
			continue
		}
		i, err := e.Open()
		if err != nil {
			return errors.New("Archive abîmée.")
		}
		m := os.FileMode(0o644)
		if e.Mode()&0o111 != 0 || !strings.Contains(filepath.Base(n), ".") {
			m = 0o755
		}
		err = ecris(filepath.Join(vers, filepath.FromSlash(n)), i, m)
		i.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func coupe(n string, k int) string {
	n = strings.TrimPrefix(n, "./")
	for ; k > 0; k-- {
		_, r, ok := strings.Cut(n, "/")
		if !ok {
			return ""
		}
		n = r
	}
	if n = strings.TrimSuffix(n, "/"); n == "" || !filepath.IsLocal(filepath.FromSlash(n)) {
		return ""
	}
	return n
}

func ecris(but string, r io.Reader, m os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(but), 0o755); err != nil {
		return err
	}
	o, err := os.OpenFile(but, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, m)
	if err != nil {
		return err
	}
	_, err = io.Copy(o, r)
	if e := o.Close(); err == nil {
		err = e
	}
	return err
}

func existe(p string) bool { _, err := os.Stat(p); return err == nil }

func derniere(s string) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(l[len(l)-1])
}
