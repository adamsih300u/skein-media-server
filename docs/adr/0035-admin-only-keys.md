# 0035. Only admins make API keys

- Status: Accepted
- Date: 2026-12-09
- Supersedes: 0025

## Context
0015 gave every person an app key that acts as its owner on the Jellyfin API.
WatchState and the scan tools are admin work, and a server key already covers
both. App keys put a second kind of key on every person's settings page.

## Decision
Long-lived keys come in two scopes. Only an admin makes, lists, copies or
revokes them.

- `server` syncs any user's watched marks through the Jellyfin API. A request
  that names a user is served as that user. It reaches only the browsing,
  watched, favorite and session calls.
- `scan` only asks for library scans, by webhook or as Sonarr's, Radarr's and
  Lidarr's "Emby / Jellyfin" connection.

The rules of 0025 about copying keys, the `key-secret` file and keys that stop
working with their owner's admin rights stay as they are. The migration deletes
every `app` key. Apps for a family member sign in with a name and password, or
with the code flow.

## Consequences
- The Login tab of User settings has no keys.
- A tool that needs playlists or playback as one user has no key to use. It
  signs in with that user's password.
- A leaked server key can rewrite the whole household's watched history.
