#!/usr/bin/bash
# Accueil de l'ISO FoxcyanOS.
d() { GTK_THEME=Adwaita:dark yad --css=/usr/share/foxcyanos/bienvenue.css --no-escape --on-top --center --title="FoxcyanOS" --window-icon=foxcyanos --image=foxcyanos --buttons-layout=center --text-align=center --width=560 "$@"; }
if [[ ! -d /sys/firmware/efi ]]; then
    d --button="Éteindre:0" --text="Ce PC a démarré en mode ancien (CSM ou Legacy).\n\nOuvre les réglages de la carte mère, active le mode UEFI, puis recommence."
    systemctl poweroff; exit 0
fi
ko=$(awk '/^MemTotal/{print $2}' /proc/meminfo)
if ((ko < 5000000)); then d --button="Continuer:0" --text="Ce PC a moins de 5 Go de mémoire.\n\nL’installation risque d’échouer : FoxcyanOS demande 8 Go."; fi
if [[ "$(/usr/libexec/bazzite-detect-nvidia-support-status)" == unsupported ]]; then d --button="Continuer:0" --text="Cette carte Nvidia est trop ancienne pour les pilotes récents.\n\nLe bureau marchera, mais pas les jeux 3D."; fi
d --button="Installer FoxcyanOS:10" --button="Réparer le démarrage:20" --button="Essayer d’abord:0" \
    --text="<span size='x-large'><b>Bienvenue sur FoxcyanOS</b></span>\n\nTu peux l’installer, ou regarder d’abord : rien n’est écrit sur ton disque tant que tu n’as pas validé l’installation.\n\nLes jeux et les pilotes graphiques arrivent une fois installé."
case $? in 10) liveinst & ;; 20) /usr/bin/bootloader_restore & ;; esac
