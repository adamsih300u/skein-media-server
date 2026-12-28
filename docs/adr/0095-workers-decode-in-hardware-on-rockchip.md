# 0095. Workers decode in hardware on Rockchip, for every video job

- Status: Accepted
- Date: 2026-12-28

## Context
ADR 0052 left Rockchip decode reported and not used until a test on the board. Scrub previews, credits detection and conversions decode on the CPU on every machine. On the Rockchip workers, AV1 scrub previews run past their 15 minute limit: the CPU decoder ignores "key frames only" and decodes every frame (11,732 frames in 10 minutes of one episode, where the chip decodes 63).

A test on an Orange Pi 5+ compared 300 frames of each kind, chip against CPU:

| Source | Frames | Times |
|---|---|---|
| H.264 progressive, normal and full range | identical | same |
| H.265 8-bit, 10-bit and HDR | identical | same |
| AV1 8-bit and 10-bit | identical | same |
| VP9 | identical | same |
| H.264 interlaced | different: the chip deinterlaces | same |
| MPEG-2 | different | different |

Four decodes at once finished without an error.

## Decision
- One function, `hwenc.Report.DecodeArgs`, says how a machine decodes a video stream. Playback, conversions, scrub previews, credits detection and the router all use it.
- Rockchip decodes H.264 (8-bit), H.265, AV1 and VP9 (up to 10-bit) when the video is 4:2:0 and not marked interlaced. MPEG-2 and everything else stay on the CPU.
- VA-API decode extends from playback to the other jobs, under the rules of ADR 0052.
- Frames return to system memory. Filters and encoders are unchanged.
- When a run with hardware decode fails, the job runs again with the CPU decoding. A conversion starts again from its samples, so the scores and the encode read the source the same way. A playback session stays on the CPU until it ends.

This extends ADR 0052 and leaves its router rule in place.

## Consequences
- In single runs on one worker: converting a minute of H.264 to H.265 dropped from 10.4 s to 4.1 s, and AV1 scrub previews for 5 minutes of video from 67.8 s to 0.4 s.
- A title scanned before Skein recorded field order counts as progressive in playback. If it is interlaced H.264, the chip deinterlaces it. Background jobs read the file first, so they know.
- A file the chip cannot decode costs one failed run before the CPU takes over.
- VA-API decode in conversions, scrub previews and credits detection has not run on a real VA-API worker.
- Scaling still runs on the CPU. Scaling on the chip needs its own ADR.
