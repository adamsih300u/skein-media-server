# 0015. Narrow API keys; watched-state sync through the Jellyfin API

- Status: Superseded by 0016
- Date: 2026-12-07

## Context
Sonarr and Radarr need to say "files changed", and households that also run
Jellyfin or Emby want watched marks to agree between them. Neither kind of tool
can sign in interactively. For sync, Skein could hold connections to the other
servers and reconcile them itself, or be a server an existing sync tool already
understands. WatchState (MIT) already matches titles across Jellyfin, Emby and
Plex and resolves conflicts by date.

## Decision
Skein has no sync engine. It answers the Jellyfin calls sync tools make, so
WatchState treats it as a Jellyfin server.

Long-lived keys come in two scopes, kept as hashes: `app` acts as its owner on
the Jellyfin API only and never as an admin; `scan` only calls
`POST /api/v1/hooks/scan`.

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
