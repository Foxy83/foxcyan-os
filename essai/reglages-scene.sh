#!/bin/bash
S() { "$@" > /dev/ttyS0 2>&1; }
U() { runuser -u foxy -- env HOME=/var/home/foxy XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus WAYLAND_DISPLAY=wayland-0 XDG_CURRENT_DESKTOP=KDE LANG=fr_FR.UTF-8 "$@"; }
until pgrep -x plasmashell >/dev/null; do sleep 2; done; sleep 40; chmod 666 /dev/ttyS0
U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false
S sh -c 'ls -la /sys/class/leds; ls /dev/hidraw*; rpm -q cups flatpak firewalld kscreen NetworkManager-openvpn openssl bluez'
echo "ESSAI-GESTE k,esc" > /dev/ttyS0; sleep 2
U systemd-run --user --quiet --collect mysurf --appli parametres > /dev/ttyS0 2>&1
for i in $(seq 260); do [ -e /tmp/reg-fin ] && break; sleep 5; done
S sh -c 'for f in kwinrc kdeglobals kxkbrc kcminputrc powerdevilrc plasmanotifyrc kscreenlockerrc; do echo "== $f"; cat /var/home/foxy/.config/$f; done | cut -c1-200'
S sh -c 'journalctl -b _UID=1000 --no-pager -o cat | grep -i "powerdevil\|kwin.*error" | tail -15 | cut -c1-200'
echo "ESSAI-FINI" > /dev/ttyS0
