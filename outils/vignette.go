package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
)

var places = make(chan struct{}, 3)

// Miniature d'une image, faite ici : une image abîmée ou piégée n'est jamais lue par la fenêtre de l'explorateur.
func vignette(f string, cote int) (string, error) {
	places <- struct{}{}
	defer func() { <-places }()
	if cote < 32 || cote > 1600 {
		cote = 256
	}
	h, e := os.Open(f)
	if e != nil {
		return "", e
	}
	defer h.Close()
	c, _, e := image.DecodeConfig(h)
	if e != nil || c.Width < 1 || c.Height < 1 || c.Width*c.Height > 120e6 {
		return "", fmt.Errorf("pas de miniature")
	}
	h.Seek(0, 0)
	m, _, e := image.Decode(h)
	if e != nil {
		return "", e
	}
	b := m.Bounds()
	w, t := b.Dx(), b.Dy()
	k := min(1, float64(cote)/float64(max(w, t)))
	nw, nt := max(1, int(float64(w)*k)), max(1, int(float64(t)*k))
	o := image.NewRGBA(image.Rect(0, 0, nw, nt))
	pas := max(1, int(1/k/3)) // moyenne de quelques points : net et rapide
	for y := 0; y < nt; y++ {
		for x := 0; x < nw; x++ {
			var r, g, bl, a, n uint64
			for yy := b.Min.Y + y*t/nt; yy < b.Min.Y+max((y+1)*t/nt, y*t/nt+1); yy += pas {
				for xx := b.Min.X + x*w/nw; xx < b.Min.X+max((x+1)*w/nw, x*w/nw+1); xx += pas {
					p, q, s, u := m.At(xx, yy).RGBA()
					r, g, bl, a, n = r+uint64(p), g+uint64(q), bl+uint64(s), a+uint64(u), n+1
				}
			}
			f := 65535*n - a // le transparent prend le fond de l'explorateur
			o.SetRGBA(x, y, color.RGBA{uint8((r + f*5/255) / n >> 8), uint8((g + f*22/255) / n >> 8), uint8((bl + f*29/255) / n >> 8), 255})
		}
	}
	var z bytes.Buffer
	jpeg.Encode(&z, o, &jpeg.Options{Quality: 82})
	return fmt.Sprintf("data:image/jpeg;base64,%s", base64.StdEncoding.EncodeToString(z.Bytes())), nil
}
