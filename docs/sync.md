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

WatchState keeps one watch history for each **identity**. Backends for two people
in one identity merge their histories. Use one identity for each person.

1. In Skein, make a key. To sync several people, make a **server key** under
   Admin, API keys. To sync only yourself, make one on your account page, under
   "Sync tools and apps".
2. In WatchState, under the `main` identity, add your existing server and then
   Skein (type **Jellyfin**). Pick the same person on both.
3. On your existing server, enable import only. On Skein, enable export only.
4. To add more people, open **Settings > Identities > Match & Provision**. Match
   each person's names, then click **Create identities**.
5. Run the import and export. Check each person's watched marks in Skein.
6. Enable import on Skein, so what you watch here flows back.

Titles are matched by the IMDb, TMDB and TVDB ids Skein has for movies and
series. Episodes follow their series.
