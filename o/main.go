// Outils Foxcyan : ce que les applis natives demandent à l'ordinateur (processus, capteurs, disques, corbeille, lumières).
// Une demande JSON par ligne sur l'entrée, une réponse par ligne sur la sortie. Aucun accès réseau, sauf les lumières sur cet ordinateur.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type M = map[string]any

type Demande struct {
	I       int      `json:"i"`
	C       string   `json:"c"`
	Pid     int      `json:"pid"`
	Force   bool     `json:"force"`
	L       []string `json:"l"`
	K       string   `json:"k"`
	On      bool     `json:"on"`
	Effet   string   `json:"effet"`
	Couleur string   `json:"couleur"`
	Vitesse float64  `json:"vitesse"`
	Lum     float64  `json:"lum"`
	Intro   bool     `json:"intro"`
}

type Proc struct {
	Pid     int     `json:"pid"`
	Pere    int     `json:"pere"`
	Nom     string  `json:"nom"`
	Exe     string  `json:"exe,omitempty"`
	Cmd     string  `json:"cmd,omitempty"`
	User    string  `json:"user,omitempty"`
	Etat    string  `json:"etat,omitempty"`
	Cpu     float64 `json:"cpu"`
	Mem     uint64  `json:"mem"`
	Disque  float64 `json:"disque"`
	Fils    int     `json:"fils"`
	Temps   float64 `json:"temps"`
	Priorit int     `json:"prio"`
	io      uint64
}
type Capteur struct {
	Id     string  `json:"id"`
	Groupe string  `json:"g"`
	Nom    string  `json:"n"`
	V      float64 `json:"v"`
	U      string  `json:"u"`
}
type Gpu struct {
	Nom   string  `json:"nom"`
	Util  float64 `json:"util"`
	Mem   uint64  `json:"mem"`
	Tot   uint64  `json:"tot"`
	Temp  float64 `json:"temp"`
	Watt  float64 `json:"watt"`
	Vent  float64 `json:"vent"`
	Mhz   float64 `json:"mhz"`
	Pilot string  `json:"pilote,omitempty"`
}
type Debit struct {
	Nom   string  `json:"nom"`
	Lu    float64 `json:"lu"`
	Ecrit float64 `json:"ecrit"`
	Pris  float64 `json:"pris"`
	Info  string  `json:"info,omitempty"`
}

var verrou sync.Mutex

func dit(v any) {
	b, _ := json.Marshal(v)
	verrou.Lock()
	os.Stdout.Write(append(b, '\n'))
	verrou.Unlock()
}

// nvidia-smi existe sous Windows comme sous Linux ; il est lent, donc lu à part et gardé deux secondes
var gpuNv struct {
	sync.Mutex
	l     []Gpu
	t     time.Time
	rate  bool
	cours bool
}

func nvidia() []Gpu {
	g := &gpuNv
	g.Lock()
	defer g.Unlock()
	if !g.rate && !g.cours && time.Since(g.t) > 1500*time.Millisecond {
		g.cours = true
		go func() {
			c := exec.Command("nvidia-smi", "--query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw,fan.speed,clocks.gr,driver_version", "--format=csv,noheader,nounits")
			cache(c)
			b, err := c.Output()
			var l []Gpu
			for _, x := range strings.Split(string(b), "\n") {
				f := strings.Split(x, ",")
				if len(f) < 9 {
					continue
				}
				n := func(i int) float64 { v, _ := strconv.ParseFloat(strings.TrimSpace(f[i]), 64); return v }
				l = append(l, Gpu{Nom: strings.TrimSpace(f[0]), Util: n(1), Mem: uint64(n(2)) << 20, Tot: uint64(n(3)) << 20, Temp: n(4), Watt: n(5), Vent: n(6), Mhz: n(7), Pilot: strings.TrimSpace(f[8])})
			}
			g.Lock()
			g.l, g.t, g.cours, g.rate = l, time.Now(), false, err != nil && len(g.l) == 0
			g.Unlock()
		}()
	}
	return g.l
}

