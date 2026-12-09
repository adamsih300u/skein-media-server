# 0038. Subtitles blank the words the filter mutes

- Status: Accepted
- Date: 2026-12-09

## Context
The language filter mutes words in the audio (ADR 0026). The subtitles still spell them out. Every client gets subtitles from one endpoint, `GET /items/{id}/subtitles/{index}`.

## Decision
For a person with the language filter on, the server replaces each listed word in a subtitle track with asterisks of the same length. `damn` becomes `****`.

- The matcher is the one the audio mute uses: same word list, same reverent-use check.
- It applies to WebVTT and SubRip.
- It follows the person's filter setting. There is no separate switch.
- Cue times and markup do not change.
- A filtered track is sent with `Cache-Control: private, no-cache`, because it changes with the word list.

## Consequences
- Every client shows blanked subtitles with no client change.
- Subtitle text and audio can differ, so a word can be muted and still shown, or shown blanked and still heard.
- Filtered tracks are not cached by the browser. The server still caches the unfiltered track.
