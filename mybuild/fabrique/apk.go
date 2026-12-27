// Package fabrique assemble une application à partir d'un site : APK signé, programme Windows, programme Linux.
// Il n'écrit rien sur le disque : le même code sert à MyBuild et, en WebAssembly, à la page de MyGit.
package fabrique

import (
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
	"encoding/json"
	"encoding/pem"
	"errors"
	"hash/crc32"
	"image/color"
	"io"
	"math/big"
	"sort"
	"strings"
	"time"
	"unicode/utf16"

	"archive/zip"
)

//go:embed classes.dex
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

// ressources : l'icône (0x7f010000), son dessin pour les icônes rondes d'Android 8 et plus (0x7f010001) et la couleur derrière (0x7f020000).
func ressources(paquet string, fond uint32) []byte {
	val := chaines([]string{"res/icone.png", "res/avant.png", "res/icone.xml"})
	typ, cle := chaines([]string{"drawable", "color"}), chaines([]string{"icone", "avant", "fond"})
	var ty bytes.Buffer
	type ent struct {
		cle   uint32
		genre byte
		v     uint32
	}
	specs := func(id byte, n int) {
		u16(&ty, 0x202, 16)
		u32(&ty, uint32(16+4*n))
		ty.Write([]byte{id, 0, 0, 0})
		u32(&ty, uint32(n))
		for range n {
			u32(&ty, 0)
		}
	}
	const cfg = 64
	valeurs := func(id byte, densite, sdk int, l []*ent) {
		k := 0
		for _, e := range l {
			if e != nil {
				k++
			}
		}
		u16(&ty, 0x201, 20+cfg)
		u32(&ty, uint32(20+cfg+4*len(l)+16*k))
		ty.Write([]byte{id, 0, 0, 0})
		u32(&ty, uint32(len(l)), uint32(20+cfg+4*len(l)))
		c := make([]byte, cfg)
		le.PutUint32(c, cfg)
		le.PutUint16(c[14:], uint16(densite))
		le.PutUint16(c[24:], uint16(sdk))
		ty.Write(c)
		o := uint32(0)
		for _, e := range l {
			if e == nil {
				u32(&ty, 0xffffffff)
			} else {
				u32(&ty, o)
				o += 16
			}
		}
		for _, e := range l {
			if e != nil {
				u16(&ty, 8, 0)
				u32(&ty, e.cle)
				u16(&ty, 8)
				ty.Write([]byte{0, e.genre})
				u32(&ty, e.v)
			}
		}
	}
	specs(1, 2)
	valeurs(1, 640, 0, []*ent{{0, 3, 0}, {1, 3, 1}})
	valeurs(1, 0xfffe, 26, []*ent{{0, 3, 2}, nil})
	specs(2, 1)
	valeurs(2, 0, 0, []*ent{{2, 0x1c, fond}})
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
	u32(&p, 288, 2, uint32(288+len(typ)), 3, 0)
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

// NouvelleCle crée la clé de signature d'un développeur, avec son certificat, au format PEM. Avec la même clé, une nouvelle
// version s'installe par-dessus l'ancienne. pkcs8 est vide, ou une clé RSA déjà tirée par le navigateur.
func NouvelleCle(dev string, pkcs8 []byte) ([]byte, error) {
	var k *rsa.PrivateKey
	var err error
	if len(pkcs8) > 0 {
		x, e := x509.ParsePKCS8PrivateKey(pkcs8)
		if e != nil {
			return nil, e
		}
		k, _ = x.(*rsa.PrivateKey)
	} else {
		k, err = rsa.GenerateKey(rand.Reader, 3072)
	}
	if err != nil || k == nil {
		return nil, errors.New("La clé de signature n’a pas pu être créée.")
	}
	if dev = strings.TrimSpace(dev); dev == "" {
		dev = "Application MyBuild"
	}
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 100))
	m := &x509.Certificate{SerialNumber: n, Subject: pkix.Name{CommonName: dev, Organization: []string{dev}}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(40, 0, 0)}
	c, err := x509.CreateCertificate(rand.Reader, m, m, &k.PublicKey, k)
	if err != nil {
		return nil, err
	}
	q, _ := x509.MarshalPKCS8PrivateKey(k)
	return append(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: q}), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c})...), nil
}

