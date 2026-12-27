package main

import (
	"os"
	"testing"
	"time"
)

func TestLeds(t *testing.T) {
	d := t.TempDir()
	racineLeds = d
	p := d + "/asus::kbd_backlight"
	os.MkdirAll(p, 0755)
	for f, v := range map[string]string{"max_brightness": "3", "brightness": "0", "multi_index": "green red blue", "multi_intensity": "0 0 0"} {
		os.WriteFile(p+"/"+f, []byte(v), 0644)
	}
	o := ouvreLeds()
	if o == nil || o.appareils()[0]["nom"] != "Clavier du PC portable" {
		t.Fatal("rien")
	}
	lu := func(f string) string { b, _ := os.ReadFile(p + "/" + f); return string(b) }
	r := reglageC{Effet: "statique", Couleur: "#00ffff", Vitesse: 1, Lum: 1, On: true}
	o.pose(r, 0)
	if lu("multi_intensity") != "255 0 255" || lu("brightness") != "3" {
		t.Fatal(lu("multi_intensity"), lu("brightness"))
	}
	v := ""
	for _, m := range []float64{0.1, 0.4, 0.7, 0.9} {
		time.Sleep(130 * time.Millisecond)
		r.monte = m
		o.pose(r, 0)
		v += lu("multi_intensity") + "/" + lu("brightness") + "  "
	}
	t.Log(v)
}
