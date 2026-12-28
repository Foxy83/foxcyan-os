package main

import (
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed coquille-windows.gz
var coquille []byte

func sys32(n string) string { return filepath.Join(os.Getenv("SystemRoot"), "System32", n) }
func cache(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}
func detache(c *exec.Cmd) {}
func tue(c *exec.Cmd) error {
	return cache(exec.Command(sys32("taskkill.exe"), "/T", "/F", "/PID", strconv.Itoa(c.Process.Pid))).Run()
}
func ouvre(u string) {
	c := exec.Command(sys32("rundll32.exe"), "url.dll,FileProtocolHandler", u)
	if !strings.HasPrefix(u, "http") {
		c = exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), u)
	}
	if c.Start() == nil {
		go c.Wait()
	}
}
func secours(u string) {
	for _, d := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		if p := filepath.Join(d, `Microsoft\Edge\Application\msedge.exe`); d != "" && existe(p) && exec.Command(p, "--app="+u, "--window-size=1280,820").Start() == nil {
			return
		}
	}
	ouvre(u)
}

var user = syscall.NewLazyDLL("user32.dll")

// devant : la fenêtre déjà ouverte passe au premier plan.
func devant(titre string) {
	t, _ := syscall.UTF16PtrFromString(titre)
	if f, _, _ := user.NewProc("FindWindowW").Call(0, uintptr(unsafe.Pointer(t))); f != 0 {
		if m, _, _ := user.NewProc("IsIconic").Call(f); m != 0 {
			user.NewProc("ShowWindow").Call(f, 9)
		}
		user.NewProc("SetForegroundWindow").Call(f)
	}
}
func executeInstalleur(p string) error { return exec.Command(p).Run() }

func espace(p string) int64 {
	for !existe(p) && filepath.Dir(p) != p {
		p = filepath.Dir(p)
	}
	var n uint64
	s, _ := syscall.UTF16PtrFromString(p)
	if r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(&n)), 0, 0); r == 0 {
		return 0
	}
	return int64(n)
}

type Lieu struct {
	Nom    string `json:"nom"`
	Chemin string `json:"chemin"`
	Libre  int64  `json:"libre"`
}

// lieux : le dossier de l'utilisateur, puis les autres disques fixes.
func lieux() []Lieu {
	sous := map[bool]string{true: "Jeux", false: "Applications"}[arcade()]
	a := filepath.Join(os.Getenv("LOCALAPPDATA"), "Foxcyan", sous)
	if x := os.Getenv("BOUTIQUE_DOSSIER"); essai == "oui" && x != "" {
		a = filepath.Join(x, sous)
	}
	l := []Lieu{{"Disque " + strings.ToUpper(filepath.VolumeName(a)), a, espace(a)}}
	k := syscall.NewLazyDLL("kernel32.dll")
	m, _, _ := k.NewProc("GetLogicalDrives").Call()
	for i := 0; i < 26; i++ {
		d := string(rune('A'+i)) + `:\`
		if m>>i&1 == 0 || strings.EqualFold(filepath.VolumeName(a)+`\`, d) {
			continue
		}
		s, _ := syscall.UTF16PtrFromString(d)
		if t, _, _ := k.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(s))); t != 3 && t != 2 {
			continue
		}
		if n := espace(d); n > 0 {
			l = append(l, Lieu{"Disque " + d[:2], filepath.Join(d, "Foxcyan", sous), n})
		}
	}
	return l
}

func commandeJeu(i *Installe, exe, pont string) (*exec.Cmd, error) {
	c := exec.Command(exe)
	c.Env, c.Dir = append(os.Environ(), "FOXCYAN_ARCADE="+pont), i.Dossier
	return c, nil
}

// ---- menu Démarrer
func dossierMenu() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Foxcyan`)
}

