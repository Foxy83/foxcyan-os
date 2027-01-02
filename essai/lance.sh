#!/usr/bin/env bash
# lance.sh "options qemu" t1 t2… : démarre un PC virtuel et photographie son écran aux secondes demandées.
# SB=1 : avec le démarrage sécurisé.
# « t:c,x,y » clique avant la photo, « t:k,touche » tape une touche, « t:t,texte » écrit.
set -ux
o=$1; shift; mkdir -p vues; c=()
if [[ "$o" == @* ]]; then
  s0=$o; o=""
  u=$(printf 'u foxy 1000 "Foxy" /var/home/foxy /bin/bash\nm foxy wheel\n' | base64 -w0)
  t=$(printf 'd /etc/plasmalogin.conf.d 0755 root root -\nf /etc/plasmalogin.conf.d/essai.conf 0644 root root - [Autologin]\\nUser=foxy\\nSession=plasma.desktop\\n\nd /var/home/foxy 0700 foxy foxy -\n' | base64 -w0)
  e=$(printf '[Unit]\nWants=network-online.target\nAfter=network-online.target\nConditionPathExists=!/var/essai\n[Service]\nType=oneshot\nTimeoutStartSec=1h\nStandardOutput=journal+console\nStandardError=journal+console\nExecStart=/bin/bash -c "touch /var/essai; bootc upgrade --check; bootc switch ghcr.io/foxy83/foxcyanos-nvidia-open:stable && echo ESSAI-BASCULE-BONNE; bootc status; sync; systemctl reboot"\n' | base64 -w0)
  if [[ "$s0" == @sansechec ]]; then e=$(printf '[Service]\nType=exec\nTimeoutStartSec=1h\nStandardOutput=journal+console\nStandardError=journal+console\nExecStart=/bin/bash -c "sleep 100; echo ESSAI-LIGNE; cat /proc/cmdline; if [ ! -e /var/essai ]; then cat /boot/grub2/custom.cfg; touch /var/essai; /usr/libexec/foxcyanos/demarrage sansechec; grub2-editenv /boot/grub2/grubenv list; sync; systemctl reboot; else sleep 25; grub2-editenv /boot/grub2/grubenv list; systemctl --failed --no-pager; ls -la /dev/dri; ls /var/home/foxy/.cache/foxcyanos/sans-echec/config; systemctl --user -M foxy@ show-environment | grep -E \\"XDG_CONFIG|LIBGL\\"; if [ ! -e /var/essai2 ]; then sleep 45; touch /var/essai2; systemctl reboot; fi; fi"\n' | base64 -w0); fi
  if [[ "$s0" == @bureau ]]; then e=$(printf '[Service]\nType=exec\nExecStart=/usr/libexec/essai-scene\n' | base64 -w0); fi
  if [[ "$s0" == @mydrop ]]; then e=$(printf '[Service]\nType=exec\nExecStart=/usr/libexec/essai-scene mydrop\n' | base64 -w0); s0=@bureau; fi
  if [[ "$s0" == @remote ]]; then e=$(printf '[Service]\nType=exec\nExecStart=/usr/libexec/essai-scene remote\n' | base64 -w0); s0=@bureau; fi
  if [[ "$s0" == @bascule ]]; then e=$(printf '[Service]\nType=exec\nExecStart=/bin/bash -c "echo %s | base64 -d | gunzip | bash"\n' "$(sed "s#CIBLE#${CIBLE:-ghcr.io/foxy83/foxcyanos:stable}#" "$(dirname "$0")/bascule-scene.sh" | gzip -9 | base64 -w0)" | base64 -w0); s0=@bureau; fi
  w=$(printf '[Unit]\nWants=essai.service\n' | base64 -w0)
  c=(-smbios "type=11,value=io.systemd.credential.binary:systemd.extra-unit.essai.service=$e" -smbios "type=11,value=io.systemd.credential.binary:systemd.unit-dropin.multi-user.target=$w" -smbios "type=11,value=io.systemd.credential.binary:sysusers.extra=$u" -smbios "type=11,value=io.systemd.credential.binary:tmpfiles.extra=$t")
fi
rm -f ./*.sock; [[ -f vars.fd ]] || cp /usr/share/OVMF/OVMF_VARS_4M${SB:+.ms}.fd vars.fd
# shellcheck disable=SC2086
qemu-system-x86_64 -enable-kvm -cpu host -smp 4 -m 9G -machine q35${SB:+,smm=on} ${SB:+-global driver=cfi.pflash01,property=secure,value=on} -device virtio-vga,xres=1600,yres=900 -display none \
  -drive if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M${SB:+.ms}.fd -drive if=pflash,format=raw,file=vars.fd \
  -drive file=disque.img,format=raw,if=virtio,cache=unsafe -nic user,model=virtio-net-pci -device qemu-xhci -device usb-tablet \
  -monitor unix:mon.sock,server,nowait -qmp unix:qmp.sock,server,nowait -serial file:vues/${P:-a}serie.txt "${c[@]}" $o &
q=$!; d=$SECONDS
photo() { echo "screendump $PWD/v.ppm" | socat - UNIX-CONNECT:mon.sock >/dev/null; sleep 0.6; convert v.ppm "vues/$1.jpg"; }
if [[ "${s0:-}" == @bureau ]]; then # la scène demande elle-même ses photos et ses gestes
  n=0
  while ((SECONDS - d < ${DUREE:-1500})) && kill -0 $q; do
    mapfile -t l < <(tr -d '\r' < "vues/${P:-a}serie.txt" | grep -ao "ESSAI-[A-Z]* *[a-zA-Z0-9_,+-]*")
    while ((n < ${#l[@]})); do case "${l[n]}" in *PHOTO*) photo "${l[n]#* }";; *GESTE*) python3 "$(dirname "$0")/geste.py" "${l[n]#* }";; *FINI*) break 2;; esac; n=$((n + 1)); done
    sleep 0.15
  done
  photo fin; set --
fi
for x in "$@"; do
  s=${x%%:*}; while ((SECONDS - d < s)); do sleep 1; done
  if [[ "$x" == *:* ]]; then python3 "$(dirname "$0")/geste.py" "${x#*:}"; sleep 1; fi
  echo "screendump $PWD/v.ppm" | socat - UNIX-CONNECT:mon.sock >/dev/null; sleep 1; convert v.ppm "vues/${P:-a}$(printf %04d "$s").jpg"
done
kill $q; wait $q; chmod -R a+rX vues; ls -la vues
