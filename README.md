# Skein

A Docker-native media server that scales from one container on a NAS to
separately scaled services on Kubernetes. Speaks the Jellyfin API so
existing Jellyfin clients work, and ships its own web client.

## Quick start

```sh
make image
SKEIN_MEDIA=/path/to/media docker compose up -d
```

Open http://localhost:8096/web/, create the admin account, then add a
library under **Libraries**. Folders are paths as the container sees them
(`/media/Movies`, `/media/TV`). Jellyfin apps can connect to the same
address and sign in with the same account.

### Media on NFS

`compose.nfs.yaml` has Docker mount NFS exports read-only at `/mnt/movies`
and `/mnt/tv`, so the host needs no fstab entries. Put this in `.env`
(gitignored) and `docker compose up -d` uses it:

```sh
COMPOSE_FILE=compose.yaml:compose.nfs.yaml
SKEIN_NFS_SERVER=nas.local
SKEIN_NFS_MOVIES=/export/Movies   # default /storage/Movies
SKEIN_NFS_TV=/export/TV           # default /storage/TV
```

## Layout

| Path | What |
|---|---|
| `api/openapi/skein.yaml` | The native API contract. Go types + strict server interface and TS types are generated from it. |
| `cmd/skein` | The single binary. `--target` picks roles. |
| `internal/db` | Postgres pool, embedded migrations (advisory-locked, safe from every pod), SQL in `queries/`, sqlc output in `dbq/`. |
| `internal/media` | Shared domain vocabulary: item kinds, streams. |
| `internal/auth` | argon2id passwords, hashed session tokens, short in-memory token cache. |
| `internal/catalog` | The one read/write layer over libraries and items, used by every API surface. |
| `internal/scanner` | Walk, name parsing, ffprobe pool, incremental diff, batched upserts, job queue. |
| `internal/services` | The service bundle handed to each API surface. |
| `internal/api/native` | Native API under `/api/v1` (implements the generated strict interface). |
| `internal/compat/jellyfin` | Jellyfin wire format adapter. Nothing Jellyfin-shaped leaks past it. |
| `internal/webui` | Embeds the built web client and serves it at `/web/`. |
| `web/` | Svelte 5 + TypeScript client. `src/lib/api/schema.gen.ts` is generated. |

## How it scales

- **API pods are stateless.** Sessions live in Postgres; each pod caches validated tokens for 30 s.
- **Scanners cooperate.** Scan jobs are claimed with `FOR UPDATE SKIP LOCKED`; requests for a library
  already queued coalesce, and a library is never scanned by two processes at once. A scanner that dies
  stops heartbeating and its job is reclaimed after 2 minutes.
- **Rescans are cheap.** Files whose size and mtime are unchanged are neither probed nor rewritten.
- **Migrations are safe to run from every pod** under a Postgres advisory lock.

## Build

Go and sqlc run inside Docker, so the host needs Docker and Node 20.19+.
Use `make GO=go ...` if Go is installed locally.

```sh
make gen           # regenerate SQL, Go and TS code after editing queries or the OpenAPI spec
make web           # type-check and build the web client
make test          # go vet + go test
make image         # build skein:dev
make sample-media  # tiny test videos in data/media
make smoke         # end-to-end run on :18096 (delete data/smoke first for a fresh database)
```

## Web client dev loop

```sh
docker compose up -d          # backend on :8096
cd web && npm run dev         # Vite on :5173, proxies /api to the backend
```

## Roles

```sh
skein --target=all                 # everything in one process
skein --target=api                 # stateless API pods
skein --target=scanner             # library scanners
skein --target=transcode           # ffmpeg workers (Milestone 2)
```

## Configuration

| Flag | Env | Default |
|---|---|---|
| `--database-url` | `SKEIN_DATABASE_URL` | required |
| `--listen` | `SKEIN_LISTEN` | `:8096` |
| `--data-dir` | `SKEIN_DATA_DIR` | `/config` |
| `--server-name` | `SKEIN_SERVER_NAME` | hostname |
| `--target` | `SKEIN_TARGET` | `all` |
| `--db-max-conns` | `SKEIN_DB_MAX_CONNS` | pgx default |
| `--scan-workers` | `SKEIN_SCAN_WORKERS` | CPU count |
| `--ffprobe` | `SKEIN_FFPROBE` | `ffprobe` |