func lisCle(b []byte) (*rsa.PrivateKey, []byte, error) {
	k, r := pem.Decode(b)
	c, _ := pem.Decode(r)
	if k != nil && c != nil {
		if x, err := x509.ParsePKCS8PrivateKey(k.Bytes); err == nil {
			if y, ok := x.(*rsa.PrivateKey); ok {
				return y, c.Bytes, nil
			}
		}
	}
	return nil, nil, errors.New("Ta clé de signature Android est illisible.")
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

var permis = map[string][]string{
	"camera":   {"android.permission.CAMERA"},
	"micro":    {"android.permission.RECORD_AUDIO", "android.permission.MODIFY_AUDIO_SETTINGS"},
	"position": {"android.permission.ACCESS_FINE_LOCATION", "android.permission.ACCESS_COARSE_LOCATION"},
}

// Android fabrique l'APK signé.
func Android(f Fiche, site []Entree, dessin []byte, cle []byte) ([]byte, error) {
	k, cert, err := lisCle(cle)
	if err != nil {
		return nil, err
	}
	im, err := image0(dessin)
	if err != nil {
		return nil, err
	}
	ent := func(n string, id uint32, v uint32) attribut { return attribut{n, id, 0x10, "", v} }
	tex := func(n string, id uint32, v string) attribut { return attribut{n, id, 3, v, 0} }
	ref := func(n string, id uint32, v uint32) attribut { return attribut{n, id, 1, "", v} }
	boo := func(n string, id uint32, v bool) attribut {
		if v {
			return attribut{n, id, 0x12, "", 0xffffffff}
		}
		return attribut{n, id, 0x12, "", 0}
	}
	nom := func(s string) attribut { return tex("name", 0x01010003, s) }
	enf := []balise{{"uses-sdk", []attribut{ent("minSdkVersion", 0x0101020c, 24), ent("targetSdkVersion", 0x01010270, 35)}, nil}}
	for _, p := range append([]string{""}, f.Permissions...) {
		l := permis[p]
		if p == "" {
			l = []string{"android.permission.INTERNET", "android.permission.ACCESS_NETWORK_STATE"}
		}
		for _, x := range l {
			enf = append(enf, balise{"uses-permission", []attribut{nom(x)}, nil})
		}
		if p == "camera" { // un téléphone sans appareil photo peut quand même installer l'appli
			enf = append(enf, balise{"uses-feature", []attribut{nom("android.hardware.camera"), boo("required", 0x0101028e, false)}, nil})
		}
	}
	act := []attribut{nom("fr.foxcyan.mybuild.MainActivity"), boo("exported", 0x01010010, true), {"configChanges", 0x0101001f, 0x11, "", 0x40001fb0}, ent("launchMode", 0x0101001d, 2), {"windowSoftInputMode", 0x0101022b, 0x11, "", 0x10}}
	if o := map[string]uint32{"portrait": 7, "paysage": 6}[f.Orientation]; o != 0 {
		act = append(act, ent("screenOrientation", 0x0101001e, o))
	}
	enf = append(enf, balise{"application", []attribut{ref("theme", 0x01010000, 0x01030129), tex("label", 0x01010001, f.Titre), ref("icon", 0x01010002, 0x7f010000), boo("hasCode", 0x0101000c, true), boo("usesCleartextTraffic", 0x010104ec, strings.HasPrefix(f.Url, "http://"))}, []balise{
		{"activity", act, []balise{{"intent-filter", nil, []balise{{"action", []attribut{nom("android.intent.action.MAIN")}, nil}, {"category", []attribut{nom("android.intent.category.LAUNCHER")}, nil}}}}}}})
	man := manifeste(balise{"manifest", []attribut{ent("versionCode", 0x0101021b, f.Code), tex("versionName", 0x0101021c, f.Version), {"package", 0, 3, f.Id, 0}}, enf})
	adapt := manifeste(balise{"adaptive-icon", nil, []balise{{"background", []attribut{ref("drawable", 0x01010199, 0x7f020000)}, nil}, {"foreground", []attribut{ref("drawable", 0x01010199, 0x7f010001)}, nil}}})
	part := 0.62
	if opaque(im) {
		part = 0.74
	}
	fond := lisCouleur(f.Fond)
	icone := carre(im, 192, 1, color.NRGBA{})
	meta, _ := json.Marshal(f)
	var tampon bytes.Buffer
	c := &compteur{w: &tampon}
	z := zip.NewWriter(c)
	met := func(n string, b []byte, serre bool) error {
		h := &zip.FileHeader{Name: n, Method: zip.Store, UncompressedSize64: uint64(len(b)), CRC32: crc32.ChecksumIEEE(b)}
		h.Flags = 0x800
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
			if r := (c.n + 30 + int64(len(n))) % 4; r != 0 {
				h.Extra = make([]byte, 4+4-r)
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
	}{{"AndroidManifest.xml", man, true}, {"classes.dex", classesDex, true}, {"resources.arsc", ressources(f.Id, 0xff000000|uint32(fond.R)<<16|uint32(fond.G)<<8|uint32(fond.B)), false},
		{"res/icone.png", icone, false}, {"res/avant.png", carre(im, 432, part, color.NRGBA{}), false}, {"res/icone.xml", adapt, true}, {"assets/mybuild.json", meta, true}, {"assets/icone.png", icone, false}} {
		if err := met(e.n, e.b, e.s); err != nil {
			return nil, err
		}
	}
	for _, e := range site {
		b, err := e.Lis()
		if err != nil {
			return nil, err
		}
		if err := met("assets/www/"+e.Nom, b, true); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return signeAPK(tampon.Bytes(), k, cert)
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
func signeAPK(b []byte, k *rsa.PrivateKey, cert []byte) ([]byte, error) {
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

// Signe ajoute la signature à un APK déjà fabriqué ailleurs.
func Signe(b, cle []byte) ([]byte, error) {
	k, c, err := lisCle(cle)
	if err != nil {
		return nil, err
	}
	return signeAPK(b, k, c)
}
