#!/bin/bash
# Fabrique MyBuild pour Windows et Linux. Il faut Go et Zig (ZIG=chemin).
set -e; cd "$(dirname "$0")"; ZIG=${ZIG:-/tmp/zig/ziglang/zig}; T=$(mktemp -d)
python3 - "$T" <<'P'
import struct,zlib,sys
T=sys.argv[1]; V=__import__('re').search(r'const version = "([\d.]+)"',open('main.go').read())[1]; b=open('icone.png','rb').read()
def ico(p): return struct.pack('<HHH',0,1,1)+struct.pack('<BBBBHHII',0,0,0,0,1,32,len(p),22)+p
open(T+'/mybuild.ico','wb').write(ico(b))
N=220*1024; reste=b[33:]; d=N-33-12-len(reste); t=b'tEXt'+(b'MYBUILD-ICONE-RESERVEE'+struct.pack('<I',N)).ljust(d,b'.')
p=b[:33]+struct.pack('>I',d)+t+struct.pack('>I',zlib.crc32(t))+reste; assert len(p)==N and p[41:63]==b'MYBUILD-ICONE-RESERVEE'
open(T+'/coquille.ico','wb').write(ico(p))
M='<?xml version="1.0" encoding="UTF-8" standalone="yes"?><assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0"><trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges><requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo><application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings><dpiAwareness xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">PerMonitorV2, PerMonitor</dpiAwareness><longPathAware xmlns="http://schemas.microsoft.com/SMI/2016/WindowsSettings">true</longPathAware></windowsSettings></application></assembly>'
open(T+'/m.xml','w').write(M)
for n,d in (('mybuild','MyBuild, compile les projets MyGit'),('coquille','Application')):
    plus='' if n=='mybuild' else 'VALUE "Reserve", "%s"\n'%('.'*2600)
    v='1 VERSIONINFO\nFILEVERSION '+V.replace('.',',')+',0\nPRODUCTVERSION '+V.replace('.',',')+',0\nBEGIN\nBLOCK "StringFileInfo"\nBEGIN\nBLOCK "040C04B0"\nBEGIN\nVALUE "FileDescription", "%s"\nVALUE "ProductName", "%s"\nVALUE "CompanyName", "%s"\nVALUE "FileVersion", "@V@"\nPLUS\nEND\nEND\nBLOCK "VarFileInfo"\nBEGIN\nVALUE "Translation", 0x40C, 1200\nEND\nEND\n'%(d,'MyBuild' if n=='mybuild' else d,'Foxcyan' if n=='mybuild' else 'MyBuild')
    v=v.replace('PLUS\n',plus).replace('@V@',V); open(f'{T}/{n}.rc','w').write(f'1 ICON "{n}.ico"\n1 24 "m.xml"\n'+v)
P
(cd $T; for n in mybuild coquille; do "$ZIG" rc /:output-format coff /:target x64 $n.rc $n.o >/dev/null; done)
cp $T/coquille.o coquille/rsrc_windows_amd64.syso; cp $T/mybuild.o rsrc_windows_amd64.syso
export CGO_ENABLED=0 GOARCH=amd64; F="-trimpath -buildvcs=false"
GOOS=windows go build $F -ldflags "-s -w -H windowsgui" -o $T/c.exe ./coquille; GOOS=linux go build $F -ldflags "-s -w" -o $T/c ./coquille
gzip -9nc $T/c.exe > coquille/coquille.exe.gz; gzip -9nc $T/c > coquille/coquille-linux.gz
mkdir -p sortie; GOOS=windows go build $F -ldflags "-s -w -H windowsgui" -o sortie/MyBuild.exe .; GOOS=linux go build $F -ldflags "-s -w" -o sortie/mybuild .
rm -rf $T; ls -la sortie
# la même fabrication pour la page de MyGit
rm -rf sortie/web; mkdir -p sortie/web; GOOS=js GOARCH=wasm go build $F -ldflags "-s -w" -o sortie/web/f.wasm ./wasm; gzip -9nc sortie/web/f.wasm > sortie/web/fabrique.wasm.gz; rm sortie/web/f.wasm
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" sortie/web/; cp coquille/coquille.exe.gz coquille/coquille-linux.gz ui/atelier.js ui/atelier.css ui/cube.js sortie/web/; (cd sortie/web; mv fabrique.wasm.gz fabrique.bin; mv coquille.exe.gz coquille-windows.bin; mv coquille-linux.gz coquille-linux.bin); ls -la sortie/web
