# 0061. Postgres 18, and a major upgrade goes through backup and restore

- Status: Accepted
- Date: 2026-12-11

## Context
A Postgres major cannot open the data folder of an older major. Swapping the image tag leaves the database container stopped. The server container cannot change the database container.

Postgres supports a major for five years. Version 16 ends in November 2028. Version 18 ends in November 2030. Version 19.0 is new and has few patch releases. `make test-db` passes on 18 and 19.

ADR 0060 gives a backup that restores into a newer major. A trial of `pgautoupgrade` (an in-place upgrade image) kept all data from 16 to 18. It needs the legacy mount and a matching superuser. If either is wrong, it starts an empty cluster in place of the old data.

## Decision
1. Skein pins Postgres 18. The compose files, `make test-db` and the image's `pg_dump` all use 18.
2. The Postgres volume mounts at `/var/lib/postgresql`. The 18 image keeps its data in `18/docker` under it. A later major adds a folder beside it.
3. The Skein image installs the newest supported client (`PG_MAJOR` in the Dockerfile). A client reads every older server. Raise `PG_MAJOR` in the same release that raises Postgres.
4. At start-up the server reads the database major and the client major. If the client is older, the server logs an error and Admin > Server states that backups fail.
5. The server records the database major it last saw. When the major rises, Admin > Server shows "Database upgraded from N to M".
6. A major upgrade goes through backup and restore: back up, start an empty database on the new major, restore. The restore works across majors and hosts, and `skein restore` creates the `skein_user` role in an empty cluster.
7. Skein uses the official `postgres` image only. It does not adopt an in-place upgrade image.

## Trial result (2026-12-11)
`pgautoupgrade/pgautoupgrade:18-alpine` upgraded a copy of the Skein 16 data to 18.7. The migration count (47), the item, user and library counts and the item-ID checksum matched the 16 data.

It upgrades only under these conditions:
- The data folder mounts at `/var/lib/postgresql/data` and `PGDATA` names it. With the 18 layout it ignores the old data and starts an empty cluster.
- `POSTGRES_USER` names the superuser of the old cluster (`skein`). With the default `postgres`, `pg_upgrade` fails.

Skein does not adopt it. The legacy mount conflicts with the 18 layout. A wrong setting looks like data loss. The image is a third-party dependency on the only copy of the data.

## Consequences
- An admin upgrades a major in steps. Back up now, start an empty database on the new major, restore. `docs/deploy.md` lists the steps.
- Restore into 18 is tested from 16, through `skein restore` and through the Admin > Server button.
- A mismatched client is caught by the check in item 4.
- A later ADR can adopt an in-place upgrade image. It supersedes this one.
- This ADR replaces item 10 of ADR 0060, which names client 16. The rest of ADR 0060 stands.
- The existing Devbox database is 16. It moves to 18 through a backup and a restore into an empty 18 folder. That move is the first real restore on the Devbox.
