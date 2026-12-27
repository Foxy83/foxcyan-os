#!/bin/bash
# Joue une petite scène sur le bureau et demande des photos par la console série.
U() { runuser -u foxy -- env HOME=/var/home/foxy XDG_RUNTIME_DIR=/run/user/1000 DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/1000/bus WAYLAND_DISPLAY=wayland-0 XDG_CURRENT_DESKTOP=KDE LANG=fr_FR.UTF-8 "$@"; }
F() { U systemd-run --user --quiet --collect "$@" > /dev/ttyS0 2>&1; }
P() { echo "ESSAI-PHOTO $1" > /dev/ttyS0; sleep 3; }
G() { echo "ESSAI-GESTE $1" > /dev/ttyS0; sleep "${2:-1.5}"; }
until pgrep -x plasmashell >/dev/null; do sleep 2; done; sleep 40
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
grep -rn "Meta+E" /etc/xdg/kglobalshortcutsrc /usr/share/kglobalaccel /home/foxy/.config/kglobalshortcutsrc /usr/share/kde-settings/kde-profile/default/xdg/kglobalshortcutsrc /usr/share/applications 2>&1 | cut -c1-200 | tr '\n' '~' > /dev/ttyS0; ls -la /usr/share/kglobalaccel > /dev/ttyS0; U busctl --user tree org.kde.kglobalaccel --list | grep -i "foxcyan\|konsole" > /dev/ttyS0; U busctl --user call org.kde.kglobalaccel /component/fr_foxcyan_fichiers_desktop org.kde.kglobalaccel.Component allShortcutInfos > /dev/ttyS0 2>&1; U busctl --user call org.kde.kglobalaccel /component/fr_foxcyan_fichiers_desktop org.kde.kglobalaccel.Component invokeShortcut s _launch > /dev/ttyS0 2>&1; sleep 5; P 15-raccourci; journalctl -b _UID=1000 --no-pager -o short | grep -i "kglobal\|kwin_way" | tail -12 | cut -c1-230 > /dev/ttyS0
echo "=== JOURNAL" > /dev/ttyS0; journalctl -b _UID=1000 --no-pager -o cat | grep "FXN" | head -30 > /dev/ttyS0; journalctl -b _UID=1000 --no-pager -o short | grep -i "notif\|run-" | tail -40 | cut -c1-250 > /dev/ttyS0; journalctl -b _UID=1000 --no-pager -o cat | grep -i "fr.foxcyan\|\.qml\|plasmashell.*rror" | sort | uniq -c | head -70 > /dev/ttyS0; coredumpctl list --no-pager 2>&1 | tail -5 > /dev/ttyS0
echo "ESSAI-FINI" > /dev/ttyS0
