# syntax=docker/dockerfile:1
# One image, every role. Pick roles at runtime with --target / SKEIN_TARGET.

# Bases are pinned by digest; Dependabot proposes new digests (ADR 0090).
FROM node:25-alpine@sha256:bdf2cca6fe3dabd014ea60163eca3f0f7015fbd5c7ee1b0e9ccb4ced6eb02ef4 AS web
ARG VERSION=dev
ENV VITE_SKEIN_VERSION=${VERSION}
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY api ../api
COPY web ./
RUN mkdir -p ../internal/webui/dist && npm run check && npm run build

FROM golang:1.26-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS server
ARG VERSION=dev
WORKDIR /src
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=web /src/internal/webui/dist ./internal/webui/dist
# Skein's own TMDB and fanart.tv project keys arrive as BuildKit secrets
# (never build args), so they reach only the binary: no layer, history or
# image config holds them. Without the secrets those providers are off
# unless SKEIN_TMDB_API_KEY / SKEIN_FANART_API_KEY are set at runtime.
# BuildKit's cache ignores secret contents, so KEYS_ID (a short one-way
# fingerprint of the keys, set by `make image`) keys the cache instead:
# changing or removing a key rebuilds this step.
ARG KEYS_ID=unset
RUN --mount=type=secret,id=tmdb_key,required=false \
    --mount=type=secret,id=fanart_key,required=false \
    echo "provider keys: ${KEYS_ID}"; \
    K=github.com/adamsih300u/skein/internal/providers/keys; \
    TMDB=$(cat /run/secrets/tmdb_key 2>/dev/null | tr -d ' \r\n"'"'"); \
    FANART=$(cat /run/secrets/fanart_key 2>/dev/null | tr -d ' \r\n"'"'"); \
    go build -trimpath \
    -ldflags "-s -w -X github.com/adamsih300u/skein/internal/version.Version=${VERSION} -X $K.builtinTMDB=$TMDB -X $K.builtinFanart=$FANART" \
    -o /out/skein ./cmd/skein


