package main

import (
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const dossierFx = "Foxcyan"

var (
	k32    = syscall.NewLazyDLL("kernel32.dll")
	nt     = syscall.NewLazyDLL("ntdll.dll")
	sh32   = syscall.NewLazyDLL("shell32.dll")
	iph    = syscall.NewLazyDLL("iphlpapi.dll")
	adv    = syscall.NewLazyDLL("advapi32.dll")
	ntInfo = nt.NewProc("NtQuerySystemInformation")
)

func cache(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func p16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}
func info(cl uintptr, n int) []byte {
	for i := 0; i < 8; i++ {
		b := make([]byte, n)
		var u uint32
		r, _, _ := ntInfo.Call(cl, uintptr(unsafe.Pointer(&b[0])), uintptr(n), uintptr(unsafe.Pointer(&u)))
		if r == 0 {
			if int(u) < n && u > 0 {
				return b[:u]
			}
			return b
		}
		n = max(n*2, int(u)+65536)
	}
	return nil
}
func u64(b []byte) uint64 { return binary.LittleEndian.Uint64(b) }
func u32(b []byte) uint32 { return binary.LittleEndian.Uint32(b) }

type memEx struct {
	l, charge                              uint32
	tot, libre, ptot, plib, vt, vl, extend uint64
}

func memoire() memEx {
	m := memEx{}
	m.l = uint32(unsafe.Sizeof(m))
	k32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m)))
	return m
}

var av struct {
	sync.Mutex
	t     time.Time
	cpu   [][2]float64
	dd    map[string][3]float64
	net   map[string][2]float64
	cache M
}

