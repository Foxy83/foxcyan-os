#!/bin/bash
S() { "$@" > /dev/ttyS0 2>&1; }
U() { runuser -u foxy -- env HOME=/var/home/foxy XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus WAYLAND_DISPLAY=wayland-0 XDG_CURRENT_DESKTOP=KDE LANG=fr_FR.UTF-8 "$@"; }
until pgrep -x plasmashell >/dev/null; do sleep 2; done; sleep 40; chmod 666 /dev/ttyS0
U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false
S sh -c 'ls -la /sys/class/leds; ls /dev/hidraw*; rpm -q cups flatpak firewalld kscreen NetworkManager-openvpn openssl bluez'
P() { echo "ESSAI-PHOTO $1" > /dev/ttyS0; sleep 3; }; G() { echo "ESSAI-GESTE $1" > /dev/ttyS0; sleep 2; }; F() { U systemd-run --user --quiet --collect "$@" > /dev/ttyS0 2>&1; }
G k,esc; P a0-bureau
S sh -c 'echo "== lumieres"; openrgb --version | head -3; pgrep -a openrgb; ss -ltn | grep 6742; echo "== heure"; readlink /etc/localtime; echo "== rate"; systemctl --failed --no-legend; cat /usr/lib/os-release | head -4; ls -la /usr/bin/myapps /usr/bin/arcade /usr/bin/systemsettings'
S U systemctl --user --failed --no-legend
F foxcyanos-maj; sleep 22; P a1-maj
F systemsettings kcm_keyboard; sleep 5; P a2-clavier
F systemsettings kcm_app-permissions.desktop; sleep 4; P a3-droits
F systemsettings kcm_tablet; sleep 8; P a4-tablette; G k,alt+f4
F foxcyanos-demarrage; sleep 5; P a5-depannage; G k,alt+f4
F myapps; sleep 14; P a6-myapps; G k,alt+f4
F arcade; sleep 14; P a7-arcade; G k,alt+f4
U busctl --user call org.kde.krunner /App org.kde.krunner.App query s "mise à jour" >/dev/null 2>&1; sleep 4; P a8-recherche; G k,esc
S U sh -c 'timedatectl set-timezone Europe/Brussels && echo FUSEAU-BON; timedatectl set-timezone Europe/Paris; hostnamectl set-hostname essai-pc && echo NOM-BON; hostname; grep -h ^version ~/.local/opt/mysurf/distribution/distribution.ini'
pkill -u foxy -f mysurf-bin; sleep 4; touch /tmp/reg-go
U systemd-run --user --quiet --collect mysurf --appli parametres > /dev/ttyS0 2>&1
for i in $(seq 330); do [ -e /tmp/reg-fin ] && break; sleep 5; done
S sh -c 'for f in kwinrc kdeglobals kxkbrc kcminputrc powerdevilrc plasmanotifyrc kscreenlockerrc; do echo "== $f"; cat /var/home/foxy/.config/$f; done | cut -c1-200'
S sh -c 'journalctl -b _UID=1000 --no-pager -o cat | grep -i "powerdevil\|kwin.*error" | tail -15 | cut -c1-200'
echo "ESSAI-FINI" > /dev/ttyS0
