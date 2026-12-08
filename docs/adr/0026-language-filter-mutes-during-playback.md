# 0026. The language filter mutes during playback

- Status: Proposed
- Date: 2026-12-08

## Context
Admins want swearing muted. Cens-arr does this by adding a muted audio track to
each video file. Skein mounts video libraries read-only, and a track in the file
is one that any viewer can switch away from.

## Decision
Skein listens to a title once, stores the times of the words to mute, and
silences them in the audio it sends. It never changes the file. An admin chooses
which titles are analysed, which words count and which users get the filter.

## Consequences
- Every app gets the same result, and a filtered user cannot turn it off.
- A filtered user's audio is always converted. Video can still pass through.
- Direct play and downloads of the original file must be refused for filtered users.
- A title that is not analysed yet is not filtered. The server must say so or hide it.
- Other media servers that read the same files do not get the filter.
- Live TV is not filtered.
