# 0043. Workers report to the api over HTTP and hold no database connection

- Status: Superseded by 0044
- Date: 2026-12-09

## Context
ADR 0042 had each worker write its heartbeat to Postgres. That needs Postgres open to every worker machine.

## Decision
- A worker starts with `SKEIN_API_URL`, `--target transcode`, `SKEIN_CLUSTER_SECRET` and `SKEIN_ADVERTISE_URL`. It never opens Postgres.
- Every 10 seconds the worker sends `POST /cluster/v1/workers` to the api process with the cluster secret. The api process records the worker in `transcode_workers`.
- The answer carries the admin's transcode settings (look-ahead and encoder). The worker applies them. Until the first answer it uses its own defaults.
- The api process keeps the session table. Workers do not read it.
- Admin > Workers lists this server's transcoder and every worker, live or silent. Admin removes a silent one.
- A process started without `SKEIN_API_URL` keeps the ADR 0042 behavior, so the Devbox needs no change.
- Worker names must be unique. Set `SKEIN_SERVER_NAME` on each worker.

## Consequences
- You do not open Postgres to any worker.
- A worker needs a route to the api process. It must stay reachable from the api process at its advertised URL.
- ADR 0042 is superseded for how workers report and what they need. Its routing, forwarding and failover stand.
- Changing the secret scheme means a new ADR.
