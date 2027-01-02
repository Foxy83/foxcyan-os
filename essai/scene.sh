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
D() {
# MyDrop : une fenêtre d'où glisser des fichiers, une page web, puis les outils d'écran
E=/dev/ttyS0; chmod 666 $E; J=/var/home/foxy/Images/essai; U mkdir -p $J; U bash -c "cd $J; M=\$(command -v magick || command -v convert); \$M -size 900x600 gradient:cyan-navy 'photo été.jpg'; \$M -size 900x600 gradient:cyan-navy -fill white -pointsize 60 -annotate +60+300 'Foxcyan lit cette phrase' texte.png; printf '# Salut\n' > note.md; printf '<title>Page</title><body style=margin:0;background:#123><img alt=\"Mon renard\" style=width:100%%;height:80vh src=texte.png>' > page.html"
systemctl status foxcyanos-geste.service --no-pager -n 8 > $E 2>&1; U systemctl --user status foxcyanos-mydrop.service --no-pager -n 8 > $E 2>&1; ls -la /run/foxcyanos-geste > $E 2>&1
F sh -c "/usr/libexec/essai-mydrop $J > $E 2>&1"; sleep 5; P 30-depart
# un PC déjà installé : on remet l'horloge et le bouton d'avant, puis on rejoue le passage à 0.8
L='; for (const p of panels()) print(p.widgets().map(w => w.type + " " + w.globalShortcut).join(", "))'; Q() { U busctl --user call org.kde.plasmashell /PlasmaShell org.kde.PlasmaShell evaluateScript s "$1" > $E 2>&1; }
Q "$L"; Q "for (const p of panels()) { p.addWidget('org.kde.plasma.digitalclock'); p.addWidget('org.kde.plasma.showdesktop') } $L"; sleep 3; P 18-avant; Q "$(cat /usr/share/foxcyanos/barre-08.js) $L"; sleep 3; P 19-apres
F notify-send -a "Capture d'écran" -i camera-photo "Capture copiée dans le presse-papiers" "Enregistrée automatiquement dans le dossier Captures d'écran de ton dossier Images"; sleep 2; P 20-premiere
for i in $(seq 12); do F notify-send -a MyIA -i mysurf "MyIA" "Ta réponse $i est prête"; done; F notify-send -a MyMail -i mail-unread -A "a=Ouvrir" "Nouveau message" "Ta réservation est confirmée pour samedi."; sleep 7; P 21-barre
G c,1540,876 2; P 22-volet; G k,esc 1; P 23-ferme; G k,meta_l+n 2; P 24-raccourci; G c,1516,812 2; P 25-concentration; G c,300,300 2; P 25b-silence; G c,1540,876 2; G c,1516,812 1; G c,300,300 1; P 26-dehors; G k,meta_l+n 2; G k,meta_l+n 1; P 27-refermee
CO() { F sh -c "echo COLLE \$(wl-paste 2>&1 | head -c 300) > $E"; sleep 1; }
G a,250,200; G b,250,200,335,245; P 31-roue; G k,tab; P 32-face2; G k,tab; G b,335,245,451,183; P 33-vise; G r,0 3; P 34-carte; G p,60,775; G b,60,775,1200,200; P 36-sort; G r,0 1; U ls -la /var/home/foxy/Téléchargements $J > $E 2>&1
G a,250,200; G b,250,200,800,500; G b,800,500,1350,200; G r,0 2; P 35-dehors
G k,meta_l+shift+c 3; G c,250,200 1; P 41-couleur; sleep 1; P 42-couleur; CO
F mysurf http://127.0.0.1:8398/page.html; (cd $J && U python3 -m http.server 8398 --bind 127.0.0.1 > /dev/null 2>&1 &); sleep 14; find /var/home/foxy -name prefs.js > $E; pkill mysurf; sleep 3; find /var/home/foxy -name prefs.js -printf '%h\n' | while read -r d; do U sh -c 'echo "user_pref(\"mysurf.bienvenue\", false);" >> "$1/user.js"' - "$d"; done; F mysurf http://127.0.0.1:8398/page.html; sleep 12; P 43-page
G a,800,420; G b,800,420,890,470; P 44-web; G b,890,470,1000,405; P 45-web-vise; G r,0 4; P 46-web-carte
G k,meta_l+shift+t 4; G p,420,250; G b,420,250,1200,620; G r,0 1; G k,ret 3; P 49-texte; CO
F mysurf --appli fichiers $J; sleep 10; P 50-fichiers; G a,1038,260; G b,1038,260,1110,300; P 51-fichiers-roue; G b,1110,300,1220,240; G r,0 3; P 52-fichiers-carte
F mydrop --seul; sleep 4; P 53-reglages; U ls -la /var/home/foxy/Téléchargements $J > $E 2>&1
journalctl -b _SYSTEMD_USER_UNIT=foxcyanos-mydrop.service --no-pager -o cat | tail -40 | cut -c1-300 > $E; journalctl -b -u foxcyanos-geste.service --no-pager -o cat | tail > $E; journalctl -b _COMM=kwin_wayland --no-pager -o cat | tail -25 | cut -c1-250 > $E; coredumpctl list --no-pager 2>&1 | tail -4 > $E
}
until pgrep -x plasmashell >/dev/null; do sleep 2; done; sleep 40
if [[ "${1:-}" == remote ]]; then U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false; G k,esc; R; journalctl -b --no-pager -o short _COMM=kwin_wayland | tail -15 | cut -c1-250 > /dev/ttyS0; echo "ESSAI-FINI" > /dev/ttyS0; exit; fi
if [[ "${1:-}" == mydrop ]]; then U kwriteconfig6 --file kscreenlockerrc --group Daemon --key Autolock false; G k,esc; D; echo "ESSAI-FINI" > /dev/ttyS0; exit; fi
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
