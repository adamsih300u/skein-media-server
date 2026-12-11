# 0064. The server builds a BIF scrub preview for TV clients

- Status: Accepted
- Date: 2026-12-11

## Context
The server keeps scrub previews as 10 by 10 sheets (ADR 0059). Web cuts frames from them. A Roku cannot: it has no image crop and no way to read a sheet.

Roku and other TV platforms read BIF, a file that holds one small JPEG per time step with an index.

## Decision
1. `GET /items/{id}/trickplay.bif` returns the preview as one BIF file. The server cuts each frame from the sheets. The index step is `intervalMs`.
2. The server keeps the file in `/cache` (ADR 0059). A newer sheet makes the server build it again.
3. A title with no sheets answers 404, as the sheet routes do.
4. A client that can crop keeps the sheet routes. A client that cannot uses the BIF. Both read the same sheets, so they show the same frames.
5. The package `internal/trickplay` builds the file. No client builds one.

## Consequences
- Roku shows a frame while you scrub, as Emby does.
- A first request for a long film costs seconds of server time. The next one reads the cache.
- A BIF is about as large as its sheets.
- Jellyfin's tile route (`/Videos/{id}/Trickplay/{width}/{index}.jpg`) stays a separate decision.
