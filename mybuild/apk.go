package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	_ "embed"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"hash/crc32"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

//go:embed apk/classes.dex
var classesDex []byte

var le = binary.LittleEndian

func u16(b *bytes.Buffer, v ...int) {
	for _, x := range v {
		binary.Write(b, le, uint16(x))
	}
}
func u32(b *bytes.Buffer, v ...uint32) {
	for _, x := range v {
		binary.Write(b, le, x)
	}
}

// chaines : la table de textes commune au manifeste et aux ressources d'Android.
func chaines(l []string) []byte {
	var idx, d bytes.Buffer
	for _, s := range l {
		u32(&idx, uint32(d.Len()))
		u := utf16.Encode([]rune(s))
		u16(&d, len(u))
		for _, c := range u {
			u16(&d, int(c))
		}
		u16(&d, 0)
	}
	for d.Len()%4 != 0 {
		d.WriteByte(0)
	}
	var o bytes.Buffer
	u16(&o, 1, 28)
	u32(&o, uint32(28+idx.Len()+d.Len()), uint32(len(l)), 0, 0, uint32(28+idx.Len()), 0)
	o.Write(idx.Bytes())
	o.Write(d.Bytes())
	return o.Bytes()
}

type attribut struct {
	nom   string
	id    uint32
	genre byte // 3 texte, 1 référence, 0x10 entier, 0x12 booléen
	texte string
	val   uint32
}
type balise struct {
	nom string
	att []attribut
	enf []balise
}

const espace = "http://schemas.android.com/apk/res/android"

func manifeste(b balise) []byte {
	var noms []string
	ids := map[string]uint32{}
	var visite func(b balise, f func(attribut))
	visite = func(b balise, f func(attribut)) {
		for _, a := range b.att {
			f(a)
		}
		for _, e := range b.enf {
			visite(e, f)
		}
	}
	visite(b, func(a attribut) {
		if _, ok := ids[a.nom]; !ok && a.id != 0 {
			ids[a.nom] = a.id
			noms = append(noms, a.nom)
		}
	})
	sort.Slice(noms, func(i, j int) bool { return ids[noms[i]] < ids[noms[j]] })
	l := append([]string{}, noms...)
	rang := map[string]uint32{}
	for i, n := range l {
		rang[n] = uint32(i)
	}
	t := func(s string) uint32 {
		if i, ok := rang["="+s]; ok {
			return i
		}
		l = append(l, s)
		rang["="+s] = uint32(len(l) - 1)
		return rang["="+s]
	}
	var x bytes.Buffer
	const rien = 0xffffffff
	pre, uri := t("android"), t(espace)
	u16(&x, 0x100, 16)
	u32(&x, 24, 1, rien, pre, uri)
	var ecrit func(b balise)
	ecrit = func(b balise) {
		sort.SliceStable(b.att, func(i, j int) bool { return b.att[i].id < b.att[j].id })
		u16(&x, 0x102, 16)
		u32(&x, uint32(36+20*len(b.att)), 1, rien, rien, t(b.nom))
		u16(&x, 20, 20, len(b.att), 0, 0, 0)
		for _, a := range b.att {
			ns, n := uri, uint32(0)
			if a.id == 0 {
				ns, n = rien, t(a.nom)
			} else {
				n = rang[a.nom]
			}
			brut, v := uint32(rien), a.val
			if a.genre == 3 {
				brut = t(a.texte)
				v = brut
			}
			u32(&x, ns, n, brut)
			u16(&x, 8)
			x.Write([]byte{0, a.genre})
			u32(&x, v)
		}
		for _, e := range b.enf {
			ecrit(e)
		}
		u16(&x, 0x103, 16)
		u32(&x, 24, 1, rien, rien, t(b.nom))
	}
	ecrit(b)
	u16(&x, 0x101, 16)
	u32(&x, 24, 1, rien, pre, uri)
	c := chaines(l)
	var o bytes.Buffer
	u16(&o, 3, 8)
	u32(&o, uint32(8+len(c)+8+4*len(noms)+x.Len()))
	o.Write(c)
	u16(&o, 0x180, 8)
	u32(&o, uint32(8+4*len(noms)))
	for _, n := range noms {
		u32(&o, ids[n])
	}
	o.Write(x.Bytes())
	return o.Bytes()
}

