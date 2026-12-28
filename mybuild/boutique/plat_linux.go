package main

import (
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

//go:embed coquille-linux.gz
var coquille []byte

func ouvre(u string)                 { c := exec.Command("xdg-open", u); detache(c); c.Start(); go c.Wait() }
func secours(u string)               { ouvre(u) }
func devant(string)                  {}
func detache(c *exec.Cmd)            { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func tue(c *exec.Cmd) error          { return syscall.Kill(-c.Process.Pid, syscall.SIGTERM) }
func executeInstalleur(string) error { return errors.New("Windows seulement") }

func fermeSecret(b []byte) ([]byte, error) { return b, nil } // lisible par son propriétaire seulement
func ouvreSecret(b []byte) ([]byte, error) { return b, nil }

func maison() string { h, _ := os.UserHomeDir(); return h }
func donnees() string {
	if x := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(x) {
		return x
	}
	return filepath.Join(maison(), ".local/share")
}
func espace(p string) int64 {
	var s syscall.Statfs_t
	for p != "/" && !existe(p) {
		p = filepath.Dir(p)
	}
	if syscall.Statfs(p, &s) != nil {
		return 0
	}
	return int64(s.Bavail) * s.Bsize
}

type Lieu struct {
	Nom    string `json:"nom"`
	Chemin string `json:"chemin"`
	Libre  int64  `json:"libre"`
}

// lieux : le dossier personnel, puis les autres disques où l'on peut écrire.
func lieux() []Lieu {
	sous := "Foxcyan/Jeux"
	a := filepath.Join(donnees(), sous)
	if x := os.Getenv("BOUTIQUE_DOSSIER"); essai == "oui" && x != "" {
		a = filepath.Join(x, sous)
	}
	l := []Lieu{{"Ce PC", a, espace(a)}}
	u := filepath.Base(maison())
	for _, m := range []string{"/run/media/" + u + "/*", "/var/run/media/" + u + "/*", "/media/" + u + "/*", "/mnt/*", "/var/mnt/*"} {
		v, _ := filepath.Glob(m)
		for _, d := range v {
			i, err := os.Stat(d)
			if err != nil || !i.IsDir() || syscall.Access(d, 2) != nil {
				continue
			}
			var s, p syscall.Stat_t
			if syscall.Stat(d, &s) != nil || syscall.Stat(filepath.Dir(d), &p) != nil || s.Dev == p.Dev {
				continue // pas un disque monté
			}
			deja := false
			for _, x := range l {
				deja = deja || filepath.Base(filepath.Dir(filepath.Dir(x.Chemin))) == filepath.Base(d)
			}
			if !deja {
				l = append(l, Lieu{filepath.Base(d), filepath.Join(d, sous), espace(d)})
			}
		}
	}
	return l
}

// commandeJeu : un jeu de la communauté tourne à l'écart. Il ne voit ni les fichiers personnels, ni le compte.
func commandeJeu(i *Installe, exe, pont string) (*exec.Cmd, error) {
	env := append(os.Environ(), "FOXCYAN_ARCADE="+pont)
	b, err := exec.LookPath("bwrap")
	if err == nil && exec.Command(b, "--dev-bind", "/", "/", "true").Run() == nil {
		h, _ := filepath.EvalSymlinks(maison())
		sien := filepath.Join(dossier(), "maisons", i.Id)
		os.MkdirAll(sien, 0o700)
		os.WriteFile(pont, nil, 0o600)
		run := os.Getenv("XDG_RUNTIME_DIR")
		a := []string{"--dev-bind", "/", "/", "--bind", sien, h}
		if h2 := maison(); h2 != h && !strings.HasPrefix(h, "/var/home") {
			a = append(a, "--bind", sien, h2)
		}
		d, _ := filepath.EvalSymlinks(i.Dossier)
		a = append(a, "--ro-bind", d, d, "--bind", pont, pont, "--unshare-pid", "--proc", "/proc", "--die-with-parent", "--chdir", d)
		if x := os.Getenv("XAUTHORITY"); strings.HasPrefix(x, maison()) && existe(x) {
			a = append(a, "--ro-bind", x, x)
		}
		if run != "" { // sans ces deux portes, un programme ne peut pas en lancer un autre hors de son enclos
			for _, x := range []string{"bus", "systemd"} {
				if p := filepath.Join(run, x); existe(p) {
					if x == "bus" {
						a = append(a, "--ro-bind", "/dev/null", p)
					} else {
						a = append(a, "--tmpfs", p)
					}
				}
			}
		}
		r, _ := filepath.Rel(i.Dossier, exe)
		c := exec.Command(b, append(a, "--unsetenv", "DBUS_SESSION_BUS_ADDRESS", "--", filepath.Join(d, r))...)
		c.Env, c.Dir = env, d
		return c, nil
	}
	c := exec.Command(exe)
	c.Env, c.Dir = env, i.Dossier
	return c, nil
}

// ---- menu des applications
func idMenu(id string) string { return "fr.foxcyan." + strings.ToLower(nomAppli()) + "-" + id }
func ficMenu(id string) string {
	return filepath.Join(donnees(), "applications", idMenu(id)+".desktop")
}
func ficIcone(n string) string {
	return filepath.Join(donnees(), "icons/hicolor/256x256/apps", n+".png")
}

var propreDesktop = strings.NewReplacer("\n", " ", "\r", " ", "\\", "")

func entre(s string) string { // valeur d'Exec
	return `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%", "\n", "").Replace(s) + `"`
}
func ajouteMenu(id, nom, phrase, exe string, args []string, ic []byte, cat, classe string) {
	n := idMenu(id)
	os.MkdirAll(filepath.Dir(ficIcone(n)), 0o755)
	os.WriteFile(ficIcone(n), ic, 0o644)
	x := entre(exe)
	for _, a := range args {
		x += " " + entre(a)
	}
	t := "[Desktop Entry]\nType=Application\nName=" + propreDesktop.Replace(nom) + "\nComment=" + propreDesktop.Replace(phrase) + "\nExec=" + x + "\nIcon=" + n + "\nTerminal=false\n"
	if cat == "" {
		cat = "Network"
	}
	t += "Categories=" + cat + ";\n"
	if classe != "" {
		t += "StartupWMClass=" + classe + "\n"
	}
	os.MkdirAll(filepath.Dir(ficMenu(id)), 0o755)
	os.WriteFile(ficMenu(id), []byte(t), 0o644)
	exec.Command("update-desktop-database", filepath.Dir(ficMenu(id))).Run()
}
func enleveMenu(id string) {
	os.Remove(ficMenu(id))
	os.Remove(ficIcone(idMenu(id)))
	exec.Command("update-desktop-database", filepath.Dir(ficMenu(id))).Run()
}
func copieBureau(id, titre string) error {
	b, err := os.ReadFile(ficMenu(id))
	if err != nil {
		return errors.New("Active les raccourcis dans Paramètres, puis réinstalle le jeu.")
	}
	d, _ := exec.Command("xdg-user-dir", "DESKTOP").Output()
	p := strings.TrimSpace(string(d))
	if p == "" || p == maison() {
		p = filepath.Join(maison(), "Desktop")
	}
	os.MkdirAll(p, 0o755)
	if os.WriteFile(filepath.Join(p, nomDossier(titre, id)+".desktop"), b, 0o755) != nil {
		return errors.New("Le raccourci n’a pas pu être créé.")
	}
	return nil
}

// ---- ce programme lui-même
func cheminSoi() string { return filepath.Join(maison(), ".local/bin", strings.ToLower(nomAppli())) }
func soiInstalle() bool {
	return existe("/usr/share/applications/"+idAppli()+".desktop") || existe(filepath.Join(donnees(), "applications", idAppli()+".desktop")) || existe(filepath.Join(donnees(), "applications", "fr.foxcyan.myapps-"+strings.ToLower(nomAppli())+".desktop"))
}
func installeSoi() error {
	moi, err := os.Executable()
	if err != nil {
		return err
	}
	but := cheminSoi()
	if moi != but {
		b, err := os.ReadFile(moi)
		if err != nil {
			return err
		}
		os.MkdirAll(filepath.Dir(but), 0o755)
		os.Remove(but)
		if err := os.WriteFile(but, b, 0o755); err != nil {
			return errors.New("Impossible d’écrire dans ton dossier personnel.")
		}
	}
	os.MkdirAll(filepath.Dir(ficIcone(idAppli())), 0o755)
	os.WriteFile(ficIcone(idAppli()), icone(), 0o644)
	d := filepath.Join(donnees(), "applications")
	os.MkdirAll(d, 0o755)
	if err := os.WriteFile(filepath.Join(d, idAppli()+".desktop"), []byte(ficheSoi(but)), 0o644); err != nil {
		return err
	}
	exec.Command("update-desktop-database", d).Run()
	exec.Command("xdg-mime", "default", idAppli()+".desktop", "x-scheme-handler/"+strings.ToLower(nomAppli())).Run()
	return nil
}
func ficheSoi(exe string) string {
	p, c := "Les jeux de PowerUp et les applications Foxcyan", "Game;PackageManager;"
	return "[Desktop Entry]\nType=Application\nName=" + nomAppli() + "\nComment=" + p + "\nExec=" + entre(exe) + " %u\nIcon=" + idAppli() + "\nTerminal=false\nStartupWMClass=" + idAppli() + "\nCategories=" + c + "\nMimeType=x-scheme-handler/" + strings.ToLower(nomAppli()) + ";\n"
}
func relance() error {
	c := exec.Command("sh", "-c", `sleep 1; exec "$0"`, cheminSoi())
	detache(c)
	os.Remove(filepath.Join(dossier(), "ouvert"))
	if err := c.Start(); err != nil {
		return err
	}
	magasin.stoppe()
	os.Exit(0)
	return nil
}

// dejaLa : une application du système, d'après sa fiche de menu.
func dejaLa(x string) string {
	if x == "" || strings.ContainsAny(x, "/\\") {
		return ""
	}
	for _, d := range []string{"/usr/share/applications", "/usr/local/share/applications", filepath.Join(donnees(), "applications")} {
		if p := filepath.Join(d, x); existe(p) {
			return p
		}
	}
	return ""
}
func ouvreLa(p string) error {
	for _, a := range [][]string{{"gio", "launch", p}, {"gtk-launch", strings.TrimSuffix(filepath.Base(p), ".desktop")}} {
		if q, err := exec.LookPath(a[0]); err == nil {
			c := exec.Command(q, a[1:]...)
			detache(c)
			if c.Start() == nil {
				go c.Wait()
				return nil
			}
		}
	}
	return errors.New("Ouvre-la depuis le menu des applications.")
}

// choisitDossier ouvre la fenêtre du bureau. Une chaîne vide : la personne a renoncé.
func choisitDossier(titre string) (string, error) {
	for _, a := range [][]string{{"kdialog", "--title", titre, "--getexistingdirectory", maison()}, {"zenity", "--file-selection", "--directory", "--title=" + titre}} {
		q, err := exec.LookPath(a[0])
		if err != nil {
			continue
		}
		b, err := exec.Command(q, a[1:]...).Output()
		if err != nil {
			return "", nil
		}
		return strings.TrimRight(string(b), "\n"), nil
	}
	return "", errors.New("Il manque « kdialog » ou « zenity » pour choisir un dossier.")
}
