# 0060. Backup is an archive the server makes. Restore runs at start-up, before the server opens the database.

- Status: Accepted
- Date: 2026-12-10

## Context
A move to Kubernetes, or a lost disk, needs one way to carry the server's state to a new place. State sits in two stores (ADR 0059): Postgres, and `/config` with the server ID, settings and the key secret. Media, `/cache` and `/derived` can be rebuilt or remounted.

The key secret lives outside the database on purpose (ADR 0025). A database dump alone reveals no stored keys. A dump without the secret cannot decrypt them.

Restoring a database under a running server leaves open sessions, jobs and caches that point at rows that no longer exist. An admin wants a button, not a shell.

## Decision
1. A backup is one `.tar.zst` archive with three parts:
   - `database.dump`: `pg_dump` custom format.
   - `config/`: everything under `/config` except `language/` (scratch) and any cache or derived folder placed there.
   - `manifest.json`: server version, newest migration number, creation time and a SHA-256 of each part.
2. The archive goes to a fifth place, `/backups` (`SKEIN_BACKUP_DIR`), on a different disk from Postgres.
3. The server makes a backup on demand and once a night. The job takes no lock that stops playback.
4. The admin sets how many backups the server keeps. The setting lives in the database, in Admin > Server, default 7, range 1 to 60. The server deletes older archives after each backup.
5. The admin can download any kept archive and upload an archive. An upload is checked on arrival: manifest, checksums and migration number. A failed check deletes it and returns the reason.
6. The admin restores from the list of kept archives, including uploaded ones. A restore is staged:
   1. The server checks the archive again and makes a safety backup of the current state, marked `before-restore`.
   2. The server writes `/backups/.restore-pending` with the archive name, then ends all sessions, stops and exits.
   3. At start-up, before the database pool opens, the process finds the marker, runs `pg_restore --clean --if-exists` and replaces `/config`, removes the marker, then starts normally.
   4. If the restore fails, the marker is renamed `.restore-failed` with the error. The server starts on whatever state exists and shows the error in Admin > Server.
   The container needs a restart policy that brings the server back. The compose files and Kubernetes pods have one.
7. Restore refuses an archive whose migration is newer than the binary. An older archive restores, and start-up migrates it forward.
8. After restore, every trickplay and marker job whose rows or files no longer match is queued again, so workers fill the gap.
9. `skein restore <archive>` runs the same code on a stopped server. It is the path for a new host with empty volumes.
10. The image gains the `postgresql-client-16` package for `pg_dump` and `pg_restore`. Workers run the same image and never call either.
11. The archive holds the key secret. The admin keeps it as private as the database.
12. Every backup, download, upload and restore goes to the audit log with the admin's name.

## Consequences
- A new host needs the archive, the image and empty volumes. One command, or one upload and one button, brings the server back.
- Restore never runs under live sessions, because it runs before the server serves anything. No code path handles a database that changes beneath it.
- The restore button is the most destructive control in the product. The dialog names the archive, its date, and says that playback history after that date is lost. The admin must type the archive name to confirm.
- A leaked archive reveals every stored key. The admin must protect the `/backups` disk, downloads and the admin account.
- Download and upload stream. Neither holds the archive in memory. The reverse proxy must allow large bodies on the upload route.
- A server that cannot restart itself stays down after the button. Documentation states the restart requirement.
- The image grows by about 10 MB.
- Playback history after the backup is lost on restore. The nightly job and the safety backup bound the damage.
- Not covered: media files, `/cache` and `/derived`. `/derived` costs worker hours to rebuild (ADR 0059).
- Passphrase encryption of the archive is deferred. It would add a key the admin can lose.