func etat() M {
	av.Lock()
	defer av.Unlock()
	if av.cache != nil && time.Since(av.t) < 400*time.Millisecond {
		return av.cache
	}
	dt := time.Since(av.t).Seconds()
	av.t = time.Now()
	// SystemProcessorPerformanceInformation : 48 octets par processeur logique (repos, noyau, utilisateur, …)
	b := info(8, 48*runtime.NumCPU())
	var cp [][2]float64
	co := []float64{}
	var st, si float64
	for i := 0; i+48 <= len(b); i += 48 {
		r, t := float64(u64(b[i:])), float64(u64(b[i+8:])+u64(b[i+16:]))
		k := len(cp)
		cp = append(cp, [2]float64{t, r})
		v := 0.0
		if k < len(av.cpu) && t > av.cpu[k][0] {
			dT, dR := t-av.cpu[k][0], r-av.cpu[k][1]
			st += dT
			si += dR
			v = max(0, 100*(1-dR/dT))
		}
		co = append(co, v)
	}
	av.cpu = cp
	cpu := 0.0
	if st > 0 {
		cpu = max(0, 100*(1-si/st))
	}
	m := memoire()
	dd := map[string][3]float64{}
	ld := []Debit{}
	for i := 0; i < 16; i++ {
		h, e := syscall.CreateFile(p16(`\\.\PhysicalDrive`+strconv.Itoa(i)), 0, 3, nil, 3, 0, 0)
		if e != nil {
			continue
		}
		var o [88]byte
		var n uint32
		e = syscall.DeviceIoControl(h, 0x70020, nil, 0, &o[0], 88, &n, nil) // IOCTL_DISK_PERFORMANCE
		nom, bus := modeleDisque(h)
		syscall.CloseHandle(h)
		if e != nil {
			continue
		}
		k := strconv.Itoa(i)
		v := [3]float64{float64(u64(o[0:])), float64(u64(o[8:])), float64(u64(o[32:]))}
		q := float64(u64(o[56:])) // instant de la mesure
		d := Debit{Nom: k, Info: strings.TrimSpace(nom + " " + bus)}
		if a, ok := av.dd[k]; ok && dt > 0 {
			d.Lu, d.Ecrit = (v[0]-a[0])/dt, (v[1]-a[1])/dt
			d.Pris = min(100, max(0, 100-(v[2]-a[2])/1e7/dt*100))
		}
		_ = q
		dd[k] = v
		ld = append(ld, d)
	}
	av.dd = dd
	nt := map[string][2]float64{}
	ln := []Debit{}
	for _, x := range interfaces() {
		v := [2]float64{x.rx, x.tx}
		d := Debit{Nom: x.nom, Info: x.genre}
		if a, ok := av.net[x.nom]; ok && dt > 0 {
			d.Lu, d.Ecrit = max(0, (v[0]-a[0])/dt), max(0, (v[1]-a[1])/dt)
		}
		nt[x.nom] = v
		ln = append(ln, d)
	}
	av.net = nt
	up, _, _ := k32.NewProc("GetTickCount64").Call()
	g := nvidia()
	av.cache = M{"cpu": cpu, "coeurs": co, "mhz": frequence(), "mem": M{"tot": m.tot, "pris": m.tot - m.libre, "cache": uint64(0), "swap": m.ptot - min(m.ptot, m.tot), "swapPris": uint64(0)}, "disques": ld, "reseau": ln, "gpu": vide(g), "depuis": float64(up) / 1000, "procs": av2.n}
	return av.cache
}
func vide[T any](l []T) []T {
	if l == nil {
		return []T{}
	}
	return l
}
func frequence() float64 {
	n := runtime.NumCPU()
	b := make([]byte, 24*n) // PROCESSOR_POWER_INFORMATION
	r, _, _ := syscall.NewLazyDLL("powrprof.dll").NewProc("CallNtPowerInformation").Call(11, 0, 0, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r != 0 {
		return 0
	}
	s := 0.0
	for i := 0; i < n; i++ {
		s += float64(u32(b[24*i+8:]))
	}
	return s / float64(n)
}
func modeleDisque(h syscall.Handle) (string, string) {
	q := make([]byte, 12) // STORAGE_PROPERTY_QUERY : description du périphérique
	o := make([]byte, 1024)
	var n uint32
	if syscall.DeviceIoControl(h, 0x2D1400, &q[0], 12, &o[0], 1024, &n, nil) != nil || n < 36 {
		return "", ""
	}
	s := ""
	if p := int(u32(o[16:])); p > 0 && p < 1000 {
		e := p
		for e < 1024 && o[e] != 0 {
			e++
		}
		s = strings.TrimSpace(string(o[p:e]))
	}
	return s, map[uint32]string{17: "(NVMe)", 11: "(SATA)", 7: "(USB)"}[u32(o[28:])]
}

type carte struct {
	nom, genre string
	rx, tx     float64
}

func interfaces() (l []carte) {
	var t *byte
	if r, _, _ := iph.NewProc("GetIfTable2").Call(uintptr(unsafe.Pointer(&t))); r != 0 || t == nil {
		return
	}
	defer iph.NewProc("FreeMibTable").Call(uintptr(unsafe.Pointer(t)))
	const taille = 1352 // MIB_IF_ROW2
	n := int(*(*uint32)(unsafe.Pointer(t)))
	for i := 0; i < n && i < 512; i++ {
		b := unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(t), 8+i*taille)), taille)
		alias := texte16(b[28 : 28+514])
		genre, materiel := u32(b[1128:]), b[1152]&1 == 1 // Type, InterfaceAndOperStatusFlags.HardwareInterface
		if !materiel || u32(b[1156:]) != 1 || (genre != 6 && genre != 71) {
			continue
		}
		l = append(l, carte{alias, map[uint32]string{6: "Câble", 71: "Wi-Fi"}[genre], float64(u64(b[1208:])), float64(u64(b[1280:]))})
	}
	return
}
func texte16(b []byte) string {
	u := []uint16{}
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

/* ---- processus : une seule lecture du système, sans ouvrir chaque programme ---- */
var av2 struct {
	sync.Mutex
	t time.Time
	c map[int][2]float64
	n int
}
var exes sync.Map

type ident struct{ exe, user string }

func processus() []Proc {
	av2.Lock()
	defer av2.Unlock()
	b := info(5, 1<<20)
	dt := time.Since(av2.t).Seconds()
	av2.t = time.Now()
	l := []Proc{}
	c := map[int][2]float64{}
	base := uintptr(0)
	if len(b) > 0 {
		base = uintptr(unsafe.Pointer(&b[0]))
	}
	now := float64(time.Now().UnixNano())/100 + 116444736000000000
	for o := 0; o+256 <= len(b); {
		x := b[o:]
		pid := int(u64(x[80:]))
		p := Proc{Pid: pid, Fils: int(u32(x[4:])), Pere: int(u64(x[88:])), Mem: u64(x[8:]), Priorit: int(int32(u32(x[72:])))}
		if n, q := int(binary.LittleEndian.Uint16(x[56:])), uintptr(u64(x[64:])); n > 0 && q >= base && q+uintptr(n) <= base+uintptr(len(b)) {
			i := int(q - base)
			p.Nom = texte16(b[i : i+n])
		}
		if pid == 4 {
			p.Nom = "Système"
		}
		v := [2]float64{float64(u64(x[40:]) + u64(x[48:])), float64(u64(x[232:]) + u64(x[240:]))}
		if cr := float64(u64(x[32:])); cr > 0 {
			p.Temps = max(0, (now-cr)/1e7)
		}
		if a, ok := av2.c[pid]; ok && dt > 0 {
			p.Cpu, p.Disque = max(0, (v[0]-a[0])/1e7/dt/float64(runtime.NumCPU())*100), max(0, (v[1]-a[1])/dt)
		}
		c[pid] = v
		if pid != 0 {
			k := strconv.Itoa(pid) + "." + strconv.FormatUint(u64(x[32:]), 36)
			if i, ok := exes.Load(k); ok {
				p.Exe, p.User = i.(ident).exe, i.(ident).user
			} else {
				i := identite(pid)
				exes.Store(k, i)
				p.Exe, p.User = i.exe, i.user
			}
			l = append(l, p)
		}
		n := int(u32(x))
		if n == 0 {
			break
		}
		o += n
	}
	runtime.KeepAlive(b)
	av2.c = c
	av2.n = len(l)
	return l
}
func identite(pid int) (r ident) {
	h, e := syscall.OpenProcess(0x1000, false, uint32(pid))
	if e != nil {
		return
	}
	defer syscall.CloseHandle(h)
	b := make([]uint16, 1024)
	n := uint32(1024)
	if x, _, _ := k32.NewProc("QueryFullProcessImageNameW").Call(uintptr(h), 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))); x != 0 {
		r.exe = syscall.UTF16ToString(b[:n])
	}
	var t syscall.Token
	if syscall.OpenProcessToken(h, syscall.TOKEN_QUERY, &t) == nil {
		if u, e := t.GetTokenUser(); e == nil {
			if a, _, _, e := u.User.Sid.LookupAccount(""); e == nil {
				r.user = a
			}
		}
		t.Close()
	}
	return
}
func tue(pid int, force bool) error {
	if pid <= 4 || pid == os.Getpid() {
		return fmt.Errorf("Ce processus ne peut pas être arrêté.")
	}
	h, e := syscall.OpenProcess(syscall.PROCESS_TERMINATE, false, uint32(pid))
	if e != nil {
		return fmt.Errorf("Windows protège ce processus : il ne peut pas être arrêté d’ici.")
	}
	defer syscall.CloseHandle(h)
	return syscall.TerminateProcess(h, 1)
}

