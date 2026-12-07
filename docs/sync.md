# Keeping libraries current and watched marks in step

## New files
Skein re-reads every library on a timer (Admin, Scanning; every 6 hours unless
changed). Sonarr, Radarr and Lidarr can report changes at once. Make a scan
key under Admin, API keys, then in each app add an **Emby / Jellyfin** connection
(Settings, Connect) with Skein's host and port, the scan key as API key, **Use
SSL** if Skein is behind https (port 443), and **Send Notifications** off. Scans
start about half a minute after the last report.

Their **Webhook** connection works too: URL `/api/v1/hooks/scan`, method POST,
the scan key as an `X-Api-Key` header or as the password.

From a script:

    curl -X POST -H "X-Api-Key: SCAN_KEY" https://skein.example/api/v1/hooks/scan

## Watched marks, with Jellyfin and Emby
Use [WatchState](https://github.com/arabcoders/watchstate). Skein has no sync
engine of its own (ADR 0017).

1. In Skein, make a key. An admin syncing several people makes a **server key**
   under Admin, API keys. Someone syncing only themselves makes one on their
   account page, under "Sync tools and apps".
2. In WatchState, add a backend of type **Jellyfin** with Skein's address and
   that key. Add your existing server (Emby or Jellyfin) as another backend.
3. First run, so a fresh Skein can't mark anything unwatched elsewhere: enable
   **import** on the existing server only and **export** to Skein. Check the
   result in Skein.
4. Then enable import on Skein too, so what you watch here flows back.

With a server key, add Skein once per user in WatchState (or use its sub-users
feature) with the same key, and pick the user each time. Titles are matched by
the IMDb, TMDB and TVDB ids Skein has for movies and series; episodes follow
their series.
