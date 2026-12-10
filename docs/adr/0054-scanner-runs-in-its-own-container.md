# 0054. The scanner can run in its own container

- Status: Accepted
- Date: 2026-12-10

## Context
`--target=all` runs the web server, scans and ffprobe in one process. A scan competes with playback and the web UI for CPU. Roles already exist (`api`, `catalog`, `scanner`, `transcode`). Scan requests already pass through Postgres (`ClaimScan`), so the API never calls the scanner directly. One thing blocked a split: the language job loop ran in the `scanner` role, but speech workers dial the `api` role and the loop needs their pool.

## Decision
- The `scanner` role runs alone in its own container. It holds the library walk, ffprobe, tag writing and scan schedules.
- The language job loop runs in the `api` role, where the worker pool lives. A scanner-only process runs it only when `SKEIN_SPEECH_URL` is set.
- `compose.split.yaml` is the opt-in layout. `all` stays the default.
- The scanner container is a server role, not a worker. It uses Postgres. Workers still do not.
- Person lookups stay in `catalog` on the server and never move to workers.

## Consequences
- A scan can no longer slow playback or the web UI. Cap the scanner with `SKEIN_SCANNER_CPUS`.
- The scanner and the API share `/config` for artwork. Both containers mount it.
- The API keeps its media mount for direct play and transcode.
- A Videos library with NFO editing needs the read-write mount on the scanner container, because it writes the tags.
- Moving ffprobe and marker analysis to workers is a later ADR.