func lecteurs() []M {
	l := []M{}
	m, _, _ := k32.NewProc("GetLogicalDrives").Call()
	for i := 0; i < 26; i++ {
		if m>>i&1 == 0 {
			continue
		}
		r := string(rune('A'+i)) + `:\`
		g, _, _ := k32.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(p16(r))))
		var li, to, f uint64
		k32.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(p16(r))), uintptr(unsafe.Pointer(&li)), uintptr(unsafe.Pointer(&to)), uintptr(unsafe.Pointer(&f)))
		n, s := make([]uint16, 262), make([]uint16, 262)
		k32.NewProc("GetVolumeInformationW").Call(uintptr(unsafe.Pointer(p16(r))), uintptr(unsafe.Pointer(&n[0])), 261, 0, 0, 0, uintptr(unsafe.Pointer(&s[0])), 261)
		nom := syscall.UTF16ToString(n)
		if nom == "" {
			nom = map[uintptr]string{2: "Lecteur amovible", 4: "Lecteur réseau", 5: "Lecteur CD"}[g]
			if nom == "" {
				nom = "Disque local"
			}
		}
		l = append(l, M{"chemin": r, "nom": nom + " (" + r[:2] + ")", "fs": syscall.UTF16ToString(s), "tot": to, "libre": li, "amovible": g == 2 || g == 5, "reseau": g == 4, "systeme": strings.EqualFold(r[:2], os.Getenv("SystemDrive"))})
	}
	return l
}

type shfo struct {
	h        uintptr
	f        uint32
	de, vers *uint16
	flags    uint16
	annule   int32
	noms     uintptr
	titre    *uint16
}

func corbeille(l []string) error {
	var u []uint16
	for _, f := range l {
		x, e := syscall.UTF16FromString(f)
		if e != nil {
			return e
		}
		u = append(u, x...)
	}
	if len(u) == 0 {
		return nil
	}
	u = append(u, 0)
	o := shfo{f: 3, de: &u[0], flags: 0x40 | 0x10 | 0x4 | 0x400} // corbeille, sans fenêtre
	if r, _, _ := sh32.NewProc("SHFileOperationW").Call(uintptr(unsafe.Pointer(&o))); r != 0 || o.annule != 0 {
		return fmt.Errorf("Windows n’a pas pu mettre ces éléments à la corbeille (fichier ouvert ailleurs ?).")
	}
	return nil
}

/* ---- capteurs : les températures demandent un pilote sous Windows, AIDA64 les partage quand il est ouvert ---- */
func sondes() []Capteur {
	h, _, _ := k32.NewProc("OpenFileMappingW").Call(4, 0, uintptr(unsafe.Pointer(p16("AIDA64_SensorValues"))))
	if h == 0 {
		return nil
	}
	defer syscall.CloseHandle(syscall.Handle(h))
	p, _, _ := k32.NewProc("MapViewOfFile").Call(h, 4, 0, 0, 0)
	if p == 0 {
		return nil
	}
	defer k32.NewProc("UnmapViewOfFile").Call(p)
	var mi struct {
		base, alloc     uintptr
		prot            uint32
		part            uint16
		taille          uintptr
		etat, pro, genr uint32
	}
	k32.NewProc("VirtualQuery").Call(p, uintptr(unsafe.Pointer(&mi)), unsafe.Sizeof(mi))
	if mi.taille == 0 {
		return nil
	}
	b := unsafe.Slice(*(**byte)(unsafe.Pointer(&p)), mi.taille)
	n := 0
	for n < len(b) && b[n] != 0 {
		n++
	}
	return aida(string(b[:n]))
}
func aida(s string) (l []Capteur) {
	var r struct {
		X []struct {
			XMLName xml.Name
			Id      string `xml:"id"`
			Label   string `xml:"label"`
			Value   string `xml:"value"`
		} `xml:",any"`
	}
	d := xml.NewDecoder(strings.NewReader("<r>" + latin(s) + "</r>"))
	d.Strict = false
	if d.Decode(&r) != nil {
		return
	}
	for _, x := range r.X {
		v, e := strconv.ParseFloat(strings.TrimSpace(x.Value), 64)
		if e != nil {
			continue
		}
		u, g := "", "AIDA64"
		switch x.XMLName.Local {
		case "temp":
			u, g = "°C", "Températures (AIDA64)"
		case "fan":
			u, g = "tr/min", "Ventilateurs (AIDA64)"
		case "duty":
			u, g = "%", "Ventilateurs (AIDA64)"
		case "volt":
			u, g = "V", "Tensions (AIDA64)"
		case "curr":
			u, g = "A", "Courants (AIDA64)"
		case "pwr":
			u, g = "W", "Puissances (AIDA64)"
		default:
			continue
		}
		l = append(l, Capteur{"aida." + x.Id, g, x.Label, v, u})
	}
	return
}
func latin(s string) string { // AIDA64 écrit dans l'alphabet de Windows
	r := make([]rune, len(s))
	for i := 0; i < len(s); i++ {
		r[i] = rune(s[i])
	}
	return string(r)
}

/* ---- applis au démarrage : registre ---- */
const cleRun = `Software\Microsoft\Windows\CurrentVersion\Run`
const cleOk = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`

func valeurs(rac syscall.Handle, cle string, f func(string, []byte)) {
	var h syscall.Handle
	if syscall.RegOpenKeyEx(rac, p16(cle), 0, syscall.KEY_READ, &h) != nil {
		return
	}
	defer syscall.RegCloseKey(h)
	for i := uint32(0); i < 500; i++ {
		n, d := make([]uint16, 512), make([]byte, 8192)
		ln, ld := uint32(512), uint32(8192)
		var t uint32
		if r, _, _ := adv.NewProc("RegEnumValueW").Call(uintptr(h), uintptr(i), uintptr(unsafe.Pointer(&n[0])), uintptr(unsafe.Pointer(&ln)), 0, uintptr(unsafe.Pointer(&t)), uintptr(unsafe.Pointer(&d[0])), uintptr(unsafe.Pointer(&ld))); r != 0 {
			return
		}
		f(syscall.UTF16ToString(n[:ln]), d[:ld])
	}
}
func demarrage() []M {
	l := []M{}
	for i, r := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		non := map[string]bool{}
		valeurs(r, cleOk, func(n string, d []byte) { non[n] = len(d) > 0 && d[0]&1 == 1 })
		valeurs(r, cleRun, func(n string, d []byte) {
			l = append(l, M{"k": n, "nom": n, "cmd": texte16(d), "on": !non[n], "systeme": i == 1})
		})
	}
	return l
}
func demarrageMet(k string, on bool) error {
	ok := false
	valeurs(syscall.HKEY_CURRENT_USER, cleRun, func(n string, _ []byte) { ok = ok || n == k })
	if !ok {
		return fmt.Errorf("Cette appli démarre pour tous les comptes du PC : change-la dans les paramètres de Windows.")
	}
	var h syscall.Handle
	if r, _, _ := adv.NewProc("RegCreateKeyExW").Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(p16(cleOk))), 0, 0, 0, 0x20006, 0, uintptr(unsafe.Pointer(&h)), 0); r != 0 {
		return syscall.Errno(r)
	}
	defer syscall.RegCloseKey(h)
	d := make([]byte, 12)
	d[0] = 2
	if !on {
		d[0] = 3
	}
	if r, _, _ := adv.NewProc("RegSetValueExW").Call(uintptr(h), uintptr(unsafe.Pointer(p16(k))), 0, 3, uintptr(unsafe.Pointer(&d[0])), 12); r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
