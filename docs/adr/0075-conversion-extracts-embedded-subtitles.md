# 0075. Conversion extracts embedded subtitles

- Status: Proposed
- Date: 2026-12-14

## Context
Many files carry subtitles inside the container. Skein already reads embedded text tracks and serves them as WebVTT or SRT (`internal/subtitles`), and it reads subtitle files beside a video as external tracks (`internal/media/sidecar.go`). Some players only handle external files, an external file is easy to edit, and a smaller container remuxes faster. ADR 0074 queues files by profile and already renames sidecars, so extraction fits the same job.

## Decision
A profile gets a subtitle setting with three values:
- Keep: subtitles stay in the file. This is the default and today's behaviour.
- Extract: each text track is also written as a file beside the video. The file keeps its tracks.
- Move: each text track is written as a file and removed from the file.

Rules:
- Only text tracks convert. `subrip` and `mov_text` write `.srt`, `ass` and `ssa` write `.ass`, and `webvtt` writes `.vtt`. Bitmap tracks (PGS, VobSub, DVB) stay in the file, and the job reports them as kept. OCR is out of scope.
- The file name is `<video stem>.<language>[.forced][.default][.<label>].<ext>`, which `parseSidecar` already reads. Two tracks with the same language and flags get a number as the label: `Title.eng.2.srt`.
- The language filter's profile languages apply: a track in a dropped language is not written.
- A file that already exists is never overwritten. The job skips that track and says so.
- Extract writes files only. It does not rewrite the video, so it needs no replace check and runs on any container. Move rewrites the file and follows the profile's output mode (Replace or Keep both).
- A title matches the profile only when its video matches and no text track is left to extract.
- The scanner already treats a new sidecar as an external track. A moved track keeps its text, so the language filter does not analyse the title again.

## Consequences
- Extract is the cheap first step: no re-encode, no swap, safe to run on a whole library.
- Move is not reversible once the original is replaced. The queue confirmation says so once.
- Bazarr and other subtitle managers write files with similar names. Skipping existing files avoids clashes. Extracted files may appear in their lists.
- Library mounts need write access for the folder, as in ADR 0074.
- Clients need no change. They already list external tracks from the server.
- `docs/parity.md` gets one row for the admin setting: web ships, other clients get a reason and an issue.
