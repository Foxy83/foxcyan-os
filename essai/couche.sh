set -eux
G=/usr/share/plasma/layout-templates/org.kde.plasma.desktop.defaultPanel/contents/layout.js; { cat /usr/share/foxcyanos/barre.js; echo 'barre(new Panel);'; } > $G
cat /usr/share/foxcyanos/barre.js /usr/share/foxcyanos/barre-05.js > /usr/share/plasma/shells/org.kde.plasma.desktop/contents/updates/foxcyanos-05.js
rm -f /usr/lib64/qt6/plugins/plasma/applets/org.kde.plasma.notifications.so
chmod 755 /usr/libexec/essai-scene
chmod 755 /usr/libexec/foxcyanos/demarrage
[[ -f /tmp/dbg.py ]] && python3 /tmp/dbg.py
