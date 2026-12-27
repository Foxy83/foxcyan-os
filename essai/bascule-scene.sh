#!/bin/bash
# Passe d'une ancienne version à la nouvelle avec un vrai compte, et regarde ce que devient le bureau.
exec 3>/dev/ttyS0; chmod 666 /dev/ttyS0; . /usr/share/foxcyanos/edition
U() { runuser -u foxy -- env HOME=/var/home/foxy XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus WAYLAND_DISPLAY=wayland-0 XDG_CURRENT_DESKTOP=KDE LANG=fr_FR.UTF-8 "$@"; }
D() { echo "== $*" >&3; "$@" 2>&1 | cut -c1-240 | tail -${N:-25} >&3; }
P() { echo "ESSAI-PHOTO $1" >&3; sleep 4; }
pret() { until pgrep -x plasmashell >/dev/null; do sleep 2; done; sleep ${1:-60}; }
etat() {
  U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false
  D U busctl --user call org.kde.plasmashell /PlasmaShell org.kde.PlasmaShell evaluateScript s 'print("theme " + theme + " panneaux " + panels().length + " "); for (const p of panels()) print(p.location + " " + p.height + " " + p.widgets().map(w => w.type).join(" ") + " ")'
  D U xdg-mime query default inode/directory; D U kreadconfig6 --file kdeglobals --group KDE --key LookAndFeelPackage; D U kreadconfig6 --file kwinrc --group org.kde.kdecoration2 --key library
  D ls -la --time-style=full-iso /var/home/foxy/.cache /usr/share/applications/fr.foxcyan.fichiers.desktop; D cat /var/home/foxy/.config/kdedefaults/package /var/home/foxy/.config/kdedefaults/kwinrc /var/home/foxy/.config/plasmashellrc
  N=60 D sh -c "grep -v '^\$' /var/home/foxy/.config/plasma-org.kde.plasma.desktop-appletsrc"
  N=60 D sh -c "journalctl -b _UID=1000 --no-pager -o cat | grep -iE 'plasmashell|qml|panel|applet|sycoca|error|foxcyan' | sort | uniq -c | sort -rn | head -60"
}
case "$VERSION" in
0.3*|0.4*|0.5*) pret 90; echo "ESSAI-AVANT $VERSION" >&3; P 1-avant; etat; U systemd-run --user --collect mysurf; sleep 25; P 2-avant-surf
  D bootc switch CIBLE; sync; sleep 3; systemctl reboot ;;
*) if [ ! -e /var/passe ]; then touch /var/passe; pret 75; echo "ESSAI-APRES $VERSION" >&3; P 3-apres; etat; U systemd-run --user --collect kde-open /usr/share/wallpapers; sleep 25; P 4-dossier; U busctl --user call org.kde.krunner /App org.kde.krunner.App query s param >/dev/null; sleep 4; P 5-param
    rm -rf /var/home/foxy/.cache/{ksycoca6*,plasma*,kwin,qmlcache,icon-cache.kcache}; sync; systemctl reboot
  else pret 60; P 6-sans-cache; etat; U systemd-run --user --collect kde-open /usr/share/wallpapers; sleep 25; P 7-dossier; echo ESSAI-FINI >&3; fi ;;
esac
