# 0022. Live TV is relayed and converted by the server

- Status: Superseded by 0023
- Date: 2026-12-07

## Context
Admins want over-the-air TV from an HDHomeRun and internet channels from M3U
playlists, with an XMLTV guide. Browsers cannot play what tuners send
(MPEG-2, AC-3 in transport streams), playlist addresses often carry
passwords, tuners are few, and family limits must still apply.

## Decision
- One table of feeds (hdhomerun, m3u, xmltv), added by admins only and
  refreshed on a timer by the catalog role.
- Clients never see a channel's source address. The transcode role runs one
  FFmpeg per channel and quality, shared by its viewers, and serves HLS.
- A feed's tuner count is enforced; a stream with no viewers stops at once.
- Live TV is off for non-admin accounts until an admin turns it on.
- Viewing time is counted by the server from the segments a viewer fetches.
  A spent budget lets the current programme finish, then stops.
- Playlist content is untrusted: only network protocols, never files, and
  never loopback or link-local hosts.

## Consequences
Every client plays the same HLS and obeys the same limits. Live viewing costs
server CPU unless the source is already H.264. Streams live in one process,
so more than one transcode worker (ADR 0011) would need channel affinity.
FFmpeg follows redirects and nested playlist addresses itself, so the host rule
covers the addresses Skein reads and vets, not those FFmpeg is sent on to.
Not included: recording (DVR), pause and rewind beyond the short window, and
the Jellyfin LiveTv API.
