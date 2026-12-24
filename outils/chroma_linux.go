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
}

func bus(a ...string) string {
	b, e := exec.Command("busctl", append([]string{"--user", "--timeout=3", "call", "org.razer"}, a...)...).Output()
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
func (o *openrazer) ferme() {}
func ponts() (l []pont) {
	if p := ouvreOpenRazer(); p != nil {
		l = append(l, p)
	}
	if p := ouvreRGB(); p != nil {
		l = append(l, p)
	}
	return
}
func chromaUneFois(r reglageC) bool { return r.fixe() }
