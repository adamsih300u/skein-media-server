# 0074. Admins queue files for conversion by profile

- Status: Proposed
- Date: 2026-12-14

## Context
Admins want to shrink or tidy the library: re-encode to HEVC, keep chosen audio and subtitle languages, remux without re-encoding. Today workers only serve playback and analysis (`internal/cluster/worker.go`). Library mounts are read-only (`compose.nfs.yaml`). Workers must not touch the database (ADR 0057 lane model).

## Decision
Admins define conversion profiles and queue titles against them. The server owns the queue. Idle workers claim jobs through the API, convert, and return the result. Live playback always wins over a batch job.

A profile holds:
- Video: copy, or encode with codec (H264, H265, AV1) and either a CRF or a VMAF target.
- Audio and subtitles: copy all, or keep only the listed languages.
- Container: MKV.
- Encoder: auto (hardware when the node has it) or software only.

Rules:
- The server probes each file first. A file that already matches the profile is marked "already matches" and skipped.
- The server replaces the original after the result passes a check: duration within one second and every kept stream present. A failed check leaves the original and marks the job failed.
- Replacing needs a writable library mount. A library without one cannot be queued. The queue action tells the admin to mount it read-write.
- Auto-queue is per show and off by default. When on, the scanner hook probes each new episode and queues it if it does not match.
- First build offers CRF, VMAF target and copy-only remux.

Queue entry points: a context menu action on movies, shows, seasons and episodes, and a bulk action on the library grid. Both go into `api/openapi/skein.yaml` first. Profiles live in Transcode settings.

## Consequences
- One queue path serves web, iOS, Roku and Android TV. Only the web gets the admin UI. `docs/parity.md` marks the others with a reason and an issue.
- Replacing the original cannot be undone. The queue confirmation states this once, before the admin starts a job.
- A VMAF target searches several CRF values on a short sample, which costs time. It needs an ffmpeg build with libvmaf, so the worker image changes. No image is built until asked.
- Workers need a convert endpoint that streams input and output. That is new API surface.
- Replaced files change size and modified time. The scanner must treat the swap as the same title, not a new one.
