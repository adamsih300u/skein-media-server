# 0011. Transcode workers behind one URL; shared state in Postgres

- Status: Accepted
- Date: 2026-12-07

## Context
Users reach Skein through one address and port. HLS sessions and watch-together
rooms live in one process's memory, so a second replica cannot answer for them,
and an `api` process without the `transcode` role offers no stream at all.

## Decision
Any `api` process accepts any request. Postgres records who is doing what, and
`api` forwards media requests to the worker that owns the session.

- **Workers** register address, working encoders, load and free scratch, and
  send a heartbeat. They are never exposed outside the cluster and accept only
  requests carrying the cluster secret. `api` authenticates the user.
- **Sessions** are rows: job description and assigned worker. `api` picks a
  worker by capability, then load. No sticky sessions at the load balancer.
- **Rooms** are rows stamped with the database clock. Changes fan out with
  LISTEN/NOTIFY, so members may be connected to different `api` processes.
- **Files:** workers need the media (read-only) and their own scratch. `api`
  and `catalog` share `/config`.
- **Failover:** when a worker stops answering, the session moves to another
  with the same encoder. Otherwise the client asks for a new plan.
- **One container** (`all`) uses the same records with no network hop.

## Consequences
- One URL, a plain load balancer, and no new service to run. NATS and Valkey,
  mentioned in 0001, stay out until Postgres is shown to be the limit.
- Media bytes cross the network twice when `api` and worker are on different
  nodes.
- LISTEN needs a direct database connection, not a transaction pooler.
- Still to be tested: whether players survive a mid-film worker change. If they
  do not, failover becomes a new plan from the client.
