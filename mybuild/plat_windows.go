package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"
)

func sansFenetre(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func tue(c *exec.Cmd) error {
	k := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "taskkill.exe"), "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid))
	sansFenetre(k)
	return k.Run()
}
func ouvre(u string) {
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", u)
	c.Start()
	go c.Wait()
}

func telechargements() string {
	// FOLDERID_Downloads : suit le dossier même si l'utilisateur l'a déplacé
	id := [16]byte{0x90, 0xE2, 0x4D, 0x37, 0x3F, 0x12, 0x65, 0x45, 0x91, 0x64, 0x39, 0xC4, 0x92, 0x5E, 0x46, 0x7B}
	var p *uint16
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath").Call(uintptr(unsafe.Pointer(&id)), 0, 0, uintptr(unsafe.Pointer(&p)))
	if r == 0 && p != nil {
		s := syscall.UTF16ToString(unsafe.Slice(p, 1024)[:func() int {
			n := 0
			for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
				n++
			}
			return n
		}()])
		syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(p)))
		return s
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "Downloads")
}

func reg(a ...string) error {
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe"), a...)
	sansFenetre(c)
	return c.Run()
}
func menuFait() bool { return reg("query", `HKCU\Software\Classes\mybuild\shell\open\command`) == nil }

// menu copie MyBuild dans le dossier de l'utilisateur, crée le raccourci et lui confie les liens « mybuild: ».
func menu() error {
	moi, err := os.Executable()
	if err != nil {
		return err
	}
	d := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "MyBuild")
	but := filepath.Join(d, "MyBuild.exe")
	if moi != but {
		b, err := os.ReadFile(moi)
		if err != nil {
			return err
		}
		os.MkdirAll(d, 0o755)
		os.Remove(but + ".ancien")
		os.Rename(but, but+".ancien")
		if err := os.WriteFile(but, b, 0o755); err != nil {
			return err
		}
	}
	k := `HKCU\Software\Classes\mybuild`
	for _, a := range [][]string{{"add", k, "/ve", "/d", "URL:MyBuild", "/f"}, {"add", k, "/v", "URL Protocol", "/d", "", "/f"}, {"add", k + `\DefaultIcon`, "/ve", "/d", but + ",0", "/f"}, {"add", k + `\shell\open\command`, "/ve", "/d", `"` + but + `" "%1"`, "/f"}} {
		if err := reg(a...); err != nil {
			return err
		}
	}
	c := exec.Command(filepath.Join(os.Getenv("SystemRoot"), `System32\WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-NonInteractive", "-Command", `$s=(New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path ([Environment]::GetFolderPath('Programs')) 'MyBuild.lnk'));$s.TargetPath=$env:MB_BUT;$s.Description='Compile un projet MyGit sur cet ordinateur';$s.Save()`)
	c.Env = append(os.Environ(), "MB_BUT="+but)
	sansFenetre(c)
	return c.Run()
}

// secours : sans WebView2, une fenêtre d'Edge sans onglet, sinon le navigateur.
func secours(u string) {
	for _, d := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		p := filepath.Join(d, `Microsoft\Edge\Application\msedge.exe`)
		if d != "" && existe(p) && exec.Command(p, "--app="+u, "--window-size=1180,800").Start() == nil {
			return
		}
	}
	ouvre(u)
}

type donnee struct {
	n uint32
	p *byte
}

func protege(nom string, b []byte) ([]byte, error) { // chiffré par Windows pour ce compte
	if len(b) == 0 {
		return nil, syscall.EINVAL
	}
	i, o := donnee{uint32(len(b)), &b[0]}, donnee{}
	r, _, err := syscall.NewLazyDLL("crypt32.dll").NewProc(nom).Call(uintptr(unsafe.Pointer(&i)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&o)))
	if r == 0 {
		return nil, err
	}
	s := append([]byte{}, unsafe.Slice(o.p, o.n)...)
	syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree").Call(uintptr(unsafe.Pointer(o.p)))
	return s, nil
}
func fermeSecret(b []byte) ([]byte, error) { return protege("CryptProtectData", b) }
func ouvreSecret(b []byte) ([]byte, error) { return protege("CryptUnprotectData", b) }
