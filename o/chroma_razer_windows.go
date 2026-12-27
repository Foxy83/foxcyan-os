package main

// Razer Chroma par le SDK natif : MySurf est une vraie « application Chroma ». Elle a sa ligne et son interrupteur
// dans Razer Chroma, avec les autres jeux et logiciels. La bibliothèque est celle que Razer installe sur le PC.

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

type infoChroma struct {
	Titre       [256]uint16
	Description [1024]uint16
	Auteur      [256]uint16
	Contact     [256]uint16
	Appareils   uint32
	Genre       uint32
}
type chromaNatif struct {
	uninit *syscall.Proc
	f      [6]*syscall.Proc
	av     [6]string
}

// Pour chaque appareil : fonction, numéro de l'effet « une couleur » et taille de la grille « couleur par lumière ».
var natifs = [6]struct {
	f                   string
	uni, perso, lig, co int
}{
	{"CreateKeyboardEffect", 4, 2, 6, 22}, {"CreateMouseEffect", 6, 8, 9, 7}, {"CreateMousepadEffect", 4, 2, 1, 15},
	{"CreateHeadsetEffect", 1, 4, 1, 5}, {"CreateKeypadEffect", 5, 2, 4, 5}, {"CreateChromaLinkEffect", 2, 1, 1, 5},
}

func ouvreChromaNatif() pont {
	var d *syscall.DLL
	n := "RzChromaSDK64.dll"
	if unsafe.Sizeof(uintptr(0)) == 4 {
		n = "RzChromaSDK.dll"
	}
	// seulement les dossiers où Windows et Razer rangent la leur, jamais celui du programme
	for _, x := range []string{filepath.Join(os.Getenv("SystemRoot"), "System32"), filepath.Join(os.Getenv("ProgramFiles"), "Razer Chroma SDK", "bin"), filepath.Join(os.Getenv("ProgramFiles(x86)"), "Razer Chroma SDK", "bin")} {
		if _, e := os.Stat(filepath.Join(x, n)); e == nil {
			if d, e = syscall.LoadDLL(filepath.Join(x, n)); e == nil {
				break
			}
			d = nil
		}
	}
	if d == nil {
		return nil
	}
	init, e := d.FindProc("InitSDK")
	z := &chromaNatif{}
	if e == nil {
		z.uninit, e = d.FindProc("UnInit")
	}
	if e != nil {
		return nil
	}
	for i, x := range natifs {
		z.f[i], _ = d.FindProc(x.f)
	}
	a := &infoChroma{Appareils: 0x3f, Genre: 1}
	copy(a.Titre[:255], syscall.StringToUTF16("MySurf"))
	copy(a.Description[:1023], syscall.StringToUTF16("Le navigateur Foxcyan : tout ton matériel en cyan."))
	copy(a.Auteur[:255], syscall.StringToUTF16("Foxcyan"))
	copy(a.Contact[:255], syscall.StringToUTF16("https://surf.foxcyan.fr"))
	if r, _, _ := init.Call(uintptr(unsafe.Pointer(a))); r != 0 {
		return nil
	}
	time.Sleep(1200 * time.Millisecond) // Razer refuse les premières couleurs trop tôt
	return z
}
func (z *chromaNatif) appareils() []M {
	return []M{{"nom": "Matériel Razer Chroma", "n": 0, "par": "Razer Chroma"}}
}
func (z *chromaNatif) pose(r reglageC, t float64) error {
	bouge := r.monte > 0 || r.Effet == "vague" || r.Effet == "arc"
	ok := false
	for i, x := range natifs {
		if z.f[i] == nil {
			continue
		}
		var g []uint32
		n := x.uni
		if bouge {
			n = x.perso
			for y := 0; y < x.lig; y++ {
				for c := 0; c < x.co; c++ {
					p := (float64(i) + float64(c)/float64(x.co)) / 6
					if i == 0 {
						p = float64(c) / float64(x.co)
					}
					g = append(g, uint32(bgr(r.a(p, t))))
				}
			}
		} else if g = []uint32{uint32(bgr(r.a(float64(i)/6, t)))}; i == 1 {
			g = []uint32{0xffff, g[0]} // souris : toutes les lumières, puis la couleur
		}
		k := string(unsafe.Slice((*byte)(unsafe.Pointer(&g[0])), len(g)*4)) + string(rune(n))
		if k == z.av[i] && int64(t*1000)%2000 >= 80 { // rien de changé
			ok = true
			continue
		}
		if h, _, _ := z.f[i].Call(uintptr(n), uintptr(unsafe.Pointer(&g[0])), 0); h == 0 {
			z.av[i], ok = k, true
		}
	}
	if !ok {
		return errors.New("Razer Chroma ne répond plus")
	}
	return nil
}
func (z *chromaNatif) ferme() { z.uninit.Call() }
