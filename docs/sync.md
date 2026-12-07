# Keeping libraries current and watched marks in step

## New files
Skein re-reads every library on a timer (Admin, Scanning; every 6 hours unless
changed). Sonarr, Radarr and Lidarr can report changes at once: add a Webhook
connection with the URL, method and scan key shown on that screen. Scans start
about half a minute after the last report.

From a script:

    curl -X POST -H "X-Api-Key: SCAN_KEY" https://skein.example/api/v1/hooks/scan

## Watched marks, with Jellyfin and Emby
Use [WatchState](https://github.com/arabcoders/watchstate). Skein has no sync
engine of its own (ADR 0015).

1. In Skein, open your account page and make a key under "Sync tools and apps".
2. In WatchState, add a backend of type **Jellyfin** with Skein's address and
   that key. Add your existing server (Emby or Jellyfin) as another backend.
3. First run, so a fresh Skein can't mark anything unwatched elsewhere: enable
   **import** on the existing server only and **export** to Skein. Check the
   result in Skein.
4. Then enable import on Skein too, so what you watch here flows back.

Each person syncs with their own key. Titles are matched by the IMDb, TMDB and
TVDB ids Skein has for movies and series; episodes follow their series.
