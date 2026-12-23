%post --nochroot --log=/tmp/anacoda_custom_logs/menu.log
# menu de démarrage du système installé : cyan sur noir, et de quoi accepter la clé si l'écran bleu a été raté.
# /boot n'est pas toujours visible ici : on ouvre sa partition avec l'identifiant laissé par le chargeur de démarrage.
set -x
m=$(mktemp -d); u=$(sed -n 's/^set BOOT_UUID="\([^"]*\)".*/\1/p' /mnt/sysroot/boot/efi/EFI/fedora/bootuuid.cfg /mnt/sysimage/boot/efi/EFI/fedora/bootuuid.cfg 2>/dev/null | head -1)
[ -n "$u" ] && mount "$(blkid -U "$u")" "$m"
for d in "$m/grub2" "$m/boot/grub2" /mnt/sysroot/boot/grub2 /mnt/sysimage/boot/grub2; do
  [ -f "$d/grub.cfg" ] || continue
  [ -e "$d/user.cfg" ] || printf 'set color_normal=cyan/black\nset menu_color_normal=cyan/black\nset menu_color_highlight=black/cyan\n' > "$d/user.cfg"
  [ -e "$d/custom.cfg" ] || cat > "$d/custom.cfg" <<'FIN'
if [ "$grub_platform" = efi ]; then
  menuentry "Autoriser FoxcyanOS (Secure Boot)" {
    search --no-floppy --set=fxesp --file /EFI/foxcyan/foxcyanos.der
    chainloader ($fxesp)/EFI/fedora/mmx64.efi
  }
fi
FIN
  ls -la "$d"; break
done
mountpoint -q "$m" && umount "$m"
true
%end
