# 0072. The client names its HLS segment container, and Roku asks for MPEG-TS

- Status: Accepted
- Date: 2026-12-13

## Context
The server cuts HLS into fragmented MP4 (fMP4) segments for every client. A Roku Streaming Stick 4K plays our fMP4 stream without sound. The same film plays with sound from Emby, which cuts MPEG-TS segments. Both streams carry H.264 and stereo AAC LC at 48 kHz.

Our fMP4 audio starts at -0.021 s. MPEG-TS cannot hold a negative timestamp, so the muxer shifts every timestamp 1.4 s later.

Behaviour belongs on the server, but the server cannot see which container a player handles. The client already reports what it decodes, so it can report this too.

## Decision
`PlaybackCaps` gains `hlsSegments`: `fmp4` or `mpegts`. The server uses `fmp4` when the field is missing or unknown. The decider copies the choice into `Plan.Segments`, which the transcoder and remote workers read. Roku sends `mpegts`. No other client changes.

An MPEG-TS session:
- cuts `.ts` pieces and joins them by bytes;
- writes a playlist with no init segment;
- sets `-muxdelay 0.7`, and subtracts the 1.4 s shift when it reads where a run starts.

## Consequences
- Web, iOS and Jellyfin clients keep fMP4.
- A worker built before this change ignores the field and sends fMP4. Update workers with the server.
- The audio codec list is unchanged: AC-3 is still encoded to AAC, and encoded audio is still stereo.
- Next: let the client report how many audio channels it takes, and encode up to that many. It needs a separate test, because Roku played no sound from 5.1 AAC in fMP4. Until then a Roku gets stereo.
- Jellyfin clients cannot ask for MPEG-TS yet. Their device profile names a transcode container, which could map to this field.
