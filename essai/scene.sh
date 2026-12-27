#!/bin/bash
# Joue une petite scène sur le bureau et demande des photos par la console série.
U() { runuser -u foxy -- env HOME=/var/home/foxy XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus WAYLAND_DISPLAY=wayland-0 XDG_CURRENT_DESKTOP=KDE LANG=fr_FR.UTF-8 "$@"; }
F() { U systemd-run --user --quiet --collect "$@" > /dev/ttyS0 2>&1; }
P() { echo "ESSAI-PHOTO $1" > /dev/ttyS0; sleep 3; }
G() { echo "ESSAI-GESTE $1" > /dev/ttyS0; sleep "${2:-1.5}"; }
R() {
# MyRemote : la fenêtre, puis une vraie connexion jouée sur le PC lui-même
chmod 666 /dev/ttyS0; U systemctl --user is-active foxcyanos-remote.service > /dev/ttyS0 2>&1; F foxcyanos-remote; sleep 7; P 19-remote-appli; G k,alt+f4
mkdir -p /run/systemd/user/foxcyanos-remote.service.d; printf '[Service]\nEnvironment=FOXREMOTE_SITE=http://127.0.0.1:8377 GST_DEBUG=pipewiresrc:4,videoconvert*:3,vp8enc:3 GST_DEBUG_NO_COLOR=1\n' > /run/systemd/user/foxcyanos-remote.service.d/essai.conf
U python3 -c 'import sys; sys.path.insert(0, "/usr/share/foxcyanos/remote"); import commun as C
with C.regle() as d: d.update(cle="a" * 64, actif=True, pin=C.derive("428193"))' > /dev/ttyS0 2>&1
U systemctl --user daemon-reload; F sh -c '/usr/libexec/essai-remote 428193 /dev/ttyS0 > /dev/ttyS0 2>&1'; sleep 2; U systemctl --user restart foxcyanos-remote.service; sleep 55
journalctl -b _SYSTEMD_USER_UNIT=foxcyanos-remote.service --no-pager -o cat | grep -v MESA | head -90 | cut -c1-420 > /dev/ttyS0; journalctl -b _UID=1000 --no-pager -o cat | grep -i "portal" | tail -12 | cut -c1-250 > /dev/ttyS0
}
until pgrep -x plasmashell >/dev/null; do sleep 2; done; sleep 40
if [[ "${1:-}" == remote ]]; then U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false; G k,esc; R; journalctl -b --no-pager -o short _COMM=kwin_wayland | tail -15 | cut -c1-250 > /dev/ttyS0; echo "ESSAI-FINI" > /dev/ttyS0; exit; fi
systemctl start foxcyanos-maj.service; systemctl status foxcyanos-maj.service --no-pager -n 6 > /dev/ttyS0 2>&1; sleep 34; P 00-annonce; sleep 9; G c,1539,876 2; P 00-centre; G k,esc
U busctl --user call org.kde.plasmashell /PlasmaShell org.kde.PlasmaShell evaluateScript s 'print("theme " + theme + " "); for (const p of panels()) print(p.height + " " + p.widgets().map(w => w.type).join(" ") + " ")' > /dev/ttyS0 2>&1
U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false
G c,800,300; G k,esc; P 01-bureau
F konsole; sleep 6; F mysurf --appli fichiers; sleep 6; F konsole; sleep 7; G m,800,300 3; P 02-fenetres
G m,790,876 0.4; P 03-vague; G m,872,876 1.5; P 04-apercu; G m,800,300
G d,740,876; P 05-menu; G k,esc
G c,662,876 2; P 06-demarrer; G k,esc
U busctl --user call org.freedesktop.Notifications /org/freedesktop/Notifications org.freedesktop.Notifications GetServerInformation > /dev/ttyS0 2>&1; F notify-send -a MyMail -i mail-unread "Nouveau message" "Ta réservation est confirmée pour samedi."; sleep 0.3; P 07-arrivee
U busctl --user call org.freedesktop.Notifications /org/freedesktop/Notifications org.freedesktop.Notifications Notify susssasa\{sv\}i "MyDoc" 0 "document-edit" "Par le bus" "Essai direct" 0 0 8000 > /dev/ttyS0 2>&1; busctl --user -M foxy@ status org.freedesktop.Notifications 2>&1 | grep -i "comm\|exe" > /dev/ttyS0; U notify-send -p "En direct" "sans service" > /dev/ttyS0 2>&1
F notify-send -a FoxcyanOS -i system-software-update -A "maj=Redémarrer" -A "tard=Plus tard" "Mise à jour prête" "FoxcyanOS 0.5 s’installera au prochain démarrage."
F notify-send -a MyMusic -u critical -i dialog-warning "Batterie faible" "Il reste 8 % : branche ton ordinateur."; sleep 1; P 08-trois
sleep 9; P 09-apres
G c,1556,876 2; P 10-centre; G c,1535,273 2; P 11-silence
G k,esc; F foxcyanos-maj; sleep 9; P 12-maj; G k,alt+f4; G c,1400,120; G k,meta_l+e; sleep 8; P 13-win-e; U gdbus call --session --dest org.freedesktop.FileManager1 --object-path /org/freedesktop/FileManager1 --method org.freedesktop.FileManager1.ShowItems "['file:///usr/share/foxcyanos/edition']" "" > /dev/ttyS0 2>&1; sleep 5; P 14-montre; cat /run/foxcyanos/maj.json > /dev/ttyS0; systemctl list-timers --all --no-pager > /dev/ttyS0; systemctl --failed --no-pager > /dev/ttyS0
R
sleep 1; F pkexec /usr/libexec/foxcyanos/maj installe; sleep 6; F foxcyanos-maj; sleep 7; P 15-avance; G c,1280,876 2; P 16-icone; G k,esc
for k in $(seq 60); do sleep 5; grep -q '"avance": null' /run/foxcyanos/maj.json && break; done; sleep 4; P 17-prete; sed 's/"points": \[[^]]*\]//g' /run/foxcyanos/maj.json > /dev/ttyS0; echo > /dev/ttyS0
U pkexec /usr/libexec/foxcyanos/maj gele 7 2>&1 | cut -c1-200 > /dev/ttyS0; sleep 3; P 18-gel
echo "=== JOURNAL" > /dev/ttyS0; journalctl -b _UID=1000 --no-pager -o cat | grep "foxcyan.*qml" | sort -u | head -30 > /dev/ttyS0; journalctl -b _UID=1000 --no-pager -o short | grep -i "notif\|run-" | tail -40 | cut -c1-250 > /dev/ttyS0; journalctl -b _UID=1000 --no-pager -o cat | grep -i "fr.foxcyan\|\.qml\|plasmashell.*rror" | sort | uniq -c | head -70 > /dev/ttyS0; coredumpctl list --no-pager 2>&1 | tail -5 > /dev/ttyS0
echo "ESSAI-FINI" > /dev/ttyS0
