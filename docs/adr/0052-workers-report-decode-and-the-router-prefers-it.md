# 0052. Workers report hardware decode, and the router prefers it

- Status: Accepted
- Date: 2026-12-10

## Context
The Workers page lists encoders only. An admin cannot see that a node decodes HEVC in hardware, or that it has no AV1 decoder. The probe also hides the cause of a failed test: it shows ffmpeg's last line ("Nothing was written") and not the first ("No usable encoding entrypoint").

The router picks the least busy worker. It ignores decode. Software AV1 decode costs several cores, so a node with a hardware decoder should take AV1 titles. Transcodes also decode in software today: `internal/transcode` passes no `-hwaccel`.

## Decision
- Each worker reports a decode state per tracked codec: `hardware`, `software` or `none`. `h264`, `hevc`, `av1`, `vp9` and `mpeg2video` are tracked. The report also names the interface (`vaapi`) and, on a miss, a reason.
- VA-API decode comes from the driver's `VAEntrypointVLD` entries (`vainfo`). Other hardware decoders come from the names in `ffmpeg -decoders` (`*_rkmpp`, `*_cuvid`, `*_qsv`). Software decode comes from the same list. A listed entry shows what the hardware claims. It does not prove a transcode works.
- A failed encode test reports ffmpeg's first error line that names a cause.
- The router prefers a node whose hardware decode the transcoder uses (VA-API now) when the session needs video encoded and the source codec is on that list. That node wins while it is eligible and its active sessions are at most 2 above the least busy eligible node. Past that, least busy wins. This process (no report) ranks as software decode.
- A worker with VA-API decode for the source codec passes `-hwaccel vaapi -hwaccel_device` before `-i`. Frames return to system memory, so the CPU filter chain is unchanged. Rockchip and other families report decode but do not use it yet.

## Consequences
- The Workers page shows decode and encode per codec. An admin sees at once why HEVC encode is missing on a node.
- AV1 titles go to a node with an AV1 decoder, and not to the least busy node.
- Hardware decode with software filters copies frames to memory. It cuts decode load and does not give a full GPU path. A full GPU path (scale and tone-map on the GPU) needs its own ADR.
- Decode for Rockchip is reported and not used. A later ADR covers it after a test on the board.
- The slack of 2 sessions is a constant and not a setting. It changes only by a new ADR.
