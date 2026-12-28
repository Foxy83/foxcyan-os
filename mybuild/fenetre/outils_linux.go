//go:build linux

package fenetre

import (
	"net/url"
	"strconv"
	"strings"
	"unsafe"
)

var garde [][]byte // GTK garde certains textes : ils ne doivent jamais être rendus

func c(s string) uintptr {
	b := append([]byte(s), 0)
	garde = append(garde, b)
	return uintptr(unsafe.Pointer(&b[0]))
}
func lisC(p uintptr) string {
	q := *(*unsafe.Pointer)(unsafe.Pointer(&p))
	n := 0
	for n < 1<<16 && *(*byte)(unsafe.Add(q, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(q), n))
}
func itoa(i int) string { return strconv.Itoa(i) }

// memeSite : le même domaine, ou un sous-domaine de celui de l'application.
func memeSite(a, dom string) bool {
	u, err := url.Parse(a)
	if err != nil {
		return false
	}
	if u.Scheme == "about" || u.Scheme == "blob" || u.Scheme == "data" {
		return true
	}
	h := strings.TrimPrefix(u.Hostname(), "www.")
	dom = strings.TrimPrefix(dom, "www.")
	return dom != "" && (h == dom || strings.HasSuffix(h, "."+dom))
}
