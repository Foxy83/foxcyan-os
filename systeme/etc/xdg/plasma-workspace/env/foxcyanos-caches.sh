# Lu juste avant le bureau. Les fichiers du système ont toujours la même date : après une mise à jour, le bureau croirait
# ses anciens caches encore bons et ne verrait ni la nouvelle barre, ni les nouvelles applis. On les vide une fois par version.
_fx_c="${XDG_CACHE_HOME:-$HOME/.cache}"; _fx_n=$(cat /usr/share/foxcyanos/edition /usr/share/foxcyanos/fabrication 2>/dev/null | cksum | tr -d ' ')
if [ -n "$_fx_n" ] && [ "$(cat "$_fx_c/foxcyanos/systeme" 2>/dev/null)" != "$_fx_n" ]; then
  rm -rf "$_fx_c"/ksycoca6* "$_fx_c"/plasma* "$_fx_c"/qmlcache "$_fx_c"/kwin "$_fx_c"/plasmashell "$_fx_c"/systemsettings "$_fx_c"/krunner "$_fx_c"/icon-cache.kcache "$_fx_c"/ksplashqml "$_fx_c"/kcmshell6
  mkdir -p "$_fx_c/foxcyanos" && printf '%s' "$_fx_n" > "$_fx_c/foxcyanos/systeme"
fi
unset _fx_c _fx_n
