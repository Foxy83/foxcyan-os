#!/usr/bin/env bash
# Habille l'installeur : page, mots, Foxcyan ID, fenêtre agrandie. Lancé pendant la fabrication de l'ISO.
set -euxo pipefail
ici="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"; page=/usr/share/cockpit/anaconda-webui
[[ -f "$page/index.html.gz" ]] && gunzip -f "$page/index.html.gz"
install -m644 "$ici"/fx.css "$ici"/fx.js "$ici"/fx-fond.jpg "$ici"/fx-renard.svg "$ici"/fx-roboto.woff2 "$page/"
sed -i 's#</head>#<link rel="stylesheet" href="fx.css"><script src="fx.js" defer></script></head>#' "$page/index.html"
grep -q 'fx.js' "$page/index.html"
# la fenêtre s'ouvre agrandie, la barre des tâches (et le Wi-Fi) reste accessible
for d in /usr/share/anaconda/firefox-theme/{default,live}; do [[ -d "$d" ]] && printf '{"chrome://browser/content/browser.xhtml":{"main-window":{"sizemode":"maximized","width":"1280","height":"800"}}}' > "$d/xulstore.json"; done
# le nom et la photo du Foxcyan ID suivent sur le système installé (jamais le mot de passe)
cat > /usr/share/anaconda/post-scripts/foxcyan-id.ks <<'FIN'
%post --nochroot --log=/tmp/anacoda_custom_logs/foxcyan-id.log
f=/run/foxcyan-id.json; r=/mnt/sysroot
[ -s "$f" ] || exit 0
n=$(jq -r .pc "$f"); case "$n" in ''|*[!a-z0-9._-]*|.*) exit 0;; esac
grep -q "^$n:" "$r/etc/passwd" || exit 0
a="$r/var/lib/AccountsService"; mkdir -p "$a/icons" "$a/users" "$r/var/lib/foxcyanos"; chmod 0775 "$a/icons"; chmod 0700 "$a/users"
if [ -n "$(jq -r '.photo // ""' "$f")" ]; then
  jq -r .photo "$f" | base64 -d > "$a/icons/$n" && chmod 0644 "$a/icons/$n"
  printf '[User]\nIcon=/var/lib/AccountsService/icons/%s\nSystemAccount=false\n' "$n" > "$a/users/$n"; chmod 0600 "$a/users/$n"
fi
# MySurf s'ouvre déjà connecté : le jeton de ce PC, lisible par son seul propriétaire
if jq -e '(.appareil // "") | test("^[0-9a-f]{64}$")' "$f" >/dev/null; then
  u=$(awk -F: -v n="$n" '$1==n{print $3}' "$r/etc/passwd"); g=$(awk -F: -v n="$n" '$1==n{print $4}' "$r/etc/passwd"); h="$r/var/home/$n"
  if [ -n "$u" ] && [ -d "$h" ] && [ ! -L "$h" ]; then
    for d in .config .config/foxcyan; do [ -d "$h/$d" ] || install -d -m 0700 -o "$u" -g "$g" "$h/$d"; done
    jq -c '{jeton:.appareil}' "$f" > "$h/.config/foxcyan/appareil.json"; chmod 0600 "$h/.config/foxcyan/appareil.json"; chown "$u:$g" "$h/.config/foxcyan/appareil.json"
  fi
fi
jq -c '{pseudo,nom,mail,pc}' "$f" > "$r/var/lib/foxcyanos/id.json"; chmod 0644 "$r/var/lib/foxcyanos/id.json"
rm -f "$f"
%end
FIN
# l'heure : une horloge déjà réglée par internet n'est plus remplacée par celle de la carte mère (décalée d'une heure ou deux si elle suit l'heure locale)
python3 - <<'FIN'
import glob, re
f = glob.glob("/usr/lib*/python3*/site-packages/pyanaconda/timezone.py")[0]; s = open(f).read()
if "is_system_clock_synchronized" not in s:
    a = '    cmd = "hwclock"\n    args = ["--hctosys"]\n'; assert s.count(a) == 1
    s = s.replace(a, '    # FoxcyanOS : heure déjà donnée par internet\n    import subprocess\n    if subprocess.run(["timedatectl", "show", "-p", "NTPSynchronized", "--value"], capture_output=True, text=True).stdout.strip() == "yes":\n        return\n\n' + a)
    compile(s, f, "exec"); open(f, "w").write(s)
FIN
