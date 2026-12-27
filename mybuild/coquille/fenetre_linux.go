package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func secours(u, id string) {
	c, _ := os.UserConfigDir()
	prof := filepath.Join(c, "mybuild-applications", id)
	for _, n := range []string{"chromium", "chromium-browser", "google-chrome", "microsoft-edge", "brave-browser"} {
		if p, err := exec.LookPath(n); err == nil {
			if exec.Command(p, "--app="+u, "--user-data-dir="+prof, "--no-first-run", "--disable-features=Translate", "--window-size=1200,800").Start() == nil {
				return
			}
		}
	}
	if p, err := exec.LookPath("mysurf"); err == nil && exec.Command(p, "--new-window", u).Start() == nil {
		return
	}
	exec.Command("xdg-open", u).Start()
}

// auMenu ajoute l'application au menu à sa première ouverture, sauf si un paquet l'a déjà fait. « --retirer » l'enlève.
func auMenu(moi string, m fiche, ic []byte, id string) bool {
	h, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	d, i := filepath.Join(h, ".local/share/applications", id+".desktop"), filepath.Join(h, ".local/share/icons/hicolor/256x256/apps", id+".png")
	if len(os.Args) > 1 && os.Args[1] == "--retirer" {
		os.Remove(d)
		os.Remove(i)
		return true
	}
	if _, err := os.Stat("/usr/share/applications/" + id + ".desktop"); err == nil || strings.ContainsAny(moi, "\"`$\\") {
		return false
	}
	q := strings.NewReplacer("\n", " ", "\\", "")
	t := "[Desktop Entry]\nType=Application\nName=" + q.Replace(m.Titre) + "\nComment=" + q.Replace(m.Description) + "\nExec=\"" + strings.ReplaceAll(moi, "%", "%%") + "\"\nIcon=" + id + "\nStartupWMClass=" + id + "\nCategories=Network;\nTerminal=false\n"
	if b, _ := os.ReadFile(d); string(b) != t {
		os.MkdirAll(filepath.Dir(d), 0o755)
		os.MkdirAll(filepath.Dir(i), 0o755)
		os.WriteFile(i, ic, 0o644)
		os.WriteFile(d, []byte(t), 0o644)
	}
	return false
}
