//go:build js && wasm

// Le même assemblage que MyBuild, dans un navigateur : rien n'est envoyé à un serveur.
package main

import (
	"encoding/json"
	"syscall/js"

	"foxcyan/mybuild/fabrique"
)

func lis(v js.Value) []byte {
	if v.IsUndefined() || v.IsNull() {
		return nil
	}
	b := make([]byte, v.Get("length").Int())
	js.CopyBytesToGo(b, v)
	return b
}
func rends(b []byte) js.Value {
	u := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(u, b)
	return u
}
func fonction(f func([]js.Value) (any, error)) js.Func {
	return js.FuncOf(func(_ js.Value, a []js.Value) any {
		r, err := f(a)
		if err != nil {
			return map[string]any{"erreur": err.Error()}
		}
		return map[string]any{"ok": r}
	})
}
func fiche(s js.Value) (fabrique.Fiche, error) {
	var f fabrique.Fiche
	if err := json.Unmarshal([]byte(s.String()), &f); err != nil {
		return f, err
	}
	return f, f.Verifie()
}

func main() {
	js.Global().Set("Fabrique", map[string]any{
		"verifie": fonction(func(a []js.Value) (any, error) {
			f, err := fiche(a[0])
			b, _ := json.Marshal(f)
			return map[string]any{"fiche": string(b), "fichier": fabrique.NomFichier(f.Titre)}, err
		}),
		"cle": fonction(func(a []js.Value) (any, error) {
			b, err := fabrique.NouvelleCle(a[0].String(), lis(a[1]))
			return string(b), err
		}),
		"icone": fonction(func(a []js.Value) (any, error) {
			b, err := fabrique.Icone(lis(a[0]), a[1].Int())
			return rends(b), err
		}),
		"android": fonction(func(a []js.Value) (any, error) {
			f, err := fiche(a[0])
			if err != nil {
				return nil, err
			}
			b, err := fabrique.Android(f, nil, lis(a[1]), []byte(a[2].String()))
			return rends(b), err
		}),
		"windows": fonction(func(a []js.Value) (any, error) {
			f, err := fiche(a[0])
			if err != nil {
				return nil, err
			}
			b, err := fabrique.Windows(lis(a[2]), f, nil, lis(a[1]))
			return rends(b), err
		}),
		"linux": fonction(func(a []js.Value) (any, error) {
			f, err := fiche(a[0])
			if err != nil {
				return nil, err
			}
			_, deb, tgz, err := fabrique.Linux(lis(a[2]), f, nil, lis(a[1]))
			return map[string]any{"deb": rends(deb), "tgz": rends(tgz)}, err
		}),
	})
	select {}
}
