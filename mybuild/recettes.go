package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"unicode"

	"foxcyan/mybuild/fabrique"
)

// Recette : une façon de compiler le projet. Les commandes sont montrées avant d'être lancées.
type Recette struct {
	ID        string   `json:"id"`
	Genre     string   `json:"genre"`
	Titre     string   `json:"titre"`
	Dossier   string   `json:"dossier"`
	Cibles    []string `json:"cibles"`
	Outils    []string `json:"-"`
	Commandes []string `json:"commandes"`
	Remarque  string   `json:"remarque"`
	Execute   bool     `json:"execute"` // le projet peut lancer son propre code pendant la compilation
	entree    string
	sources   []string
	cpp       bool
}

var ici = map[string]string{"windows": "windows", "linux": "linux"}[runtime.GOOS]

func lisTexte(p string, max int) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, max)
	n, _ := f.Read(b)
	return string(b[:n])
}

var ignore = map[string]bool{"node_modules": true, "vendor": true, "target": true, "bin": true, "obj": true, "test": true, "tests": true, "testdata": true, "examples": true, "docs": true, "third_party": true, "venv": true, "build": true, "dist": true}
var reMain = regexp.MustCompile(`(?m)^\s*(?:(?:extern|static|signed|unsigned|const|int|void|auto)\s+)+(?:WINAPI\s+)?(?:main|wmain|WinMain|wWinMain)\s*\(`)
var reExe = regexp.MustCompile(`(?i)<OutputType>\s*(Win)?Exe\s*</OutputType>|Sdk="Microsoft\.NET\.Sdk\.Web"`)

