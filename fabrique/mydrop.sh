#!/usr/bin/env bash
# Prépare le moteur de MyDrop dans /sortie.
set -euxo pipefail
apt-get update -qq; apt-get install -yqq git curl xz-utils >/dev/null
v=992450ee54d3f5cc59d399ebf2650e664587ffab # Filee 2.8.0
git init -q /filee; cd /filee; git fetch -q --depth 1 https://github.com/KnifeLemon/Filee "$v"; git checkout -q FETCH_HEAD; [[ "$(git rev-parse HEAD)" == "$v" ]]
dotnet publish src/Filee.Cli -c Release -r linux-x64 --self-contained true -p:PublishReadyToRun=false -p:DebugType=none -p:GenerateDocumentationFile=false -o /sortie
mkdir -p /sortie/licences /sortie/engines/{rhwp,7zip,pandoc}; cp LICENSE THIRD-PARTY-NOTICES* /sortie/licences/
prend() { curl -fsSL --retry 5 --retry-all-errors "$1" -o "/tmp/$3"; echo "$2  /tmp/$3" | sha256sum -c -; }
prend https://github.com/edwardkim/rhwp/releases/download/v0.8.7/rhwp-v0.8.7-linux-x86_64.tar.gz f1e541a25cfe76b6bc1daf18bf9c1f9a5ac5e03e2c01b188daaf54107214f631 r.tgz
prend https://github.com/ip7z/7zip/releases/download/26.06/7z2606-linux-x64.tar.xz 2b539cf067b2ad48e1baa5093dbaa8818b73542d1222a0ffde9dc5f2922ea62e z.txz
prend https://github.com/jgm/pandoc/releases/download/3.14/pandoc-3.14-linux-amd64.tar.gz c5f4720cdefb3f7bdc5d07202ef579feef0d1370773c873804dd8fdaa8c4f1b8 p.tgz
tar xzf /tmp/r.tgz --no-same-owner --strip-components=1 -C /sortie/engines/rhwp rhwp/rhwp rhwp/LICENSE
tar xJf /tmp/z.txz --no-same-owner -C /sortie/engines/7zip 7zzs License.txt
tar xzf /tmp/p.tgz --no-same-owner --strip-components=2 -C /sortie/engines/pandoc pandoc-3.14/bin/pandoc
chown -R root:root /sortie; chmod -R u+rwX,go+rX,go-w /sortie; chmod 755 /sortie/filee-cli /sortie/engines/{rhwp/rhwp,7zip/7zzs,pandoc/pandoc}; du -sh /sortie
