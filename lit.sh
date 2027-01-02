# lit.sh <run> : attend, puis range journaux et photos
R=$1; for i in $(seq 1 ${2:-35}); do s=$(gh api repos/Foxy83/foxcyan-os/actions/runs/$R -q .status); [ "$s" = completed ] && break; sleep 15; done; echo "$s"; mkdir -p /tmp/gv
for j in $(gh api repos/Foxy83/foxcyan-os/actions/runs/$R/jobs -q '.jobs[].id'); do gh api repos/Foxy83/foxcyan-os/actions/jobs/$j/logs > /tmp/gv/$j.log 2>/dev/null; python3 - /tmp/gv/$j.log <<'P'
import sys,re,base64
t=open(sys.argv[1],errors='replace').read(); api=re.search(r'system-images;android-(\d+)',t); api=api[1] if api else '?'; L=[re.sub(r'^\S+Z ','',l) for l in t.split('\n')]; n=None; d=''
print('=== API',api)
def g():
    if n and d: open(f'/tmp/gv/{api}-{n}','wb').write(base64.b64decode(d))
for l in L:
    m=re.match(r'=PHOTO= (\S+)',l)
    if m or l.startswith('=FIN='): g(); n=m[1] if m else None; d=''
    elif n and re.fullmatch(r'[A-Za-z0-9+/=]+',l.strip()): d+=l.strip()
s=t.find('monkey'); 
i=next((i for i,l in enumerate(L) if l.startswith('touche ') ),0)
for l in L[i:]:
    if l.startswith('##[group]Run python3'): break
    if not re.search(r'site-packages|\^\^\^|^    |^  File|~~~',l): print(l[:260])
P
done; ls /tmp/gv
