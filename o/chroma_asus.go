package main

import (
	"time"
)

/*
---- Claviers des PC portables ASUS (ROG, TUF, Vivobook) : ils parlent directement en HID, sans logiciel de la marque ----

	Un rapport de 64 octets, numéro 0x5d. b3 : couleur et effet d'une zone, b5 : montrer, b4 : garder dans le clavier.
	b4 n'est envoyé qu'une fois le réglage posé : pendant une animation, rien n'est écrit dans la mémoire du clavier.
*/
type hid interface {
	rapport(b []byte) error
	ferme()
}
type asus struct {
	h   hid
	nom string
	der string
	t   time.Time
	pas int
}

func (a *asus) dit(b ...byte) error {
	m := make([]byte, 64)
	m[0] = 0x5d
	copy(m[1:], b)
	return a.h.rapport(m)
}
func ouvreAsus() pont {
	h, nom := cherche(0x0b05, 0x5d)
	if h == nil {
		return nil
	}
	a := &asus{h: h, nom: nom, pas: -1}
	if a.dit([]byte("ASUS Tech.Inc.")...) != nil {
		h.ferme()
		return nil
	}
	a.dit(0x05, 0x20, 0x31, 0, 0x1a)
	a.dit(0xba, 0xc5, 0xc4, 3) // rétroéclairage allumé
	return a
}
func (a *asus) appareils() []M { return []M{{"nom": a.nom, "n": 0, "par": "USB"}} }
func (a *asus) ferme()         { a.h.ferme() }
func (a *asus) zone(z, mode byte, c rgb, v byte) error {
	return a.dit(0xb3, z, mode, byte(c[0]), byte(c[1]), byte(c[2]), v, 0, 0, byte(c[0]/8), byte(c[1]/8), byte(c[2]/8))
}
func (a *asus) pose(r reglageC, t float64) error {
	if r.monte > 0 { // quatre zones qui s'allument l'une après l'autre
		if n := int(r.monte * 24); n != a.pas {
			a.pas, a.der = n, ""
			for z := 0; z < 4; z++ {
				if e := a.zone(byte(z+1), 0, r.charge((float64(z)+0.5)/4), 0xe1); e != nil {
					return e
				}
			}
			return a.dit(0xb5)
		}
		return nil
	}
	cle := r.Effet + r.Couleur + string(rune(int(r.Lum*20))) + string(rune(int(r.Vitesse*10)))
	if cle == a.der {
		return nil
	}
	if a.der != "" && time.Since(a.t) < 250*time.Millisecond { // curseur qu'on fait glisser
		return nil
	}
	c := couleur(r.Couleur)
	for i := range c {
		c[i] *= r.Lum
	}
	v := byte(0xeb) // moyen
	if r.Vitesse < 0.8 {
		v = 0xe1
	} else if r.Vitesse > 1.6 {
		v = 0xf5
	}
	mode := map[string]byte{"respire": 1, "spectre": 2, "vague": 3, "arc": 3}[r.Effet]
	if r.Effet == "eteint" {
		c = rgb{}
	}
	if e := a.zone(0, mode, c, v); e != nil {
		return e
	}
	a.dit(0xb5)
	a.dit(0xb4)
	a.der, a.t = cle, time.Now()
	return nil
}
func nomsDe(p pont) (s string) {
	for _, x := range p.appareils() {
		n, _ := x["nom"].(string)
		s += n + "|"
	}
	return
}