func detecte(racine string) []Recette {
	var o []Recette
	type dos struct {
		p string
		f map[string]bool
	}
	var ds []dos
	filepath.WalkDir(racine, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(racine, p)
		if rel != "." && (strings.HasPrefix(e.Name(), ".") || ignore[strings.ToLower(e.Name())] || strings.Count(rel, string(filepath.Separator)) > 2) {
			return filepath.SkipDir
		}
		d := dos{p, map[string]bool{}}
		if l, err := os.ReadDir(p); err == nil && len(ds) < 400 {
			for _, x := range l {
				if !x.IsDir() {
					d.f[x.Name()] = true
				}
			}
			ds = append(ds, d)
		}
		return nil
	})
	sort.SliceStable(ds, func(i, j int) bool {
		return strings.Count(ds[i].p, string(filepath.Separator)) < strings.Count(ds[j].p, string(filepath.Separator))
	})
	deux := []string{"windows", "linux"}
	couvert := func(d, genre string) bool {
		for _, r := range o {
			if r.Genre == genre && (r.Dossier == "." || strings.HasPrefix(d+"/", r.Dossier+"/")) {
				return true
			}
		}
		return false
	}
	aj := func(r Recette) {
		if len(o) < 24 {
			r.ID = fmt.Sprintf("r%d", len(o))
			o = append(o, r)
		}
	}
	for _, d := range ds {
		rel, _ := filepath.Rel(racine, d.p)
		rel = filepath.ToSlash(rel)
		lieu := ""
		if rel != "." {
			lieu = " (" + rel + ")"
		}
		// Go : chaque « package main » est un programme
		if d.f["go.mod"] && !couvert(rel, "go") {
			n := 0
			for _, x := range ds {
				xr, _ := filepath.Rel(d.p, x.p)
				if !filepath.IsLocal(xr) || n > 7 {
					continue
				}
				for f := range x.f {
					if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") && regexp.MustCompile(`(?m)^package main\b`).MatchString(lisTexte(filepath.Join(x.p, f), 20000)) {
						e := "./" + filepath.ToSlash(xr)
						t := ""
						if e != "./." {
							t = " " + filepath.Base(x.p)
						}
						aj(Recette{Genre: "go", Titre: "Programme Go" + t + lieu, Dossier: rel, Cibles: deux, Outils: []string{"go"}, entree: e, Commandes: []string{"go build -trimpath -ldflags \"-s -w\" " + e}, Remarque: "Go ne lance pas le code du projet pendant la compilation."})
						n++
						break
					}
				}
			}
		}
		if d.f["Cargo.toml"] && !couvert(rel, "rust") {
			aj(Recette{Genre: "rust", Titre: "Programme Rust" + lieu, Dossier: rel, Cibles: []string{ici}, Outils: rustOutils(), Commandes: []string{"cargo build --release"}, Execute: true})
		}
		if d.f["CMakeLists.txt"] && !couvert(rel, "cmake") {
			aj(Recette{Genre: "cmake", Titre: "Projet C ou C++ (CMake)" + lieu, Dossier: rel, Cibles: deux, Outils: []string{"zig", "cmake", "ninja"}, Commandes: []string{"cmake -G Ninja -DCMAKE_BUILD_TYPE=Release", "cmake --build ."}, Execute: true})
		} else if !couvert(rel, "cmake") && !couvert(rel, "c") {
			var s []string
			cpp, mains := false, 0
			for f := range d.f {
				e := strings.ToLower(filepath.Ext(f))
				if e == ".c" || e == ".cpp" || e == ".cc" || e == ".cxx" {
					s = append(s, f)
					cpp = cpp || e != ".c"
					if reMain.MatchString(lisTexte(filepath.Join(d.p, f), 400000)) {
						mains++
					}
				}
			}
			sort.Strings(s)
			l, c := "C", "zig cc -O2 "
			if cpp {
				l, c = "C++", "zig c++ -O2 "
			}
			if mains == 1 {
				aj(Recette{Genre: "c", Titre: "Programme " + l + lieu, Dossier: rel, Cibles: deux, Outils: []string{"zig"}, sources: s, cpp: cpp, Commandes: []string{c + strings.Join(s, " ")}, Remarque: "Le code du projet n’est pas lancé pendant la compilation."})
			} else if mains > 1 && mains <= 8 { // plusieurs petits programmes, un par fichier
				for _, f := range s {
					if reMain.MatchString(lisTexte(filepath.Join(d.p, f), 400000)) {
						aj(Recette{Genre: "c1", Titre: "Programme " + f + lieu, Dossier: rel, Cibles: deux, Outils: []string{"zig"}, sources: []string{f}, cpp: cpp, Commandes: []string{c + f}, Remarque: "Le code du projet n’est pas lancé pendant la compilation."})
					}
				}
			}
		}
		for f := range d.f {
			if e := filepath.Ext(f); e == ".csproj" || e == ".fsproj" || e == ".vbproj" {
				t := lisTexte(filepath.Join(d.p, f), 100000)
				if !reExe.MatchString(t) {
					continue
				}
				r := Recette{Genre: "dotnet", Titre: "Application .NET " + strings.TrimSuffix(f, e) + lieu, Dossier: rel, Cibles: deux, Outils: []string{"dotnet"}, entree: f, Commandes: []string{"dotnet publish " + f + " -c Release --self-contained -p:PublishSingleFile=true"}, Execute: true}
				if regexp.MustCompile(`(?i)<UseW(PF|indowsForms)>\s*true|-windows`).MatchString(t) {
					r.Cibles, r.Remarque = []string{"windows"}, "Cette application utilise des fenêtres propres à Windows."
				}
				if strings.Contains(t, "<TargetFrameworkVersion>") {
					r.Remarque = "Ce projet suit un format ancien : la compilation peut échouer."
				}
				aj(r)
			}
		}
		web := false
		if d.f["package.json"] && !couvert(rel, "node") {
			var j struct {
				Scripts map[string]string
				Main    string
			}
			json.Unmarshal([]byte(lisTexte(filepath.Join(d.p, "package.json"), 200000)), &j)
			if j.Scripts["build"] != "" {
				c := "npm install"
				if d.f["package-lock.json"] {
					c = "npm ci"
				}
				aj(Recette{Genre: "node", Titre: "Application web à construire" + lieu, Dossier: rel, Cibles: []string{"windows", "linux", "android"}, Outils: []string{"node"}, Commandes: []string{c, "npm run build", "assemblage de l’application par MyBuild"}, Execute: true})
				web = true
			}
		}
		if !web && !couvert(rel, "node") && d.f["index.html"] && !couvert(rel, "web") {
			r := Recette{Genre: "web", Titre: "Application web" + lieu, Dossier: rel, Cibles: []string{"windows", "linux", "android"}, Commandes: []string{"assemblage de l’application par MyBuild"}, Remarque: "Rien du projet n’est lancé pendant l’assemblage."}
			for f := range d.f {
				if strings.HasSuffix(f, ".php") {
					r.Remarque = "Ce site contient du PHP : dans l’application, seules les pages HTML fonctionneront."
				}
			}
			aj(r)
		}
		if !couvert(rel, "python") {
			for _, f := range []string{"main.py", "app.py", "__main__.py", "run.py"} {
				if d.f[f] {
					aj(Recette{Genre: "python", Titre: "Programme Python " + f + lieu, Dossier: rel, Cibles: []string{ici}, Outils: []string{"uv"}, entree: f, Commandes: []string{"uv venv", "installation des bibliothèques demandées", "pyinstaller --onefile " + f}, Execute: true})
					break
				}
			}
		}
		if (d.f["build.gradle"] || d.f["build.gradle.kts"]) && (d.f["gradlew"] || d.f["gradlew.bat"]) && !couvert(rel, "gradle") {
			r := Recette{Genre: "gradle", Titre: "Application Android ou Java (Gradle)" + lieu, Dossier: rel, Cibles: []string{"android"}, Outils: []string{"java", "android"}, Commandes: []string{"gradlew assembleRelease, sinon assembleDebug", "signature de l’APK avec ta clé"}, Execute: true, Remarque: "La première fois, Gradle télécharge aussi la version d’Android demandée par le projet : compte plusieurs minutes."}
			aj(r)
		}
	}
	return o
}

