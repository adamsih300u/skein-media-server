# 0074. Admins queue files for conversion by profile

- Status: Proposed
- Date: 2026-12-14

## Context
Admins want to shrink or tidy the library: re-encode to HEVC, keep chosen audio and subtitle languages, remux without re-encoding. Today workers only serve playback and analysis (`internal/cluster/worker.go`). Library mounts were read-only (`compose.nfs.yaml`); this ADR makes Movies, TV and Media read-write. Workers must not touch the database (ADR 0057 lane model).

## Decision
Admins define conversion profiles and queue titles against them. The server owns the queue. Idle workers claim jobs through the API, convert, and return the result. Live playback always wins over a batch job.

A profile holds:
- Video: copy, or encode with codec (H264, H265, AV1) and either a CRF or a VMAF target.
- Audio and subtitles: copy all, or keep only the listed languages.
- Container: MKV.
- Encoder: auto (hardware when the node has it) or software only.

Rules:
- The server probes each file first. A file that already matches the profile is marked "already matches" and skipped.
- Each profile sets the output mode: Replace the original, or Keep both. Keep both writes the new file next to the original and leaves the original in place.
- The server accepts a result only after a check: duration within one second and every kept stream present. A failed check leaves the original and marks the job failed.
- Replacing needs a writable library mount. Movies, TV and Media mount read-write in `compose.nfs.yaml`; the NFS server must export them read-write. A library whose mount is read-only cannot be queued, and the queue action says so.
- The output name follows the source name (see Naming).
- Auto-queue is per show and off by default. When on, the scanner hook probes each new episode and queues it if it does not match.
- First build offers CRF, VMAF target and copy-only remux.

Naming:
- The server finds codec tokens in the file name: `x264`, `H.264`, `H264`, `AVC`, `x265`, `H.265`, `H265`, `HEVC`, `AV1`, `XviD`, `DivX`. It swaps each one for the new codec and keeps the writing style: `x264` becomes `x265`, `H.264` becomes `H.265`, `AVC` becomes `HEVC`. AV1 is always `AV1`. A hardware encode uses the `H.265` style, because `x265` names a software encoder.
- When the name has no codec token, the server adds one in the style the name already uses. Scene names (dots) get `.HEVC` before the `-GROUP` suffix: `Title.2020.1080p.BluRay-GRP.mkv` becomes `Title.2020.1080p.BluRay.HEVC-GRP.mkv`. Plex and Jellyfin names (spaces) get ` - HEVC` before the extension: `Title (2020).mkv` becomes `Title (2020) - HEVC.mkv`.
- Resolution, source, audio and edition tokens stay as they are. A copied stream keeps its token. A changed resolution or audio codec is out of scope for the first build.
- The extension becomes `.mkv`.
- Sidecar files that share the old stem (subtitles, `.nfo`, artwork) are renamed to the new stem. Keep both leaves the sidecars with the original.
- If the new name already exists, the job fails and names the clash. It never overwrites another file.
- Replace keeps the title's identity: the server updates the stored path in place, so watch history, markers and collections stay attached.

Queue entry points: a context menu action on movies, shows, seasons and episodes, and a bulk action on the library grid. Both go into `api/openapi/skein.yaml` first. Profiles live in Transcode settings.

## Consequences
- One queue path serves web, iOS, Roku and Android TV. Only the web gets the admin UI. `docs/parity.md` marks the others with a reason and an issue.
- Replacing the original cannot be undone. The queue confirmation states this once, before the admin starts a job. Keep both uses more disk and gives the admin an undo.
- Sonarr and Radarr track files by name and may flag renamed files. Admins rescan there after a conversion.
- Read-write mounts let the Skein container change library files. Only the conversion job writes to them.
- A VMAF target searches several CRF values on a short sample, which costs time. It needs an ffmpeg build with libvmaf, so the worker image changes. No image is built until asked.
- Workers need a convert endpoint that streams input and output. That is new API surface.
- Replaced files change size and modified time. The scanner must treat the swap as the same title, not a new one.
