# 0056. A remote scanner works through the API

- Status: Accepted
- Date: 2026-12-10

## Context
ADR 0054 lets the scanner run in its own container, but it still opens Postgres. Postgres stays on the main node's private network. A scanner on another machine has no path to it. The scanner package (about 4,300 lines) writes through Postgres transactions for every library kind.

## Decision
- The scanner is a role of the core image. No new image and no new node type.
- The role has two modes. With no `SKEIN_API_URL`, it runs inside the server and uses the database in process. With `SKEIN_API_URL` and a worker key, it holds no database connection and works through the API.
- One code path serves both modes. The scanner talks to a `Store` interface. A local `Store` calls the database. A remote `Store` calls the API.
- The scanner reads and computes. It claims a scan, lists known file state, walks folders, parses names, runs ffprobe and extracts cover art.
- The server validates and writes. The scanner sends typed batches. The server assigns IDs, runs the transactions and removes missing items.
- Cover art travels as bytes. The API stores it under its own `/config`.
- The scanner polls the API for a queued scan and sends a heartbeat. A scan whose heartbeat stops returns to the queue.
- Tag writing stays on the API node, which holds the read-write mount.
- The wire contract goes into `api/openapi/skein.yaml` first, under the `worker` key scope. One worker key serves every remote role.
- Probing uses the existing paths (ADR 0055): workers when the scanner runs beside the API, local ffprobe in a remote scanner.

## Consequences
- Postgres needs no exposed port. A scanner on any machine needs the API URL, a key and the media mounts.
- The remote scanner needs no shared `/config`.
- Write logic moves behind the `Store` seam: video, music, books and extras each get one batch type. This is the bulk of the work.
- Each batch is a network call. Batches stay at 200 items, as today.
