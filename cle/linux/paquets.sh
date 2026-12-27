#!/bin/bash
# Fabrique les paquets .deb, .rpm et .pkg.tar.zst dans ./sortie. Le programme est le même partout.
set -euo pipefail; cd "$(dirname "$0")"; V=$(sed -n "s/^VERSION = '\(.*\)'/\1/p" foxcyanos-cle); S=$PWD/sortie; T=$(mktemp -d); rm -rf "$S"; mkdir -p "$S"
D='Prépare une clé USB pour installer FoxcyanOS'; R=$T/racine
install -Dm755 foxcyanos-cle "$R/usr/bin/foxcyanos-cle"; install -Dm644 fr.foxcyan.cle.desktop "$R/usr/share/applications/fr.foxcyan.cle.desktop"
install -Dm644 fr.foxcyan.cle.svg "$R/usr/share/icons/hicolor/scalable/apps/fr.foxcyan.cle.svg"; install -Dm644 fr.foxcyan.cle.png "$R/usr/share/icons/hicolor/256x256/apps/fr.foxcyan.cle.png"
P=$(du -sk "$R" | cut -f1)
# Debian, Ubuntu, Mint, Pop!_OS, Zorin
cp -r "$R" "$T/deb"; mkdir "$T/deb/DEBIAN"; cat > "$T/deb/DEBIAN/control" <<X
Package: foxcyanos-cle
Version: $V
Architecture: all
Maintainer: Foxcyan <contact@foxcyan.fr>
Installed-Size: $P
Depends: python3 (>= 3.9), python3-gi, python3-gi-cairo, gir1.2-gtk-4.0, udisks2, ca-certificates
Section: admin
Priority: optional
Homepage: https://os.foxcyan.fr/foxcyanos
Description: $D
 Télécharge FoxcyanOS, vérifie son empreinte, l'écrit sur une clé USB et la relit.
X
dpkg-deb --root-owner-group -Zxz -b "$T/deb" "$S/FoxcyanOS-Creation-Cle.deb" >/dev/null
# Fedora, Nobara, openSUSE
mkdir -p "$T/rpm"; cat > "$T/x.spec" <<X
Name: foxcyanos-cle
Version: $V
Release: 1
Summary: $D
License: MIT
URL: https://os.foxcyan.fr/foxcyanos
BuildArch: noarch
AutoReqProv: no
Requires: python3 >= 3.9
Requires: python3-gobject
Requires: (python3-gobject-cairo if openSUSE-release else python3-cairo)
Requires: (typelib-1_0-Gtk-4_0 if openSUSE-release else gtk4)
Requires: (python3-gobject-Gdk if openSUSE-release)
Requires: udisks2
%description
Télécharge FoxcyanOS, vérifie son empreinte, l'écrit sur une clé USB et la relit.
%install
cp -a $R/. %{buildroot}/
%files
/usr/bin/foxcyanos-cle
/usr/share/applications/fr.foxcyan.cle.desktop
/usr/share/icons/hicolor/scalable/apps/fr.foxcyan.cle.svg
/usr/share/icons/hicolor/256x256/apps/fr.foxcyan.cle.png
X
rpmbuild -bb --quiet --define "_topdir $T/rpm" --define "_binary_payload w9.gzdio" --define "__brp_mangle_shebangs %{nil}" "$T/x.spec"; cp "$T"/rpm/RPMS/noarch/*.rpm "$S/FoxcyanOS-Creation-Cle.rpm"
# Arch, Manjaro, EndeavourOS, CachyOS
cp -r "$R" "$T/arch"; cat > "$T/arch/.PKGINFO" <<X
pkgname = foxcyanos-cle
pkgbase = foxcyanos-cle
pkgver = $V-1
pkgdesc = $D
url = https://os.foxcyan.fr/foxcyanos
builddate = $(date +%s)
packager = Foxcyan
size = $((P * 1024))
arch = any
license = MIT
depend = python
depend = python-gobject
depend = python-cairo
depend = gtk4
depend = udisks2
X
(cd "$T/arch"; bsdtar --uid 0 --gid 0 --uname root --gname root -cf - .PKGINFO usr | zstd -q -19 -o "$S/FoxcyanOS-Creation-Cle.pkg.tar.zst")
cp foxcyanos-cle "$S/FoxcyanOS-Creation-Cle.py"; rm -rf "$T"; ls -la "$S"
