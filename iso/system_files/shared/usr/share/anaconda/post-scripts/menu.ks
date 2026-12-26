%post --nochroot --log=/tmp/anacoda_custom_logs/menu.log
# menu de démarrage du système installé : cyan sur noir, et de quoi accepter la clé si l'écran bleu a été raté.
# /boot n'est pas toujours visible ici : on ouvre sa partition avec l'identifiant laissé par le chargeur de démarrage.
set -x
m=$(mktemp -d); u=$(sed -n 's/^set BOOT_UUID="\([^"]*\)".*/\1/p' /mnt/sysroot/boot/efi/EFI/fedora/bootuuid.cfg /mnt/sysimage/boot/efi/EFI/fedora/bootuuid.cfg 2>/dev/null | head -1)
[ -n "$u" ] && mount "$(blkid -U "$u")" "$m"
for d in "$m/grub2" "$m/boot/grub2" /mnt/sysroot/boot/grub2 /mnt/sysimage/boot/grub2; do
  [ -f "$d/grub.cfg" ] || continue
  # habillage : nos polices si le démarrage sécurisé les accepte, sinon celle du chargeur, sinon du texte cyan
  t="$d/foxcyan"; mkdir -p "$t"; cp /usr/share/foxcyanos/menu/* "$t/"
  [ -e "$d/user.cfg" ] || cat > "$d/user.cfg" <<'FIN'
set color_normal=cyan/black
set menu_color_normal=cyan/black
set menu_color_highlight=black/cyan
insmod all_video
insmod gfxterm
insmod gfxmenu
insmod png
set gfxmode=1920x1080,1600x900,1280x800,1280x720,1024x768,auto
if loadfont $prefix/foxcyan/t24.pf2; then
  loadfont $prefix/foxcyan/t46.pf2
  loadfont $prefix/foxcyan/t17.pf2
  set theme=$prefix/foxcyan/theme.txt
  export theme
  terminal_output gfxterm
elif loadfont (memdisk)/fonts/unicode.pf2; then
  set theme=$prefix/foxcyan/theme-sb.txt
  export theme
  terminal_output gfxterm
fi
FIN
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
