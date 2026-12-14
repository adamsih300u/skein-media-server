# 0082. A finished Keep both file asks for a scan

- Status: Accepted
- Date: 2026-12-14

## Context
Keep both leaves the original in place and writes a new file beside it. The worker did not tell the library. The new file appeared only when something else triggered a scan. The item page also showed one file, so a grouped title looked like a single file.

## Decision
- **Scan:** when a Keep both job finishes, the server queues a scan of that library with the 30 s delay that imports use. Finished files in one burst share one scan. Replace mode needs none, because it updates the item in place.
- **Scope:** the scan covers the whole library. The scanner has no folder-only scan. Narrowing it is a separate change.
- **Files list:** the item detail has `versions` for a movie or episode with more than one file. Each entry has a name such as "1080p hevc", container, size and a lead mark. Admins also get the path. A single file has no list.
- **Per-file streams (2026-12-14):** each `versions` entry also carries that file's own `streams`. The web Details heading shows the file count and total size when a title has more than one file, and each file lists its own streams and path beneath it.
- **Label:** `catalog.File.Label` names a file. The Jellyfin media sources use it too.
- **Clients:** web shows the list under Details. Other clients keep the server's choice (ADR 0080).

## Consequences
- A converted file shows up within about a minute of the job ending.
- A long queue of Keep both jobs costs one full-library scan per burst, not per file.
- If the scan request fails, the job reads "failed" although the file exists. A manual scan still finds it.