// ressources : une seule entrée, l'icône (0x7f010000).
func ressources(paquet string) []byte {
	val, typ, cle := chaines([]string{"res/icone.png"}), chaines([]string{"drawable"}), chaines([]string{"icone"})
	var ty bytes.Buffer // spécification puis valeur
	u16(&ty, 0x202, 16)
	u32(&ty, 20)
	ty.Write([]byte{1, 0, 0, 0})
	u32(&ty, 1, 0)
	const cfg = 64
	u16(&ty, 0x201, 20+cfg)
	u32(&ty, 20+cfg+4+16)
	ty.Write([]byte{1, 0, 0, 0})
	u32(&ty, 1, 20+cfg+4)
	c := make([]byte, cfg)
	le.PutUint32(c, cfg)
	le.PutUint16(c[14:], 640) // densité xxxhdpi
	ty.Write(c)
	u32(&ty, 0)
	u16(&ty, 8, 0)
	u32(&ty, 0)
	u16(&ty, 8)
	ty.Write([]byte{0, 3})
	u32(&ty, 0)
	var p bytes.Buffer
	u16(&p, 0x200, 288)
	u32(&p, uint32(288+len(typ)+len(cle)+ty.Len()), 0x7f)
	n := make([]byte, 256)
	for i, r := range utf16.Encode([]rune(paquet)) {
		if i < 127 {
			le.PutUint16(n[i*2:], r)
		}
	}
	p.Write(n)
	u32(&p, 288, 1, uint32(288+len(typ)), 1, 0)
	p.Write(typ)
	p.Write(cle)
	p.Write(ty.Bytes())
	var o bytes.Buffer
	u16(&o, 2, 12)
	u32(&o, uint32(12+len(val)+p.Len()), 1)
	o.Write(val)
	o.Write(p.Bytes())
	return o.Bytes()
}

func paquetAndroid(a, b string) string {
	f := func(s string) string {
		var o strings.Builder
		for _, r := range strings.ToLower(s) {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
				o.WriteRune(r)
			} else {
				o.WriteByte('_')
			}
		}
		s = o.String()
		if len(s) > 40 {
			s = s[:40]
		}
		return "a" + s // jamais un chiffre ni un mot réservé en premier
	}
	return "fr.foxcyan.application." + f(a) + "." + f(b)
}

// cleAPK : la clé de l'utilisateur, créée une fois. Elle permet d'installer une nouvelle version par-dessus l'ancienne.
func cleAPK() (*rsa.PrivateKey, []byte, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return nil, nil, err
	}
	if x := os.Getenv("MYBUILD_DOSSIER"); x != "" {
		d = x
	}
	p := filepath.Join(d, "MyBuild", "android.pem")
	if b, err := os.ReadFile(p); err == nil {
		k, r := pem.Decode(b)
		c, _ := pem.Decode(r)
		if k != nil && c != nil {
			if x, err := x509.ParsePKCS8PrivateKey(k.Bytes); err == nil {
				if y, ok := x.(*rsa.PrivateKey); ok {
					return y, c.Bytes, nil
				}
			}
		}
		return nil, nil, errors.New("Ta clé Android est abîmée : " + p)
	}
	k, err := rsa.GenerateKey(rand.Reader, 3072)
	if err != nil {
		return nil, nil, err
	}
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 100))
	m := &x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: "Application MyBuild"}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(40, 0, 0)}
	c, err := x509.CreateCertificate(rand.Reader, m, m, &k.PublicKey, k)
	if err != nil {
		return nil, nil, err
	}
	q, _ := x509.MarshalPKCS8PrivateKey(k)
	os.MkdirAll(filepath.Dir(p), 0o700)
	return k, c, os.WriteFile(p, append(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: q}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c})...), 0o600)
}

type compteur struct {
	w io.Writer
	n int64
}

func (c *compteur) Write(b []byte) (int, error) {
	n, err := c.w.Write(b)
	c.n += int64(n)
	return n, err
}

