# 0040. Subtitles default to 14 percent above the bottom

- Status: Accepted
- Date: 2026-12-09

## Context
ADR 0037 set the default subtitle position to 10 percent. On the web player the text still sits too low.

## Decision
The default position is 14 percent. Size, background and color defaults stay as in ADR 0037. The server owns the value; the web fallback matches it.

## Consequences
- A person who never saved a subtitle look gets the higher position in every client.
- A saved position does not change.
