#!/bin/bash
# Fabrique Arcade et MyApps pour Windows et Linux. Il faut Go et Zig (ZIG=chemin). ESSAI=oui : version de test, adresses prises dans l'environnement.
set -e; cd "$(dirname "$0")"; ZIG=${ZIG:-/tmp/zig/ziglang/zig}; T=$(mktemp -d); S=${1:-../sortie-boutique}; mkdir -p "$S"; S=$(cd "$S"; pwd)
export CGO_ENABLED=0 GOARCH=amd64
for f in arcade apps; do
  N=$([ $f = arcade ] && echo Arcade || echo MyApps); V=$(cat VERSION-$f); L="-s -w -X main.face=$f -X main.version=$V -X main.essai=$ESSAI"
  python3 - "$T" $f $N $V <<'P'
import struct,sys
T,f,N,V=sys.argv[1:]; p=open(f'icone-{f}.png','rb').read(); open(T+'/i.ico','wb').write(struct.pack('<HHH',0,1,1)+struct.pack('<BBBBHHII',0,0,0,0,1,32,len(p),22)+p)
open(T+'/m.xml','w').write('<?xml version="1.0" encoding="UTF-8" standalone="yes"?><assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo><application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings><dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness><longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware></windowsSettings></application></assembly>')
v=V.replace('.',','); open(T+'/r.rc','w').write(f'1 ICON "i.ico"\n1 24 "m.xml"\n1 VERSIONINFO\nFILEVERSION {v},0\nPRODUCTVERSION {v},0\nBEGIN\nBLOCK "StringFileInfo"\nBEGIN\nBLOCK "040C04B0"\nBEGIN\nVALUE "FileDescription", "{N}"\nVALUE "ProductName", "{N}"\nVALUE "CompanyName", "Foxcyan"\nVALUE "FileVersion", "{V}"\nEND\nEND\nBLOCK "VarFileInfo"\nBEGIN\nVALUE "Translation", 0x40C, 1200\nEND\nEND\n')
P
  (cd $T; "$ZIG" rc /:output-format coff /:target x64 r.rc r.o >/dev/null); cp $T/r.o rsrc_windows_amd64.syso
  GOOS=windows go build -trimpath -buildvcs=false -ldflags "$L -H windowsgui" -o "$S/$N.exe" .; GOOS=linux go build -trimpath -buildvcs=false -ldflags "$L" -o "$S/${N,,}" .
done
rm -rf "$T" rsrc_windows_amd64.syso; ls -la "$S"
