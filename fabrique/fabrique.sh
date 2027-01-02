#!/usr/bin/env bash
# Transforme l'image de base en FoxcyanOS. Lancé par le Containerfile.
set -euxo pipefail
: "${EDITION:?}" "${REGISTRE:?}" "${VERSION:?}"

cp -a /ctx/systeme/. /
chmod 0755 /usr/bin/foxcyanos-remote /usr/bin/mybuild /usr/bin/arcade /usr/bin/mysurf /usr/bin/foxcyanos-exe /usr/bin/foxcyanos-maj /usr/bin/foxcyanos-demarrage /usr/lib/systemd/user-environment-generators/60-foxcyanos-sansechec /usr/libexec/foxcyanos/*
chmod 0755 /usr/share/polkit-1 /usr/share/polkit-1/actions; chmod 0644 /usr/share/polkit-1/actions/fr.foxcyan.os.*.policy /usr/share/polkit-1/rules.d/6[012]-foxcyanos-*.rules

# ---- MySurf, seul navigateur du système. L'archive est vérifiée avant d'être posée. ----
curl -fsSL --retry 5 --retry-all-errors https://surf.foxcyan.fr/maj.json -o /tmp/maj.json
url=$(jq -er .lin.url /tmp/maj.json); [[ "$url" == https://surf.foxcyan.fr/* ]]
curl -fsSL --retry 5 --retry-all-errors "$url" -o /tmp/mysurf.tar.xz
echo "$(jq -er .lin.sha256 /tmp/maj.json)  /tmp/mysurf.tar.xz" | sha256sum -c -
tar -xJf /tmp/mysurf.tar.xz -C /usr/share/foxcyanos --no-same-owner
test -x /usr/share/foxcyanos/mysurf/mysurf-bin && test -f /usr/share/foxcyanos/mysurf/installer.sh && test -x /usr/share/foxcyanos/mysurf/outils/mysurf-outils
for t in 16 32 48 64 128 256; do install -Dm644 "/usr/share/foxcyanos/mysurf/icones/$t.png" "/usr/share/icons/hicolor/${t}x${t}/apps/mysurf.png"; done
if rpm -q firefox; then dnf5 -y remove firefox firefox-langpacks; fi
rm -f /usr/share/applications/{org.mozilla.firefox,firefox}.desktop
for x in x-scheme-handler/http x-scheme-handler/https text/html application/xhtml+xml; do
  kwriteconfig6 --file /etc/xdg/mimeapps.list --group "Default Applications" --key "$x" mysurf.desktop
done

# ---- MyFiles, Paramètres et les programmes Windows ----
kwriteconfig6 --file /etc/xdg/mimeapps.list --group "Default Applications" --key inode/directory fr.foxcyan.fichiers.desktop
for x in application/x-ms-dos-executable application/x-msdos-program application/vnd.microsoft.portable-executable application/x-msdownload application/x-msi application/x-ms-installer application/x-dosexec; do
  kwriteconfig6 --file /etc/xdg/mimeapps.list --group "Default Applications" --key "$x" fr.foxcyan.windows.desktop
done
for f in systemsettings org.kde.plasma-systemmonitor; do [[ -f /usr/share/applications/$f.desktop ]] && kwriteconfig6 --file "/usr/share/applications/$f.desktop" --group "Desktop Entry" --key NoDisplay true; done
# Paramètres remplace l'ancienne fenêtre de réglages, partout où le bureau l'ouvrait
grep -rl systemsettings /usr/share/dbus-1/services /usr/share/kglobalaccel /usr/lib/systemd/user 2>/dev/null | sed 's/^/FOXCYAN réglages : /' || true
test -x /usr/bin/systemsettings; mv /usr/bin/systemsettings /usr/libexec/foxcyanos/systemsettings-origine; mv /usr/libexec/foxcyanos/systemsettings /usr/bin/systemsettings; chmod 0755 /usr/bin/systemsettings; chmod 0644 /usr/share/foxcyanos/reglages.txt
# une seule entrée « Mises à jour » dans la recherche : la nôtre
grep -lE '^Name(\[fr\])?=(System Update|Mises? à jour|Mise à jour du système|Update System)' /usr/share/applications/*.desktop | grep -v foxcyan | while read -r f; do echo "FOXCYAN entrée cachée : $f"; kwriteconfig6 --file "$f" --group "Desktop Entry" --key NoDisplay true; done
# MyChroma : OpenRGB pilote les cartes mères, la mémoire et les ventilateurs. Il tourne sans fenêtre, MyChroma s'occupe du reste.
command -v openrgb || dnf5 -y install openrgb; command -v openrgb; rpm -q --qf 'FOXCYAN %{NAME} %{VERSION}\n' openrgb
for f in /usr/share/applications/*{openrgb,OpenRGB}*.desktop; do [[ -f "$f" ]] && kwriteconfig6 --file "$f" --group "Desktop Entry" --key NoDisplay true; done; rm -f /etc/xdg/autostart/*[Oo]pen[Rr][Gg][Bb]*
# MyFiles est le seul gestionnaire de fichiers. Rien d'important ne doit partir avec l'ancien.
if rpm -q dolphin; then rpm -qa --qf '%{NAME}\n' | sort > /tmp/avant; dnf5 -y remove --no-autoremove dolphin; rpm -qa --qf '%{NAME}\n' | sort > /tmp/apres; comm -23 /tmp/avant /tmp/apres | sed 's/^/FOXCYAN retiré : /'; rpm -q plasma-desktop plasma-workspace kio-extras kde-cli-tools xdg-desktop-portal-kde; fi
! command -v dolphin; rm -f /usr/share/kglobalaccel/org.kde.dolphin.desktop /usr/share/dbus-1/services/org.kde.dolphin.FileManager1.service
mkdir -p /usr/share/kglobalaccel; ln -sf ../applications/fr.foxcyan.fichiers.desktop /usr/share/kglobalaccel/fr.foxcyan.fichiers.desktop # Windows + E
command -v umu-run || dnf5 -y install umu-launcher || true
command -v umu-run
for x in kdialog notify-send lspci; do command -v "$x"; done

# ---- identité ----
sed -i -E \
  -e "s/^NAME=.*/NAME=\"FoxcyanOS\"/" -e "s/^PRETTY_NAME=.*/PRETTY_NAME=\"FoxcyanOS ${VERSION}\"/" -e "s/^VERSION=.*/VERSION=\"${VERSION}\"/" \
  -e "s/^BOOTLOADER_NAME=.*/BOOTLOADER_NAME=\"FoxcyanOS ${VERSION}\"/" -e "s/^DEFAULT_HOSTNAME=.*/DEFAULT_HOSTNAME=\"foxcyanos\"/" -e "s/^LOGO=.*/LOGO=foxcyanos/" \
  -e "s/^VARIANT_ID=.*/VARIANT_ID=${EDITION}/" -e "s/^ANSI_COLOR=.*/ANSI_COLOR=\"0;38;2;0;229;255\"/" \
  -e "s#^HOME_URL=.*#HOME_URL=\"https://os.foxcyan.fr/foxcyanos\"#" -e "s#^DOCUMENTATION_URL=.*#DOCUMENTATION_URL=\"https://os.foxcyan.fr/foxcyanos\"#" \
  -e "s#^SUPPORT_URL=.*#SUPPORT_URL=\"https://os.foxcyan.fr/foxcyanos\"#" -e "s#^BUG_REPORT_URL=.*#BUG_REPORT_URL=\"https://os.foxcyan.fr/foxcyanos\"#" /usr/lib/os-release
