# FoxcyanOS : une image système construite par-dessus Bazzite (Universal Blue, Fedora).
ARG BASE="ghcr.io/ublue-os/bazzite:stable"
FROM scratch AS ctx
COPY fabrique /fabrique
COPY systeme /systeme

FROM ${BASE}
ARG EDITION="foxcyanos"
ARG REGISTRE="ghcr.io/foxy83"
ARG VERSION="0.1.1"
RUN --mount=type=bind,from=ctx,source=/,target=/ctx \
    --mount=type=cache,dst=/var/cache \
    --mount=type=cache,dst=/var/log \
    --mount=type=tmpfs,dst=/tmp \
    EDITION="${EDITION}" REGISTRE="${REGISTRE}" VERSION="${VERSION}" bash /ctx/fabrique/fabrique.sh
RUN bootc container lint
