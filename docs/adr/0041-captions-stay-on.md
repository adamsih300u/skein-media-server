# 0041. Captions stay on, and the web player draws them

- Status: Accepted
- Date: 2026-12-09

## Context
Turning captions on lasted one title. The web player also let the browser place each cue, so a one-line cue sat higher than the last line of a two-line cue.

## Decision
- The server stores one flag per person, `captionsOn`, in the person's look. `PUT /account/captions` sets it. A player calls it when you turn captions on or off.
- A playback plan carries `subtitleIndex` when the flag is on and the title has text tracks. The pick is English first, then the file's default, then the first track. Forced tracks come last.
- A pick in a player's menu wins over `subtitleIndex` for the rest of that player session.
- The web player keeps time with a hidden text track and draws the words itself, bottom-anchored at the saved position. The settings preview uses the same box and units.

## Consequences
- One setting per person, not per title. Roku and Jellyfin apps keep their own caption menus.
- Saving the look from Appearance keeps the flag.
- Changing the choice means a new ADR.
