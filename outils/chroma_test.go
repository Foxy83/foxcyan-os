package main

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestLumieres(t *testing.T) {
	recu := make(chan []byte, 9)
	l, e := net.Listen("tcp", "127.0.0.1:6742")
	if e != nil {
		t.Skip(e)
	}
	go func() {
		c, _ := l.Accept()
		s := func(x string) []byte { return append([]byte{byte(len(x) + 1), 0}, append([]byte(x), 0)...) }
		u := func(v uint32) []byte { b := make([]byte, 4); binary.LittleEndian.PutUint32(b, v); return b }
		for {
			h := make([]byte, 16)
			if _, e := io.ReadFull(c, h); e != nil {
				return
			}
			b := make([]byte, binary.LittleEndian.Uint32(h[12:]))
			io.ReadFull(c, b)
			cmd := binary.LittleEndian.Uint32(h[8:])
			var r []byte
			switch cmd {
			case 0:
				r = u(1)
			case 1:
				r = append(u(0), u(5)...)
				for _, x := range []string{"Clavier d'essai", "d", "v", "s", "l"} {
					r = append(r, s(x)...)
				}
				r = append(r, 1, 0)
				r = append(r, u(0)...)
				r = append(r, s("Direct")...)
				r = append(r, make([]byte, 36)...)
				r = append(r, 1, 0)
				r = append(r, u(1)...)
				r = append(r, 1, 0)
				r = append(r, s("Zone")...)
				r = append(r, u(1)...)
				r = append(r, u(7)...)
				r = append(r, u(7)...)
				r = append(r, u(7)...)
				r = append(r, 0, 0)
			case 1050:
				recu <- b
			}
			if r != nil {
				binary.LittleEndian.PutUint32(h[12:], uint32(len(r)))
				c.Write(append(h, r...))
			}
		}
	}()
	p := ouvreRGB()
	if p == nil || p.appareils()[0]["nom"] != "Clavier d'essai" || p.appareils()[0]["n"] != 7 {
		t.Fatal("OpenRGB", p)
	}
	p.pose(reglageC{Effet: "statique", Couleur: "#00ffff", Vitesse: 1, Lum: 1, On: true}, 0)
	b := <-recu
	if len(b) != 6+28 || b[6] != 0 || b[7] != 255 || b[8] != 255 {
		t.Fatal(b)
	}
	vus := make(chan string, 99)
	go http.ListenAndServe("127.0.0.1:54235", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		x, _ := io.ReadAll(r.Body)
		vus <- r.Method + r.URL.Path + string(x)
		json.NewEncoder(w).Encode(M{"sessionid": 1, "uri": "http://localhost:54235/chromasdk/1"})
	}))
	time.Sleep(200 * time.Millisecond)
	z := ouvreRazer()
	if z == nil {
		t.Fatal("Razer")
	}
	z.pose(reglageC{Effet: "statique", Couleur: "#00ffff", Vitesse: 1, Lum: 1, On: true}, 0)
	z.pose(reglageC{Effet: "vague", Couleur: "#00ffff", Vitesse: 1, Lum: 1, On: true}, 1)
	for len(vus) > 0 {
		s := <-vus
		if len(s) > 150 {
			s = s[:150]
		}
		t.Log(s)
	}
}

func TestAsus(t *testing.T) {
	f := &faux{}
	a := &asus{h: f, nom: "x", pas: -1}
	r := reglageC{Effet: "statique", Couleur: "#00ffff", Vitesse: 1, Lum: 1, On: true}
	a.pose(r, 0)
	a.pose(r, 1)
	if len(f.l) != 3 || f.l[0][1] != 0xb3 || f.l[0][4] != 0 || f.l[0][5] != 255 || f.l[2][1] != 0xb4 {
		t.Fatal(f.l)
	}
	f.l = nil
	r.monte = 0.3
	a.pose(r, 1)
	for _, x := range f.l {
		if x[1] == 0xb4 {
			t.Fatal("rien ne doit être gardé pendant l'animation")
		}
	}
}

type faux struct{ l [][]byte }

func (f *faux) rapport(b []byte) error { f.l = append(f.l, b); return nil }
func (f *faux) ferme()                 {}