# --- FFmpeg: one pinned source for every image ------------------------------
# nyanmisaka's FFmpeg fork is plain FFmpeg plus Rockchip patches. Both images
# compile this exact commit, so the arg builder sees identical behaviour on
# amd64, arm64 and Rockchip. It has no release tags, so pins are commits. To
# bump: take new commits from `git ls-remote`, rebuild both targets, check the
# admin Transcode tab, then change the ARGs together.
FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e AS ff-base
ARG FFMPEG_REF=9f4b3ed30399f2fb84579c4597482940638e0442
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential git ca-certificates pkg-config nasm meson ninja-build xxd \
    libx264-dev libx265-dev libsvtav1enc-dev libmp3lame-dev libzimg-dev libva-dev libdav1d-dev libchromaprint-dev \
 && rm -rf /var/lib/apt/lists/*
COPY docker/build-ffmpeg.sh /usr/local/bin/

FROM ff-base AS ff-generic
ARG FFMPEG_REF
RUN build-ffmpeg.sh generic "$FFMPEG_REF"

FROM ff-base AS ff-rockchip
ARG FFMPEG_REF
ARG MPP_REF=848b885f95587994a53216e435f650041a894e31
ARG RGA_REF=1d330cc28551943bed3380261a5a9c6fbd58ff53
RUN apt-get update && apt-get install -y --no-install-recommends \
    cmake libdrm-dev \
 && rm -rf /var/lib/apt/lists/*
RUN build-ffmpeg.sh rockchip "$FFMPEG_REF" "$MPP_REF" "$RGA_REF"

# --- Runtime ----------------------------------------------------------------
FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e AS runtime
LABEL org.opencontainers.image.source="https://github.com/adamsih300u/skein-media-server" \
      org.opencontainers.image.licenses="AGPL-3.0"
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates tzdata wget libx264-164 libx265-199 libsvtav1enc1 libmp3lame0 libzimg2 libdav1d6 libchromaprint1 libva2 libva-drm2 libdrm2 \
 && rm -rf /var/lib/apt/lists/*
# pg_dump and pg_restore for backups (ADR 0060, 0061). They must be as new as
# the Postgres server, and bookworm ships 15, so the image takes them from PGDG.
# PG_MAJOR is the newest major the image supports. A client reads older servers.
ARG PG_MAJOR=18
RUN apt-get update && apt-get install -y --no-install-recommends gnupg \
 && wget -qO- https://www.postgresql.org/media/keys/ACCC4CF8.asc | gpg --dearmor -o /usr/share/keyrings/pgdg.gpg \
 && echo "deb [signed-by=/usr/share/keyrings/pgdg.gpg] https://apt.postgresql.org/pub/repos/apt bookworm-pgdg main" > /etc/apt/sources.list.d/pgdg.list \
 && apt-get update && apt-get install -y --no-install-recommends postgresql-client-${PG_MAJOR} \
 && apt-get purge -y gnupg && apt-get autoremove -y \
 && rm -rf /var/lib/apt/lists/*
RUN useradd -M -u 1000 skein \
 && mkdir -p /config /backups && chown skein /config /backups
COPY --from=server /out/skein /usr/local/bin/skein
USER skein
VOLUME ["/config"]
EXPOSE 8096
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8096/healthz || exit 1
ENTRYPOINT ["skein"]
CMD ["--target=all"]

# `docker build --target rockchip`: RK3588 hardware encode (arm64).
FROM runtime AS rockchip
USER root
COPY --from=ff-rockchip /opt/ff/ /
RUN ldconfig
USER skein

# Default image (last stage): CPU everywhere, VAAPI on amd64 Intel GPUs.
# The Intel VA driver exists for amd64 only.
FROM runtime AS default
USER root
COPY --from=ff-generic /opt/ff/ /
RUN ldconfig \
 && if [ "$(dpkg --print-architecture)" = amd64 ]; then \
      apt-get update && apt-get install -y --no-install-recommends intel-media-va-driver vainfo \
      && rm -rf /var/lib/apt/lists/*; \
    fi
USER skein

# `docker build --target speech`: the default image plus the speech engine
# (ADR 0050). amd64 workers run it so a title is heard on the node. The Go
# binary is unchanged: the entrypoint starts the engine beside it. Python
# comes from the same Debian release, so its libraries match this image.
FROM python:3.12-slim-bookworm@sha256:44cf1793efa7c7a476bb0f2cff81443f4a072c90c1cb127e2924933daa3e8c64 AS speech-py
COPY docker/speech/requirements.txt /tmp/
RUN pip install --no-cache-dir --target /opt/speech-site -r /tmp/requirements.txt

FROM default AS speech
USER root
RUN apt-get update && apt-get install -y --no-install-recommends libexpat1 libsqlite3-0 libffi8 libssl3 \
 && rm -rf /var/lib/apt/lists/* \
 && mkdir -p /models && chown skein /models
COPY --from=speech-py /usr/local/bin/python3.12 /usr/local/bin/python3.12
COPY --from=speech-py /usr/local/lib/libpython3.12.so.1.0 /usr/local/lib/
COPY --from=speech-py /usr/local/lib/python3.12 /usr/local/lib/python3.12
COPY --from=speech-py /opt/speech-site /opt/speech-site
COPY docker/speech/server.py /opt/speech/server.py
COPY docker/speech/worker-entry.sh /usr/local/bin/worker-entry
RUN ldconfig
ENV PYTHONPATH=/opt/speech-site PYTHONUNBUFFERED=1 HOME=/tmp SKEIN_SPEECH_URL=http://127.0.0.1:8000
USER skein
VOLUME ["/models"]
ENTRYPOINT ["worker-entry"]

# Last stage, so a build without --target stays the default image.
FROM default
