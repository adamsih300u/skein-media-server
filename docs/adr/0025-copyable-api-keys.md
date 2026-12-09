# 0025. API keys can be copied again

- Status: Superseded by 0035
- Date: 2026-12-08
- Supersedes: 0017

## Context
0017 kept only a hash of each key, so a key was shown once. Sonarr, Radarr,
Jellyfin and Emby let an admin copy a key again, and people expect to come
back for it when they set up another tool.

## Decision
Skein has no sync engine. It answers the Jellyfin calls sync tools make, so
WatchState treats it as a Jellyfin server.

Long-lived keys come in three scopes. A hash checks each request. A copy
encrypted with a secret in the data folder (`key-secret`) lets whoever may
revoke a key also copy it.


- `app` acts as its owner on the Jellyfin API only and never as an admin.
- `server` is made by an admin, for sync. It lists users, and a request that
  names one is served as that user, within their libraries and tag limits. It
  reaches only the browsing, watched, favorite and session calls: no playback,
  playlists, account changes or native API. A write must name a user.
- `scan` only asks for scans, through the webhook or as Sonarr's, Radarr's and
  Lidarr's "Emby / Jellyfin" connection, to which every list is empty.

Scan and server keys stop working when their owner is disabled or is no longer
an admin, and any admin can revoke them.

A scan never deletes titles under a library folder that holds no media at all,
or under a path it could not read, because deleting a title deletes its watch
history and an unmounted share looks like an emptied folder.

## Consequences
- A signed-in admin session can read scan and server keys, and a user their own
  app keys. A database dump alone reveals none; a dump plus the data folder does.
- Losing `key-secret` leaves keys working but not copyable. Every process that
  serves the API needs the same data folder.
- Keys created before this cannot be copied.
- A leaked server key can rewrite the whole household's watched history. Admins
  who don't need that keep using per-user app keys.
- Conflict rules, scheduling and Plex support are WatchState's job, not ours.
- Skein must keep these Jellyfin behaviours: external ids and paths on items,
  libraries on a bare item list, pages of 1000, `DatePlayed` and `UserData`
  writes, `/Sessions`.
- App and server keys are told a file's own date as `DateCreated`. Sync tools
  read it as the age of "not watched", and the scan date would outrank older
  viewings.
- A movie or episode whose file is swapped for an upgrade keeps its id.
- Syncing playlists needs an app key until a tool shows it needs more.
- App keys survive a password change; they are listed and revocable, and stop
  working when the account is disabled.
- Emptying a whole library folder on purpose leaves its titles, with a warning,
  until the folder is removed from the library or holds a file again.
- The calling app is told apart by its User-Agent, only to narrow which kind of
  library is scanned. An unknown caller may scan any library.
- "Send Notifications" must stay off in those apps, as with Jellyfin itself.
