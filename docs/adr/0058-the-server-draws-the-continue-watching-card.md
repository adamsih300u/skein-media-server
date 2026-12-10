# 0058. The server draws the Continue watching card

- Status: Accepted
- Date: 2026-12-10

## Context
Continue watching mixed portrait posters and 16:9 stills in one row. Each client picked its own image, so rows differed between web, iPhone and Roku.

## Decision
Every card is 16:9, and the server picks and draws the picture. It extends ADR 0033 from library tiles to cards.

- `ContinuePage.cards` maps each item id to a picture tag. `GET /card-images/{tag}?maxWidth=` serves the picture.
- The source is the show's backdrop, then the item's own image. An episode inherits its show's backdrop, so the show's art comes first.
- A wide source fills the card, cropped at the sides.
- A tall source, such as a poster, sits whole on a blurred, darkened copy of itself.
- The tag names the source image, so a replaced image gets a new tag. Cards share the library tile store: one drawing per width, cached on disk, removed after a week unused.
- The tag is the only credential, as for library tiles.

## Rule
No client crops, fits or colors a card picture. A client shows the picture from `cards` and adds the title, the caption and the progress bar.

## Consequences
- Movies and episodes share one row shape on every client.
- Jellyfin apps keep `/items/resume`. They do not get card pictures.
- An item with no image has no entry in `cards`. The client shows its own placeholder.
- A show with no backdrop and an episode with no still get no card picture, even when the show has a poster.