info=/usr/share/ublue-os/image-info.json
jq --arg n "$EDITION" --arg v "${REGISTRE##*/}" --arg r "ostree-image-signed:docker://${REGISTRE}/${EDITION}" '."image-name"=$n | ."image-vendor"=$v | ."image-ref"=$r' "$info" > /tmp/info.json
cat /tmp/info.json > "$info"
date -u +%s > /usr/share/foxcyanos/fabrication
printf 'REGISTRE=%s\nVERSION=%s\nEDITION=%s\n' "$REGISTRE" "$VERSION" "$EDITION" > /usr/share/foxcyanos/edition
cat > /etc/xdg/kcm-about-distrorc <<FIN
[General]
LogoPath=/usr/share/foxcyanos/foxcyan.png
Name=FoxcyanOS
Website=https://os.foxcyan.fr/foxcyanos
Variant=Version ${VERSION}
FIN

# ---- logos : partout où la base affiche le sien ----
renard=/usr/share/icons/hicolor/scalable/apps/foxcyanos.svg
while read -r f; do rm -f "$f"; cp "$renard" "$f"; done < <(find /usr/share/icons -regextype posix-extended \( -type f -o -type l \) -regex '.*/(distributor-logo|bazzite-logo|start-here|steamdeck)[^/]*\.svg')
while read -r f; do t=$(basename "$(dirname "$f")"); [[ -f "/usr/share/foxcyanos/icones/${t%%x*}.png" ]] && cp "/usr/share/foxcyanos/icones/${t%%x*}.png" "$f"; done < <(find /usr/share/icons/hicolor -name 'bazzite-logo-icon.png')
for f in system-logo-white.png fedora-logo.png fedora-logo-small.png fedora-logo-sprite.png fedora-gdm-logo.png fedora_logo_med.png fedora_whitelogo_med.png; do [[ -e /usr/share/pixmaps/$f ]] && cp /usr/share/foxcyanos/foxcyan.png "/usr/share/pixmaps/$f"; done
for f in fedora_whitelogo.svg fedora-logo-sprite.svg; do [[ -e /usr/share/pixmaps/$f ]] && cp "$renard" "/usr/share/pixmaps/$f"; done
cp /usr/share/foxcyanos/logo.txt /usr/share/ublue-os/bazzite/logo.txt
gtk-update-icon-cache -f /usr/share/icons/hicolor || true

