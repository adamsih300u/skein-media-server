# 0077. Conversion encodes on Rockchip hardware

- Status: Accepted
- Date: 2026-12-14

## Context
ADR 0076 names two hardware encoders for conversion, `h264_vaapi` and `hevc_vaapi`. Rockchip workers have no VAAPI. They encode H.264 and H.265 with `h264_rkmpp` and `hevc_rkmpp`. Without an entry for those, a Rockchip node falls back to software x265, which is the slowest path on an ARM core.

## Decision
Each target codec lists its hardware encoders in order: VAAPI first, then Rockchip. The worker uses the first one whose test encode passed on that machine. This extends ADR 0076 and leaves its other rules in place.

- Rockchip encoders run in constant-QP mode: `-rc_mode CQP` with `-qp_init` as the quality number. A higher number gives a smaller file, so the VMAF search works unchanged.
- Rockchip encoders take system frames. No `hwupload` and no device flag.
- Rockchip encoders keep 8-bit video only. A 10-bit source falls back to software.
- The worker log names every hardware encoder it skipped, with the reason.

## Consequences
- ARM workers convert to H.264 and H.265 in hardware.
- A new hardware family needs one table entry and a test, not new selection code.
- The quality ranges (`-qp_init` 16 to 42 for H.265) are a first estimate. Check them against real VMAF scores and adjust the table.
