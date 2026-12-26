#!/bin/bash
# Dans l'image FoxcyanOS : ouvre un vrai bureau Plasma sans écran, avec les fichiers de ce dépôt, et le photographie.
export V=/code/vues; cp -r /code/systeme/usr/share/{plasma,foxcyanos} /usr/share/
G=/usr/share/plasma/layout-templates/org.kde.plasma.desktop.defaultPanel/contents/layout.js; { cat /usr/share/foxcyanos/barre.js; echo 'barre(new Panel);'; } > $G
M=/usr/share/plasma/shells/org.kde.plasma.desktop/contents/updates; cat /usr/share/foxcyanos/barre.js /usr/share/foxcyanos/barre-05.js > $M/foxcyanos-05.js
rm -f /usr/lib64/qt6/plugins/plasma/applets/org.kde.plasma.notifications.so
useradd -m foxy 2>/dev/null; mkdir -p /run/user/1000 /tmp/.X11-unix; chmod 1777 /tmp/.X11-unix; chown foxy /run/user/1000 $V; chmod 700 /run/user/1000; usermod -aG video,render foxy; chmod 666 /dev/dri/* 2>/dev/null; ls -la /dev/dri
cat > /tmp/dedans.sh <<'X'
cd ~; export XDG_CURRENT_DESKTOP=KDE KDE_FULL_SESSION=true KDE_SESSION_VERSION=6 LANG=fr_FR.UTF-8 QT_QPA_PLATFORM=wayland
kwriteconfig6 --file kdeglobals --group KDE --key LookAndFeelPackage fr.foxcyan.os.desktop
kbuildsycoca6 >/dev/null 2>&1
dbus-update-activation-environment --all 2>/dev/null
date; timeout 40 plasma-apply-lookandfeel -a fr.foxcyan.os.desktop 2>&1 | tail -3
kactivitymanagerd >/dev/null 2>&1 & 
date
plasmashell > $V/plasma.txt 2>&1 &
photo() { date +%T; spectacle -b -n -f -o "$V/$1.png" >/dev/null 2>&1; for k in 1 2 3 4 5 6 7 8; do [ -s "$V/$1.png" ] && break; sleep 0.5; done; }
script() { busctl --address="$DBUS_SESSION_BUS_ADDRESS" call org.kde.plasmashell /PlasmaShell org.kde.PlasmaShell evaluateScript s "$1" 2>&1 | head -c 1500; echo; }
sleep 22; pgrep -a 'kwin|plasmashell'; photo a1-bureau; pgrep -a 'kwin|plasmashell'; [ -s $V/a1-bureau.png ] || { kill $(jobs -p); exit 1; }
script 'print("theme " + theme + "\n"); for (const p of panels()) print(p.height + " " + p.widgets().map(w => w.type).join(" ") + "\n")'
konsole >/dev/null 2>&1 & dolphin >/dev/null 2>&1 & sleep 9; konsole >/dev/null 2>&1 & sleep 6; photo a2-fenetres
notify-send -a "MyMail" -i mail-unread "Nouveau message" "Ta réservation est confirmée pour samedi." &
sleep 0.25; photo b1-arrivee; sleep 1
notify-send -a "FoxcyanOS" -i system-software-update -A maj="Redémarrer" -A tard="Plus tard" "Mise à jour prête" "FoxcyanOS 0.5 s’installera au prochain démarrage." &
notify-send -a "MyMusic" -u critical -i dialog-warning "Batterie faible" "Il reste 8 % : branche ton ordinateur." &
sleep 1.6; photo b2-trois; sleep 8; photo b3-apres
busctl --address="$DBUS_SESSION_BUS_ADDRESS" call org.freedesktop.Notifications /org/freedesktop/Notifications org.freedesktop.Notifications GetServerInformation
script 'for (const p of panels()) for (const w of p.widgets()) if (w.type === "fr.foxcyan.notifs") w.globalShortcut = "Meta+N";'
kwriteconfig6 --file kwinrc --group x --key y z
busctl --address="$DBUS_SESSION_BUS_ADDRESS" call org.kde.kglobalaccel /component/plasmashell org.kde.kglobalaccel.Component invokeShortcut s "$(busctl --address="$DBUS_SESSION_BUS_ADDRESS" call org.kde.kglobalaccel /component/plasmashell org.kde.kglobalaccel.Component shortcutNames | grep -o 'activate widget [0-9]*' | tail -1)" 2>&1; busctl --address="$DBUS_SESSION_BUS_ADDRESS" call org.kde.kglobalaccel /component/plasmashell org.kde.kglobalaccel.Component shortcutNames | tr '"' '\n' | grep -i widget
sleep 0.12; photo c1-ouvre; sleep 2; photo c2-centre
kill $(jobs -p) 2>/dev/null; kill $PPID
X
chmod 755 /tmp/dedans.sh
which gdb coredumpctl
essai() { # nom, réglages
    [ -s $V/a2-fenetres.png ] && return; echo "=== $1"; n=$1; shift
    runuser -u foxy -- env HOME=/home/foxy USER=foxy V=$V XDG_RUNTIME_DIR=/run/user/1000 KWIN_SCREENSHOT_NO_PERMISSION_CHECKS=1 KWIN_WAYLAND_NO_PERMISSION_CHECKS=1 LANG=fr_FR.UTF-8 "$@" timeout 300 dbus-run-session -- kwin_wayland --virtual --width 1600 --height 900 --no-lockscreen "bash /tmp/dedans.sh" 2>&1 | grep -v 'dbus-daemon' | tail -60
    mv $V/plasma.txt $V/plasma-$n.txt; rm -rf /run/user/1000/*
}
sed -i 's/kwin_wayland --virtual/gdb -batch -ex "handle SIGPIPE nostop noprint" -ex run -ex bt --args kwin_wayland --virtual/' /dev/null
G=1; essai() { :; }
runuser -u foxy -- env HOME=/home/foxy USER=foxy V=$V XDG_RUNTIME_DIR=/run/user/1000 KWIN_SCREENSHOT_NO_PERMISSION_CHECKS=1 KWIN_WAYLAND_NO_PERMISSION_CHECKS=1 LANG=fr_FR.UTF-8 timeout 400 dbus-run-session -- gdb -batch -ex "set debuginfod enabled off" -ex "handle SIGPIPE nostop noprint" -ex run -ex bt --args kwin_wayland --virtual --width 1600 --height 900 --no-lockscreen "bash /tmp/dedans.sh" 2>&1 | grep -v "dbus-daemon\|New Thread\|Thread.*exited" | tail -90
