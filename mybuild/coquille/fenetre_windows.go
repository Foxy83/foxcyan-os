package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

var propre = regexp.MustCompile(`[^a-z0-9.-]`)

func fenetre(u, id string) {
	for _, d := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		p := filepath.Join(d, `Microsoft\Edge\Application\msedge.exe`)
		if _, err := os.Stat(p); d != "" && err == nil {
			prof := filepath.Join(os.Getenv("LOCALAPPDATA"), "MyBuild-applications", propre.ReplaceAllString(id, "_"))
			if exec.Command(p, "--app="+u, "--user-data-dir="+prof, "--no-first-run", "--disable-features=Translate", "--no-default-browser-check", "--window-size=1200,800").Start() == nil {
				return
			}
		}
	}
	exec.Command(filepath.Join(os.Getenv("SystemRoot"), `System32\rundll32.exe`), "url.dll,FileProtocolHandler", u).Start()
}
