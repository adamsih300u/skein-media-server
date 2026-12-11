# 0060. Backup is an archive the server makes. Restore is a command on a stopped server.

- Status: Proposed
- Date: 2026-12-10

## Context
A move to Kubernetes, or a lost disk, needs one way to carry the server's state to a new place. State sits in two stores (ADR 0059): Postgres, and `/config` with the server ID, settings and the key secret. Media, `/cache` and `/derived` can be rebuilt or remounted.

The key secret lives outside the database on purpose (ADR 0025). A database dump alone reveals no stored keys. A dump without the secret cannot decrypt them.

Restoring a database under a running server leaves open sessions, jobs and caches that point at rows that no longer exist.

## Decision
1. A backup is one `.tar.zst` archive with three parts:
   - `database.dump`: `pg_dump` custom format.
   - `config/`: everything under `/config` except `language/` (scratch) and any cache or derived folder placed there.
   - `manifest.json`: server version, newest migration number, creation time and a SHA-256 of each part.
2. The archive goes to a fifth place, `/backups` (`SKEIN_BACKUP_DIR`), on a different disk from Postgres. The server keeps the newest 7 and deletes older ones. An admin can download an archive.
3. The server makes a backup on demand (`POST /admin/backups`) and once a night. The job runs in the server role, takes no lock that stops playback and reports its state in Admin > Server.
4. Restore is `skein restore <archive>`. It refuses to run while the server is up, and refuses an archive whose migration is newer than the binary. An older archive restores, and start-up migrates it forward.
5. Restore replaces the database and `/config`. It then marks every trickplay and marker job whose files or rows no longer match as queued, so workers fill the gap.
6. The image gains the `postgresql-client-16` package for `pg_dump` and `pg_restore`. Workers run the same image and never call either.
7. The archive holds the key secret. The admin keeps it as private as the database.

## Consequences
- A new host needs the archive, the image and empty volumes. One command brings the server back.
- Restore never runs under live sessions, so no code path handles a database that changes beneath it.
- A leaked archive reveals every stored key. The admin must protect the `/backups` disk and downloads.
- The image grows by about 10 MB.
- Playback history after the backup is lost on restore. The nightly job bounds that to one day.
- Not covered: media files, `/cache` and `/derived`. `/derived` costs worker hours to rebuild (ADR 0059).
- Passphrase encryption of the archive is deferred. It would add a key the admin can lose.
