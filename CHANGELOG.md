# Changelog

One section per server version (ADR 0062). Each entry says what changed for the person using Skein.

## Unreleased

- Decode video in hardware on Rockchip workers for playback, conversions, scrub previews and credits detection. The CPU takes over when the hardware cannot read a file (ADR 0095).
- Add a Genre panel to Movies and TV shows lists on web, iOS and Roku. Pick a genre to narrow the list; the letters, total and order follow (ADR 0093).
- Add collections. An admin picks a tag and a name on Admin > Libraries, and every movie and show with that tag appears in a Collections library (ADR 0094).
- Raise the API level to 2. Apps at level 1 still work, without the Collections library.
- Read ASS and SSA subtitles through the file's index, so they appear quickly on large files.
- Prepare subtitles before anyone presses play when a file's index leaves them out. The server reads one file at a time, and starts no new file while someone watches. Set `SKEIN_SUBTITLES_AHEAD=false` to turn it off.
- Fix subtitles that never appear on large films. The time limit now grows with the file, one read collects every text track, and the server keeps the result across restarts.
- Add versions: the server, each client and the API level show in an About screen. The server answers 426 to a client below its oldest API level.
- Add `X-Skein-Client` and `X-Skein-Api-Level` headers to web, iOS and Roku calls.
- Show each worker's version on Admin > Workers.
- Move worker keys to Admin > API keys (ADR 0063). Each key shows how many workers use it and how many are connected. Each worker shows its key.
- Upgrade the database to Postgres 18. A later major upgrade goes through backup and restore (ADR 0061).
- Add backup and restore on Admin > Server (ADR 0060).
