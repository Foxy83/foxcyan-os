//go:build windows

package fenetre

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

var user = syscall.NewLazyDLL("user32.dll")

func echelle() float64 {
	if p := user.NewProc("GetDpiForSystem"); p.Find() == nil {
		if d, _, _ := p.Call(); d >= 96 {
			return float64(d) / 96
		}
	}
	return 1
}

// Ouvre bloque jusqu'à la fermeture de la fenêtre. Il faut l'appeler depuis le fil principal.
func Ouvre(u string, o Options) error {
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		return ErrAbsent
	}
	runtime.LockOSThread()
	os.Setenv("WEBVIEW2_DEFAULT_BACKGROUND_COLOR", "0xFF02070A") // pas d'éclair blanc à l'ouverture
	if p := syscall.NewLazyDLL("shell32.dll").NewProc("SetCurrentProcessExplicitAppUserModelID"); p.Find() == nil && o.Id != "" {
		s, _ := syscall.UTF16PtrFromString(o.Id)
		p.Call(uintptr(unsafe.Pointer(s)))
	}
	k := echelle()
	l, h := int(float64(o.Largeur)*k), int(float64(o.Hauteur)*k)
	zone := struct{ G, H, D, B int32 }{}
	if r, _, _ := user.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&zone)), 0); r != 0 { // jamais plus grande que l'écran
		l, h = min(l, int(zone.D-zone.G)), min(h, int(zone.B-zone.H))
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{DataPath: o.Donnees, AutoFocus: true, WindowOptions: webview2.WindowOptions{Title: o.Titre, Width: uint(l), Height: uint(h), IconId: 1, Center: true}})
	if w == nil {
		return ErrAbsent
	}
	f := uintptr(w.Window())
	if p := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute"); p.Find() == nil {
		sombre, titre, bord := int32(1), uint32(0x0e0902), uint32(0x4a3a0b)
		p.Call(f, 20, uintptr(unsafe.Pointer(&sombre)), 4)
		p.Call(f, 35, uintptr(unsafe.Pointer(&titre)), 4) // Windows 11 : barre de titre de la même couleur que la page
		p.Call(f, 34, uintptr(unsafe.Pointer(&bord)), 4)
	}
	w.SetSize(int(380*k), int(420*k), webview2.HintMin)
	if o.Plein {
		user.NewProc("ShowWindow").Call(f, 3)
	}
	w.Navigate(u)
	if o.Pret != nil {
		o.Pret()
	}
	w.Run()
	return nil
}
