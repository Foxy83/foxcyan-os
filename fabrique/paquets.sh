#!/bin/bash
# Versions des briques du système, montrées dans la page Mises à jour. Écrit du JSON sur une ligne.
v() { local x; for p in "${@:2}"; do x=$(rpm -q --qf '%{VERSION}\n' "$p" 2>/dev/null | grep -v 'pas installé\|not installed' | sort -V | tail -1); [[ -n "$x" ]] && { printf '"%s":"%s",' "$1" "$x"; return; }; done; return 0; }
s=$(v "Noyau" kernel-core kernel; v "Mesa" mesa-dri-drivers; v "Pilote Nvidia" nvidia-driver nvidia-kmod-common xorg-x11-drv-nvidia; v "Plasma" plasma-desktop; v "Gamescope" gamescope; v "Steam" steam; v "Audio" pipewire)
printf '{%s}\n' "${s%,}"
