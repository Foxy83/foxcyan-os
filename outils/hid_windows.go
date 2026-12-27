package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	hidd = syscall.NewLazyDLL("hid.dll")
	sapi = syscall.NewLazyDLL("setupapi.dll")
)

type hidW struct {
	h syscall.Handle
	n int // taille attendue par le clavier
}

func (h hidW) rapport(b []byte) error {
	if len(b) < h.n {
		b = append(b, make([]byte, h.n-len(b))...)
	}
	r, _, e := hidd.NewProc("HidD_SetFeature").Call(uintptr(h.h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if r&0xff == 0 {
		return e
	}
	return nil
}
func (h hidW) ferme() { syscall.CloseHandle(h.h) }

// un clavier de cette marque qui comprend ce rapport
func cherche(marque uint16, rap byte) (hid, string) {
	var g [16]byte
	hidd.NewProc("HidD_GetHidGuid").Call(uintptr(unsafe.Pointer(&g[0])))
	s, _, _ := sapi.NewProc("SetupDiGetClassDevsW").Call(uintptr(unsafe.Pointer(&g[0])), 0, 0, 0x12) // présents, interfaces
	if s == 0 || s == ^uintptr(0) {
		return nil, ""
	}
	defer sapi.NewProc("SetupDiDestroyDeviceInfoList").Call(s)
	for i := 0; i < 512; i++ {
		var d struct {
			n uint32
			g [16]byte
			f uint32
			r uintptr
		}
		d.n = uint32(unsafe.Sizeof(d))
		if r, _, _ := sapi.NewProc("SetupDiEnumDeviceInterfaces").Call(s, 0, uintptr(unsafe.Pointer(&g[0])), uintptr(i), uintptr(unsafe.Pointer(&d))); r == 0 {
			break
		}
		b := make([]uint16, 1024)
		*(*uint32)(unsafe.Pointer(&b[0])) = 8 // taille de l'en-tête en 64 bits
		if r, _, _ := sapi.NewProc("SetupDiGetDeviceInterfaceDetailW").Call(s, uintptr(unsafe.Pointer(&d)), uintptr(unsafe.Pointer(&b[0])), 2048, 0, 0); r == 0 {
			continue
		}
		h, e := syscall.CreateFile(&b[2], syscall.GENERIC_READ|syscall.GENERIC_WRITE, 3, nil, 3, 0, 0)
		if e != nil {
			continue
		}
		if k := rapportOk(h, marque); k > 0 && (hidW{h, k}).rapport(append([]byte{rap}, append([]byte("ASUS Tech.Inc."), make([]byte, 49)...)...)) == nil {
			n := "Clavier ASUS"
			x := make([]uint16, 128)
			if r, _, _ := hidd.NewProc("HidD_GetProductString").Call(uintptr(h), uintptr(unsafe.Pointer(&x[0])), 256); r&0xff != 0 {
				if q := syscall.UTF16ToString(x); q != "" {
					n = fmt.Sprintf("Clavier ASUS (%s)", q)
				}
			}
			return hidW{h, k}, n
		}
		syscall.CloseHandle(h)
	}
	return nil, ""
}

// taille du rapport de réglage si c'est la partie « lumières » d'un clavier de la marque, sinon 0
func rapportOk(h syscall.Handle, marque uint16) int {
	a := struct {
		n       uint32
		v, p, r uint16
	}{n: 12}
	if r, _, _ := hidd.NewProc("HidD_GetAttributes").Call(uintptr(h), uintptr(unsafe.Pointer(&a))); r&0xff == 0 || a.v != marque {
		return 0
	}
	var pp uintptr
	if r, _, _ := hidd.NewProc("HidD_GetPreparsedData").Call(uintptr(h), uintptr(unsafe.Pointer(&pp))); r&0xff == 0 {
		return 0
	}
	defer hidd.NewProc("HidD_FreePreparsedData").Call(pp)
	var c [32]uint16 // HIDP_CAPS : usage, page, tailles des rapports entrée, sortie, réglage
	if r, _, _ := hidd.NewProc("HidP_GetCaps").Call(pp, uintptr(unsafe.Pointer(&c[0]))); uint32(r) != 0x110000 {
		return 0
	}
	if c[1] != 0xff31 || c[4] < 64 {
		return 0
	}
	return int(c[4])
}
