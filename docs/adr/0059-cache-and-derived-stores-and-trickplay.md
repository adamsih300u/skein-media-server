# 0059. Separate cache and derived stores, and trickplay on workers

- Status: Accepted
- Date: 2026-12-10

## Context
The server keeps settings, resized pictures and, soon, scrub previews under one `/config` folder. Pictures are cheap to redraw. Scrub previews cost hours of worker time. Postgres and `/config` are small and backed up; previews are large.

Media mounts are read-only. Workers hold no state (ADR 0044).

## Decision
1. The server has four places, split by what a loss costs:
   - Postgres volume: the database.
   - `/config` (`SKEIN_DATA_DIR`): settings, keys and identity.
   - `/cache` (`SKEIN_CACHE_DIR`): resized pictures, library tiles and cards. The server redraws them.
   - `/derived` (`SKEIN_DERIVED_DIR`): trickplay sheets. Optimised versions can join later.
2. Each directory defaults to a folder under `/config`, so an install with no new settings keeps working.
3. One package, `internal/derived`, reads, writes and deletes in `/derived`. No feature touches that disk on its own.
4. Trickplay is one frame every 10 seconds, 320 px wide, in 10 by 10 JPEG sheets. A worker extracts the sheets in the shared analysis slot (ADR 0057) and returns them in its reply. The server writes them.
5. Postgres holds one `trickplay_jobs` row per movie and episode: state, node, sheet count, frame size and the source file's size. A replaced file is extracted again.
6. Media stays read-only. Workers write nothing to disk.

## Consequences
- A full cache disk cannot stop Postgres or block a settings write.
- Backup takes Postgres and `/config`. It can skip `/cache` and `/derived`.
- An admin can clear `/cache` safely. `/derived` is never cleared by that.
- A sheet travels from worker to server as part of one reply, so a title needs about 3 to 12 MB of reply.
- Sheets cost an estimated 100 GB for 38,000 titles. This is an estimate: check the first batch before the full queue runs.
- Optimised versions (multi-GB files) need a separate decision about a shared read/write share.
