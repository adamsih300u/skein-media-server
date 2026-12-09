# 0042. Transcode workers share Postgres and the media; api forwards sessions

- Status: Superseded by 0043 (how workers report, and the Postgres access)
- Date: 2026-12-09

## Context
ADR 0011 describes workers behind one URL. The sessions lived in one process, so a second process could not help. The Devbox is busy with other work, and an ARM64 board can take streams.

## Decision
- A process with the `transcode` role and `SKEIN_ADVERTISE_URL` reports to `transcode_workers` every 10 seconds: URL, encoder, active sessions. A worker is live for 30 seconds after its last report.
- A process with the `api` role and `SKEIN_CLUSTER_SECRET` starts each session on the least busy live worker. Its own transcoder joins the list. A worker wins a tie. A worker that refuses or does not answer is skipped.
- The api process records the session in `transcode_sessions`, then forwards each file request to that worker. The worker checks the user and item, as before.
- Requests between processes carry `Authorization: Bearer <secret>`. Without the secret, no worker handler runs.
- Workers read the same media paths and the same Postgres. They are on a trusted network.
- A worker that stops answering gives the player a 502. The player starts the video again, and the new session goes to another worker.

## Consequences
- Segments pass through the api process. Media crosses the network twice.
- You open Postgres to each worker and keep the secret private.
- Parked sessions do not move between workers.
- Workers do not yet show in Admin.
- Changing the secret scheme means a new ADR.
