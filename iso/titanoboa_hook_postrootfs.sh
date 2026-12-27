#!/usr/bin/env bash

set -exo pipefail

source /etc/os-release

# Remove all versionlocks, in order to avoid dependency issues
dnf -qy versionlock clear

PACKAGES=(
  firefox
  anaconda-live
  libblockdev-{btrfs,lvm,dm}
  udisks2-btrfs
  # memtest86+ injection for iso.yml
  yq
)

dnf install -qy --enable-repo=fedora-cisco-openh264 --allowerasing "${PACKAGES[@]}"

mkdir -p /var/lib/rpm-state # Needed for Anaconda Web UI

# Utilities for displaying a dialog prompting users to review secure boot documentation
dnf install -qy --setopt=install_weak_deps=0 qrencode yad

# Variables
imageref="$(podman images --format '{{ index .Names 0 }}\n' '*foxcyanos*' | head -1)"
imageref="${imageref##*://}"
imageref="${imageref%%:*}"
imagetag="$(podman images --format '{{ .Tag }}\n' "$imageref" | head -1)"
sbkey='https://github.com/ublue-os/akmods/raw/main/certs/public_key.der'
SECUREBOOT_KEY="/usr/share/ublue-os/sb_pubkey.der"

# Bazzite anaconda profile
: ${VARIANT_ID:?}

echo "FoxcyanOS release $VERSION_ID ($VERSION_CODENAME)" >/etc/system-release

# Secureboot Key Fetch
mkdir -p /usr/share/ublue-os
curl -Lo /usr/share/ublue-os/sb_pubkey.der "$sbkey"

# Default Kickstart
cat <<EOF >>/usr/share/anaconda/interactive-defaults.ks

# Create log directory
%pre
mkdir -p /tmp/anacoda_custom_logs
%end

# Check if there is a BitLocker partition and warn the user
%ksappend /usr/share/anaconda/pre-scripts/detect-bitlocker.ks

# Remove the efi dir, must match efi_dir from the profile config
%pre-install --erroronfail
rm -rf /mnt/sysroot/boot/efi/EFI/fedora
%end

# Relabel the boot partition for the
%pre-install --erroronfail --log=/tmp/anacoda_custom_logs/repartitioning.log
set -x
xboot_dev=\$(findmnt -o SOURCE --nofsroot --noheadings -f --target /mnt/sysroot/boot)
if [[ -z \$xboot_dev ]]; then
  echo "ERROR: xboot_dev not found"
  exit 1
fi
e2label "\$xboot_dev" "foxcyan_xboot"
%end

# Open a dialog with the installation logs
%onerror
run0 --user=liveuser yad \
    --timeout=0 \
    --text-info \
    --no-buttons \
    --width=600 \
    --height=400 \
    --text="L’installation a échoué. Prends ce texte en photo pour qu’on puisse t’aider." \
    < /tmp/anaconda.log
%end

bootc --source-imgref=containers-storage:$imageref:$imagetag --target-imgref=$imageref:$imagetag

# https://discussion.fedoraproject.org/t/root-mount-options-are-ignored-in-fedora-atomic-desktops-42-and-later/148562
# using bootc kargs.d might be a pain later because they are added to every
# existing installation as well which for whatever reason might not be BTRFS and blow up
# this can probably be removed with F46
# https://bugzilla.redhat.com/show_bug.cgi?id=2332319
bootloader --append "rootflags=compress=zstd:1"

# TODO: remove this once https://github.com/rhinstaller/anaconda/releases/tag/anaconda-40.22.3.59 makes it to fedora silverblue/kinoite
%include /usr/share/anaconda/post-scripts/set-user-home.ks

%include /usr/share/anaconda/post-scripts/disable-fedora-flatpak.ks
%include /usr/share/anaconda/post-scripts/install-flatpaks.ks
%include /usr/share/anaconda/post-scripts/foxcyan-id.ks
%include /usr/share/anaconda/post-scripts/menu.ks
%include /usr/share/anaconda/post-scripts/restore-selinux-labels.ks
%include /usr/share/anaconda/post-scripts/secureboot-enroll-key.ks
# Must run last because set-kargs writes a new bootversion.
%include /usr/share/anaconda/post-scripts/set-vconsole-keymap.ks

EOF

# Enroll Secureboot Key
cat <<EOF >>/usr/share/anaconda/post-scripts/secureboot-enroll-key.ks
%post --erroronfail --nochroot --log=/tmp/anacoda_custom_logs/secureboot-enroll-key.log
set -oue pipefail

# court, et les mêmes touches en AZERTY et en QWERTY : l'écran bleu parle anglais
readonly ENROLLMENT_PASSWORD="foxos"
readonly SECUREBOOT_KEY="$SECUREBOOT_KEY"

if [[ ! -d "/sys/firmware/efi" ]]; then
	echo "EFI mode not detected. Skipping key enrollment."
	exit 0
