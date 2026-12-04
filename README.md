# Skein

A Docker-native media server that scales from one container on a NAS to
separately scaled services on Kubernetes. Speaks the Jellyfin API so
existing Jellyfin clients work, and ships its own web client.

## Layout

| Path | What |
|---|---|
| `api/openapi/skein.yaml` | The native API contract. Go and TS types are generated from it. |
| `cmd/skein` | The single binary. `--target` picks roles. |
| `internal/roles` | Role parsing (`all`, `api`, `catalog`, `scanner`, `transcode`). |
| `internal/api/native` | Native API under `/api/v1`. |
| `internal/compat/jellyfin` | Jellyfin wire format adapter. Nothing Jellyfin-shaped leaks past it. |
| `internal/apitypes` | Generated Go types. Do not edit. |
| `internal/webui` | Embeds the built web client and serves it at `/web/`. |
| `web/` | Svelte 5 + TypeScript client. `src/lib/api/schema.gen.ts` is generated. |

## Build

Go runs inside Docker, so the host needs Docker and Node 20.19+.
Use `make GO=go ...` if Go is installed locally.

```sh
make gen     # regenerate Go + TS types after editing the OpenAPI spec
make web     # type-check and build the web client
make test    # go vet + go test
make image   # build skein:dev
docker compose up
```

Then open http://localhost:8096/web/.

## Web client dev loop

```sh
docker compose up -d          # backend on :8096
cd web && npm run dev         # Vite on :5173, proxies /api to the backend
```

## Roles

```sh
skein --target=all                 # everything in one process
skein --target=api                 # stateless API pods
skein --target=transcode           # ffmpeg workers
```

Config via flags or `SKEIN_LISTEN`, `SKEIN_DATA_DIR`, `SKEIN_SERVER_NAME`, `SKEIN_TARGET`.