func rustOutils() []string {
	if runtime.GOOS == "windows" {
		return []string{"rust"}
	}
	if _, err := os.Stat("/usr/bin/cc"); err == nil {
		return []string{"rust"}
	}
	return []string{"rust", "zig"}
}

func apprete(s, d string) string { // nom de fichier sûr
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-_.", r) || r > 127 && unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	if s = strings.Trim(b.String(), ".-"); s == "" {
		return d
	}
	return s
}

// compile lance la recette et rend les fichiers obtenus, déjà rangés dans le dossier de sortie.
func compile(ctx context.Context, t *Travail, r Recette, cible string) ([]string, error) {
	src := filepath.Join(t.racine, filepath.FromSlash(r.Dossier))
	nom := apprete(t.Depot.Nom, "programme")
	if (r.Genre == "go" && r.entree != "./.") || r.Genre == "c1" {
		nom = apprete(strings.TrimSuffix(filepath.Base(r.entree+strings.Join(r.sources, "")), filepath.Ext(strings.Join(r.sources, ""))), nom)
	}
	bat := filepath.Join(t.dossier, "sortie")
	os.RemoveAll(bat)
	if err := os.MkdirAll(bat, 0o755); err != nil {
		return nil, err
	}
	suf := ""
	if cible == "windows" {
		suf = ".exe"
	}
	a := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[runtime.GOARCH]
	arch := runtime.GOARCH
	if cible != ici { // vers l'autre système : le PC courant d'abord
		a, arch = "x86_64", "amd64"
	}
	zt := a + map[string]string{"windows": "-windows-gnu", "linux": "-linux-gnu.2.28"}[cible]
	range1 := func(l ...string) ([]string, error) { return t.range_(l, cible) }
	switch r.Genre {
	case "go":
		out := filepath.Join(bat, nom+suf)
		err := t.lance(ctx, src, []string{"GOOS=" + cible, "GOARCH=" + arch, "CGO_ENABLED=0", "GOTOOLCHAIN=auto", "GOFLAGS=-mod=mod"}, chemin("go"), "build", "-trimpath", "-ldflags", "-s -w", "-o", out, r.entree)
		if err != nil {
			return nil, err
		}
		return range1(out)
	case "c", "c1":
		out := filepath.Join(bat, nom+suf)
		c := []string{"cc"}
		if r.cpp {
			c[0] = "c++"
		}
		tout := ""
		for _, s := range r.sources {
			tout += lisTexte(filepath.Join(src, s), 200000)
		}
		c = append(c, "-target", zt, "-O2", "-s", "-I.", "-Iinclude", "-o", out)
		c = append(c, r.sources...)
		if cible == "windows" {
			c = append(c, "-lgdi32", "-luser32", "-lcomdlg32", "-lole32", "-lws2_32", "-lwinmm")
			if strings.Contains(tout, "WinMain") {
				c = append(c, "-mwindows")
				if strings.Contains(tout, "wWinMain") {
					c = append(c, "-municode")
				}
			}
		} else {
			c = append(c, "-lm", "-lpthread")
		}
		if err := t.lance(ctx, src, nil, chemin("zig"), c...); err != nil {
			return nil, err
		}
		return range1(out)
	case "cmake":
		bd := filepath.Join(t.dossier, "cmake")
		os.RemoveAll(bd)
		os.MkdirAll(bd, 0o755)
		z := filepath.ToSlash(chemin("zig"))
		sys := map[string]string{"windows": "Windows", "linux": "Linux"}[cible]
		tc := fmt.Sprintf("set(CMAKE_SYSTEM_NAME %s)\nset(CMAKE_SYSTEM_PROCESSOR %s)\nset(CMAKE_C_COMPILER \"%s\" cc)\nset(CMAKE_CXX_COMPILER \"%s\" c++)\nset(CMAKE_C_COMPILER_TARGET %s)\nset(CMAKE_CXX_COMPILER_TARGET %s)\nset(CMAKE_LINK_DEPENDS_USE_LINKER FALSE)\n", sys, a, z, z, zt, zt)
		// « zig ar » et « zig ranlib » passent par deux petits scripts
		for _, n := range []string{"ar", "ranlib", "rc"} {
			p, c := filepath.Join(bd, "z"+n), "#!/bin/sh\nexec \""+z+"\" "+n+" \"$@\"\n"
			if runtime.GOOS == "windows" {
				p, c = p+".cmd", "@\""+filepath.FromSlash(z)+"\" "+n+" %*\r\n"
			}
			os.WriteFile(p, []byte(c), 0o755)
			tc += fmt.Sprintf("set(CMAKE_%s \"%s\")\n", map[string]string{"ar": "AR", "ranlib": "RANLIB", "rc": "RC_COMPILER"}[n], filepath.ToSlash(p))
		}
		os.WriteFile(filepath.Join(bd, "outils.cmake"), []byte(tc), 0o644)
		cm := chemin("cmake")
		if err := t.lance(ctx, src, nil, cm, "-S", ".", "-B", filepath.Join(bd, "b"), "-G", "Ninja", "-DCMAKE_BUILD_TYPE=Release", "-DCMAKE_MAKE_PROGRAM="+filepath.ToSlash(chemin("ninja")), "-DCMAKE_TOOLCHAIN_FILE="+filepath.ToSlash(filepath.Join(bd, "outils.cmake"))); err != nil {
			return nil, err
		}
		if err := t.lance(ctx, src, nil, cm, "--build", filepath.Join(bd, "b"), "--parallel"); err != nil {
			return nil, err
		}
		return range1(programmes(filepath.Join(bd, "b"), cible, 4)...)
	case "rust":
		cg := chemin("rust")
		env := []string{"CARGO_TARGET_DIR=" + filepath.Join(t.dossier, "cible")}
		if d := filepath.Join(dossierOutils(), "rust"); strings.HasPrefix(cg, d) {
			env = append(env, "RUSTUP_HOME="+filepath.Join(d, "rustup"), "RUSTUP_TOOLCHAIN=stable")
		}
		env = append(env, "CARGO_HOME="+filepath.Join(t.cache(), "cargo"))
		if len(r.Outils) > 1 {
			w := filepath.Join(t.dossier, "lien.sh")
			os.WriteFile(w, []byte("#!/bin/sh\nfor a; do shift; case $a in -lgcc_s) a=-lunwind;; -lgcc) continue;; esac; set -- \"$@\" \"$a\"; done\nexec \""+chemin("zig")+"\" cc \"$@\"\n"), 0o755)
			env = append(env, "CARGO_TARGET_"+strings.ToUpper(a)+"_UNKNOWN_LINUX_GNU_LINKER="+w, "CC="+w)
		}
		if err := t.lance(ctx, src, env, cg, "build", "--release"); err != nil {
			return nil, err
		}
		return range1(programmes(filepath.Join(t.dossier, "cible", "release"), cible, 0)...)
	case "dotnet":
		rid := map[string]string{"windows": "win-", "linux": "linux-"}[cible] + map[string]string{"amd64": "x64", "arm64": "arm64"}[arch]
		if err := t.lance(ctx, src, []string{"DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1", "DOTNET_CLI_HOME=" + filepath.Join(t.cache(), "dotnet"), "NUGET_PACKAGES=" + filepath.Join(t.cache(), "nuget"), "DOTNET_ROLL_FORWARD=Major", "DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1"}, chemin("dotnet"), "publish", r.entree, "-c", "Release", "-r", rid, "--self-contained", "true", "-p:PublishSingleFile=true", "-p:IncludeNativeLibrariesForSelfExtract=true", "-p:DebugType=none", "-p:EnableWindowsTargeting=true", "-o", bat); err != nil {
			return nil, err
		}
		l := programmes(bat, cible, 0)
		if e, _ := os.ReadDir(bat); len(e) > len(l)+1 { // une application web .NET a aussi des fichiers à côté
			return t.zippe(bat, nom, cible)
		}
		return range1(l...)
	case "python":
		if t.isolable() == "" && runtime.GOOS != "windows" {
			t.dis("Ton système ne permet pas d’isoler la compilation.")
		}
		v := filepath.Join(t.dossier, "venv")
		os.RemoveAll(v)
		uv := chemin("uv")
		env := []string{"UV_CACHE_DIR=" + filepath.Join(t.cache(), "uv"), "UV_PYTHON_INSTALL_DIR=" + filepath.Join(t.cache(), "python"), "UV_PYTHON_PREFERENCE=only-managed", "UV_LINK_MODE=copy", "UV_NO_PROGRESS=1", "VIRTUAL_ENV=" + v, "PYINSTALLER_CONFIG_DIR=" + filepath.Join(t.dossier, "pyi")}
		if os.Getenv("MYBUILD_PYTHON_SYSTEME") != "" {
			env[2] = "UV_PYTHON_PREFERENCE=only-system"
		}
		if err := t.lance(ctx, src, env, uv, "venv", v); err != nil {
			return nil, err
		}
		dep := []string{"pip", "install", "pyinstaller"}
		if existe(filepath.Join(src, "requirements.txt")) {
			dep = append(dep, "-r", "requirements.txt")
		} else if existe(filepath.Join(src, "pyproject.toml")) {
			dep = append(dep, ".")
		}
		if err := t.lance(ctx, src, env, uv, dep...); err != nil {
			return nil, err
		}
		py := filepath.Join(v, "bin", "python")
		if runtime.GOOS == "windows" {
			py = filepath.Join(v, "Scripts", "python.exe")
		}
		c := []string{"-m", "PyInstaller", "--onefile", "--noconfirm", "--clean", "--name", nom, "--distpath", bat, "--workpath", filepath.Join(t.dossier, "pyi-w"), "--specpath", filepath.Join(t.dossier, "pyi-s")}
		tout := lisTexte(filepath.Join(src, r.entree), 200000)
		if regexp.MustCompile(`(?m)^\s*(import|from)\s+(tkinter|PyQt|PySide|pygame|customtkinter|wx|kivy)`).MatchString(tout) {
			c = append(c, "--windowed")
		}
		for _, d := range []string{"assets", "data", "images", "img", "sounds", "fonts", "templates", "static", "res", "resources"} {
			if i, err := os.Stat(filepath.Join(src, d)); err == nil && i.IsDir() {
				c = append(c, "--add-data", filepath.Join(src, d)+string(os.PathListSeparator)+d)
			}
		}
		if err := t.lance(ctx, src, env, py, append(c, r.entree)...); err != nil {
			return nil, err
		}
		return range1(programmes(bat, cible, 0)...)
	case "node":
		nd := chemin("node")
		npm := filepath.Join(filepath.Dir(filepath.Dir(nd)), "lib", "node_modules", "npm", "bin", "npm-cli.js")
		if runtime.GOOS == "windows" {
			npm = filepath.Join(filepath.Dir(nd), "node_modules", "npm", "bin", "npm-cli.js")
		}
		if !existe(npm) {
			return nil, errors.New("npm est introuvable à côté de Node.js.")
		}
		env := []string{"npm_config_cache=" + filepath.Join(t.cache(), "npm"), "npm_config_update_notifier=false", "npm_config_fund=false", "npm_config_audit=false", "CI=1", "MYBUILD_CHEMIN=" + filepath.Dir(nd)}
		if !t.nodeFait {
			i := "install"
			if existe(filepath.Join(src, "package-lock.json")) {
				i = "ci"
			}
			if err := t.lance(ctx, src, env, nd, npm, i); err != nil {
				return nil, err
			}
			if err := t.lance(ctx, src, append(env, "CI=false"), nd, npm, "run", "build"); err != nil {
				return nil, err
			}
			t.nodeFait = true
		}
		for _, d := range []string{"dist", "build", "out", "public", "www", "docs", ".output/public"} {
			p := filepath.Join(src, filepath.FromSlash(d))
			if existe(filepath.Join(p, "index.html")) {
				return t.emballe(p, cible)
			}
			if l, _ := filepath.Glob(filepath.Join(p, "*", "index.html")); len(l) == 1 {
				return t.emballe(filepath.Dir(l[0]), cible)
			}
			if l, _ := filepath.Glob(filepath.Join(p, "*", "browser", "index.html")); len(l) == 1 {
				return t.emballe(filepath.Dir(l[0]), cible)
			}
		}
		return nil, errors.New("La construction a réussi mais aucune page index.html n’en est sortie. Ce projet est peut-être un serveur, pas une application web.")
	case "web":
		return t.emballe(src, cible)
	case "gradle":
		java, sdk := filepath.Dir(filepath.Dir(chemin("java"))), filepath.Join(t.cache(), "sdk")
		// les outils restent intacts : le projet travaille avec sa propre copie des licences et des paquets
		if err := t.sdk(ctx, java, sdk); err != nil {
			return nil, err
		}
		os.WriteFile(filepath.Join(src, "local.properties"), []byte("sdk.dir="+strings.NewReplacer("\\", "\\\\", ":", "\\:").Replace(sdk)+"\n"), 0o644)
		env := []string{"JAVA_HOME=" + java, "ANDROID_HOME=" + sdk, "ANDROID_SDK_ROOT=" + sdk, "GRADLE_USER_HOME=" + filepath.Join(t.cache(), "gradle"), "ANDROID_USER_HOME=" + filepath.Join(t.cache(), "android")}
		var err error
		for _, tache := range []string{"assembleRelease", "assembleDebug"} {
			if runtime.GOOS == "windows" {
				err = t.lance(ctx, src, env, filepath.Join(src, "gradlew.bat"), tache, "--no-daemon", "--console=plain")
			} else {
				err = t.lance(ctx, src, env, "/bin/sh", "./gradlew", tache, "--no-daemon", "--console=plain")
			}
			if err == nil || ctx.Err() != nil {
				break
			}
			t.dis("› La version finale ne se compile pas, essai de la version de test")
		}
		if err != nil {
			return nil, err
		}
		var l []string
		filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
			if err == nil && strings.HasSuffix(p, ".apk") && !strings.Contains(p, "intermediates") {
				l = append(l, p)
			}
			return nil
		})
		for i, p := range l { // une version finale sort sans signature : Android la refuserait
			if !strings.HasSuffix(p, "-unsigned.apk") {
				continue
			}
			k, err := cleAndroid(t.Depot.Proprio)
			if err != nil {
				return nil, err
			}
			b, err := os.ReadFile(p)
			if err == nil {
				b, err = fabrique.Signe(b, k)
			}
			if err != nil {
				return nil, err
			}
			l[i] = strings.TrimSuffix(p, "-unsigned.apk") + ".apk"
			if err := os.WriteFile(l[i], b, 0o644); err != nil {
				return nil, err
			}
		}
		return range1(l...)
	}
	return nil, errors.New("Recette inconnue.")
}