// lien crée un raccourci. Les valeurs passent par l'environnement : aucune n'est lue comme une commande.
func lien(vers, exe, args, phrase, ic string) error {
	c := cache(exec.Command(sys32(`WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-NonInteractive", "-Command", `$s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:B_VERS);$s.TargetPath=$env:B_EXE;$s.Arguments=$env:B_ARGS;$s.Description=$env:B_PHRASE;$s.WorkingDirectory=(Split-Path $env:B_EXE);if($env:B_IC){$s.IconLocation=$env:B_IC};$s.Save()`))
	c.Env = append(os.Environ(), "B_VERS="+vers, "B_EXE="+exe, "B_ARGS="+args, "B_PHRASE="+phrase, "B_IC="+ic)
	os.MkdirAll(filepath.Dir(vers), 0o755)
	if c.Run() != nil {
		return errors.New("Le raccourci n’a pas pu être créé.")
	}
	return nil
}
func ficIcone(id string) string { return filepath.Join(dossier(), "icones", id+".ico") }
func ajouteMenu(id, nom, phrase, exe string, args []string, ic []byte, cat, classe string) {
	// une icône Windows peut contenir directement un PNG de 256 points
	t := []byte{0, 0, 1, 0, 1, 0, 0, 0, 0, 0, 1, 0, 32, 0, byte(len(ic)), byte(len(ic) >> 8), byte(len(ic) >> 16), byte(len(ic) >> 24), 22, 0, 0, 0}
	os.MkdirAll(filepath.Dir(ficIcone(id)), 0o755)
	os.WriteFile(ficIcone(id), append(t, ic...), 0o644)
	os.WriteFile(ficIcone(id)+".nom", []byte(nomDossier(nom, id)), 0o644)
	lien(filepath.Join(dossierMenu(), nomDossier(nom, id)+".lnk"), exe, strings.Join(args, " "), phrase, ficIcone(id))
}
func nomLien(id string) string { b, _ := os.ReadFile(ficIcone(id) + ".nom"); return string(b) }
func enleveMenu(id string) {
	if n := nomLien(id); n != "" {
		os.Remove(filepath.Join(dossierMenu(), n+".lnk"))
	}
	os.Remove(ficIcone(id))
	os.Remove(ficIcone(id) + ".nom")
	os.Remove(dossierMenu()) // seulement s'il est vide
}
func copieBureau(id, titre string) error {
	n := nomLien(id)
	b, err := os.ReadFile(filepath.Join(dossierMenu(), n+".lnk"))
	if n == "" || err != nil {
		return errors.New("Active les raccourcis dans Paramètres, puis réinstalle le jeu.")
	}
	o, _ := cache(exec.Command(sys32(`WindowsPowerShell\v1.0\powershell.exe`), "-NoProfile", "-NonInteractive", "-Command", `[Console]::OutputEncoding=[Text.Encoding]::UTF8;[Environment]::GetFolderPath('Desktop')`)).Output()
	d := strings.TrimSpace(string(o))
	if d == "" {
		d = filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
	}
	if os.WriteFile(filepath.Join(d, n+".lnk"), b, 0o644) != nil {
		return errors.New("Le raccourci n’a pas pu être créé.")
	}
	return nil
}

// ---- ce programme lui-même
func cheminSoi() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", nomAppli(), nomAppli()+".exe")
}
func soiInstalle() bool {
	return existe(filepath.Join(dossierMenu(), nomAppli()+".lnk"))
}
func reg(a ...string) error { return cache(exec.Command(sys32("reg.exe"), a...)).Run() }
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
		os.Remove(but + ".ancien")
		os.Rename(but, but+".ancien")
		if err := os.WriteFile(but, b, 0o755); err != nil {
			return errors.New("Impossible d’écrire dans " + filepath.Dir(but) + ".")
		}
	}
	s := strings.ToLower(nomAppli())
	k := `HKCU\Software\Classes\` + s
	for _, a := range [][]string{{"add", k, "/ve", "/d", "URL:" + nomAppli(), "/f"}, {"add", k, "/v", "URL Protocol", "/d", "", "/f"}, {"add", k + `\DefaultIcon`, "/ve", "/d", but + ",0", "/f"}, {"add", k + `\shell\open\command`, "/ve", "/d", `"` + but + `" "%1"`, "/f"}} {
		if err := reg(a...); err != nil {
			return errors.New("Windows a refusé l’ajout au menu.")
		}
	}
	return lien(filepath.Join(dossierMenu(), nomAppli()+".lnk"), but, "", nomAppli()+", par Foxcyan", but+",0")
}
func relance() error {
	os.Remove(filepath.Join(dossier(), "ouvert"))
	if err := exec.Command(cheminSoi()).Start(); err != nil {
		return err
	}
	magasin.stoppe()
	os.Exit(0)
	return nil
}
func dejaLa(x string) string {
	if x == "" {
		return ""
	}
	for _, v := range []string{"LOCALAPPDATA", "ProgramFiles"} {
		x = strings.ReplaceAll(x, "%"+v+"%", os.Getenv(v))
	}
	if filepath.IsAbs(x) && existe(x) {
		return x
	}
	return ""
}
func ouvreLa(p string) error {
	c := exec.Command(p)
	if c.Start() != nil {
		return errors.New("Elle ne se lance pas.")
	}
	go c.Wait()
	return nil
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
