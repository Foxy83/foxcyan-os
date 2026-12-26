// La coquille d'une application web faite par MyBuild : le site est rangé à la fin de ce fichier.
package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

type fiche struct{ Id, Titre string }

func main() {
	moi, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	z, err := zip.OpenReader(moi)
	if err != nil {
		os.Exit(2)
	}
	l := map[string]*zip.File{}
	var m fiche
	var ic []byte
	for _, f := range z.File {
		if f.Name == "icone.png" {
			r, _ := f.Open()
			ic, _ = io.ReadAll(r)
			r.Close()
		}
		if n, ok := strings.CutPrefix(f.Name, "www/"); ok {
			l[n] = f
		} else if f.Name == "mybuild.json" {
			r, _ := f.Open()
			json.NewDecoder(r).Decode(&m)
			r.Close()
		}
	}
	// toujours le même port : c'est lui qui garde les sauvegardes de l'application
	h := fnv.New32a()
	h.Write([]byte(m.Id))
	port := 20000 + int(h.Sum32()%28000)
	var e net.Listener
	for i := 0; i < 20; i++ {
		a := fmt.Sprintf("127.0.0.1:%d", port+i)
		if e, err = net.Listen("tcp4", a); err == nil {
			port += i
			break
		}
		c := &http.Client{Timeout: time.Second}
		if r, er := c.Get("http://" + a + "/__mybuild/id"); er == nil { // déjà ouverte : une fenêtre de plus suffit
			b, _ := io.ReadAll(io.LimitReader(r.Body, 300))
			r.Body.Close()
			if string(b) == m.Id {
				fenetre("http://"+a+"/", m.Id)
				return
			}
		}
	}
	if e == nil {
		os.Exit(3)
	}
	hote := fmt.Sprintf("127.0.0.1:%d", port)
	var vus, dernier atomic.Int64
	dernier.Store(time.Now().Add(40 * time.Second).Unix())
	go func() { // plus aucune page ouverte : on s'arrête
		for {
			time.Sleep(3 * time.Second)
			if vus.Load() == 0 && time.Now().Unix() > dernier.Load() {
				os.Exit(0)
			}
		}
	}()
	mime.AddExtensionType(".js", "text/javascript; charset=utf-8")
	mime.AddExtensionType(".mjs", "text/javascript; charset=utf-8")
	mime.AddExtensionType(".wasm", "application/wasm")
	mime.AddExtensionType(".css", "text/css; charset=utf-8")
	mime.AddExtensionType(".svg", "image/svg+xml")
	mime.AddExtensionType(".json", "application/json")
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	go fenetre("http://"+hote+"/", m.Id)
	http.Serve(e, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != hote {
			http.Error(w, "", 421)
			return
		}
		switch r.URL.Path {
		case "/__mybuild/id":
			io.WriteString(w, m.Id)
			return
		case "/__mybuild/icone.png":
			w.Header().Set("Content-Type", "image/png")
			w.Write(ic)
			return
		case "/__mybuild/vie.js":
			w.Header().Set("Content-Type", "text/javascript")
			io.WriteString(w, "new EventSource('/__mybuild/vie');")
			return
		case "/__mybuild/vie":
			w.Header().Set("Content-Type", "text/event-stream")
			vus.Add(1)
			defer func() { dernier.Store(time.Now().Add(6 * time.Second).Unix()); vus.Add(-1) }()
			for {
				if _, err := io.WriteString(w, ": ici\n\n"); err != nil {
					return
				}
				w.(http.Flusher).Flush()
				select {
				case <-r.Context().Done():
					return
				case <-time.After(5 * time.Second):
				}
			}
		}
		n := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if n == "" || strings.HasSuffix(r.URL.Path, "/") {
			n = path.Join(n, "index.html")
		}
		f := l[n]
		if f == nil && l[n+".html"] != nil {
			f, n = l[n+".html"], n+".html"
		}
		if f == nil && l[n+"/index.html"] != nil {
			http.Redirect(w, r, "/"+n+"/", 302)
			return
		}
		st := 200
		if f == nil && path.Ext(n) == "" { // applications à une seule page
			f, n = l["index.html"], "index.html"
		} else if f == nil {
			if f, n, st = l["404.html"], "404.html", 404; f == nil {
				http.NotFound(w, r)
				return
			}
		}
		t := mime.TypeByExtension(filepath.Ext(n))
		if strings.HasPrefix(t, "text/html") || t == "" && strings.HasSuffix(n, ".html") {
			t = "text/html; charset=utf-8"
		}
		if t != "" {
			w.Header().Set("Content-Type", t)
		}
		w.Header().Set("Cache-Control", "no-cache")
		c, err := f.Open()
		if err != nil {
			http.Error(w, "", 500)
			return
		}
		defer c.Close()
		b, _ := io.ReadAll(c)
		if strings.HasPrefix(t, "text/html") {
			s := string(b)
			v := `<script src="/__mybuild/vie.js"></script>`
			if !strings.Contains(s, "rel=\"icon") && !strings.Contains(s, "rel=icon") && !strings.Contains(s, "shortcut icon") {
				v += `<link rel="icon" href="/__mybuild/icone.png">`
			}
			if i := max(strings.LastIndex(s, "</body>"), strings.LastIndex(s, "</BODY>")); i >= 0 {
				s = s[:i] + v + s[i:]
			} else {
				s += v
			}
			w.WriteHeader(st)
			io.WriteString(w, s)
			return
		}
		if st == 200 { // lecture par morceaux, pour l'audio et la vidéo
			http.ServeContent(w, r, "", time.Time{}, strings.NewReader(string(b)))
			return
		}
		w.WriteHeader(st)
		w.Write(b)
	}))
}
