# 0078. Admins pause conversion

- Status: Accepted
- Date: 2026-12-14

## Context
A conversion queue can hold hundreds of files and run for days. Admins need to stop it without removing jobs, for example to free the workers or the NFS server. ADR 0074 has no stop.

## Decision
One server-wide switch, `convert_state.paused`. While it is on, the claim query returns no job, so no worker takes new work. A running job finishes: stopping it throws away hours of encoding. Queued jobs keep their place. A job whose worker went silent is not reclaimed while paused. Auto-queue keeps adding episodes, and they wait.

Admins switch it with `PUT /convert/pause`. `GET /convert/queue` returns `paused`. Web shows Pause and Resume above the queue.

## Consequences
- Pause takes effect after the running jobs end, which can be hours.
- A pause survives a restart, because it is stored in Postgres.
- Stopping a running job is not part of this ADR. It needs a worker cancel path.
- Other clients stay on web for conversion admin (ADR 0074).