fi

if [[ ! -f "\$SECUREBOOT_KEY" ]]; then
	echo "Secure boot key not provided: \$SECUREBOOT_KEY"
	exit 0
fi

SYS_ID="\$(cat /sys/devices/virtual/dmi/id/product_name)"
if [[ ":Jupiter:Galileo:Fremont:" =~ ":\$SYS_ID:" ]]; then
	echo "Valve hardware detected. Skipping key enrollment."
	exit 0
fi

# la clé reste aussi sur le disque : le menu de démarrage peut la proposer à nouveau
esp=/mnt/sysroot/boot/efi
if [[ -d "\$esp/EFI" ]]; then mkdir -p "\$esp/EFI/foxcyan"; cp "\$SECUREBOOT_KEY" "\$esp/EFI/foxcyan/foxcyanos.der" || :; fi

# sans démarrage sécurisé, l'écran bleu ne sert à rien
etat="\$(LC_ALL=C mokutil --sb-state 2>&1 || :)"
echo "\$etat"
if [[ "\$etat" != *"SecureBoot enabled"* ]]; then
	echo "Secure Boot is off. Skipping key enrollment."
	exit 0
fi

mokutil --timeout -1 || :
echo -e "\$ENROLLMENT_PASSWORD\n\$ENROLLMENT_PASSWORD" | mokutil --import "\$SECUREBOOT_KEY" || :
# l'installeur explique l'écran bleu avant de redémarrer (fx.js)
etat="\$(LC_ALL=C mokutil -t "\$SECUREBOOT_KEY" 2>&1 || :)"
echo "\$etat"
if [[ "\$etat" == *"in the enrollment request"* ]]; then echo oui >/run/foxcyan-cle; chmod 0644 /run/foxcyan-cle; fi
%end
EOF


# TODO (@Zeglius): Hide grub by default and set timeout to 5 seconds
# # Hide grub by default and set timeout to 5 seconds
# mkdir -p /boot/grub2
# cat >>/boot/grub2/grub.cfg <<'EOF'

# # Setup for liveisos
# set menu_auto_hide=2
# set timeout_style=hidden
# set timeout=5
# EOF

### Livecds runtime tweaks ###

# Disable services
(
    set +e
    for s in \
        rpm-ostree-countme.service \
        tailscaled.service \
        bazzite-hardware-setup.service \
        ublue-hardware-setup.service \
        bootloader-update.service \
        brew-upgrade.timer \
        brew-update.timer \
        brew-setup.service \
        rpm-ostreed-automatic.timer \
        uupd.timer \
        ublue-guest-user.service \
        ublue-os-media-automount.service \
        ublue-system-setup.service \
        bazzite-flatpak-manager.service \
        ublue-flatpak-manager.service \
        flatpak-add-fedora-repos.service \
        greenboot-set-rollback-trigger.service \
        greenboot-healthcheck.service \
        input-remapper.service \
        switcheroo-control.service \
        check-sb-key.service; do
        if systemctl list-unit-files "$s" >/dev/null 2>&1; then
            systemctl disable "$s"
        fi
    done

    for s in \
        podman-auto-update.timer \
        bazzite-user-setup.service \
        ublue-user-setup.service; do
        if systemctl --global list-unit-files "$s" >/dev/null 2>&1; then
            systemctl --global disable "$s"
        fi
    done
)

### Desktop-enviroment specific tweaks ###
# Setup script to show dialog popups at login

# Use GSK_RENDERER=gl for nvidia, workaround for GTK apps not opening.
if [[ $imageref == *-nvidia* ]]; then
    mkdir -p /etc/environment.d /etc/skel/.config/environment.d
    echo "GSK_RENDERER=gl" >>/etc/environment.d/99-nvidia-fix.conf
    echo "GSK_RENDERER=gl" >>/etc/skel/.config/environment.d/99-nvidia-fix.conf
fi

# Reenable nouveau
if [[ $imageref == *-nvidia* ]]; then
    for pkg in nvidia-gpu-firmware mesa-vulkan-drivers; do
        dnf -yq reinstall --allowerasing $pkg ||
            dnf -yq install --allowerasing $pkg
    done
    # Ensure nouveau vulkan icds exist
    (
        shopt -u nullglob
        ls /usr/share/vulkan/icd.d/nouveau_icd.*.json >/dev/null
    ) || {
        echo >&2 "::error::No nouveau vulkan icds found at /usr/share/vulkan/icd.d/nouveau_icd.*.json"
        exit 1
    }
fi

# Determine desktop environment. Must match one of /usr/libexec/livesys/sessions.d/livesys-{desktop_env}
# See https://github.com/ublue-os/titanoboa/blob/6c2e8ba58c7534b502081fe24363d2a60e7edca9/Justfile#L199-L213
desktop_env=""
_session_file="$(find /usr/share/wayland-sessions/ /usr/share/xsessions \
    -maxdepth 1 -type f -not -name '*gamescope*.desktop' -and -name '*.desktop' -printf '%P' -quit)"
