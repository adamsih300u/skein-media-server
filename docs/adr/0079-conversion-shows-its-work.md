# 0079. Conversion shows its work

- Status: Accepted
- Date: 2026-12-14

## Context
A running job shows a node and a percentage. The admin cannot tell which encoder it uses, whether it is searching or encoding, how fast it runs, or whether the worker is alive. A stuck job and a slow job look the same.

## Decision
A job records what it does while it runs. The worker sends status lines on the stream that already carries progress. The server saves them.

- **Fields on the job:** `stage` (reading, searching, encoding, checking, placing), `encoder`, `hardware`, `quality`, `score`, `speed` (times real time), `attempt`, `started_at` and `heartbeat_at`.
- **Log:** `convert_events` holds one line per step: node taken, encoder chosen and why a hardware encoder was skipped, each VMAF try, each stage, each failure and each return to the queue. Lines belong to a job and go with it. A job keeps its last 200 lines.
- **API:** `GET /convert/queue` returns the new fields. `GET /convert/queue/{id}/events` returns the log, oldest first. Both are admin only.
- **Web:** a running row reads "Encoding · hevc_rkmpp (hardware) QP 28 · 1.8x · wkr04 · heard 4 s ago". A **Log** link opens the lines.

## Consequences
- Workers send a few extra lines per job. Speed lines go out at most every 10 seconds.
- A worker older than this change sends no status. Its jobs show node and percentage only.
- The log is for admins. Other clients stay on web (ADR 0074).