# ---- bureau ----
fond=/usr/share/wallpapers/FoxcyanOS/contents/images/3840x2160.jpg
rm -f /usr/share/backgrounds/default.jxl /usr/share/backgrounds/default-dark.jxl
ln -s "$fond" /usr/share/backgrounds/default.jxl; ln -s "$fond" /usr/share/backgrounds/default-dark.jxl
sed -i "s#file:///usr/share/backgrounds/default.jxl#file://$fond#g" /usr/lib/plasmalogin/defaults.conf
printf '[Greeter]\nTheme=fr.foxcyan.os.desktop\n\n[Greeter][Wallpaper][org.kde.image][General]\nImage=%s\nPreviewImage=%s\n' "$fond" "$fond" > /etc/xdg/kscreenlockerrc
k() { kwriteconfig6 --file /etc/xdg/kdeglobals "$@"; }
k --group KDE --key LookAndFeelPackage fr.foxcyan.os.desktop; k --group KDE --key widgetStyle Breeze
k --group General --key ColorScheme Foxcyan; k --group General --key AccentColor 0,229,255; k --group General --key BrowserApplication mysurf.desktop
k --group Icons --key Theme breeze-dark
# bords et boutons de fenêtre
moteur=$(find /usr/lib64/qt6/plugins -name 'org.kde.kwin.aurorae*.so' -printf '%f\n' | sort | tail -1)
[[ -n "$moteur" ]] || { dnf5 -y install aurorae; moteur=$(find /usr/lib64/qt6/plugins -name 'org.kde.kwin.aurorae*.so' -printf '%f\n' | sort | tail -1); }
echo "FOXCYAN bords : $moteur"; [[ -n "$moteur" ]]
sed -i "s/^library=.*/library=${moteur%.so}/" /usr/share/plasma/look-and-feel/fr.foxcyan.os.desktop/contents/defaults
kw() { kwriteconfig6 --file /etc/xdg/kwinrc --group org.kde.kdecoration2 "$@"; }
kw --key library "${moteur%.so}"; kw --key theme __aurorae__svg__Foxcyan; kw --key ButtonsOnLeft M; kw --key ButtonsOnRight IAX; kw --key BorderSizeAuto false; kw --key BorderSize Normal
# Verr. Num. allumé dès l'écran de connexion (0 : allumé)
kwriteconfig6 --file /etc/xdg/kcminputrc --group Keyboard --key NumLock 0
# barre des tâches : menu et applis au centre
gabarit=/usr/share/plasma/layout-templates/org.kde.plasma.desktop.defaultPanel/contents/layout.js
{ cat /usr/share/foxcyanos/barre.js; echo 'barre(new Panel);'; } > "$gabarit"
maj=/usr/share/plasma/shells/org.kde.plasma.desktop/contents/updates; rm -f "$maj/bazzite-pins.js"
cat /usr/share/foxcyanos/barre.js /usr/share/foxcyanos/barre-maj.js > "$maj/foxcyanos-04.js"
cat /usr/share/foxcyanos/barre.js /usr/share/foxcyanos/barre-05.js > "$maj/foxcyanos-05.js"; cp /usr/share/foxcyanos/barre-08.js "$maj/foxcyanos-08.js"; ls "$maj"
# le centre de notifications de FoxcyanOS prend la place de celui d'origine : deux à la fois afficheraient tout en double
rm /usr/lib64/qt6/plugins/plasma/applets/org.kde.plasma.notifications.so
ls /usr/lib64/qt6/qml/org/kde/plasma/workspace/components | sed "s/^/FOXCYAN composant : /"; for m in kwindowsystem notification plasma/workspace/components taskmanager notificationmanager pipewire layershell plasma/private/kicker; do test -d "/usr/lib64/qt6/qml/org/kde/$m"; done
for f in fr.foxcyan.barre fr.foxcyan.notifs fr.foxcyan.maj; do test -f "/usr/share/plasma/plasmoids/$f/contents/ui/main.qml"; done

