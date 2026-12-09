# 0033. The server draws the library tile

- Status: Accepted
- Date: 2026-12-09

## Context
Web drew a fan of posters, Roku showed one poster and iPhone showed a plain button. Jellyfin apps got no library art. Three layouts drifted apart, and each new client would add a fourth.

## Decision
The server draws one 16:9 picture per library: a fan of up to five posters on a theme color. Every client shows that picture as is and draws the library name itself.

- `Library.imageTag` names the picture. `GET /library-images/{tag}?maxWidth=` serves it.
- Jellyfin apps get the same picture as the library's Primary image.
- Poster picks come from what the signed-in user may see. A tag exists only for posters that user could see.
- The tag is the only credential. TV posters and `<img>` tags send no token, and item images are public by id already.
- The tag changes when the posters, the theme or the tile style change. Pictures are cached on disk and removed after a week unused.
- A tile with the style set to colors, or with no posters yet, is the theme color alone.

## Rule
No client draws, crops or colors a library tile. A new client reads `imageTag` and shows the picture. This is in `AGENTS.md`.

## Consequences
- Tiles match on every client, current and future, and a theme change reaches all of them.
- Clients ship less code and need no tile color logic.
- The web hover effect that spread the posters is gone.
- A Jellyfin client that asks for a library image without a tag gets none.
- The server stores a small JSON file and up to five pictures per tag.
