# 0061. Postgres 18, and a major upgrade needs no manual dump

- Status: Proposed
- Date: 2026-12-11

## Context
A Postgres major cannot open the data folder of an older major. Swapping the image tag leaves the database container stopped. The server container cannot change the database container.

Postgres supports a major for five years. Version 16 ends in November 2028. Version 18 ends in November 2030. Version 19.0 is new and has few patch releases. `make test-db` passes on 18 and 19.

ADR 0060 gives a backup that restores into a newer major. That path is safe but manual. The admin wants an upgrade that runs when the image changes.

## Decision
1. Skein pins Postgres 18. The compose files, `make test-db` and the image's `pg_dump` all use 18.
2. The Postgres volume mounts at `/var/lib/postgresql`. The 18 image keeps its data in `18/docker` under it. A later major adds a folder beside it.
3. The Skein image installs the newest supported client (`PG_MAJOR` in the Dockerfile). A client reads every older server. The server and the client never fall out of step if you raise `PG_MAJOR` in the same release that raises Postgres.
4. At start-up the server reads the database major and the client major. If the client is older, the server logs an error and Admin > Server states that backups fail.
5. The server records the database major it last saw. When the major rises, Admin > Server shows "Database upgraded from N to M".
6. A major upgrade runs in place, with no manual dump. The Postgres container uses an image that runs `pg_upgrade` when it finds an older data folder. Skein adopts that image only after a 16 to 18 trial on the throwaway stack keeps every row, every migration and passes `make test-db`.
7. Restore from an archive remains the fallback. It works across majors and across hosts.

## Trial result (2026-12-11)
`pgautoupgrade/pgautoupgrade:18-alpine` upgraded a copy of the Skein 16 data to 18.7. The migration count (47), the item, user and library counts and the item-ID checksum matched the 16 data.

The image upgrades only under these conditions:
- The data folder mounts at `/var/lib/postgresql/data` and `PGDATA` names it. With the 18 layout (`/var/lib/postgresql`, data in `16/docker`) it ignores the old data and starts an empty cluster.
- `POSTGRES_USER` names the superuser of the old cluster (`skein`). With the default `postgres`, `pg_upgrade` fails.

An empty cluster in place of the old data is the risk. Item 2 must change before this ADR is accepted, so that a deployment with in-place upgrades keeps the legacy mount. Not decided yet.

## Consequences
- An admin raises one image tag. The database upgrades on the next start.
- The upgrade rewrites the data folder. A failed upgrade can leave the database unusable, so the admin runs Back up now first. Admin > Server and `docs/deploy.md` state this once, at the step.
- The nightly backup bounds the loss to one day if the admin forgets.
- The upgrade image is a third-party dependency on the only copy of the data. Item 6 keeps it out until the trial passes. If the trial fails, item 7 is the upgrade path and this ADR is superseded.
- This ADR replaces item 10 of ADR 0060, which names client 16. The rest of ADR 0060 stands.
- The existing Devbox database is 16. It moves to 18 through a backup and a restore into an empty 18 folder. That move is the first real restore.
