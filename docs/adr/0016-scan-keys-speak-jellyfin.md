# 0016. Scan keys also work as Sonarr's Emby / Jellyfin connection

- Status: Superseded by 0017
- Date: 2026-12-07
- Supersedes: 0015

## Context
0015 let a scan key call only `POST /api/v1/hooks/scan`. Sonarr, Radarr and
Lidarr also offer an "Emby / Jellyfin" connection that needs only a host, port
and API key, which is what people expect to fill in. It tests with
`GET /System/Configuration`, may list titles or folders, then posts
`/Library/Media/Updated` or `/Library/Refresh`.

## Decision
Skein has no sync engine. It answers the Jellyfin calls sync tools make, so
WatchState treats it as a Jellyfin server.

Long-lived keys come in two scopes, kept as hashes: `app` acts as its owner on
the Jellyfin API only and never as an admin; `scan` only asks for scans, either
through the webhook or through the Jellyfin calls above. To a scan key every
list of titles or folders is empty. Those apps then report the folder they
changed, or ask for a refresh, so the key never has to read the catalog.

A scan never deletes titles under a library folder that holds no media at all,
or under a path it could not read, because deleting a title deletes its watch
history and an unmounted share looks like an emptied folder.

## Consequences
- Conflict rules, scheduling and Plex support are WatchState's job, not ours.
  A household that wants sync runs one more container.
- Skein must keep these Jellyfin behaviours: external ids and paths on items,
  libraries on a bare item list, pages of 1000, `DatePlayed` and `UserData`
  writes, `/Sessions`.
- An app key is told a file's own date as `DateCreated`. Sync tools read it as
  the age of "not watched", and the scan date would outrank older viewings.
- A movie or episode whose file is swapped for an upgrade keeps its id, so its
  watched mark stays and sync tools see the same title.
- Skein never writes one user's data with another's key, so each user who wants
  sync makes their own app key.
- App keys survive a password change; they are listed and revocable, and stop
  working when the account is disabled.
- Emptying a whole library folder on purpose leaves its titles, with a warning,
  until the folder is removed from the library or holds a file again.
- The calling app is told apart by its User-Agent, only to narrow which kind of
  library is scanned. An unknown caller may scan any library.
- "Send Notifications" must stay off in those apps, as with Jellyfin itself.
