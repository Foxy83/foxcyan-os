//go:build linux

package fenetre

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ebitengine/purego"
)

func texte(p uintptr) string {
	if p == 0 {
		return ""
	}
	return lisC(p)
}

// Ouvre bloque jusqu'à la fermeture de la fenêtre. Il faut l'appeler depuis le fil principal.
func Ouvre(u string, o Options) error {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return ErrAbsent
	}
	var web, gtk uintptr
	quatre := false
	for _, n := range [][2]string{{"libwebkit2gtk-4.1.so.0", "libgtk-3.so.0"}, {"libwebkit2gtk-4.0.so.37", "libgtk-3.so.0"}, {"libwebkitgtk-6.0.so.4", "libgtk-4.so.1"}} {
		w, err := purego.Dlopen(n[0], purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			continue
		}
		if g, err := purego.Dlopen(n[1], purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
			web, gtk, quatre = w, g, strings.Contains(n[0], "6.0")
			break
		}
	}
	if web == 0 {
		return ErrAbsent
	}
	runtime.LockOSThread()
	glib, _ := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	gobj, _ := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	f := func(lib uintptr, nom string) func(...uintptr) uintptr {
		a, err := purego.Dlsym(lib, nom)
		if err != nil {
			return func(...uintptr) uintptr { return 0 }
		}
		return func(x ...uintptr) uintptr { r, _, _ := purego.SyscallN(a, x...); runtime.KeepAlive(x); return r }
	}
	signal := func(obj uintptr, nom string, r any) {
		f(gobj, "g_signal_connect_data")(obj, c(nom), purego.NewCallback(r), 0, 0, 0)
	}
	// le nom du programme relie la fenêtre à son icône dans la barre des tâches
	f(glib, "g_set_prgname")(c(o.Id))
	f(glib, "g_set_application_name")(c(o.Titre))
	if quatre {
		if f(gtk, "gtk_init_check")()&0xff == 0 {
			return ErrAbsent
		}
	} else if f(gtk, "gtk_init_check")(0, 0)&0xff == 0 {
		return ErrAbsent
	}
	if s := f(gtk, "gtk_settings_get_default")(); s != 0 {
		f(gobj, "g_object_set")(s, c("gtk-application-prefer-dark-theme"), 1, 0)
	}
	var fen uintptr
	if quatre {
		fen = f(gtk, "gtk_window_new")()
	} else {
		fen = f(gtk, "gtk_window_new")(0)
	}
	f(gtk, "gtk_window_set_title")(fen, c(o.Titre))
	f(gtk, "gtk_window_set_default_size")(fen, uintptr(o.Largeur), uintptr(o.Hauteur))
	f(gtk, "gtk_window_set_icon_name")(fen, c(o.Id))
	if !quatre && len(o.Icone) > 0 && o.Donnees != "" {
		p := filepath.Join(o.Donnees, "icone.png")
		os.MkdirAll(o.Donnees, 0o700)
		if os.WriteFile(p, o.Icone, 0o600) == nil {
			f(gtk, "gtk_window_set_icon_from_file")(fen, c(p), 0)
		}
	}
	var vue uintptr
	if quatre {
		ses := f(web, "webkit_network_session_new")(c(filepath.Join(o.Donnees, "donnees")), c(filepath.Join(o.Donnees, "cache")))
		f(web, "webkit_cookie_manager_set_persistent_storage")(f(web, "webkit_network_session_get_cookie_manager")(ses), c(filepath.Join(o.Donnees, "cookies.sqlite")), 1)
		vue = f(gobj, "g_object_new")(f(web, "webkit_web_view_get_type")(), c("network-session"), ses, 0)
		signal(ses, "download-started", func(_, d, _ uintptr) { recois(f, web, d, signal) })
	} else {
		dm := f(web, "webkit_website_data_manager_new")(c("base-data-directory"), c(filepath.Join(o.Donnees, "donnees")), c("base-cache-directory"), c(filepath.Join(o.Donnees, "cache")), 0)
		ctx := f(web, "webkit_web_context_new_with_website_data_manager")(dm)
		f(web, "webkit_cookie_manager_set_persistent_storage")(f(web, "webkit_web_context_get_cookie_manager")(ctx), c(filepath.Join(o.Donnees, "cookies.sqlite")), 1)
		vue = f(web, "webkit_web_view_new_with_context")(ctx)
		signal(ctx, "download-started", func(_, d, _ uintptr) { recois(f, web, d, signal) })
	}
	reg := f(web, "webkit_web_view_get_settings")(vue)
	for _, n := range []string{"enable-media-stream", "enable-webgl", "javascript-can-access-clipboard", "enable-smooth-scrolling"} {
		f(gobj, "g_object_set")(reg, c(n), 1, 0)
	}
	// une nouvelle fenêtre ou un lien vers un autre site : dans le navigateur de l'utilisateur
	signal(vue, "create", func(_, act, _ uintptr) uintptr {
		a := texte(f(web, "webkit_uri_request_get_uri")(f(web, "webkit_navigation_action_get_request")(act)))
		if memeSite(a, o.Domaine) {
			f(web, "webkit_web_view_load_uri")(vue, c(a))
		} else {
			dehors(a)
		}
		return 0
	})
	signal(vue, "decide-policy", func(_, dec, genre, _ uintptr) uintptr {
		if o.Domaine == "" || uint32(genre) != 0 {
			return 0
		}
		act := f(web, "webkit_navigation_policy_decision_get_navigation_action")(dec)
		if uint32(f(web, "webkit_navigation_action_get_navigation_type")(act)) != 0 { // seulement un lien cliqué
			return 0
		}
		a := texte(f(web, "webkit_uri_request_get_uri")(f(web, "webkit_navigation_action_get_request")(act)))
		if memeSite(a, o.Domaine) {
			return 0
		}
		f(web, "webkit_policy_decision_ignore")(dec)
		dehors(a)
		return 1
	})
	signal(vue, "context-menu", func(_, _, _, _, _ uintptr) uintptr {
		if o.Domaine == "" {
			return 1
		}
		return 0
	})
	boucle := f(glib, "g_main_loop_new")(0, 0)
	if quatre {
		f(gtk, "gtk_window_set_child")(fen, vue)
		signal(fen, "close-request", func(_, _ uintptr) uintptr { f(glib, "g_main_loop_quit")(boucle); return 0 })
	} else {
		f(gtk, "gtk_container_add")(fen, vue)
		signal(fen, "destroy", func(_, _ uintptr) { f(glib, "g_main_loop_quit")(boucle) })
	}
	f(web, "webkit_web_view_load_uri")(vue, c(u))
	if o.Plein {
		f(gtk, "gtk_window_maximize")(fen)
	}
	if quatre {
		f(gtk, "gtk_window_present")(fen)
	} else {
		f(gtk, "gtk_widget_show_all")(fen)
	}
	montre := purego.NewCallback(func(uintptr) uintptr { f(gtk, "gtk_window_present")(fen); return 0 })
	Devant = func() { f(glib, "g_idle_add")(montre, 0) }
	if o.Pret != nil {
		o.Pret()
	}
	f(glib, "g_main_loop_run")(boucle)
	Devant = nil
	return nil
}

