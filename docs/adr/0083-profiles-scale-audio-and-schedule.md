# 0083. Profiles scale down, re-encode audio and keep a schedule

- Status: Accepted (decision 2 superseded by 0086, decision 4 narrowed by 0096)
- Date: 2026-12-14

## Context
A profile (ADR 0074) sets codec, quality, languages and output. It cannot
cap resolution, re-encode audio or run at set hours. The VMAF search scores
four fixed samples (ADR 0076). One background slot per worker is shared by
conversion, intro detection and language listening. Live viewer transcodes
have no cap.

## Decision
1. **Resolution.** A profile has a cap: Keep, 1080p, 720p or 480p. It only
   scales down. VMAF scores the encode against the source scaled to the same
   size. Copy-only profiles refuse a cap.
2. **VMAF samples.** One sample per 10 minutes of runtime, at least 4 and at
   most 12.
3. **Audio.** A profile picks Copy or Encode.
   - Encode targets AAC, AC-3, E-AC-3 or Opus, with a channel cap (keep,
     5.1, stereo) and a bitrate.
   - "Keep the original track too" writes the encoded track after the
     original, so players that cannot decode the original use the copy.
   - "Convert only these audio codecs" limits encoding to the listed source
     codecs. Other tracks are copied.
   - Removing tracks: the existing language list drops other languages. A new
     "Drop commentary and description tracks" option drops tracks that are
     not the main audio (`IsMainAudio`).
   - Verify accepts the changed codec and still requires every kept track.
4. **Two limits.** The Transcode pane sets "Background jobs" (conversion,
   intro detection, language listening) and "Live transcodes" for the
   server. The Workers list overrides each per worker. The Devbox's own
   worker follows the same rule. Live at its limit refuses the new stream
   with a message to try again. 0 means no limit for live; background jobs
   default to 1.
5. **Schedule.** Each profile has a list of windows: days, start and end
   time, in the server time zone. Outside its windows a profile's queued
   jobs wait and running jobs finish. An empty list means always. Pause
   (ADR 0078) overrides every schedule.

## Consequences
- Downscaled files lose detail by design; the cap is opt-in per profile.
- The audio copy roughly adds 10 to 20 percent to a file that keeps both.
- One profile can run overnight and another all day on the same queue.
- Order of work: 1 (resolution, samples, audio) shares one migration and one
  change to the args builder, then 4, then 5.
- Web gets the admin UI. Other clients get a parity row with a reason and an
  issue.
