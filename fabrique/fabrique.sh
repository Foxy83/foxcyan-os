#!/usr/bin/env bash
# Transforme l'image de base en FoxcyanOS. Lancé par le Containerfile.
set -euxo pipefail
: "${EDITION:?}" "${REGISTRE:?}" "${VERSION:?}"

cp -a /ctx/systeme/. /
chmod 0755 /usr/bin/mysurf /usr/bin/foxcyanos-maj /usr/libexec/foxcyanos/*
chmod 0755 /usr/share/polkit-1 /usr/share/polkit-1/actions; chmod 0644 /usr/share/polkit-1/actions/fr.foxcyan.os.maj.policy /usr/share/polkit-1/rules.d/60-foxcyanos-maj.rules

# ---- MySurf, seul navigateur du système. L'archive est vérifiée avant d'être posée. ----
curl -fsSL --retry 5 --retry-all-errors https://surf.foxcyan.fr/maj.json -o /tmp/maj.json
url=$(jq -er .lin.url /tmp/maj.json); [[ "$url" == https://surf.foxcyan.fr/* ]]
curl -fsSL --retry 5 --retry-all-errors "$url" -o /tmp/mysurf.tar.xz
echo "$(jq -er .lin.sha256 /tmp/maj.json)  /tmp/mysurf.tar.xz" | sha256sum -c -
tar -xJf /tmp/mysurf.tar.xz -C /usr/share/foxcyanos --no-same-owner
test -x /usr/share/foxcyanos/mysurf/mysurf-bin && test -f /usr/share/foxcyanos/mysurf/installer.sh
for t in 16 32 48 64 128 256; do install -Dm644 "/usr/share/foxcyanos/mysurf/icones/$t.png" "/usr/share/icons/hicolor/${t}x${t}/apps/mysurf.png"; done
if rpm -q firefox; then dnf5 -y remove firefox firefox-langpacks; fi
rm -f /usr/share/applications/{org.mozilla.firefox,firefox}.desktop
for x in x-scheme-handler/http x-scheme-handler/https text/html application/xhtml+xml; do
  kwriteconfig6 --file /etc/xdg/mimeapps.list --group "Default Applications" --key "$x" mysurf.desktop
done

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
# Verr. Num. allumé dès l'écran de connexion (0 : allumé)
kwriteconfig6 --file /etc/xdg/kcminputrc --group Keyboard --key NumLock 0
# barre des tâches : le renard, MySurf, Steam, les fichiers
gabarit=/usr/share/plasma/layout-templates/org.kde.plasma.desktop.defaultPanel/contents/layout.js
sed -i '/^const allPanels/,$d' "$gabarit"; cat /usr/share/foxcyanos/barre.js >> "$gabarit"
cp /usr/share/foxcyanos/barre.js /usr/share/plasma/shells/org.kde.plasma.desktop/contents/updates/bazzite-pins.js

# ---- ce qui parlerait d'autre chose au premier démarrage ----
rm -f /etc/skel/.config/autostart/{bazzite-portal,steam}.desktop /etc/xdg/autostart/bazzite-announcement.desktop /etc/profile.d/verify_motd.sh /usr/share/fish/vendor_conf.d/bazzite-verify-image.fish
mkdir -p /etc/skel/.config; touch /etc/skel/.config/no-show-user-motd
for f in /usr/share/applications/*{yafti,bazzite-documentation,bazzite-steam-bpm}*.desktop; do [[ -f "$f" ]] && kwriteconfig6 --file "$f" --group "Desktop Entry" --key NoDisplay true; done

# ---- services ----
systemctl enable foxcyanos-materiel.service foxcyanos-clavier.service
# l'appli Mises à jour (+ et −)
verif() { python3 -c 'import cairo, gi; gi.require_version("Gtk", "4.0"); gi.require_foreign("cairo"); from gi.repository import Gtk'; }
verif || { dnf5 -y install gtk4 python3-gobject python3-cairo; verif; }
python3 -m py_compile /usr/bin/foxcyanos-maj /usr/libexec/foxcyanos/maj; rm -rf /usr/bin/__pycache__ /usr/libexec/foxcyanos/__pycache__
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
grep -q '^NAME="FoxcyanOS"' /usr/lib/os-release; rpm -q steam lutris; command -v gamescope; ! rpm -q firefox; test -f /usr/share/applications/steam.desktop
rmdir "$(realpath -m /root)" || true
rm -rf /var/lib/dnf /var/lib/rpm-state /tmp/* || true
