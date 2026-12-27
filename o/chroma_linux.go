package main

import (
	"math"
	"os/exec"
	"strconv"
	"strings"
)

const dossierFx = "foxcyan"

type openrazer struct {
	d   []string
	n   []string
	der string
	mat map[string][2]int
}

func bus(a ...string) string {
	b, e := exec.Command("busctl", append([]string{"--user", "--timeout=3", "call", "org.razer"}, a...)...).Output()
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func sysBus(a ...string) string {
	b, e := exec.Command("busctl", append([]string{"--system", "--timeout=2", "call"}, a...)...).Output()
	if e != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}
func ouvreOpenRazer() pont {
	if exec.Command("sh", "-c", "command -v openrazer-daemon").Run() != nil {
		return nil
	}
	o := &openrazer{}
	for i, x := range strings.Split(bus("/org/razer", "razer.devices", "getDevices"), `"`) {
		if i%2 == 1 && x != "" && !strings.ContainsAny(x, "/ ") {
			o.d = append(o.d, x)
			n := strings.Split(bus("/org/razer/device/"+x, "razer.device.misc", "getDeviceName"), `"`)
			if len(n) > 1 {
				o.n = append(o.n, n[1])
			} else {
				o.n = append(o.n, "Appareil Razer")
			}
		}
	}
	if len(o.d) == 0 {
		return nil
	}
	return o
}
func (o *openrazer) appareils() (l []M) {
	for _, n := range o.n {
		l = append(l, M{"nom": n, "n": 0, "par": "OpenRazer"})
	}
	return
}

// le matériel fait lui-même les effets : une seule demande suffit
func (o *openrazer) pose(r reglageC, t float64) error {
	if r.monte > 0 {
		return o.trame(r)
	}
	c := couleur(r.Couleur)
	k := func(i int) string { return strconv.Itoa(int(math.Round(c[i] * r.Lum))) }
	cle := r.Effet + k(0) + "," + k(1) + "," + k(2)
	if cle == o.der {
		return nil
	}
	o.der = cle
	for _, d := range o.d {
		p := "/org/razer/device/" + d
		rgb := []string{"yyy", k(0), k(1), k(2)}
		for _, z := range [][2]string{{"chroma", ""}, {"logo", "Logo"}, {"scroll", "Scroll"}, {"left", "Left"}, {"right", "Right"}, {"backlight", "Backlight"}} {
			i := "razer.device.lighting." + z[0]
			switch r.Effet {
			case "eteint":
				bus(p, i, "set"+z[1]+"None")
			case "respire":
				bus(append([]string{p, i, "set" + z[1] + "BreathSingle"}, rgb...)...)
			case "spectre":
				bus(p, i, "set"+z[1]+"Spectrum")
			case "vague", "arc":
				bus(p, i, "set"+z[1]+"Wave", "i", "1")
			default:
				bus(append([]string{p, i, "set" + z[1] + "Static"}, rgb...)...)
			}
		}
	}
	return nil
}

// le chargement se dessine touche par touche sur les appareils qui ont une matrice
func (o *openrazer) trame(r reglageC) error {
	o.der = ""
	if o.mat == nil {
		o.mat = map[string][2]int{}
		for _, d := range o.d {
			f := strings.Fields(bus("/org/razer/device/"+d, "razer.device.misc", "getMatrixDimensions"))
			if len(f) == 4 {
				a, _ := strconv.Atoi(f[2])
				b, _ := strconv.Atoi(f[3])
				if a > 0 && b > 0 && a <= 12 && b <= 40 {
					o.mat[d] = [2]int{a, b}
				}
			}
		}
	}
	for d, m := range o.mat {
		b := []string{}
		for y := 0; y < m[0]; y++ {
			b = append(b, strconv.Itoa(y), "0", strconv.Itoa(m[1]-1))
			for x := 0; x < m[1]; x++ {
				c := r.charge((float64(x) + 0.5) / float64(m[1]))
				b = append(b, strconv.Itoa(int(c[0])), strconv.Itoa(int(c[1])), strconv.Itoa(int(c[2])))
			}
		}
		p := "/org/razer/device/" + d
		bus(append([]string{p, "razer.device.lighting.chroma", "setKeyRow", "ay", strconv.Itoa(len(b))}, b...)...)
		bus(p, "razer.device.lighting.chroma", "setCustom")
	}
	return nil
}
func (o *openrazer) ferme() {}
func ponts() (l []pont) {
	if p := ouvreOpenRazer(); p != nil {
		l = append(l, p)
	}
	rgbOuvert := ouvreRGB()
	if rgbOuvert != nil {
		l = append(l, rgbOuvert)
	}
	asus := rgbOuvert == nil || !strings.Contains(strings.ToLower(nomsDe(rgbOuvert)), "asus")
	if p := ouvreAsus(); asus && p != nil {
		l = append(l, p)
	} else if p := ouvreLeds(); asus && p != nil {
		l = append(l, p)
	}
	return
}
func demarreC(bool)                 {} // FoxcyanOS le lance avec la session
func chromaUneFois(r reglageC) bool { return r.fixe() }
