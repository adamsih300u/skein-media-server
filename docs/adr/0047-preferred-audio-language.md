# 0047. A preferred audio language, chosen by the server

- Status: Accepted
- Date: 2026-12-09

## Context
A file with French and English audio started in whichever track the file marks as default. Choosing the other track lasted until you closed the player.

## Decision
- Each person has one setting, `audioLanguage`, in their preferences. It is a two-letter code, or empty for the file's default track. User settings > Playback sets it.
- A playback plan starts in the first audio track in that language. It skips tracks titled "commentary", "description" or "descriptive". With no match it starts in the file's default track.
- A track you pick in a player is sent as `audioIndex`. It wins over the setting for that player session only. The next title starts from the setting again.
- Language codes are matched through one table in `internal/langcode`, so `fre`, `fra` and `fr` are the same language. The server sends the list of choices with the preferences, so no client keeps its own list.
- A save that leaves `audioLanguage` out keeps the stored value, so older clients don't clear it.

## Consequences
- Every client agrees, because the pick happens in the plan.
- A person who wants a different track for one title picks it in the player and changes nothing else.
- Files with untagged audio (`und`) never match. Those play in the default track.
- Changing the rule means a new ADR.
