# syntax=docker/dockerfile:1
# One image, every role. Pick roles at runtime with --target / SKEIN_TARGET.

FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY api ../api
COPY web ./
RUN mkdir -p ../internal/webui/dist && npm run check && npm run build

FROM golang:1.26-alpine AS server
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

FROM alpine:3
# ffmpeg is the transcode engine; swap for jellyfin-ffmpeg when hw accel lands.
RUN apk add --no-cache ffmpeg ca-certificates tzdata \
 && adduser -D -H -u 1000 skein \
 && mkdir -p /config && chown skein /config
COPY --from=server /out/skein /usr/local/bin/skein
USER skein
VOLUME ["/config"]
EXPOSE 8096
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8096/healthz || exit 1
ENTRYPOINT ["skein"]
CMD ["--target=all"]
