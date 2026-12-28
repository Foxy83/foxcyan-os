package fabrique

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"
	"unicode/utf16"
)

func deplie(g []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(g))
	if err != nil {
		return g, nil // déjà dépliée
	}
	return io.ReadAll(r)
}

// colle range le site et la fiche à la fin du programme.
func colle(prog []byte, f Fiche, site []Entree, ic []byte) ([]byte, error) {
	o := bytes.NewBuffer(prog)
	z := zip.NewWriter(o)
	z.SetOffset(int64(len(prog)))
	meta, _ := json.Marshal(f)
	for _, e := range append([]Entree{{"mybuild.json", func() ([]byte, error) { return meta, nil }}, {"icone.png", func() ([]byte, error) { return ic, nil }}}, prefixe(site)...) {
		w, err := z.Create(e.Nom)
		if err != nil {
			return nil, err
		}
		b, err := e.Lis()
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(b); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return o.Bytes(), nil
}
func prefixe(l []Entree) []Entree {
	o := make([]Entree, len(l))
	for i, e := range l {
		o[i] = Entree{"www/" + e.Nom, e.Lis}
	}
	return o
}

// Windows fabrique le .exe : la coquille, avec l'icône, le nom, la version et le développeur de l'application.
func Windows(coquille []byte, f Fiche, site []Entree, dessin []byte) ([]byte, error) {
	prog, err := deplie(coquille)
	if err != nil {
		return nil, err
	}
	ic, err := Icone(dessin, 256)
	if err != nil {
		return nil, err
	}
	metIcone(prog, ic)
	if err := metVersion(prog, f); err != nil {
		return nil, err
	}
	return colle(prog, f, site, ic)
}

// Linux fabrique le programme, puis son paquet .deb et son archive.
func Linux(coquille []byte, f Fiche, site []Entree, dessin []byte) (prog, deb, archive []byte, err error) {
	if prog, err = deplie(coquille); err != nil {
		return
	}
	ic, err := Icone(dessin, 256)
	if err != nil {
		return nil, nil, nil, err
	}
	if prog, err = colle(prog, f, site, ic); err != nil {
		return nil, nil, nil, err
	}
	n := NomFichier(f.Titre)
	if archive, err = tgz([]fic{{n + "/" + n, prog, 0o755}, {n + "/LISEZMOI.txt", []byte(f.Titre + " " + f.Version + "\n\nOuvre le fichier « " + n + " » : l’application s’ajoute à ton menu au premier lancement.\nPour l’enlever du menu : ./" + n + " --retirer\n"), 0o644}}); err != nil {
		return nil, nil, nil, err
	}
	deb, err = paquetDeb(f, n, prog, ic)
	return prog, deb, archive, err
}

type fic struct {
	nom  string
	b    []byte
	mode int64
}

func tgz(l []fic) ([]byte, error) {
	var o bytes.Buffer
	g, _ := gzip.NewWriterLevel(&o, 9)
	t := tar.NewWriter(g)
	vus := map[string]bool{}
	for _, e := range l {
		d := ""
		for _, m := range strings.Split(path.Dir(e.nom), "/") {
			if d += m + "/"; m != "." && m != "" && !vus[d] {
				vus[d] = true
				if err := t.WriteHeader(&tar.Header{Name: d, Typeflag: tar.TypeDir, Mode: 0o755, ModTime: time.Now(), Uname: "root", Gname: "root"}); err != nil {
					return nil, err
				}
			}
		}
		if err := t.WriteHeader(&tar.Header{Name: e.nom, Mode: e.mode, Size: int64(len(e.b)), ModTime: time.Now(), Uname: "root", Gname: "root"}); err != nil {
			return nil, err
		}
		t.Write(e.b)
	}
	t.Close()
	err := g.Close()
	return o.Bytes(), err
}

// Lanceur : la fiche du menu des applications.
func Lanceur(f Fiche, prog string) string {
	q := strings.NewReplacer("\n", " ", "\\", "")
	return "[Desktop Entry]\nType=Application\nName=" + q.Replace(f.Titre) + "\nComment=" + q.Replace(f.Description) + "\nExec=\"" + prog + "\"\nIcon=" + f.Id + "\nStartupWMClass=" + f.Id + "\nCategories=Network;\nTerminal=false\n"
}

func paquetDeb(f Fiche, n string, prog, ic []byte) ([]byte, error) {
	pq := strings.ToLower(strings.NewReplacer(".", "-", "_", "-").Replace(f.Id))
	dev := f.Dev
	if dev == "" {
		dev = "MyBuild"
	}
	desc := f.Description
	if desc == "" {
		desc = f.Titre
	}
	bin := "/opt/" + f.Id + "/" + n
	net := strings.NewReplacer("<", "", ">", "", "\n", " ")
	data, err := tgz([]fic{{"." + bin, prog, 0o755}, {"./usr/share/applications/" + f.Id + ".desktop", []byte(Lanceur(f, bin)), 0o644}, {"./usr/share/icons/hicolor/256x256/apps/" + f.Id + ".png", ic, 0o644}})
	if err != nil {
		return nil, err
	}
	ctl, err := tgz([]fic{{"./control", []byte(fmt.Sprintf("Package: %s\nVersion: %s\nArchitecture: amd64\nMaintainer: %s <inconnu@localhost>\nInstalled-Size: %d\nDepends: libgtk-3-0 | libgtk-3-0t64, libwebkit2gtk-4.1-0\nSection: web\nPriority: optional\nDescription: %s\n", pq, f.Version, net.Replace(dev), len(prog)/1024+1, net.Replace(desc))), 0o644}})
	if err != nil {
		return nil, err
	}
	var o bytes.Buffer
	o.WriteString("!<arch>\n")
	for _, e := range []fic{{"debian-binary", []byte("2.0\n"), 0}, {"control.tar.gz", ctl, 0}, {"data.tar.gz", data, 0}} {
		fmt.Fprintf(&o, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", e.nom, time.Now().Unix(), 0, 0, "100644", len(e.b))
		o.Write(e.b)
		if len(e.b)%2 == 1 {
			o.WriteByte('\n')
		}
	}
	return o.Bytes(), nil
}

// metIcone remplace l'image réservée dans la coquille Windows. La place est fixe : les octets en trop
// après la fin d'un PNG sont ignorés.
var marque = []byte("MYBUILD-ICONE-" + "RESERVEE")

func metIcone(prog, png []byte) {
	i := bytes.Index(prog, append([]byte("tEXt"), marque...)) + 4
	if i < 4 {
		return
	}
	// la marque est dans un bloc « tEXt » : le PNG commence 8 (signature) + 25 (IHDR) + 8 octets avant
	d := i - 41
	n := int(binary.LittleEndian.Uint32(prog[i+len(marque):]))
	if d < 0 || len(png) > n || !bytes.HasPrefix(prog[d:], []byte("\x89PNG")) {
		return
	}
	clear(prog[d : d+n])
	copy(prog[d:], png)
}

// metVersion écrit la fiche « Propriétés » du .exe à la place de celle, plus grande, réservée dans la coquille.
func metVersion(p []byte, f Fiche) error {
	rate := errors.New("Coquille Windows illisible.")
	if len(p) < 0x100 {
		return rate
	}
	pe := int(le.Uint32(p[0x3c:]))
	ns, os := int(le.Uint16(p[pe+6:])), int(le.Uint16(p[pe+20:]))
	base, va := -1, uint32(0)
	for i := range ns {
		s := p[pe+24+os+40*i:]
		if string(s[:5]) == ".rsrc" {
			base, va = int(le.Uint32(s[20:])), le.Uint32(s[12:])
		}
	}
	if base < 0 {
		return rate
	}
	r := p[base:]
	cherche := func(d int, id uint32) int {
		n := int(le.Uint16(r[d+12:])) + int(le.Uint16(r[d+14:]))
		for i := range n {
			if e := r[d+16+8*i:]; id == 0 || le.Uint32(e) == id {
				return int(le.Uint32(e[4:]) & 0x7fffffff)
			}
		}
		return -1
	}
	d := cherche(0, 16)
	if d < 0 {
		return rate
	}
	d = cherche(cherche(d, 0), 0)
	if d < 0 {
		return rate
	}
	place, taille := int(le.Uint32(r[d:])-va), int(le.Uint32(r[d+4:]))
	v := [4]uint16{}
	fmt.Sscanf(strings.ReplaceAll(f.Version+".0.0.0", ".", " "), "%d %d %d %d", &v[0], &v[1], &v[2], &v[3])
	dev := f.Dev
	if dev == "" {
		dev = f.Titre
	}
	b := infoVersion(v, [][2]string{{"FileDescription", f.Titre}, {"ProductName", f.Titre}, {"CompanyName", dev}, {"LegalCopyright", dev}, {"FileVersion", f.Version}, {"ProductVersion", f.Version}, {"InternalName", f.Id}, {"Comments", f.Description}})
	if len(b) > taille {
		return rate
	}
	clear(r[place : place+taille])
	copy(r[place:], b)
	le.PutUint32(r[d+4:], uint32(len(b)))
	return nil
}

func infoVersion(v [4]uint16, l [][2]string) []byte {
	large := func(s string) []byte {
		var o []byte
		for _, u := range append(utf16.Encode([]rune(s)), 0) {
			o = le.AppendUint16(o, u)
		}
		return o
	}
	cale := func(b []byte) []byte {
		for len(b)%4 != 0 {
			b = append(b, 0)
		}
		return b
	}
	bloc := func(cle string, val []byte, nval, texte int, enf ...[]byte) []byte {
		o := le.AppendUint16(le.AppendUint16(le.AppendUint16(nil, 0), uint16(nval)), uint16(texte))
		o = cale(append(o, large(cle)...))
		o = append(o, val...)
		for _, e := range enf {
			o = append(cale(o), e...)
		}
		le.PutUint16(o, uint16(len(o)))
		return o
	}
	fixe := []byte{}
	h, b := uint32(v[0])<<16|uint32(v[1]), uint32(v[2])<<16|uint32(v[3])
	for _, x := range []uint32{0xfeef04bd, 0x10000, h, b, h, b, 0x3f, 0, 0x40004, 1, 0, 0, 0} {
		fixe = le.AppendUint32(fixe, x)
	}
	var s [][]byte
	for _, e := range l {
		if e[1] != "" {
			w := large(e[1])
			s = append(s, bloc(e[0], w, len(w)/2, 1))
		}
	}
	return bloc("VS_VERSION_INFO", fixe, len(fixe), 0, bloc("StringFileInfo", nil, 0, 1, bloc("040C04B0", nil, 0, 1, s...)), bloc("VarFileInfo", nil, 0, 1, bloc("Translation", []byte{0x0c, 0x04, 0xb0, 0x04}, 4, 0)))
}