// recois range un téléchargement dans le dossier Téléchargements, sans écraser un autre fichier.
func recois(f func(uintptr, string) func(...uintptr) uintptr, web, d uintptr, signal func(uintptr, string, any)) {
	signal(d, "decide-destination", func(dl, nom, _ uintptr) uintptr {
		n := filepath.Base(texte(nom))
		if n == "." || n == "/" || n == "" {
			n = "fichier"
		}
		b, _ := exec.Command("xdg-user-dir", "DOWNLOAD").Output()
		dos := strings.TrimSpace(string(b))
		if dos == "" {
			h, _ := os.UserHomeDir()
			dos = filepath.Join(h, "Downloads")
		}
		os.MkdirAll(dos, 0o755)
		p := filepath.Join(dos, n)
		for i := 2; ; i++ {
			if _, err := os.Stat(p); err != nil {
				break
			}
			e := filepath.Ext(n)
			p = filepath.Join(dos, strings.TrimSuffix(n, e)+" "+itoa(i)+e)
		}
		if _, err := purego.Dlsym(web, "webkit_network_session_new"); err == nil {
			f(web, "webkit_download_set_destination")(dl, c(p))
		} else {
			f(web, "webkit_download_set_destination")(dl, c((&url.URL{Scheme: "file", Path: p}).String()))
		}
		return 1
	})
}

func dehors(a string) {
	if u, err := url.Parse(a); err == nil && (u.Scheme == "https" || u.Scheme == "http" || u.Scheme == "mailto" || u.Scheme == "tel") {
		k := exec.Command("xdg-open", a)
		if k.Start() == nil {
			go k.Wait()
		}
	}
}
