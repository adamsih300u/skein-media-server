# 0012. Watch-together members share conversions, with no forced downgrade

- Status: Accepted
- Date: 2026-12-07

## Context
Each room member gets a private session, so five phones can mean five encodes.
One stream for the whole room at the weakest device's level would punish the
members who can play the file as it is. A session today follows one playhead:
two viewers a few segments apart would keep moving ffmpeg under each other.

## Decision
The server uses the fewest conversions that give each member what they would
get alone.

- Members who can direct play do so.
- Members needing the same video treatment and audio track share one session,
  with audio in a form all of them can play. Encoded video is always H.264
  8-bit SDR up to 1080p, so one video encode per audio track serves a room,
  plus one more for members under a remote bitrate limit (0013).
- A late or weaker joiner adds a session if needed. Nobody else is restarted.
- The shared converter follows the room clock: it paces to the furthest member,
  keeps segments for the slowest, and moves when the room seeks. A straggler
  is brought back to the room by their client.
- Every request is still checked for membership, library access and viewing
  budget.
- The session lives on one worker (0011). Members do not need to share an `api`
  process.

## Consequences
- Cost grows with the kinds of device in a room, not with its headcount.
- Sessions need several viewers, which changes ownership checks and pacing.
- A different audio language costs a second video encode until audio is split
  into its own HLS track.
- Jellyfin apps cannot join: Skein reports SyncPlay permission but has no
  SyncPlay routes. That needs its own work.
