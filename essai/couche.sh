set -eux
G=/usr/share/plasma/layout-templates/org.kde.plasma.desktop.defaultPanel/contents/layout.js; { cat /usr/share/foxcyanos/barre.js; echo 'barre(new Panel);'; } > $G
cat /usr/share/foxcyanos/barre.js /usr/share/foxcyanos/barre-05.js > /usr/share/plasma/shells/org.kde.plasma.desktop/contents/updates/foxcyanos-05.js
cp /usr/share/foxcyanos/barre-08.js /usr/share/plasma/shells/org.kde.plasma.desktop/contents/updates/foxcyanos-08.js; ls /usr/lib64/qt6/qml/org/kde/plasma/workspace/components; cat /usr/lib64/qt6/qml/org/kde/plasma/workspace/components/KeyboardLayoutSwitcher.qml || true; for m in kwindowsystem notification plasma/workspace/components; do test -d /usr/lib64/qt6/qml/org/kde/$m || echo "MANQUE $m"; done
rm -f /usr/lib64/qt6/plugins/plasma/applets/org.kde.plasma.notifications.so
chmod 755 /usr/libexec/essai-scene /usr/libexec/essai-remote /usr/libexec/essai-mydrop /usr/bin/foxcyanos-remote; systemctl --global enable foxcyanos-remote.service; for x in webrtcbin nicesrc vp8enc pipewiresrc pulsesrc videoconvertscale; do gst-inspect-1.0 $x >/dev/null || echo "MANQUE $x"; done; command -v wl-copy pactl notify-send
chmod 755 /usr/libexec/foxcyanos/* /usr/bin/foxcyanos-maj
# ---- MyDrop et les outils d'écran ----
chmod 0755 /usr/bin/mydrop /usr/bin/foxcyanos-outil
python3 -c 'from PyQt6 import QtQml, QtQuick, QtDBus' 2>/dev/null || dnf5 -y install python3-pyqt6
rpm -q tesseract tesseract-langpack-fra tesseract-langpack-eng || dnf5 -y install tesseract tesseract-langpack-fra tesseract-langpack-eng
command -v spectacle || dnf5 -y install spectacle
python3 -c 'from PyQt6 import QtQml, QtQuick, QtDBus'; tesseract --list-langs | grep -qx fra; command -v spectacle wl-copy ffmpeg tesseract
for x in pipette texte; do desktop-file-validate "/usr/share/applications/fr.foxcyan.$x.desktop"; ln -sf "../applications/fr.foxcyan.$x.desktop" "/usr/share/kglobalaccel/fr.foxcyan.$x.desktop"; done; desktop-file-validate /usr/share/applications/fr.foxcyan.mydrop.desktop
for f in /usr/libexec/foxcyanos/{geste,mydrop} /usr/share/foxcyanos/mydrop/moteur.py; do python3 -c "compile(open('$f').read(), '$f', 'exec')"; done
MYDROP_MOTEUR=/usr/lib/foxcyanos/mydrop/filee-cli PG=/usr/share/foxcyanos/mydrop HOME=/tmp python3 /tmp/mydrop-essai.py
systemctl enable foxcyanos-geste.service; systemctl --global enable foxcyanos-mydrop.service
rpm -q dolphin && dnf5 -y remove --no-autoremove dolphin; ln -sf ../applications/fr.foxcyan.fichiers.desktop /usr/share/kglobalaccel/fr.foxcyan.fichiers.desktop; bash /tmp/paquets.sh > /usr/share/foxcyanos/paquets.json; systemctl enable foxcyanos-maj.timer; systemctl mask uupd.timer; gtk-update-icon-cache -f /usr/share/icons/hicolor || true
rm -rf /var/cache/* /var/log/* /var/lib/dnf
