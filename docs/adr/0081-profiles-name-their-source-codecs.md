# 0081. Profiles name the source codecs they convert

- Status: Accepted
- Date: 2026-12-14

## Context
A profile names only its target codec. The worker checks the match after it claims the job. An AV1 file under an H.265 profile gets re-encoded. A profile cannot say "only touch H.264". Auto-queue picks up every new episode, so the waste repeats.

## Decision
A profile has a list of source codecs. The server checks the list when you queue and when auto-queue sweeps.

- **Field:** `convert_profiles.source_codecs`, a list of ffprobe codec names: `h264`, `hevc`, `av1`, `mpeg2video`, `mpeg4`, `vc1`, `vp9`. Empty means any codec.
- **Test:** the file's first video stream, ignoring cover art, must be in the list.
- **No match:** the server adds no job. The queue request reports how many files it skipped.
- **Default:** the web form pre-fills the codecs that rank below the target. H.265 pre-fills H.264, MPEG-2, MPEG-4 and VC-1. H.264 pre-fills MPEG-2, MPEG-4 and VC-1. AV1 pre-fills every other codec. You can edit the list.
- **Existing profiles:** the migration leaves the list empty, so they behave as before.
- **Worker:** its "already matches" check stays as the second guard.
- **Clients:** web only, as in ADR 0074. The rule runs on the server, so other clients agree.

## Consequences
- Auto-queue converts a new H.264 episode and leaves a new AV1 episode alone.
- A converted Keep both file under the same profile never queues again, because its codec is the target.
- A skipped file leaves no row. The queue note is the only record.
- The codec list lives in `internal/convert`. The OpenAPI enum and the web labels must follow it.