func faitAPK(but string, site map[string]string, titre, paquet string, ic []byte) error {
	ent := func(n string, id uint32, v uint32) attribut { return attribut{n, id, 0x10, "", v} }
	tex := func(n string, id uint32, v string) attribut { return attribut{n, id, 3, v, 0} }
	ref := func(n string, id uint32, v uint32) attribut { return attribut{n, id, 1, "", v} }
	boo := func(n string, id uint32, v uint32) attribut { return attribut{n, id, 0x12, "", v} }
	const vrai = 0xffffffff
	v := time.Now()
	man := manifeste(balise{"manifest", []attribut{ent("versionCode", 0x0101021b, uint32(v.Unix()/60)), tex("versionName", 0x0101021c, v.Format("2006.01.02")), {"package", 0, 3, paquet, 0}}, []balise{
		{"uses-sdk", []attribut{ent("minSdkVersion", 0x0101020c, 24), ent("targetSdkVersion", 0x01010270, 34)}, nil},
		{"uses-permission", []attribut{tex("name", 0x01010003, "android.permission.INTERNET")}, nil},
		{"application", []attribut{ref("theme", 0x01010000, 0x01030129), tex("label", 0x01010001, titre), ref("icon", 0x01010002, 0x7f010000), boo("hasCode", 0x0101000c, vrai)}, []balise{
			{"activity", []attribut{tex("name", 0x01010003, "fr.foxcyan.mybuild.MainActivity"), boo("exported", 0x01010010, vrai), {"configChanges", 0x0101001f, 0x11, "", 0x0fb0}}, []balise{
				{"intent-filter", nil, []balise{{"action", []attribut{tex("name", 0x01010003, "android.intent.action.MAIN")}, nil}, {"category", []attribut{tex("name", 0x01010003, "android.intent.category.LAUNCHER")}, nil}}}}}}}}})
	var tampon bytes.Buffer
	c := &compteur{w: &tampon}
	z := zip.NewWriter(c)
	date := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	met := func(n string, b []byte, serre bool) error {
		h := &zip.FileHeader{Name: n, Method: zip.Store, UncompressedSize64: uint64(len(b)), CRC32: crc32.ChecksumIEEE(b)}
		h.Flags = 0x800
		_ = date
		h.ModifiedDate, h.ModifiedTime = 0x5021, 0
		d := b
		if serre {
			var s bytes.Buffer
			w, _ := flate.NewWriter(&s, 9)
			w.Write(b)
			w.Close()
			if s.Len() < len(b)*9/10 {
				d, h.Method = s.Bytes(), zip.Deflate
			}
		}
		h.CompressedSize64 = uint64(len(d))
		if err := z.Flush(); err != nil {
			return err
		}
		if h.Method == zip.Store { // Android lit ces fichiers sans les copier : il les veut alignés sur 4 octets
			r := (c.n + 30 + int64(len(n))) % 4
			if r != 0 {
				h.Extra = make([]byte, 4+4-r) // un champ vide : numéro 0, longueur, zéros
				le.PutUint16(h.Extra, 0xd935)
				le.PutUint16(h.Extra[2:], uint16(4-r))
			}
		}
		w, err := z.CreateRaw(h)
		if err != nil {
			return err
		}
		_, err = w.Write(d)
		return err
	}
	for _, e := range []struct {
		n string
		b []byte
		s bool
	}{{"AndroidManifest.xml", man, true}, {"classes.dex", classesDex, true}, {"resources.arsc", ressources(paquet), false}, {"res/icone.png", ic, false}} {
		if err := met(e.n, e.b, e.s); err != nil {
			return err
		}
	}
	noms := make([]string, 0, len(site))
	for n := range site {
		noms = append(noms, n)
	}
	sort.Strings(noms)
	for _, n := range noms {
		b, err := os.ReadFile(site[n])
		if err != nil {
			return err
		}
		if err := met("assets/www/"+n, b, true); err != nil {
			return err
		}
	}
	if err := z.Close(); err != nil {
		return err
	}
	s, err := signeAPK(tampon.Bytes())
	if err != nil {
		return err
	}
	return os.WriteFile(but, s, 0o644)
}

func lp(p ...[]byte) []byte { // longueur sur 4 octets, puis le contenu
	n := 0
	for _, x := range p {
		n += len(x)
	}
	o := le.AppendUint32(nil, uint32(n))
	for _, x := range p {
		o = append(o, x...)
	}
	return o
}

// signeAPK ajoute la signature Android v2 entre les fichiers et la table du ZIP.
func signeAPK(b []byte) ([]byte, error) {
	k, cert, err := cleAPK()
	if err != nil {
		return nil, err
	}
	f := bytes.LastIndex(b, []byte("PK\x05\x06"))
	if f < 0 || len(b)-f != 22 {
		return nil, errors.New("APK mal formé.")
	}
	cd := int(le.Uint32(b[f+16:]))
	var emp []byte
	n := uint32(0)
	for _, s := range [][]byte{b[:cd], b[cd:f], b[f:]} {
		for len(s) > 0 {
			m := min(len(s), 1<<20)
			h := sha256.New()
			h.Write(le.AppendUint32([]byte{0xa5}, uint32(m)))
			h.Write(s[:m])
			emp = h.Sum(emp)
			s = s[m:]
			n++
		}
	}
	tout := sha256.Sum256(append(le.AppendUint32([]byte{0x5a}, n), emp...))
	alg := le.AppendUint32(nil, 0x0103) // RSA PKCS#1 v1.5, SHA-256
	signees := append(append(lp(lp(alg, lp(tout[:]))), lp(lp(cert))...), lp()...)
	h := sha256.Sum256(signees)
	sig, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, h[:])
	if err != nil {
		return nil, err
	}
	pub, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if err != nil {
		return nil, err
	}
	val := lp(lp(lp(signees), lp(lp(alg, lp(sig))), lp(pub)))
	paire := append(le.AppendUint64(nil, uint64(4+len(val))), append(le.AppendUint32(nil, 0x7109871a), val...)...)
	t := uint64(len(paire) + 24)
	bloc := append(le.AppendUint64(nil, t), paire...)
	bloc = append(le.AppendUint64(bloc, t), "APK Sig Block 42"...)
	o := append(append(append([]byte{}, b[:cd]...), bloc...), b[cd:]...)
	le.PutUint32(o[len(o)-6:], uint32(cd+len(bloc)))
	return o, nil
}
