#!/bin/bash
# Dans une distribution neuve : installe le paquet, vérifie ses dépendances, ouvre la fenêtre et la photographie.
set -e; cd "$(dirname "$0")"; . /etc/os-release; echo "== $PRETTY_NAME"
case "$1" in
  deb) export DEBIAN_FRONTEND=noninteractive; apt-get update -qq; apt-get install -yqq --no-install-recommends ./sortie/FoxcyanOS-Creation-Cle.deb >/dev/null; apt-get install -yqq --no-install-recommends xvfb imagemagick dbus fonts-dejavu-core x11-utils >/dev/null;;
  dnf) dnf install -yq ./sortie/FoxcyanOS-Creation-Cle.rpm >/dev/null; dnf install -yq xorg-x11-server-Xvfb ImageMagick dbus-daemon dejavu-sans-fonts procps-ng >/dev/null;;
  zypper) zypper -nq --no-gpg-checks install --allow-unsigned-rpm ./sortie/FoxcyanOS-Creation-Cle.rpm >/dev/null; zypper -nq install xorg-x11-server-Xvfb ImageMagick dbus-1-daemon dejavu-fonts procps util-linux >/dev/null;;
  pacman) pacman -Syu --noconfirm --quiet >/dev/null; pacman -U --noconfirm ./sortie/FoxcyanOS-Creation-Cle.pkg.tar.zst >/dev/null; pacman -S --noconfirm --quiet xorg-server-xvfb imagemagick ttf-dejavu procps-ng >/dev/null;;
esac
head -1 /usr/bin/foxcyanos-cle; python3 --version; useradd -m essai 2>/dev/null || true; mkdir -p photos; chmod 777 photos
cat > /tmp/x.sh <<'X'
export HOME=/home/essai XDG_RUNTIME_DIR=/tmp/essai-run GSK_RENDERER=cairo GDK_BACKEND=x11 LANG=C.UTF-8 DISPLAY=:9; mkdir -p -m700 $XDG_RUNTIME_DIR; cd "$1"
foxcyanos-cle --version; Xvfb :9 -screen 0 660x760x24 >/dev/null 2>&1 & sleep 3; dbus-run-session -- foxcyanos-cle > /tmp/essai.log 2>&1 & sleep 9
if command -v magick >/dev/null; then magick import -window root "$2"; else import -window root "$2"; fi; pgrep -f bin/foxcyanos-cle >/dev/null && echo OUVERTE; grep -vi "dbus-daemon\|egl\|portal\|mesa\|vulkan" /tmp/essai.log | head -20; pkill -f bin/foxcyanos-cle; true
X
chmod 755 /tmp/x.sh; su essai -s /bin/bash -c "bash /tmp/x.sh '$PWD' 'photos/$ID-$VERSION_ID.png'" | tee /tmp/r; grep -q OUVERTE /tmp/r