case $_session_file in
budgie*) desktop_env=budgie ;;
cosmic*) desktop_env=cosmic ;;
gnome*) desktop_env=gnome ;;
plasma*) desktop_env=kde ;;
sway*) desktop_env=sway ;;
xfce*) desktop_env=xfce ;;
esac

# Install conky to display hardware information on the desktop
# Excluded from GNOME for the time being
if [[ $desktop_env == kde ]]; then
    :
fi

# Don't start Steam at login
rm -vf /etc/skel/.config/autostart/steam*.desktop

# Remove packages that shouldn't be used in a live session
dnf -yq remove steam lutris bazaar waydroid || :

# Don't check for verified image
rm -vf /etc/profile.d/verify_motd.sh


# Enable on-screen keyboard
if [[ $imageref == *-deck* ]]; then
    # Enable keyboard here
    if [[ $desktop_env == gnome ]]; then
        echo >>/etc/skel/.bash_profile \
            "gsettings set org.gnome.desktop.a11y.applications screen-keyboard-enabled true >/dev/null 2>&1 || :"
        rm -rf /usr/share/gnome-shell/extensions/block-caribou-36@lxylxy123456.ercli.dev
    elif [[ $desktop_env == kde ]]; then
        mv /usr/share/ublue-os/backup/com.github.maliit.keyboard.desktop \
            /usr/share/applications/com.github.maliit.keyboard.desktop || :
    fi
fi

# Change default pins for KDE
if [[ $desktop_env == kde ]]; then
    # FoxcyanOS : la même barre, avec l'installeur à la place des jeux
    b=/usr/share/plasma/layout-templates/org.kde.plasma.desktop.defaultPanel/contents/layout.js
    b=/usr/share/plasma/plasmoids/fr.foxcyan.barre/contents/config/main.xml # barre de FoxcyanOS : l'installeur en premier
    sed -i 's#\(<entry name="launchers" type="StringList"><default>\)[^<]*#\1applications:liveinst.desktop,applications:mysurf.desktop,applications:fr.foxcyan.fichiers.desktop#' "$b"
    grep -q 'liveinst.desktop' "$b"
fi

# Don't start the fedora-welcome app (gnome only)
if [[ $desktop_env == gnome ]]; then
    sed -i 's@\[Desktop Entry\]@\[Desktop Entry\]\nHidden=true@g' /usr/share/anaconda/gnome/org.fedoraproject.welcome-screen.desktop || :
fi

rm -f /usr/share/applications/bbrew.desktop /usr/share/applications/bazzite-steam*.desktop
rm -f /usr/bin/rpm-ostree # Should never under any circumstance be ran on the live ISO

# Set new background for GNOME
if [[ $desktop_env == gnome ]]; then
    glib-compile-schemas /usr/share/glib-2.0/schemas
fi

# Install Gparted
dnf -yq install gparted

###############################

# FoxcyanOS : le moteur de page de l'installeur n'est pas proposé comme navigateur, MySurf reste le seul
for f in /usr/share/applications/{org.mozilla.firefox,firefox}.desktop; do [[ -f "$f" ]] && sed -i '/^NoDisplay=/d; s/^\[Desktop Entry\]/[Desktop Entry]\nNoDisplay=true/' "$f"; done
rm -f /etc/xdg/autostart/foxcyanos-pilotes.desktop
systemctl disable foxcyanos-materiel.service || :
# en français, clavier compris ; l'installeur propose d'autres langues
printf 'LANG=fr_FR.UTF-8\n' >/etc/locale.conf
printf 'KEYMAP=fr\n' >/etc/vconsole.conf
printf '[Layout]\nLayoutList=fr\nOptions=caps:shiftlock\nResetOldOptions=true\nUse=true\n' >/etc/xdg/kxkbrc
for f in /usr/share/applications/liveinst.desktop /usr/share/applications/anaconda.desktop; do [[ -f "$f" ]] && sed -i -E '/^Name\[/d; s/^Name=.*/Name=Installer FoxcyanOS/; s/^Icon=.*/Icon=foxcyanos/' "$f"; done
chmod 0755 /usr/bin/foxcyanos-bienvenue /usr/bin/on_gui_login.sh; python3 -m py_compile /usr/bin/foxcyanos-bienvenue; rm -rf /usr/bin/__pycache__
# dernières fenêtres faites avec yad (réparation, messages) : le renard plutôt que l'icône par défaut
for f in /usr/share/applications/*yad*.desktop; do [[ "$f" == */yad.desktop ]] || sed -i 's/^Icon=.*/Icon=foxcyanos/' "$f"; done
grep -q '^Icon=foxcyanos' /usr/share/applications/yad.desktop
bash "$(dirname "${BASH_SOURCE[0]}")/installeur/pose.sh"
true
