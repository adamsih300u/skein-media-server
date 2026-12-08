# 0023. Live TV is granted like a library

- Status: Accepted
- Date: 2026-12-08

## Context
ADR 0022 gave Live TV its own per-account switch, off by default. The owner
wants it handled like a library that people are given access to. The rest of
ADR 0022 stands and is restated here.

## Decision
- One table of feeds (hdhomerun, m3u, xmltv), added by admins only and
  refreshed on a timer by the catalog role.
- Clients never see a channel's source address. The transcode role runs one
  FFmpeg per channel and quality, shared by its viewers, and serves HLS.
- A feed's tuner count is enforced; a stream with no viewers stops at once.
- Live TV is granted like a library: an account with all libraries has it,
  an account with picked libraries has it only when it is picked, and admins
  always may watch. It stays outside the libraries table, because it has no
  files, scans or items.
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
New accounts start with all libraries, so they start with Live TV. Library tag
rules cannot filter broadcasts: to keep an account off Live TV, pick its
libraries and leave Live TV out.