func services() []M {
	l := []M{}
	m, _, _ := adv.NewProc("OpenSCManagerW").Call(0, 0, 4)
	if m == 0 {
		return l
	}
	defer adv.NewProc("CloseServiceHandle").Call(m)
	b := make([]byte, 256<<10)
	var suite uint32
	for {
		var manque, n uint32
		r, _, e := adv.NewProc("EnumServicesStatusExW").Call(m, 0, 0x30, 3, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), uintptr(unsafe.Pointer(&manque)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&suite)), 0)
		base := uintptr(unsafe.Pointer(&b[0]))
		s := func(o int) string {
			q := uintptr(u64(b[o:]))
			if q < base || q >= base+uintptr(len(b)) {
				return ""
			}
			return texte16(b[q-base:])
		}
		for i := 0; i < int(n); i++ {
			o := i * 56
			et := u32(b[o+20:])
			t := "inactive"
			if et == 4 {
				t = "active"
			}
			l = append(l, M{"nom": s(o), "texte": s(o + 8), "etat": t, "detail": map[uint32]string{1: "arrêté", 2: "démarre", 3: "s’arrête", 4: "en cours", 7: "en pause"}[et], "pid": u32(b[o+44:])})
		}
		if r != 0 || e != syscall.ERROR_MORE_DATA || n == 0 {
			break
		}
	}
	return l
}
func reg(cle, v string) string {
	r := ""
	valeurs(syscall.HKEY_LOCAL_MACHINE, cle, func(n string, d []byte) {
		if strings.EqualFold(n, v) {
			r = texte16(d)
		}
	})
	return strings.TrimSpace(r)
}
func fiche() M {
	h, _ := os.Hostname()
	const w = `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	o := reg(w, "ProductName")
	b := reg(w, "CurrentBuild")
	if n, _ := strconv.Atoi(b); n >= 22000 {
		o = strings.Replace(o, "Windows 10", "Windows 11", 1)
	}
	g := []string{}
	for i := 0; i < 8; i++ {
		if x := reg(`SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}\000`+strconv.Itoa(i), "DriverDesc"); x != "" {
			g = append(g, x)
		}
	}
	return M{"os": o, "version": reg(w, "DisplayVersion"), "id": "windows", "noyau": b, "nom": h, "cpu": reg(`HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString"), "coeurs": 0, "logiques": runtime.NumCPU(), "mem": memoire().tot, "gpu": g,
		"carte": strings.TrimSpace(reg(`HARDWARE\DESCRIPTION\System\BIOS`, "BaseBoardManufacturer") + " " + reg(`HARDWARE\DESCRIPTION\System\BIOS`, "BaseBoardProduct")), "modele": strings.TrimSpace(reg(`HARDWARE\DESCRIPTION\System\BIOS`, "SystemManufacturer") + " " + reg(`HARDWARE\DESCRIPTION\System\BIOS`, "SystemProductName")), "plateforme": "windows"}
}

