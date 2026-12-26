package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

var propre = regexp.MustCompile(`[^a-z0-9.-]`)

func fenetre(u, id string) {
	c, _ := os.UserConfigDir()
	prof := filepath.Join(c, "mybuild-applications", propre.ReplaceAllString(id, "_"))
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
