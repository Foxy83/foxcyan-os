#!/usr/bin/bash
# Accueil de l'ISO FoxcyanOS.
if [[ ! -d /sys/firmware/efi ]]; then foxcyanos-bienvenue ancien; systemctl poweroff; exit 0; fi
ko=$(awk '/^MemTotal/{print $2}' /proc/meminfo)
if ((ko < 5000000)); then foxcyanos-bienvenue memoire; fi
if [[ "$(/usr/libexec/bazzite-detect-nvidia-support-status)" == unsupported ]]; then foxcyanos-bienvenue carte; fi
foxcyanos-bienvenue accueil
case $? in 10) liveinst & ;; 20) /usr/bin/bootloader_restore & ;; esac
