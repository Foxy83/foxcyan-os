package main

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type hidL struct{ f *os.File }

func (h hidL) rapport(b []byte) error { // HIDIOCSFEATURE
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, h.f.Fd(), uintptr(0xC0000000|len(b)<<16|'H'<<8|6), uintptr(unsafe.Pointer(&b[0]))); e != 0 {
		return e
	}
	return nil
}
func (h hidL) ferme() { h.f.Close() }

// un clavier de cette marque qui comprend ce rapport
func cherche(marque uint16, rap byte) (hid, string) {
	l, _ := filepath.Glob("/sys/class/hidraw/*/device")
	for _, d := range l {
		u, _ := os.ReadFile(d + "/uevent")
		if !strings.Contains(string(u), fmt.Sprintf(":%08X:", marque)) {
			continue
		}
		desc, _ := os.ReadFile(d + "/report_descriptor")
		if !bytes.Contains(desc, []byte{0x85, rap}) {
			continue
		}
		f, e := os.OpenFile("/dev/"+filepath.Base(filepath.Dir(d)), os.O_RDWR, 0)
		if e != nil {
			continue
		}
		return hidL{f}, "Clavier ASUS"
	}
	return nil, ""
}

/* ---- Rétroéclairage que Linux connaît déjà : PC portables de toutes marques, en couleur ou en blanc ---- */
type led struct {
	d, nom string
	max    int
	ordre  []int // place du rouge, du vert et du bleu ; vide : une seule couleur
	upower bool
	der    string
}
type leds struct {
	l []*led
	t time.Time
}

var racineLeds = "/sys/class/leds"

func texte(f string) string { b, _ := os.ReadFile(f); return strings.TrimSpace(string(b)) }
func ecrit(f, v string) error {
	h, e := os.OpenFile(f, os.O_WRONLY, 0)
	if e != nil {
		return e
	}
	defer h.Close()
	_, e = h.WriteString(v)
	return e
}
func ouvreLeds() pont {
	o := &leds{}
	l, _ := filepath.Glob(racineLeds + "/*")
	for _, d := range l {
		n := strings.ToLower(filepath.Base(d))
		if !strings.Contains(n, "kbd_backlight") && !strings.HasPrefix(n, "rgb:") {
			continue
		}
		x := &led{d: d, nom: "Clavier du PC portable"}
		if strings.HasPrefix(n, "rgb:") && !strings.Contains(n, "kbd") {
			x.nom = "Lumières du PC"
		}
		x.max, _ = strconv.Atoi(texte(d + "/max_brightness"))
		if x.max < 1 {
			continue
		}
		if ix := strings.Fields(texte(d + "/multi_index")); len(ix) >= 3 && syscall.Access(d+"/multi_intensity", 2) == nil {
			for _, k := range []string{"red", "green", "blue"} {
				for i, y := range ix {
					if y == k {
						x.ordre = append(x.ordre, i)
					}
				}
			}
			if len(x.ordre) != 3 || len(ix) != 3 {
				x.ordre = nil
			}
		}
		if x.ordre == nil {
			x.nom += " (une couleur)"
		}
		if syscall.Access(d+"/brightness", 2) != nil {
			if !strings.Contains(n, "kbd_backlight") || sysBus("org.freedesktop.UPower", "/org/freedesktop/UPower/KbdBacklight", "org.freedesktop.UPower.KbdBacklight", "GetMaxBrightness") == "" {
				continue
			}
			x.upower = true
		}
		o.l = append(o.l, x)
	}
	if len(o.l) == 0 {
		return nil
	}
	return o
}
func (o *leds) appareils() (l []M) {
	for _, x := range o.l {
		l = append(l, M{"nom": x.nom, "n": 0, "par": "Linux"})
	}
	return
}
func (o *leds) pose(r reglageC, t float64) error {
	if (r.monte > 0 || !r.fixe()) && time.Since(o.t) < 120*time.Millisecond {
		return nil
	}
	o.t = time.Now()
	for i, x := range o.l {
		c := r.a((float64(i)+0.5)/float64(len(o.l)), t)
		k := max(c[0], c[1], c[2]) / 255
		if r.monte > 0 && r.monte < 0.8 && len(o.l) == 1 { // une seule zone : elle monte par paliers, comme une jauge
			k = r.monte / 0.8
			b := couleur(r.Couleur)
			c = rgb{b[0] * k, b[1] * k, b[2] * k}
		}
		v, v2 := "", strconv.Itoa(int(math.Round(k*float64(x.max))))
		if x.ordre != nil {
			g := make([]string, 3)
			for j, q := range x.ordre {
				g[q] = strconv.Itoa(int(math.Round(c[j])))
			}
			v = strings.Join(g, " ")
			if v2 = strconv.Itoa(x.max); k == 0 {
				v2 = "0"
			}
		}
		if v+"|"+v2 == x.der {
			continue
		}
		if v != "" {
			if e := ecrit(x.d+"/multi_intensity", v); e != nil {
				return e
			}
		}
		if x.upower {
			sysBus("org.freedesktop.UPower", "/org/freedesktop/UPower/KbdBacklight", "org.freedesktop.UPower.KbdBacklight", "SetBrightness", "i", v2)
		} else if e := ecrit(x.d+"/brightness", v2); e != nil {
			return e
		}
		x.der = v + "|" + v2
	}
	return nil
}
func (o *leds) ferme() {}