func ponts() (l []pont) {
	if p := ouvreChromaNatif(); p != nil {
		l = append(l, p)
	} else if p := ouvreRazer(); p != nil { // vieille version de Razer : son service local
		l = append(l, p)
	}
	rgbOuvert := ouvreRGB()
	if rgbOuvert != nil {
		l = append(l, rgbOuvert)
	}
	if rgbOuvert == nil || !strings.Contains(strings.ToLower(nomsDe(rgbOuvert)), "asus") {
		if p := ouvreAsus(); p != nil {
			l = append(l, p)
		}
	}
	return
}

// Windows : les lumières reviennent à chaque ouverture de session, tant qu'elles sont allumées dans MyChroma
func demarreC(on bool) {
	k := `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	if !on {
		c := exec.Command("reg", "delete", k, "/v", "MyChroma", "/f")
		cache(c)
		c.Run()
		return
	}
	if x, e := os.Executable(); e == nil {
		if m := filepath.Join(filepath.Dir(x), "MySurf Chroma.exe"); fichierLa(m) { // le nom et l'icône que Razer Chroma affiche
			x = m
		}
		c := exec.Command("reg", "add", k, "/v", "MyChroma", "/t", "REG_SZ", "/d", `"`+x+`" chroma`, "/f")
		cache(c)
		c.Run()
	}
}
func chromaUneFois(reglageC) bool { return false }

func fichierLa(f string) bool { i, e := os.Stat(f); return e == nil && !i.IsDir() }
