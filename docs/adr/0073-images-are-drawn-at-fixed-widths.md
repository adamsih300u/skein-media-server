# 0073. The server draws images at fixed widths

- Status: Accepted
- Date: 2026-12-14

## Context
Clients ask for any width. Web sends 180 and 360, Roku 440 and 640, iOS sends its tile width times the screen scale, and Jellyfin apps send their own. Each new width needs a fresh resize of the original, so a first view after a letter jump waits on the server. The warm-up drew 240 px, a width no client asked for, so it never helped.

## Decision
The server draws images at these widths only: 96, 180, 360, 480, 640, 960, 1280 and 1920 px. A request for another width gets the next width up. A width above 1920 is served as asked. A request with no width gets the original.

Warm-up draws the widths that grid tiles land on:
- Movies, shows and other video: 180, 360 and 480.
- Music, books and authors: 96, 180, 360 and 480.

Warm-up runs at start and every 30 minutes. It skips pictures that are drawn.

Clients keep sending the width they need. They do not know the list.

## Consequences
- Every client, Jellyfin apps included, shares the same cached files.
- A client may receive a picture up to one step wider than it asked for.
- Changing the list later redraws the new widths on first use. Old files stay until the cache is pruned.
- Height limits are not rounded.
- Next: decode each original once and write all widths from it. Today each width decodes the original again.
