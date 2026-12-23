# Skein

A Docker-native media server that scales from one container on a NAS to
separately scaled services on Kubernetes. Speaks the Jellyfin API so
existing Jellyfin clients work, and ships its own web client.

## Quick start

```sh
make image
SKEIN_MEDIA=/path/to/media docker compose up -d
```

Open http://localhost:8096/web/ and create the admin account. Setup asks
for a one-time **setup code**, so nobody else on the network can claim a
fresh server: it is in the log (`docker compose logs skein | grep setup_code`)
and in `setup-code` in the data folder. Then add a library under **Admin**. Folders are paths as the container sees them
(`/media/Movies`, `/media/TV`). Jellyfin apps can connect to the same
address and sign in with the same account.

### Published images

Every push to `main` that passes the tests publishes
`ghcr.io/adamsih300u/skein-media-server`:

| Tag | For |
|---|---|
| `latest`, `sha-<commit>` | AMD64 and ARM64 (CPU encoding; VAAPI on AMD64 GPUs) |
| `rockchip`, `rockchip-sha-<commit>` | RK3588 hardware encoding (ARM64, vendor kernel) |

To run one instead of building, set `SKEIN_IMAGE` in `.env`, then:

```sh
docker compose pull && docker compose up -d --no-build
```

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

Linux reads only 128 KB ahead on NFS mounts, so while converting a video
Skein reads the file ahead of ffmpeg itself, several reads at once. This needs
no host settings. Direct play does not do it yet: if that is slow, raising
`/sys/class/bdi/<device>/read_ahead_kb` on the Docker host (the device is in
`/proc/self/mountinfo`) may help. The value resets when the share is remounted.

## Layout

| Path | What |
|---|---|
| `api/openapi/skein.yaml` | The native API contract. Go types + strict server interface and TS types are generated from it. |
| `cmd/skein` | The single binary. `--target` picks roles. |
| `internal/db` | Postgres pool, embedded migrations (advisory-locked, safe from every pod), SQL in `queries/`, sqlc output in `dbq/`. |
| `internal/media` | Shared domain vocabulary: item kinds, streams. |
| `internal/auth` | argon2id passwords, hashed session tokens, short in-memory token cache, setup code, account admin, login throttle. |
| `internal/catalog` | The one read/write layer over libraries and items, used by every API surface. |
| `internal/scanner` | Walk, name parsing, ffprobe pool, incremental diff, batched upserts, job queue. |
| `internal/services` | The service bundle handed to each API surface. |
| `internal/api/native` | Native API under `/api/v1` (implements the generated strict interface). |
| `internal/compat/jellyfin` | Jellyfin wire format adapter. Nothing Jellyfin-shaped leaks past it. |
| `internal/webui` | Embeds the built web client and serves it at `/web/`. |
| `web/` | Svelte 5 + TypeScript client. `src/lib/api/schema.gen.ts` is generated. |

## Roku
See [Skein for Roku](docs/roku.md).

## Scanning and sync
Timed scans, the Sonarr and Radarr webhook, and watched-mark sync with Jellyfin
and Emby are covered in [docs/sync.md](docs/sync.md).

## Users and privacy

- **Accounts.** Admins add users under **Admin > Users** and choose which libraries each one sees
  (all by default, including libraries added later). Disabling a user or resetting their password
  signs them out on every device; changing your own password signs out your other devices.
- **Per-user data.** Watched state and favorites belong to one user. Nobody else, admins included,
  sees or changes them through the API.
- **Enforced by Postgres.** Every user request runs in a transaction as the `skein_user` role with
  row-level security: hidden libraries, their items and other users' data are invisible to it, so a
  missed filter in the code can't leak them. Items in hidden libraries answer 404, never 403.
  Background workers (scanner, art) run as the owning role. The database user needs `CREATEROLE`
  the first time migrations run (the stock Postgres image's user has it).
- **Sign-in throttle.** 10 failures for one name from one address, or 50 from one address, in
  15 minutes return 429 with `Retry-After`. Behind a reverse proxy, set `SKEIN_TRUSTED_PROXIES`
  so the real client address is used.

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
make test-db       # database tests (RLS, accounts) against a throwaway Postgres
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
| `--subtitles-ahead` | `SKEIN_SUBTITLES_AHEAD` | `true` |
| `--ffprobe` | `SKEIN_FFPROBE` | `ffprobe` |
| `--trusted-proxies` | `SKEIN_TRUSTED_PROXIES` | none |
| (compose) | `SKEIN_UID` / `SKEIN_GID` | `1000` |

## License

Skein is licensed under the [GNU AGPL v3.0](LICENSE). If you run a modified
version as a network service, the AGPL requires you to offer its source to
your users. Third-party components, FFmpeg source pins and data-provider
attribution are listed in [NOTICE](NOTICE).
