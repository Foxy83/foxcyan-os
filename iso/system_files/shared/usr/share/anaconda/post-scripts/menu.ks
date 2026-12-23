%post --nochroot --log=/tmp/anacoda_custom_logs/menu.log
# menu de démarrage du système installé : cyan sur noir, comme celui de l'ISO
d=/mnt/sysroot/boot/grub2
[ -d "$d" ] && [ ! -e "$d/user.cfg" ] && printf 'set color_normal=cyan/black\nset menu_color_normal=cyan/black\nset menu_color_highlight=black/cyan\n' > "$d/user.cfg"
if [ -d "$d" ] && [ -d /sys/firmware/efi ] && [ ! -e "$d/custom.cfg" ]; then cat > "$d/custom.cfg" <<'FIN'
if [ "$grub_platform" = efi ]; then
  menuentry "Autoriser FoxcyanOS (Secure Boot)" {
    search --no-floppy --set=fxesp --file /EFI/foxcyan/foxcyanos.der
    chainloader ($fxesp)/EFI/fedora/mmx64.efi
  }
fi
FIN
fi
true
%end
