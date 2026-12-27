package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func cache(c *exec.Cmd)   {}
func lis(f string) string { b, _ := os.ReadFile(f); return strings.TrimSpace(string(b)) }
func nb(s string) float64 { v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64); return v }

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
	var cp [][2]float64
	var pc []float64
	for _, x := range strings.Split(lis("/proc/stat"), "\n") {
		f := strings.Fields(x)
		if len(f) < 8 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		t := 0.0
		for _, y := range f[1:9] {
			t += nb(y)
		}
		cp = append(cp, [2]float64{t, nb(f[4]) + nb(f[5])})
	}
	for i, x := range cp {
		v := 0.0
		if i < len(av.cpu) && x[0] > av.cpu[i][0] {
			v = max(0, 100*(1-(x[1]-av.cpu[i][1])/(x[0]-av.cpu[i][0])))
		}
		pc = append(pc, v)
	}
	av.cpu = cp
	m := map[string]uint64{}
	for _, x := range strings.Split(lis("/proc/meminfo"), "\n") {
		if f := strings.Fields(x); len(f) > 1 {
			m[strings.TrimSuffix(f[0], ":")] = uint64(nb(f[1])) << 10
		}
	}
	dd := map[string][3]float64{}
	var ld []Debit
	for _, x := range strings.Split(lis("/proc/diskstats"), "\n") {
		f := strings.Fields(x)
		if len(f) < 13 {
			continue
		}
		n := f[2]
		if _, e := os.Stat("/sys/block/" + n + "/device"); e != nil || strings.HasPrefix(n, "sr") {
			continue
		}
		v := [3]float64{nb(f[5]) * 512, nb(f[9]) * 512, nb(f[12])}
		a, ok := av.dd[n]
		d := Debit{Nom: n, Info: strings.TrimSpace(lis("/sys/block/" + n + "/device/model"))}
		if ok && dt > 0 {
			d.Lu, d.Ecrit, d.Pris = (v[0]-a[0])/dt, (v[1]-a[1])/dt, min(100, (v[2]-a[2])/dt/10)
		}
		dd[n] = v
		ld = append(ld, d)
	}
	av.dd = dd
	nt := map[string][2]float64{}
	var ln []Debit
	for _, x := range strings.Split(lis("/proc/net/dev"), "\n") {
		n, r, ok := strings.Cut(x, ":")
		n = strings.TrimSpace(n)
		f := strings.Fields(r)
		if !ok || len(f) < 9 || n == "lo" {
			continue
		}
		if _, e := os.Stat("/sys/class/net/" + n + "/device"); e != nil {
			continue
		}
		v := [2]float64{nb(f[0]), nb(f[8])}
		d := Debit{Nom: n}
		if a, ok := av.net[n]; ok && dt > 0 {
			d.Lu, d.Ecrit = (v[0]-a[0])/dt, (v[1]-a[1])/dt
		}
		if _, e := os.Stat("/sys/class/net/" + n + "/wireless"); e == nil {
			d.Info = "Wi-Fi"
		} else {
			d.Info = "Câble"
		}
		nt[n] = v
		ln = append(ln, d)
	}
	av.net = nt
	mhz, k := 0.0, 0.0
	for _, f := range glob("/sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_cur_freq") {
		mhz += nb(lis(f)) / 1000
		k++
	}
	if k > 0 {
		mhz /= k
	} else {
		for _, x := range strings.Split(lis("/proc/cpuinfo"), "\n") {
			if strings.HasPrefix(x, "cpu MHz") {
				mhz = nb(x[strings.Index(x, ":")+1:])
				break
			}
		}
	}
	g := append([]Gpu{}, nvidia()...)
	g = append(g, amd()...)
	if len(pc) == 0 {
		pc = []float64{0}
	}
	np := 0
	for _, x := range glob("/proc/[0-9]*") {
		_ = x
		np++
	}
	av.cache = M{"cpu": pc[0], "coeurs": pc[1:], "mhz": mhz, "mem": M{"tot": m["MemTotal"], "pris": m["MemTotal"] - m["MemAvailable"], "cache": m["Cached"], "swap": m["SwapTotal"], "swapPris": m["SwapTotal"] - m["SwapFree"]}, "disques": vide(ld), "reseau": vide(ln), "gpu": g, "depuis": nb(strings.Fields(lis("/proc/uptime") + " 0")[0]), "procs": np}
	return av.cache
}
func vide[T any](l []T) []T {
	if l == nil {
		return []T{}
	}
	return l
}
func glob(p string) []string { l, _ := filepath.Glob(p); return l }

