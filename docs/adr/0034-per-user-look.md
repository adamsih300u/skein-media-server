# 0034. Each person chooses their look and Home layout

- Status: Accepted
- Date: 2026-12-09

## Context
An admin picks one theme and one tile style for the whole server (ADR 0033). Every library shows on Home in one fixed order. People want their own theme, a smaller library chooser and control over which libraries show.

## Decision
The server stores one look for each person. Every client reads it and applies it. No client keeps its own copy.

- **Theme:** one per person, on all of their apps. Empty means the server's theme.
- **Library chooser:** `tiles` (the 16:9 picture, ADR 0033) or `chips` (the library name on the theme's panel color).
- **Layout:** the order of libraries, whether each shows on Home, and whether each has a Recently added row.
- `GET /account/appearance` and `PUT /account/appearance` read and save it.
- `GET /libraries` applies the layout: order, hidden libraries left out, `homeRow` set for the caller. An admin passing `manage=true` still gets every library.
- A library added later appears last, shown, with its default row setting. A library the person loses access to drops out of the layout.

## Rules
- A device keeps no theme of its own. Text size, focus rings and other device needs are not theme settings.
- A chip is plain text. Clients draw it from the theme palette only: panel for the fill, line for the border, text for the label, accent when focused. A chip carries no picture, so ADR 0033 does not apply to it.

## Consequences
- Theme and layout follow the person to every app and every new client.
- The admin theme becomes the default, not a mandate.
- Order and visibility affect Home and the library chooser only. Search, favorites and direct links still reach hidden libraries.
- Jellyfin apps get the same order and hidden rules through the library list.