func capteurs(e M) []Capteur {
	l := []Capteur{}
	a := func(id, g, n string, v float64, u string) { l = append(l, Capteur{id, g, n, v, u}) }
	a("cpu", "Processeur", "Utilisation", e["cpu"].(float64), "%")
	for i, v := range e["coeurs"].([]float64) {
		a("cpu."+strconv.Itoa(i), "Processeur", "Cœur "+strconv.Itoa(i+1), v, "%")
	}
	if v := e["mhz"].(float64); v > 0 {
		a("cpu.mhz", "Processeur", "Fréquence", v, "MHz")
	}
	m := e["mem"].(M)
	tot, pris := float64(m["tot"].(uint64)), float64(m["pris"].(uint64))
	if tot > 0 {
		a("mem", "Mémoire", "Utilisation", pris/tot*100, "%")
		a("mem.pris", "Mémoire", "Utilisée", pris/(1<<30), "Go")
		a("mem.libre", "Mémoire", "Libre", (tot-pris)/(1<<30), "Go")
	}
	for i, g := range e["gpu"].([]Gpu) {
		k, n := "gpu"+strconv.Itoa(i), g.Nom
		a(k, n, "Utilisation", g.Util, "%")
		a(k+".temp", n, "Température", g.Temp, "°C")
		if g.Tot > 0 {
			a(k+".mem", n, "Mémoire", float64(g.Mem)/float64(g.Tot)*100, "%")
			a(k+".memo", n, "Mémoire utilisée", float64(g.Mem)/(1<<30), "Go")
		}
		a(k+".watt", n, "Puissance", g.Watt, "W")
		a(k+".vent", n, "Ventilateur", g.Vent, "%")
		a(k+".mhz", n, "Fréquence", g.Mhz, "MHz")
	}
	for _, d := range e["disques"].([]Debit) {
		a("dd."+d.Nom, "Disque "+d.Nom, "Activité", d.Pris, "%")
		a("dd."+d.Nom+".lu", "Disque "+d.Nom, "Lecture", d.Lu/(1<<20), "Mo/s")
		a("dd."+d.Nom+".ec", "Disque "+d.Nom, "Écriture", d.Ecrit/(1<<20), "Mo/s")
	}
	for _, d := range lecteurs() {
		t, f := float64(d["tot"].(uint64)), float64(d["libre"].(uint64))
		if t > 0 {
			n := d["nom"].(string)
			a("vol."+n, "Espace "+n, "Rempli", (t-f)/t*100, "%")
			a("vol."+n+".libre", "Espace "+n, "Libre", f/(1<<30), "Go")
		}
	}
	for _, d := range e["reseau"].([]Debit) {
		a("net."+d.Nom+".rx", "Réseau "+d.Nom, "Réception", d.Lu*8/1e6, "Mbit/s")
		a("net."+d.Nom+".tx", "Réseau "+d.Nom, "Envoi", d.Ecrit*8/1e6, "Mbit/s")
	}
	return append(l, sondes()...)
}

func repond(d Demande) (r any, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = fmt.Errorf("%v", x)
		}
	}()
	switch d.C {
	case "fiche":
		return fiche(), nil
	case "etat":
		return etat(), nil
	case "procs":
		return processus(), nil
	case "capteurs":
		return capteurs(etat()), nil
	case "tue":
		return true, tue(d.Pid, d.Force)
	case "lecteurs":
		return lecteurs(), nil
	case "vignette":
		return vignette(d.K, d.Pid)
	case "corbeille":
		return true, corbeille(d.L)
	case "demarrage":
		return demarrage(), nil
	case "demarrage.met":
		return true, demarrageMet(d.K, d.On)
	case "services":
		return services(), nil
	case "chroma":
		return chroma(d), nil
	}
	return nil, fmt.Errorf("demande inconnue")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "chroma" { // au démarrage de la session : les lumières reprennent la dernière couleur choisie
		chromaService()
		return
	}
	s := bufio.NewScanner(os.Stdin)
	s.Buffer(make([]byte, 1<<20), 16<<20)
	for s.Scan() {
		var d Demande
		if json.Unmarshal(s.Bytes(), &d) != nil {
			continue
		}
		go func() {
			r, err := repond(d)
			if err != nil {
				dit(M{"i": d.I, "e": err.Error()})
				return
			}
			dit(M{"i": d.I, "r": r})
		}()
	}
}
