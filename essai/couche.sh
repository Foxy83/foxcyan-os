set -eux
G=/usr/share/plasma/layout-templates/org.kde.plasma.desktop.defaultPanel/contents/layout.js; { cat /usr/share/foxcyanos/barre.js; echo 'barre(new Panel);'; } > $G
cat /usr/share/foxcyanos/barre.js /usr/share/foxcyanos/barre-05.js > /usr/share/plasma/shells/org.kde.plasma.desktop/contents/updates/foxcyanos-05.js
rm -f /usr/lib64/qt6/plugins/plasma/applets/org.kde.plasma.notifications.so
chmod 755 /usr/libexec/essai-scene /usr/libexec/essai-remote /usr/bin/foxcyanos-remote; systemctl --global enable foxcyanos-remote.service; for x in webrtcbin nicesrc vp8enc pipewiresrc pulsesrc videoconvertscale; do gst-inspect-1.0 $x >/dev/null || echo "MANQUE $x"; done; command -v wl-copy pactl notify-send
chmod 755 /usr/libexec/foxcyanos/* /usr/bin/foxcyanos-maj
rpm -q dolphin && dnf5 -y remove --no-autoremove dolphin; ln -sf ../applications/fr.foxcyan.fichiers.desktop /usr/share/kglobalaccel/fr.foxcyan.fichiers.desktop; bash /tmp/paquets.sh > /usr/share/foxcyanos/paquets.json; systemctl enable foxcyanos-maj.timer; systemctl mask uupd.timer; gtk-update-icon-cache -f /usr/share/icons/hicolor || true
rm -rf /var/cache/* /var/log/* /var/lib/dnf