// programmes cherche les vrais programmes (en-tête PE ou ELF exécutable) dans un dossier.
func programmes(d, cible string, prof int) []string {
	var l []string
	filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(d, p)
		if e.IsDir() {
			if rel != "." && (e.Name() == "CMakeFiles" || strings.Count(rel, string(filepath.Separator)) >= prof) {
				return filepath.SkipDir
			}
			return nil
		}
		b := []byte(lisTexte(p, 64))
		if cible == "windows" && strings.EqualFold(filepath.Ext(p), ".exe") && bytes.HasPrefix(b, []byte("MZ")) {
			l = append(l, p)
		}
		if x := filepath.Ext(p); cible == "linux" && len(b) > 18 && bytes.HasPrefix(b, []byte("\x7fELF")) && (b[16] == 2 || b[16] == 3) && x != ".so" && !strings.Contains(e.Name(), ".so.") && x != ".o" {
			l = append(l, p)
		}
		return nil
	})
	return l
}

// sdk prépare le SDK Android du projet. La licence a été acceptée par la personne avant d'arriver ici.
func (t *Travail) sdk(ctx context.Context, java, sdk string) error {
	if existe(filepath.Join(sdk, "licenses", "android-sdk-license")) {
		return nil
	}
	lien := filepath.Join(sdk, "cmdline-tools", "latest")
	if err := os.MkdirAll(filepath.Dir(lien), 0o755); err != nil {
		return err
	}
	cp := filepath.Dir(filepath.Dir(chemin("android")))
	t.entree = strings.Repeat("y\n", 40)
	defer func() { t.entree = "" }()
	err := t.lance(ctx, sdk, []string{"JAVA_HOME=" + java}, filepath.Join(java, "bin", "java"+ext()), "-Dcom.android.sdklib.toolsdir="+cp, "-classpath", chemin("android"), "com.android.sdklib.tool.sdkmanager.SdkManagerCli", "--sdk_root="+sdk, "--licenses")
	if err != nil || !existe(filepath.Join(sdk, "licenses", "android-sdk-license")) {
		return errors.New("Les outils Android ne se sont pas installés. Le journal dit pourquoi.")
	}
	return nil
}
