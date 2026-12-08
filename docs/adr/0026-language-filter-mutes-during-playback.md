# 0026. The language filter mutes during playback

- Status: Accepted
- Date: 2026-12-08
- The admin passed one test clip and waived the other two. Some words slip through in noisy scenes.

## Context
Admins want swearing muted. Cens-arr does this by adding a muted audio track to
each video file. Skein mounts video libraries read-only, and a track in the file
is one that any viewer can switch away from.

## Decision
Skein listens to a title once and stores every word it hears and every subtitle
line, with their times. It works out the mutes from these and the word list, and
silences them in the audio it sends. It never changes the file. An admin chooses
which titles are analysed, which words count and which users get the filter.
The server has one word list. It applies to every filtered user.

A title that is not analysed yet plays unfiltered for a filtered user. Skein
marks it **Not filtered**. The server decides the mark, so every client agrees.

## Consequences
- A change to the word list applies to analysed titles without a new analysis.
- Every app gets the same mutes, and a filtered user cannot turn them off.
- For an analysed title, a filtered user's audio is always converted. Video can
  still pass through.
- For an analysed title, Skein refuses direct play and downloads of the original
  file to filtered users.
- A filtered user can hear swearing in a title that is not analysed yet.
- A title with no text subtitles relies on the speech engine alone. More words
  slip through, and Skein warns the admin.
- Skein's apps show the mark. Other apps that use the Jellyfin API may not.
- Other media servers that read the same files do not get the filter.
- Live TV is not filtered.