# ---- ce qui parlerait d'autre chose au premier démarrage ----
rm -f /etc/skel/.config/autostart/{bazzite-portal,steam}.desktop /etc/xdg/autostart/bazzite-announcement.desktop /etc/profile.d/verify_motd.sh /usr/share/fish/vendor_conf.d/bazzite-verify-image.fish
mkdir -p /etc/skel/.config; touch /etc/skel/.config/no-show-user-motd
for f in /usr/share/applications/*{yafti,bazzite-documentation,bazzite-steam-bpm,bazzite-portal,bazzite_portal}*.desktop; do [[ -f "$f" ]] && kwriteconfig6 --file "$f" --group "Desktop Entry" --key NoDisplay true; done

# ---- tout en français par défaut ----
printf 'LANG=fr_FR.UTF-8\n' > /etc/locale.conf
locale -a | grep -qi '^fr_FR' || dnf5 -y install glibc-langpack-fr
grep -rIl -i 'preparing system' /usr/libexec /usr/bin /usr/lib/systemd /usr/share/ublue-os 2>/dev/null | while read -r f; do echo "FOXCYAN message : $f"; sed -i -E 's/[Pp]reparing [Ss]ystem( - Please wait, this may take a while)?/Préparation du système, encore quelques minutes/g' "$f"; done
grep -rIn 'plymouth .*--text\|plymouth display-message\|plymouth message' /usr/libexec /usr/bin /usr/lib/systemd 2>/dev/null | cut -c1-200 | sed 's/^/FOXCYAN plymouth : /' || true

grep -l '^Name.*Portal\|^Name.*Bazzite' /usr/share/applications/*.desktop | sed 's/^/FOXCYAN appli : /'
ls /usr/share/applications | grep -i 'lutris\|konsole\|bazaar'

# ---- services ----
# aucune mise à jour automatique : on cherche toutes les heures, on prévient, et c'est tout
for u in uupd.timer uupd.service rpm-ostreed-automatic.timer bootc-fetch-apply-updates.timer bootc-fetch-apply-updates.service flatpak-system-update.timer ublue-update.timer dnf5-automatic.timer brew-upgrade.timer brew-update.timer packagekit-offline-update.service; do
  [[ -e /usr/lib/systemd/system/$u || -e /etc/systemd/system/$u ]] && { echo "FOXCYAN automatique coupé : $u"; systemctl disable "$u" || true; systemctl mask "$u"; } || true
done
for u in flatpak-user-update.timer ublue-user-setup-update.timer; do [[ -e /usr/lib/systemd/user/$u ]] && systemctl --global mask "$u" || true; done
rm -f /etc/xdg/autostart/org.kde.discover.notifier.desktop
[[ -f /etc/rpm-ostreed.conf ]] && sed -i -E 's/^#?AutomaticUpdatePolicy=.*/AutomaticUpdatePolicy=none/' /etc/rpm-ostreed.conf
systemctl list-unit-files '*updat*' '*upgrad*' '*uupd*' --no-pager | sed 's/^/FOXCYAN maj : /'; grep -rln 'uupd\|bootc upgrade\|rpm-ostree upgrade' /usr/lib/systemd /etc/systemd 2>/dev/null | sed 's/^/FOXCYAN maj encore : /' || true
command -v skopeo || dnf5 -y install skopeo; command -v bootc rpm-ostree notify-send
bash /ctx/fabrique/paquets.sh | tee /usr/share/foxcyanos/paquets.json; jq -e . /usr/share/foxcyanos/paquets.json; jq -e --arg v "$VERSION" 'map(select(.version == $v)) | length == 1' /usr/share/foxcyanos/nouveautes.json
chmod 0644 /usr/share/foxcyanos/{paquets,nouveautes}.json
# ---- MyDrop et les outils d'écran ----
chmod 0755 /usr/bin/mydrop /usr/bin/foxcyanos-outil
python3 -c 'from PyQt6 import QtQml, QtQuick, QtDBus' 2>/dev/null || dnf5 -y install python3-pyqt6
rpm -q tesseract tesseract-langpack-fra tesseract-langpack-eng || dnf5 -y install tesseract tesseract-langpack-fra tesseract-langpack-eng
command -v spectacle || dnf5 -y install spectacle
python3 -c 'from PyQt6 import QtQml, QtQuick, QtDBus'; tesseract --list-langs | grep -qx fra; command -v spectacle wl-copy ffmpeg tesseract
for x in pipette texte; do desktop-file-validate "/usr/share/applications/fr.foxcyan.$x.desktop"; ln -sf "../applications/fr.foxcyan.$x.desktop" "/usr/share/kglobalaccel/fr.foxcyan.$x.desktop"; done; desktop-file-validate /usr/share/applications/fr.foxcyan.mydrop.desktop
for f in /usr/libexec/foxcyanos/{geste,mydrop} /usr/share/foxcyanos/mydrop/moteur.py; do python3 -c "compile(open('$f').read(), '$f', 'exec')"; done
MYDROP_MOTEUR=/usr/lib/foxcyanos/mydrop/filee-cli PG=/usr/share/foxcyanos/mydrop HOME=/tmp python3 /ctx/fabrique/mydrop-essai.py
systemctl enable foxcyanos-geste.service; systemctl --global enable foxcyanos-mydrop.service
# ---- MyRemote : accès à distance, fermé tant que la personne ne l'active pas ----
paq=(); for x in "webrtcbin gstreamer1-plugins-bad-free" "nicesrc libnice-gstreamer1" "vp8enc gstreamer1-plugins-good" "opusenc gstreamer1-plugins-base" "pipewiresrc pipewire-gstreamer" "pulsesrc gstreamer1-plugins-good" "videoconvertscale gstreamer1-plugins-base"; do gst-inspect-1.0 "${x% *}" >/dev/null 2>&1 || paq+=("${x#* }"); done
command -v gst-inspect-1.0 >/dev/null || paq+=(gstreamer1 gstreamer1-plugins-base gstreamer1-plugins-good gstreamer1-plugins-bad-free libnice-gstreamer1 pipewire-gstreamer); command -v wl-copy >/dev/null || paq+=(wl-clipboard); command -v pactl >/dev/null || paq+=(pulseaudio-utils)
[[ ${#paq[@]} -eq 0 ]] || dnf5 -y install $(printf '%s\n' "${paq[@]}" | sort -u)
for x in capssetter webrtcbin nicesrc vp8enc rtpvp8pay opusenc rtpopuspay pipewiresrc pulsesrc videoconvertscale input-selector dtlsenc sctpenc; do gst-inspect-1.0 $x >/dev/null || { echo "MyRemote : il manque $x"; exit 1; }; done
python3 -c 'import gi; [gi.require_version(x, "1.0") for x in ("Gst", "GstWebRTC", "GstSdp")]; from gi.repository import Gst, GstWebRTC, GstSdp'
for f in /usr/libexec/foxcyanos/remote /usr/bin/foxcyanos-remote /usr/share/foxcyanos/remote/commun.py; do python3 -c "compile(open('$f').read(), '$f', 'exec')"; done
desktop-file-validate /usr/share/applications/fr.foxcyan.{remote,parametres,Arcade,os.maj,os.demarrage}.desktop
for x in myapps arcade; do kwriteconfig6 --file /etc/xdg/mimeapps.list --group "Default Applications" --key "x-scheme-handler/$x" fr.foxcyan.Arcade.desktop; done
systemctl --global enable foxcyanos-remote.service
systemctl enable foxcyanos-maj.timer
systemctl enable foxcyanos-materiel.service foxcyanos-clavier.service foxcyanos-fuseau.service foxcyanos-menu.service foxcyanos-menu.path foxcyanos-demarre.service
command -v mokutil grub2-editenv grub2-script-check konsole; 
# la clé proposée à la carte mère doit être celle qui signe vraiment ce noyau
curl -fsSL --retry 5 --retry-all-errors https://github.com/ublue-os/akmods/raw/main/certs/public_key.der -o /usr/share/foxcyanos/secureboot.der; chmod 0644 /usr/share/foxcyanos/secureboot.der
command -v sbverify >/dev/null || dnf5 -y install sbsigntools
openssl x509 -inform der -in /usr/share/foxcyanos/secureboot.der -out /tmp/cle.pem; openssl x509 -in /tmp/cle.pem -noout -subject -enddate
for v in /usr/lib/modules/*/vmlinuz; do sbverify --list "$v" | sed 's/^/FOXCYAN signature : /'; sbverify --cert /tmp/cle.pem "$v"; done
systemctl cat ostree-finalize-staged.service | sed 's/^/FOXCYAN fin : /'
# l'appli Mises à jour
verif() { python3 -c 'import cairo, gi; gi.require_version("Gtk", "4.0"); gi.require_foreign("cairo"); from gi.repository import Gtk'; }
verif || { dnf5 -y install gtk4 python3-gobject python3-cairo; verif; }
python3 -m py_compile /usr/libexec/foxcyanos/maj-fenetre /usr/libexec/foxcyanos/maj /usr/libexec/foxcyanos/demarrage-fenetre /usr/libexec/foxcyanos/demarrage /usr/libexec/foxcyanos/montre-dossier; rm -rf /usr/bin/__pycache__ /usr/libexec/foxcyanos/__pycache__
bootc upgrade --help | head -40; bootc status --help | head -30

# ---- écran de démarrage, à mettre dans l'image de démarrage du noyau ----
t=/usr/share/plymouth/themes/foxcyan
for f in /usr/share/plymouth/themes/spinner/*.png; do [[ -e "$t/$(basename "$f")" || "$(basename "$f")" == @(throbber|animation|watermark)* ]] || cp "$f" "$t/"; done
plymouth-set-default-theme foxcyan
noyau=$(find /usr/lib/modules -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort -V | tail -1)
mkdir -p "$(realpath -m /root)" # absent des images système, dracut en a besoin
DRACUT_NO_XATTR=1 dracut --no-hostonly --kver "$noyau" --reproducible --add "ostree fido2" -f "/usr/lib/modules/$noyau/initramfs.img"
chmod 0600 "/usr/lib/modules/$noyau/initramfs.img"
lsinitrd "/usr/lib/modules/$noyau/initramfs.img" > /tmp/initrd.txt; grep -q 'plymouth/themes/foxcyan' /tmp/initrd.txt; grep -q 'ostree-prepare-root' /tmp/initrd.txt

# ---- contrôles ----
test -f /usr/share/plasma/plasmoids/fr.foxcyan.demarrer/metadata.json; test -d /usr/lib64/qt6/qml/org/kde/plasma/private/kicker; test -d /usr/lib64/qt6/qml/org/kde/plasma/private/sessions
grep -q '^NAME="FoxcyanOS"' /usr/lib/os-release; rpm -q steam lutris; command -v gamescope; ! rpm -q firefox; test -f /usr/share/applications/steam.desktop
rmdir "$(realpath -m /root)" || true
rm -rf /var/lib/dnf /var/lib/rpm-state /tmp/* || true
