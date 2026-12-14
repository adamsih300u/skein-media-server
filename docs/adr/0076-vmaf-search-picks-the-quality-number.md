# 0076. A VMAF search picks the quality number

- Status: Accepted
- Date: 2026-12-14

## Context
ADR 0074 lets a profile ask for a VMAF score. Software encoders take a CRF and VAAPI encoders take a QP. The same number gives a different picture on each, so a fixed number cannot meet a score.

## Decision
A VMAF profile searches for the highest quality number that reaches the target, then encodes the whole file at it.
- **Samples:** four 20-second stretches, evenly spaced. A file under 160 seconds is scored whole.
- **Score:** the mean VMAF of the samples, with both sides scaled to at most 1920 pixels wide. FFmpeg's `libvmaf` filter does the scoring.
- **Search:** at most 8 rounds. It interpolates between a passing and a failing number and stops within 0.5 of the target.
- **Encoder:** a worker uses a hardware encoder when its test encode worked and the profile allows it. Otherwise it uses software. Hardware covers H.264 and H.265 on VAAPI. AV1 is software only (SVT-AV1) until its VAAPI scale is checked.
- **HDR:** a VMAF profile refuses HDR video and says to use a CRF profile.
- **Image:** FFmpeg gains `libx265`, `libsvtav1` and `libvmaf`.

## Consequences
- A hardware encode is judged by the same score as a software one, so the admin sees the real size cost.
- A search costs up to 8 rounds of sample encodes before the full encode starts.
- A 10-bit source goes to hardware only through H.265. H.264 hardware falls back to software.
- The queue shows no progress during the search. A later change adds a phase.
- Rockchip encoders are not used for conversion until a test on an RK3588 node sets their quality scale.
