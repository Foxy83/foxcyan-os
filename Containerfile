# FoxcyanOS : une image système construite par-dessus Bazzite (Universal Blue, Fedora).
ARG BASE="ghcr.io/ublue-os/bazzite:stable"
FROM scratch AS ctx
COPY fabrique /fabrique
COPY systeme /systeme

FROM docker.io/library/golang:1.24-bookworm AS mybuild
COPY mybuild /mybuild
RUN apt-get update -qq && apt-get install -yqq python3-pip >/dev/null && pip install --break-system-packages -q ziglang==0.14.1 && ZIG=$(python3 -c "import ziglang,os;print(os.path.dirname(ziglang.__file__)+'/zig')") bash /mybuild/fabrique.sh && ZIG=$(python3 -c "import ziglang,os;print(os.path.dirname(ziglang.__file__)+'/zig')") bash /mybuild/boutique/fabrique.sh /mybuild/sortie

# MyDrop : le moteur de conversion (Filee, licence MIT), compilé depuis une version figée, et ses outils vérifiés
FROM mcr.microsoft.com/dotnet/sdk:10.0 AS mydrop
COPY fabrique/mydrop.sh /mydrop.sh
RUN bash /mydrop.sh

FROM ${BASE}
COPY --from=mydrop /sortie /usr/lib/foxcyanos/mydrop
COPY --from=mybuild --chmod=755 /mybuild/sortie/mybuild /mybuild/sortie/arcade /usr/bin/
ARG EDITION="foxcyanos"
ARG REGISTRE="ghcr.io/foxy83"
ARG VERSION="0.8"
RUN --mount=type=bind,from=ctx,source=/,target=/ctx \
    --mount=type=cache,dst=/var/cache \
    --mount=type=cache,dst=/var/log \
    --mount=type=tmpfs,dst=/tmp \
    EDITION="${EDITION}" REGISTRE="${REGISTRE}" VERSION="${VERSION}" bash /ctx/fabrique/fabrique.sh
RUN bootc container lint
