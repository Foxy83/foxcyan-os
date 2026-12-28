#!/bin/bash
# Passe d'une ancienne version à la nouvelle avec un vrai compte, et regarde ce que devient le bureau.
chmod 666 /dev/ttyS0; . /usr/share/foxcyanos/edition
U() { runuser -u foxy -- env HOME=/var/home/foxy XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus WAYLAND_DISPLAY=wayland-0 XDG_CURRENT_DESKTOP=KDE LANG=fr_FR.UTF-8 "$@"; }
D() { echo "== $*" >/dev/ttyS0; "$@" 2>&1 | cut -c1-240 | tail -${N:-25} >/dev/ttyS0; }
P() { echo "ESSAI-PHOTO $1" >/dev/ttyS0; sleep 4; }
pret() { until pgrep -x plasmashell >/dev/null; do sleep 2; done; sleep ${1:-60}; }
etat() {
  U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false
  D U busctl --user call org.kde.plasmashell /PlasmaShell org.kde.PlasmaShell evaluateScript s 'print("theme " + theme + " panneaux " + panels().length + " "); for (const p of panels()) print(p.location + " " + p.height + " " + p.widgets().map(w => w.type).join(" ") + " ")'
  D U xdg-mime query default inode/directory; D U kreadconfig6 --file kdeglobals --group KDE --key LookAndFeelPackage; D U kreadconfig6 --file kwinrc --group org.kde.kdecoration2 --key library
  D ls -la --time-style=full-iso /var/home/foxy/.cache /usr/share/applications/fr.foxcyan.fichiers.desktop; D cat /var/home/foxy/.config/kdedefaults/package /var/home/foxy/.config/kdedefaults/kwinrc /var/home/foxy/.config/plasmashellrc
  N=60 D sh -c "grep -v '^\$' /var/home/foxy/.config/plasma-org.kde.plasma.desktop-appletsrc"
  N=60 D sh -c "journalctl -b _UID=1000 --no-pager -o cat | grep -iE 'plasmashell|qml|panel|applet|sycoca|error|foxcyan' | sort | uniq -c | sort -rn | head -60"
}
M() { D sh -c "sed 's/\"points\": \[[^]]*\]//g' /run/foxcyanos/maj.json"; }
F() { U systemd-run --user --quiet --collect "$@"; }; G() { echo "ESSAI-GESTE $1" > /dev/ttyS0; sleep 2; }
fin() { pkill -u foxy -f mysurf-bin; sleep 5; sync; systemctl reboot; }
case "$VERSION" in
0.6*) if [ ! -e /var/passe ]; then pret 80; echo "ESSAI-AVANT $VERSION" >/dev/ttyS0; P 1-avant; F mysurf; sleep 30; P 2-avant-surf; D U grep -h ^version /var/home/foxy/.local/opt/mysurf/distribution/distribution.ini; D bootc switch CIBLE; touch /var/passe; fin
  else pret 60; echo "ESSAI-RETOUR $VERSION" >/dev/ttyS0
    if [ ! -e /var/home/foxy/temoin.txt ] && [ ! -e /var/passe2 ]; then # la nouvelle version ne s'est jamais ouverte : pourquoi ?
      touch /var/passe2; N=60 D journalctl -b -1 --no-pager -o short-precise -u ostree-finalize-staged -u bootc-status-updated -u ostree-finalize-staged-hold -u rpm-ostreed; N=40 D sh -c "journalctl -b -1 --no-pager -o short-precise | grep -iE 'ostree|bootc|foxcyanos-maj|staged' | tail -40"; D df -h /boot /boot/efi /sysroot; D ostree admin status; D ls -la /boot/ostree /boot/loader/entries /run/ostree; D bootc switch CIBLE; D ls -la /run/ostree; D ostree admin status; D ostree admin finalize-staged; D systemctl status ostree-finalize-staged --no-pager; fin; sleep 60
    fi
    P 9-revenu; D ls /var/home/foxy/temoin.txt; F mysurf; sleep 25; P 9b-surf; echo ESSAI-FINI >/dev/ttyS0; fi ;;
*) pret 75; echo "ESSAI-APRES $VERSION" >/dev/ttyS0; P 3-apres; U touch /var/home/foxy/temoin.txt; D readlink /etc/localtime; D systemctl --failed --no-pager; D U systemctl --user --failed --no-pager
  D openrgb --version; D U systemctl --user status foxcyanos-openrgb --no-pager; D pgrep -a "openrgb|mysurf-outils"; D sh -c "ss -ltn | grep 6742"; D sh -c "journalctl -b _UID=1000 --no-pager -o cat | grep -i openrgb | tail -5"; D ls -la /usr/bin/arcade /usr/bin/mybuild
  F kde-open /usr/share/wallpapers; sleep 25; P 4-dossier; D U grep -h ^version /var/home/foxy/.local/opt/mysurf/distribution/distribution.ini
  F foxcyanos-maj; sleep 14; P 5-maj; F systemsettings kcm_keyboard; sleep 6; P 5b-clavier; F systemsettings; sleep 5; P 5c-param; G k,alt+f4; G k,alt+f4
  F arcade; sleep 18; P 5d-arcade; G k,alt+f4; U busctl --user call org.kde.krunner /App org.kde.krunner.App query s "mise à jour" >/dev/null; sleep 5; P 5e-recherche; G k,esc
  D U pkexec /usr/libexec/foxcyanos/maj retour; sleep 20; M; F foxcyanos-maj; sleep 14; P 6-retour; N=60 D sh -c "journalctl -b _UID=1000 --no-pager -o cat | grep -iE 'qml|error|foxcyan' | sort | uniq -c | sort -rn | head -30"; fin ;;
esac