func amd() (l []Gpu) {
	for _, c := range glob("/sys/class/drm/card[0-9]*/device/gpu_busy_percent") {
		d := filepath.Dir(c)
		g := Gpu{Nom: "Carte graphique", Util: nb(lis(c)), Mem: uint64(nb(lis(d + "/mem_info_vram_used"))), Tot: uint64(nb(lis(d + "/mem_info_vram_total")))}
		if n := lis(d + "/product_name"); n != "" {
			g.Nom = n
		} else if lis(d+"/vendor") == "0x1002" {
			g.Nom = "Carte graphique AMD"
		}
		for _, h := range glob(d + "/hwmon/hwmon*") {
			g.Temp = nb(lis(h+"/temp1_input")) / 1000
			g.Watt = max(nb(lis(h+"/power1_average")), nb(lis(h+"/power1_input"))) / 1e6
			if m := nb(lis(h + "/pwm1")); m > 0 {
				g.Vent = m / 2.55
			}
			g.Mhz = nb(lis(h+"/freq1_input")) / 1e6
		}
		l = append(l, g)
	}
	return
}

var nomSonde = map[string]string{"coretemp": "Processeur", "k10temp": "Processeur", "zenpower": "Processeur", "nvme": "SSD NVMe", "drivetemp": "Disque", "amdgpu": "Carte graphique", "acpitz": "Carte mère", "iwlwifi_1": "Wi-Fi", "spd5118": "Mémoire", "jc42": "Mémoire", "BAT0": "Batterie", "BAT1": "Batterie"}

func sondes() (l []Capteur) {
	vu := map[string]int{}
	for _, h := range glob("/sys/class/hwmon/hwmon*") {
		p := lis(h + "/name")
		g := nomSonde[p]
		if g == "" {
			g = "Carte mère (" + p + ")"
		}
		vu[g]++
		if vu[g] > 1 {
			g += " " + strconv.Itoa(vu[g])
		}
		for _, t := range [][4]string{{"temp", "Température", "°C", "1000"}, {"fan", "Ventilateur", "tr/min", "1"}, {"in", "Tension", "V", "1000"}, {"power", "Puissance", "W", "1000000"}, {"curr", "Courant", "A", "1000"}} {
			for _, f := range glob(h + "/" + t[0] + "[0-9]*_input") {
				s := lis(f)
				if s == "" {
					continue
				}
				b := strings.TrimSuffix(f, "_input")
				n := lis(b + "_label")
				if n == "" {
					n = t[1]
					if k := strings.TrimPrefix(filepath.Base(b), t[0]); k != "1" {
						n += " " + k
					}
				}
				l = append(l, Capteur{"hw." + p + "." + strconv.Itoa(vu[nomSonde[p]]) + "." + filepath.Base(b), g, n, nb(s) / nb(t[3]), t[2]})
			}
		}
	}
	return
}

var avp struct {
	sync.Mutex
	t time.Time
	c map[int][2]float64
}
var noms sync.Map

func processus() []Proc {
	avp.Lock()
	defer avp.Unlock()
	dt := time.Since(avp.t).Seconds()
	avp.t = time.Now()
	c := map[int][2]float64{}
	l := []Proc{}
	up := nb(strings.Fields(lis("/proc/uptime") + " 0")[0])
	page := uint64(os.Getpagesize())
	for _, d := range glob("/proc/[0-9]*") {
		pid, _ := strconv.Atoi(filepath.Base(d))
		s := lis(d + "/stat")
		a, b := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
		if a < 0 || b < a || len(s) < b+3 {
			continue
		}
		f := strings.Fields(s[b+2:])
		if len(f) < 22 || f[1] == "2" || pid == 2 { // tâches internes du noyau : à part
			continue
		}
		p := Proc{Pid: pid, Nom: s[a+1 : b], Etat: f[0], Fils: int(nb(f[17])), Priorit: int(nb(f[16])), Temps: up - nb(f[19])/100}
		p.Pere = int(nb(f[1]))
		if m := strings.Fields(lis(d + "/statm")); len(m) > 2 {
			p.Mem = uint64(max(0, nb(m[1])-nb(m[2]))) * page
		}
		p.Cmd = strings.TrimSpace(string(bytes.ReplaceAll([]byte(lis(d+"/cmdline")), []byte{0}, []byte{' '})))
		if len(p.Cmd) > 400 {
			p.Cmd = p.Cmd[:400]
		}
		p.Exe, _ = os.Readlink(d + "/exe")
		if p.Exe != "" && len(p.Nom) == 15 && strings.HasPrefix(filepath.Base(p.Exe), p.Nom) {
			p.Nom = filepath.Base(p.Exe)
		}
		if st, e := os.Stat(d); e == nil {
			u := strconv.Itoa(int(st.Sys().(*syscall.Stat_t).Uid))
			if n, ok := noms.Load(u); ok {
				p.User = n.(string)
			} else {
				p.User = u
				if x, e := user.LookupId(u); e == nil {
					p.User = x.Username
				}
				noms.Store(u, p.User)
			}
		}
		io := 0.0
		for _, x := range strings.Split(lis(d+"/io"), "\n") {
			if strings.HasPrefix(x, "read_bytes") || strings.HasPrefix(x, "write_bytes") {
				io += nb(x[strings.Index(x, ":")+1:])
			}
		}
		v := [2]float64{nb(f[11]) + nb(f[12]), io}
		if o, ok := avp.c[pid]; ok && dt > 0 {
			p.Cpu, p.Disque = max(0, (v[0]-o[0])/dt/float64(runtime.NumCPU())), max(0, (v[1]-o[1])/dt)
		}
		c[pid] = v
		l = append(l, p)
	}
	avp.c = c
	return l
}

