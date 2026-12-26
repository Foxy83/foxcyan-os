#!/bin/bash
# Compile chaque projet d'essai avec MyBuild, avec les outils officiels téléchargés pour de vrai, puis lance le résultat.
M=$1; cd "$(dirname "$0")/essais"; mkdir -p ../vues; export MYBUILD_PROPRE=1 PYTHONIOENCODING=utf-8; W=$(uname -s | grep -qi mingw && echo 1)
S=linux; [ $W ] && S=windows; J=../vues/$S.txt; : > $J
for d in gogo c1 cpp2 cm rou net py nod site; do rm -f ../$d.zip; if [ $W ]; then 7z a -bd -bso0 ../$d.zip ./$d; else zip -qr ../$d.zip $d; fi
  c=$S; case $d in gogo|c1|cm|net) c=windows,linux;; site) c=windows,linux,android;; esac
  echo "=== $d ($c)" >> $J; "$M" --compile ../$d.zip $c > ../l.txt 2>&1; echo "code $?" >> $J; tail -n 14 ../l.txt >> $J
done
if [ $W ]; then D=$(cygpath "$USERPROFILE")/Downloads/MyBuild; else D=~/Downloads/MyBuild; [ -d "$D" ] || D=$(xdg-user-dir DOWNLOAD)/MyBuild; fi
echo "=== lancés" >> $J; for f in "$D"/{gogo,c1,cpp2,cm,rou,net,py}/*; do case "$f" in *.exe) [ $W ] || continue;; *) [ $W ] && continue;; esac; echo "$(basename "$f") : $(timeout 60 "$f" 2>&1 | head -2 | tr '\r\n' '  ')" >> $J; done
cat $J; cp "$D"/site/* ../vues/ 2>/dev/null; ls "$D"/*
