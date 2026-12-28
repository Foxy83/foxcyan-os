package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func sansFenetre(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func tue(c *exec.Cmd) error   { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
func ouvre(u string)          { c := exec.Command("xdg-open", u); c.Start(); go c.Wait() }

func telechargements() string {
	h, _ := os.UserHomeDir()
	c := os.Getenv("XDG_CONFIG_HOME")
	if c == "" {
		c = filepath.Join(h, ".config")
	}
	for _, l := range strings.Split(lisTexte(filepath.Join(c, "user-dirs.dirs"), 8000), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "XDG_DOWNLOAD_DIR="); ok {
			if v = strings.ReplaceAll(strings.Trim(v, "\""), "$HOME", h); filepath.IsAbs(v) && existe(v) {
				return v
			}
		}
	}
	return filepath.Join(h, "Downloads")
}

func menuFait() bool {
	h, _ := os.UserHomeDir()
	return existe(filepath.Join(h, ".local/share/applications/fr.foxcyan.MyBuild.desktop")) || existe("/usr/share/applications/fr.foxcyan.MyBuild.desktop")
}

// menu copie MyBuild dans ~/.local, l'ajoute au menu et lui confie les liens « mybuild: ».
func menu() error {
	h, _ := os.UserHomeDir()
	moi, err := os.Executable()
	if err != nil {
		return err
	}
	but := filepath.Join(h, ".local/bin/mybuild")
	if moi != but {
		b, err := os.ReadFile(moi)
		if err != nil {
			return err
		}
		os.MkdirAll(filepath.Dir(but), 0o755)
		os.Remove(but)
		if err := os.WriteFile(but, b, 0o755); err != nil {
			return err
		}
	}
	ic := filepath.Join(h, ".local/share/icons/hicolor/256x256/apps/fr.foxcyan.MyBuild.png")
	os.MkdirAll(filepath.Dir(ic), 0o755)
	os.WriteFile(ic, icone, 0o644)
	d := filepath.Join(h, ".local/share/applications")
	os.MkdirAll(d, 0o755)
	if err := os.WriteFile(filepath.Join(d, "fr.foxcyan.MyBuild.desktop"), []byte("[Desktop Entry]\nType=Application\nName=MyBuild\nComment=Compile un projet MyGit sur cet ordinateur\nExec=\""+but+"\" %u\nIcon=fr.foxcyan.MyBuild\nCategories=Development;\nMimeType=x-scheme-handler/mybuild;\n"), 0o644); err != nil {
		return err
	}
	exec.Command("update-desktop-database", d).Run()
	exec.Command("xdg-mime", "default", "fr.foxcyan.MyBuild.desktop", "x-scheme-handler/mybuild").Run()
	return nil
}

func secours(u string) { ouvre(u) }

// Sur Linux, le fichier n'est lisible que par son propriétaire, et les projets compilés ne voient pas le dossier personnel.
func fermeSecret(b []byte) ([]byte, error) { return b, nil }
func ouvreSecret(b []byte) ([]byte, error) { return b, nil }

// choisitDossier ouvre la fenêtre du bureau. Une chaîne vide : la personne a renoncé.
func choisitDossier(titre string) (string, error) {
	for _, a := range [][]string{{"kdialog", "--title", titre, "--getexistingdirectory", os.Getenv("HOME")}, {"zenity", "--file-selection", "--directory", "--title=" + titre}} {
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
