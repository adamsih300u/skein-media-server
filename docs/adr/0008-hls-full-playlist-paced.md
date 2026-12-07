# 0008. HLS: full playlist up front, converter paced to the player

- Status: Accepted
- Date: 2026-12-06

## Context
ffmpeg ran unthrottled into a growing playlist and kept every segment. A
remux fills the 2 GB scratch space within about twenty minutes of film. The
playlist only listed what had been made, so players could not scrub ahead.
Capping how far ahead ffmpeg runs, without more, would break resume.

## Decision
The server plans every segment before ffmpeg starts and publishes a complete
VOD playlist. A segment request ahead of, or behind, what ffmpeg is making
restarts it there. ffmpeg is suspended once it is far enough ahead of the
last requested segment, and segments outside a window are deleted.

- Encoded video is cut on a fixed 6 s grid.
- Copied video is cut on source keyframes, read from the Matroska Cues or the
  MP4 sample tables, with an ffprobe packet scan for other containers.
- ffmpeg cuts at every keyframe with source timestamps; the server joins
  those pieces into the planned segments, so restarts cannot drift.

## Consequences
- Scrubbing and resume work in every client with no client change, including
  Jellyfin apps.
- Scratch use is bounded per session (time window and byte budget).
- Seeking far costs an ffmpeg restart.
- We own two small container index readers.
- An idle session keeps its plan, so a long pause can be resumed.
