# 0037. Each person chooses how subtitles look

- Status: Superseded by 0040 (default position only)
- Date: 2026-12-09

## Context
Players draw subtitles at the edge of the picture. Many screens crop that edge, so the text is cut off. People differ on size and contrast. A setting kept in one player does not reach the others.

## Decision
The server stores one subtitle look for each person, next to their theme (ADR 0034). Every client reads it from `GET /account/appearance` and draws subtitles from it.

- **Position:** 0 to 40 percent of the picture height, measured from the bottom. The default is 10.
- **Size:** small, medium, large or xlarge. The default is medium.
- **Background:** none, shadow or box. The default is shadow.
- **Color:** white or yellow. The default is white.

## Rules
- Position is measured from the picture, not the screen. Letterbox bars do not count.
- A client keeps no subtitle look of its own. A device that cannot honor a value says so in `docs/parity.md`.

## Consequences
- One change reaches every app.
- A new client gets the same look by reading the same four values.
- Per-device overrides and font families are not offered.