func tue(pid int, force bool) error {
	if pid < 2 || pid == os.Getpid() {
		return fmt.Errorf("Ce processus ne peut pas être arrêté.")
	}
	s := syscall.SIGTERM
	if force {
		s = syscall.SIGKILL
	}
	switch e := syscall.Kill(pid, s); e {
	case nil:
		return nil
	case syscall.EPERM:
		return fmt.Errorf("Ce processus appartient au système : tu n’as pas le droit de l’arrêter.")
	case syscall.ESRCH:
		return fmt.Errorf("Ce processus est déjà arrêté.")
	default:
		return e
	}
}

func lecteurs() []M {
	l := []M{}
	vu := map[string]bool{}
	et := map[string]string{}
	for _, f := range glob("/dev/disk/by-label/*") {
		if d, e := filepath.EvalSymlinks(f); e == nil {
			n := filepath.Base(f)
			for i := 0; i+3 < len(n); i++ {
				if n[i] == '\\' && n[i+1] == 'x' {
					if v, e := strconv.ParseUint(n[i+2:i+4], 16, 8); e == nil {
						n = n[:i] + string([]byte{byte(v)}) + n[i+4:]
					}
				}
			}
			et[d] = n
		}
	}
	decode := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\134`, `\`)
	acc := func(p, src, fs string) {
		var s syscall.Statfs_t
		if vu[src] || syscall.Statfs(p, &s) != nil || s.Blocks == 0 {
			return
		}
		vu[src] = true
		r := false
		if b := filepath.Base(src); b != "" {
			for _, x := range glob("/sys/block/*/" + b) {
				r = lis(filepath.Dir(x)+"/removable") == "1"
			}
		}
		n := et[src]
		if p == "/var/home" || p == "/" {
			n = "Système"
		}
		if n == "" {
			n = filepath.Base(p)
		}
		reseau := strings.HasPrefix(fs, "nfs") || fs == "cifs" || fs == "smb3" || strings.HasPrefix(fs, "fuse.sshfs") || fs == "fuse.rclone"
		l = append(l, M{"chemin": p, "nom": n, "fs": fs, "tot": s.Blocks * uint64(s.Bsize), "libre": s.Bavail * uint64(s.Bsize), "amovible": r, "reseau": reseau, "systeme": p == "/" || p == "/var/home", "src": src})
	}
	m := [][]string{}
	for _, x := range strings.Split(lis("/proc/self/mounts"), "\n") {
		if f := strings.Fields(x); len(f) > 3 {
			m = append(m, []string{f[0], decode.Replace(f[1]), f[2]})
		}
	}
	sort.SliceStable(m, func(i, j int) bool { return m[i][1] == "/var/home" && m[j][1] != "/var/home" })
	for _, f := range m {
		ok := strings.HasPrefix(f[0], "/dev/") || strings.HasPrefix(f[2], "nfs") || f[2] == "cifs" || f[2] == "smb3" || strings.HasPrefix(f[2], "fuse.sshfs") || f[2] == "fuse.rclone"
		if !ok || strings.HasPrefix(f[1], "/boot") || strings.HasPrefix(f[1], "/snap") || strings.HasPrefix(f[1], "/sysroot") || strings.HasPrefix(f[1], "/etc") || f[2] == "squashfs" || f[2] == "erofs" || strings.HasPrefix(f[0], "/dev/loop") {
			continue
		}
		if strings.HasPrefix(f[1], "/var") && f[1] != "/var/home" && !strings.HasPrefix(f[1], "/var/mnt") && !strings.HasPrefix(f[1], "/var/run/media") {
			continue
		}
		acc(f[1], f[0], f[2])
	}
	if len(l) == 0 { // FoxcyanOS : « / » est une image en lecture seule, la place est dans /var
		if _, e := os.Stat("/var/home"); e == nil {
			acc("/var/home", "/var", "")
		} else {
			acc("/", "/", "")
		}
	}
	return l
}

func corbeille(l []string) error {
	for _, f := range l {
		if o, e := exec.Command("gio", "trash", "--", f).CombinedOutput(); e != nil {
			return fmt.Errorf("Impossible de mettre à la corbeille : %s", strings.TrimSpace(string(o)))
		}
	}
	return nil
}

func ini(f, k string) string {
	g := false
	for _, x := range strings.Split(lis(f), "\n") {
		if strings.HasPrefix(x, "[") {
			g = x == "[Desktop Entry]"
		}
		if g && strings.HasPrefix(x, k+"=") {
			return x[len(k)+1:]
		}
	}
	return ""
}
func dossiersDem() (string, []string) {
	h, _ := os.UserHomeDir()
	return h + "/.config/autostart", []string{"/etc/xdg/autostart"}
}
func demarrage() []M {
	moi, sys := dossiersDem()
	l := []M{}
	vu := map[string]bool{}
	for _, d := range append([]string{moi}, sys...) {
		for _, f := range glob(d + "/*.desktop") {
			b := filepath.Base(f)
			if vu[b] {
				continue
			}
			vu[b] = true
			o, sf := ini(f, "OnlyShowIn"), f
			if d == moi && ini(f, "Exec") == "" {
				sf = sys[0] + "/" + b
			}
			if ini(sf, "Exec") == "" || (o != "" && !strings.Contains(o, "KDE")) || (d != moi && ini(sf, "NoDisplay") == "true") {
				continue
			}
			n := ini(sf, "Name[fr]")
			if n == "" {
				n = ini(sf, "Name")
			}
			l = append(l, M{"k": b, "nom": n, "cmd": ini(sf, "Exec"), "on": ini(f, "Hidden") != "true", "systeme": d != moi})
		}
	}
	return l
}
func demarrageMet(k string, on bool) error {
	if k != filepath.Base(k) || !strings.HasSuffix(k, ".desktop") {
		return fmt.Errorf("Nom refusé.")
	}
	moi, sys := dossiersDem()
	f := moi + "/" + k
	s, e := os.ReadFile(f)
	if e != nil {
		if s, e = os.ReadFile(sys[0] + "/" + k); e != nil {
			return e
		}
	}
	var o []string
	g := false
	for _, x := range strings.Split(strings.TrimRight(string(s), "\n"), "\n") {
		if strings.HasPrefix(x, "Hidden=") {
			continue
		}
		o = append(o, x)
		if !g && x == "[Desktop Entry]" {
			g = true
			if !on {
				o = append(o, "Hidden=true")
			}
		}
	}
	os.MkdirAll(moi, 0755)
	return os.WriteFile(f, []byte(strings.Join(o, "\n")+"\n"), 0644)
}
func services() []M {
	l := []M{}
	b, _ := exec.Command("systemctl", "list-units", "--type=service", "--all", "--plain", "--no-legend", "--no-pager").Output()
	for _, x := range strings.Split(string(b), "\n") {
		f := strings.Fields(x)
		if len(f) > 4 && f[1] != "not-found" {
			l = append(l, M{"nom": strings.TrimSuffix(f[0], ".service"), "etat": f[2], "detail": f[3], "texte": strings.Join(f[4:], " ")})
		}
	}
	return l
}
func fiche() M {
	c := ""
	for _, x := range strings.Split(lis("/proc/cpuinfo"), "\n") {
		if strings.HasPrefix(x, "model name") {
			c = strings.TrimSpace(x[strings.Index(x, ":")+1:])
			break
		}
	}
	h, _ := os.Hostname()
	o := map[string]string{}
	for _, x := range strings.Split(lis("/etc/os-release"), "\n") {
		if k, v, ok := strings.Cut(x, "="); ok {
			o[k] = strings.Trim(v, `"`)
		}
	}
	co := map[string]bool{}
	for _, f := range glob("/sys/devices/system/cpu/cpu[0-9]*/topology") {
		co[lis(f+"/physical_package_id")+"."+lis(f+"/core_id")] = true
	}
	return M{"os": o["PRETTY_NAME"], "version": o["VERSION"], "id": o["ID"], "noyau": lis("/proc/sys/kernel/osrelease"), "nom": h, "cpu": c, "coeurs": len(co), "logiques": runtime.NumCPU(), "mem": etat()["mem"].(M)["tot"], "gpu": nomsGpu(), "carte": strings.TrimSpace(lis("/sys/class/dmi/id/board_vendor") + " " + lis("/sys/class/dmi/id/board_name")), "modele": strings.TrimSpace(lis("/sys/class/dmi/id/sys_vendor") + " " + lis("/sys/class/dmi/id/product_name")), "plateforme": "linux"}
}
func nomsGpu() []string {
	l := []string{}
	b, _ := exec.Command("lspci").Output()
	for _, x := range strings.Split(string(b), "\n") {
		if strings.Contains(x, "VGA") || strings.Contains(x, "3D controller") {
			if i := strings.Index(x, ": "); i > 0 {
				l = append(l, x[i+2:])
			}
		}
	}
	return l
}
