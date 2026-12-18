# 0088. Profiles set a source type and HDR; interlaced video is deinterlaced

- Status: Accepted
- Date: 2026-12-18

## Context
Every profile encodes with the same encoder settings. Grainy film loses its
grain or bloats, and animation gains nothing from its flat colour. HDR files
fail on VMAF profiles (ADR 0076) and lose their colour data on CRF profiles.
Interlaced DVD and broadcast files keep their combing after a re-encode.

## Decision
1. **Source type.** A profile has one source type: Standard, Film grain or
   Animation. Standard is the default and changes nothing.
2. **Film grain.** The profile encodes in software. H.264 and H.265 use
   `-tune grain` and keep the grain. AV1 removes the grain and stores a grain
   model the player draws back (SVT-AV1 `film-grain=8`). An AV1 film grain
   profile must use CRF, because VMAF scores redrawn grain as damage.
3. **Animation.** H.264 and H.265 software encoders use `-tune animation`.
   AV1 and hardware encoders encode as Standard.
4. **Convert HDR.** A profile checkbox, off by default.
   - Off: the queue skips HDR files (PQ and HLG) and a worker refuses one.
   - On: the profile must use CRF and H.265 or AV1. HDR files encode in
     software at 10 bits and keep their colour data. The result must keep
     the source transfer, or the job fails.
   - Dolby Vision files are always refused. A re-encode loses the Dolby
     Vision layer.
5. **Deinterlacing.** A worker deinterlaces a video stream that ffprobe
   reports as interlaced, with `bwdif` on interlaced frames only. It runs
   before scaling. A VMAF search deinterlaces its reference the same way.
   There is no setting.

## Consequences
- Grain and HDR encodes run in software, which takes hours per film on the
  Rockchip workers.
- Grain profiles keep more bits. They need a lower minimum saving (ADR 0085).
- An AV1 grain result looks right only on players that draw AV1 grain. Other
  players get a live transcode, which draws it.
- Hard-telecined film is deinterlaced, not inverse-telecined. It loses a
  little sharpness.
- Files scanned before this change have no field order or Dolby Vision mark.
  The worker probes each file itself, so it still decides correctly.
- The rules live in the shared `convert` package and on the server. Profiles
  are edited on the web only (ADR 0074).
