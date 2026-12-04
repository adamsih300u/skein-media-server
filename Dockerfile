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
RUN go build -trimpath \
    -ldflags "-s -w -X github.com/adamsih300u/skein/internal/version.Version=${VERSION}" \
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
