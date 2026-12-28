package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
	if !strings.HasPrefix(u, "http") { // un dossier : sans ça, Windows préfère « MyBuild.exe » au dossier « MyBuild » d'à côté
		c = exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), u)
	}
	if c.Start() == nil {
		go c.Wait()
	}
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

// choisitDossier ouvre la fenêtre de Windows. Une chaîne vide : la personne a renoncé.
func choisitDossier(titre string) (string, error) {
	type rep struct {
		d string
		e error
	}
	c := make(chan rep)
	go func() {
		runtime.LockOSThread() // cette fenêtre veut un fil d'exécution rien qu'à elle, qui se ferme ensuite
		d, err := fenetreDossier(titre)
		c <- rep{d, err}
	}()
	r := <-c
	return r.d, r.e
}

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

func appel(o uintptr, n int, a ...uintptr) uintptr { // la n-ième fonction d'un objet COM
	t := *(*uintptr)(unsafe.Pointer(o))
	r, _, _ := syscall.SyscallN(*(*uintptr)(unsafe.Pointer(t + uintptr(n)*unsafe.Sizeof(t))), append([]uintptr{o}, a...)...)
	return r
}
func fenetreDossier(titre string) (string, error) {
	rate := errors.New("La fenêtre de choix ne s’ouvre pas.")
	ole, u32 := syscall.NewLazyDLL("ole32.dll"), syscall.NewLazyDLL("user32.dll")
	ole.NewProc("CoInitializeEx").Call(0, 2|4)
	defer ole.NewProc("CoUninitialize").Call()
	cls := guid{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iid := guid{0xD57C7288, 0xD4AD, 0x4768, [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	var f uintptr
	if r, _, _ := ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&f))); r != 0 || f == 0 {
		return "", rate
	}
	defer appel(f, 2)
	var o uint32
	appel(f, 10, uintptr(unsafe.Pointer(&o)))
	appel(f, 9, uintptr(o|0x20|0x40)) // des dossiers, et seulement ceux du disque
	t, _ := syscall.UTF16PtrFromString(titre)
	appel(f, 17, uintptr(unsafe.Pointer(t)))
	h, _, _ := u32.NewProc("GetForegroundWindow").Call()
	if r := appel(f, 3, h); r != 0 {
		return "", nil
	}
	var i uintptr
	if appel(f, 20, uintptr(unsafe.Pointer(&i))) != 0 || i == 0 {
		return "", rate
	}
	defer appel(i, 2)
	var p *uint16
	if appel(i, 5, 0x80058000, uintptr(unsafe.Pointer(&p))) != 0 || p == nil {
		return "", rate
	}
	defer ole.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(p)))
	l := []uint16{}
	for q := p; *q != 0; q = (*uint16)(unsafe.Add(unsafe.Pointer(q), 2)) {
		l = append(l, *q)
	}
	return syscall.UTF16ToString(l), nil
}
