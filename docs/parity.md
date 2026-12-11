# Client parity matrix

Legend: yes = shipped, no = planned (issue linked), n/a = does not apply (reason).

| Feature | Web | iOS | Android | TV |
|---------|-----|-----|---------|----|
| Sign in, switch user | yes | yes (switching users not yet checked) | no | Roku: several accounts and switching built, awaiting check (ADR 0030) |
| Sign in a TV by code (ADR 0019): web and iPhone approve, TV shows the code | built (User settings), awaiting check | built (User settings), awaiting TestFlight check | no (no app yet) | Roku: yes |
| Browse libraries | yes | yes | no | Roku: movies, shows, videos, music and audiobooks built, awaiting check |
| Library tiles: one 16:9 picture drawn by the server, name drawn by the client (ADR 0033; Jellyfin apps get it as the library image) | built, awaiting check | built, awaiting TestFlight check | no (no app yet) | Roku: built, awaiting check; Libraries row is 16:9 |
| Your look: theme, library chooser (tiles or chips) and Home layout (order, shown or hidden, Recently added row) saved on the server (ADR 0034) | built, awaiting check | built, awaiting TestFlight check | no (no app yet) | Roku: order, hidden libraries and rows built, awaiting check. Theme and chips no: Roku draws one fixed palette and a picture row; planned |
| Videos libraries (ADR 0029): folders, folder tags, edits saved to .nfo | built, awaiting check | flat list, awaiting TestFlight check; no folders or editing yet | no | Roku: folders built, awaiting check; editing is web only |
| Admin edits item details and tags (ADR 0020, 0024, server enforced) | built, awaiting check | shows edits; editing is web only for now | no (shows edits via Jellyfin apps) | n/a (no admin on TV) |
| Admin writes album and track tags into files (ADR 0021, 0024) | built, awaiting check | web only for now | no (admin task, web) | n/a (no admin on TV) |
| Albums and books labelled by artist or author, sortable | built, awaiting check | built, awaiting TestFlight check | no | Roku: labelled, awaiting check; sorted by name only |
| Search | yes | built, awaiting TestFlight check | no | Roku: built, awaiting check |
| Video playback, direct play and transcode | yes | yes | no | Roku: converted playback yes; direct play awaiting check |
| Scrub and resume anywhere in converted video (server side, ADR 0008) | built, awaiting check | built, awaiting check | no | Roku: built, awaiting check; scrub bar and icon row with the d-pad |
| Subtitles, audio track choice | yes | subtitles yes; audio choice awaiting check | no | Roku: subtitles yes; audio choice built, awaiting check |
| Preferred audio language (ADR 0047): the server starts every title in it; a track you pick in the player wins for that viewing | built (User settings > Playback), awaiting check | built (User settings > Playback), awaiting TestFlight check; the player Audio menu lets you pick a track | no (no app yet) | Roku: plans start in the language; the Audio menu on the control bar picks a track (built, awaiting check). Jellyfin apps: no picker, set it on the web |
| Admin More menu on an item page: Edit details, Filter language, Edit file tags in one place, so the button row stays fixed | built, awaiting check | no: admin editing is web only, issue to decide whether iOS gets it | no (no app yet) | n/a: admin editing is web only |
| Cast opens a person page: that person's movies and shows you can see, newest first (`GET /people/{id}`, `listItems` with `personId`) | built, awaiting check | no: cast is plain text, issue to link it | no (no app yet) | built, awaiting check: a cast name opens a grid of their titles, newest first; no photo or bio |
| Right-click or long-press a title to mark it Watched or Unwatched (both always listed), or add it to favorites; a show or season marks every episode (server fans out) | built, awaiting check | built (long-press menu on every poster), awaiting TestFlight check | no (no app yet) | no: needs an options-key menu, issue to add it |
| Continue watching (ADR 0048): one row of unfinished titles and the next episode of each show, with a caption per card; a look-back from 2 weeks to any time (User settings > Home); dismiss from the title's menu (`GET /items/continue`, `POST /items/{id}/continue/dismiss`) | built, awaiting check | built (Home row, User settings > Home, long-press Remove), awaiting TestFlight check | no (no app yet) | built (one row from `/items/continue`, captions), awaiting check; no dismiss yet, issue to add the options-key dismiss; Jellyfin apps keep `/items/resume` and `/items/next-up` |
| Continue watching card picture (ADR 0058): every card is 16:9, drawn by the server from the show backdrop or the item image (`ContinuePage.cards`, `GET /card-images/{tag}`) | built, awaiting check | built (SkeinCore `Tile.cardTag`, `PosterView`), awaiting TestFlight check | no (no app yet) | built (16:9 `/card-images`), awaiting check; Jellyfin apps keep their own images |
| Music, Mixes, radio | yes | no | no | Roku: built, awaiting check; no gapless playback or volume leveling |
| Audiobooks, podcasts | yes | no | no | Roku: built, awaiting check; no playback speed |
| Watch-together | yes | no | no | Roku: no (needs the live event stream; not built) |
| Wrapped story, inferences and opt-out | yes | no | no | Roku: story built, awaiting check (account circle menu > Wrapped, shown unless you opted out; slides advance by themselves; no music under it, no saved card, no details page) |
| Continue watching, progress sync | yes | built, awaiting TestFlight check | no | Roku: built, awaiting check |
| Next up row, and the next episode plays by itself (server side) | no (server ready) | no (server ready) | no | Roku: built, awaiting check |
| Skip intro (ADR 0051, 0057): a button while the position is inside the intro that workers found (`GET /items/{id}/markers`); the server matches fingerprints across a season, so a season needs three analysed episodes | built, awaiting check | built (Skip intro button over the picture), awaiting TestFlight check | no (no app yet) | Roku: built, awaiting check (a button bottom right; OK presses it). Jellyfin apps get an Intro and an Outro segment from `GET /MediaSegments/{itemId}` (Jellyfin 10.10), awaiting check |
| Next episode inside the credits: the server finds where the credits start (`credits` in `GET /items/{id}/markers`) | built, awaiting check: a "Next episode" button with the episode code and name appears once the position reaches the credits start, from `GET /items/{id}/next`; it plays the episode from its start. A title with no credits span shows no button | no: issue to add the button | no (no app yet) | Roku: built, awaiting check (same rule; OK presses it) |
| Admin sees the marker queue and the machine that runs each title (`GET /marker-jobs`, Admin > Workers) | built, awaiting check | n/a: admin tasks are on the web | no (no app yet) | n/a (no admin on TV) |
| Scrub previews: the server holds one frame every 10 seconds in sheets that workers cut in the shared analysis slot (ADR 0059; `GET /items/{id}/trickplay`, `/items/{id}/trickplay/{sheet}`, `/items/{id}/trickplay.bif`) | built, awaiting check (frame above the time while you hover the scrub bar) | built, awaiting check (frame above the thumb while you drag; `ScrubFrame` in SkeinCore, app target not built here) | no (no app yet) | built, awaiting check (frame above the scrub bar from `GET /items/{id}/trickplay.bif`, ADR 0064). Jellyfin apps: `Trickplay` on the item and `/Videos/{id}/Trickplay/{width}/{index}.jpg` are not built yet |
| Admin sees the trickplay queue, the machine that cuts each title and the space the sheets use (`GET /trickplay-jobs`, Admin > Workers) | built, awaiting check | n/a: admin tasks are on the web | no (no app yet) | n/a (no admin on TV) |
| Power-aware playback (Low Power Mode, heat, metered network) | no | built, awaiting TestFlight check | no | no |
| Lock screen and headphone controls | no | built, awaiting TestFlight check | no | no |
| Playback statistics | yes | built, awaiting TestFlight check | no | no |
| Title pages (synopsis, cast, extras) | yes | built, awaiting TestFlight check | no | Roku: synopsis, cast and extras built; backdrop, episode still, series name above the title and score in the facts built; the series name opens the show, and one button row holds Play, Extras and Cast, then watched, heart and recommend, awaiting check |
| Favorites and watched marks | yes | built (long-press menu on posters), awaiting TestFlight check | no | Roku: built, awaiting check |
| Playlists and play queue | yes | no | no | Roku: play, queue and add to a playlist built, awaiting check; playlists are made on web |
| Track menu: one More button per track (also right click) with Play next, Add to queue, Add to playlist, Remove from playlist | built, awaiting check | no (iPhone has no queue yet) | no (no app yet) | Roku: play, queue and add to a playlist built, awaiting check |
| Recommendations between users | yes | no | no | Roku: built, awaiting check |
| Chapters and bookmarks | yes | no | no | Roku: built, awaiting check |
| User settings, Account tab (viewing time, recommendations, Wrapped) and Login tab (password, music app password; sign in a TV is built on iPhone) | yes | no (the iPhone has the TV sign-in only; password and preferences stay on web) | no | Roku: no (passwords and preferences stay on web) |
| Subtitle look (position, size, background, color), set under Appearance (ADR 0037) | yes | built (CaptionLook in SkeinCore, tested; the player draws cues with your Appearance values), app target unbuilt here, awaiting Codemagic and TestFlight check | no | Roku: no, not built yet; apply position and size where the caption API allows |
| Server administration | yes | no | no | no |
| Videos kept out of movie rows, with an optional row per library you choose (ADR 0032, 0034; server enforced) | built, awaiting check | built, awaiting TestFlight check | no (server rule applies to Jellyfin apps) | Roku: built, awaiting check |
| Watch history, last sign-in and last active per account (admin, ADR 0031) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Transcode settings (admin) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Reports what it is playing to Now Playing (Jellyfin and Subsonic apps too, ADR 0014) | built, awaiting check | built, awaiting TestFlight check | no | Roku: built, awaiting check |
| Now Playing list (admin) | built, awaiting check | built, awaiting TestFlight check | no | no |
| Limit for streams away from home (server side, ADR 0013) | built, awaiting check | built, awaiting check (server enforced) | no | no |
| Network settings (admin) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| "Ends at" times on movie and episode pages and in the video player (with a clock) | built, awaiting check | built, awaiting TestFlight check | no | Roku: built, awaiting check |
| "Stops at" on the sleep timer, end time on the music queue | built, awaiting check | no (iPhone has no sleep timer or queue yet) | no | Roku: sleep timer and "Stops at" built, awaiting check |
| Timed scans, Sonarr and Radarr connection and hook (server side) | built, awaiting check | n/a (server does it) | n/a (same) | n/a (same) |
| Server keys: one admin key to sync every user (ADR 0017) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Timed scan per library and scan keys (admin) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Scanner in its own container (server deploy, ADR 0054) | built | n/a (server does it) | n/a (same) | n/a (same) |
| Copy API keys and the app password again (ADR 0025) | built, awaiting check | no (keys are managed on web) | no (same) | no (same) |
| Server keys and scan keys (Admin, ADR 0035) | built | no (admin tool, made once on web) | no (same) | no (same) |
| Language filter: mutes (server side, ADR 0026) and the Not filtered mark on the title page, not in the player (`languageFilter` on the item detail) | built, awaiting check | built, awaiting TestFlight check | no (no app yet; Jellyfin apps get mutes, no mark) | Roku: built, awaiting check |
| Language filter switch in the audio menu: turn it off or on for one playback; your account setting stays the default (server side, `languageFilter` on the playback request) | built, awaiting check | built, awaiting TestFlight check | no (no app yet) | Roku: built as an icon on the control bar, awaiting check; Jellyfin apps keep your account setting |
| Language filter admin: queue, words, review, per user | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Listed words blanked in subtitles (server side, ADR 0038) | yes | yes | n/a (no app yet; Jellyfin apps get blanked tracks only where they use the native subtitle endpoint) | yes |
| Subtitle delay per title, set by the admin (server side, ADR 0039) | yes | yes | n/a (no app yet; Jellyfin apps get shifted tracks from the native subtitle endpoint) | yes |
| Live TV: guide and watching, granted like a library (ADR 0023) | built, awaiting check | no (web first; server ready) | no (no app yet) | Roku: built, awaiting check (no channels set up yet); list of now and next, no grid |
| Live TV sources and channels (admin, ADR 0022) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Captions stay on from title to title (server side, ADR 0041) | yes | yes, not compiled yet | n/a (no app yet) | Roku: no, its own caption menu does not report the choice; issue to file |
| Captions drawn by the app, last line on the saved position | yes | yes (the iPhone player already draws its own) | n/a (no app yet) | Roku: no, its player draws them |
| Workers page, per-worker encoders and settings (admin) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Worker keys live in Admin > API keys; each key shows its worker count and how many are connected, each worker names its key (ADR 0063) | built, awaiting check | no (admin stays on web for now) | no (same) | no (same) |
| Speech analysis runs on workers, AMD64 first; the admin sees the node per title (server side, ADR 0049) | built, awaiting check (Admin > Language filter shows "on <node>", Admin > Workers shows CPU and Speech) | no (admin stays on web for now) | no (same) | no (same) |
| Workers page shows hardware decode and encode per codec, with the cause of a failed encode test; the router sends a video to a node that decodes its codec in hardware (server side, ADR 0052) | built, awaiting check (Admin > Workers and Admin > Transcode list Codecs: a Decode row, the working encoders, one Unavailable line with the short reason, one Devices line) | no (admin stays on web for now) | no (same) | no (same) |
| Transcode runs on worker machines (server side, ADR 0042) | yes (no client change) | yes (no client change) | n/a (no app yet) | Roku and Jellyfin apps: yes, they only see the server's HLS URL; not tested |
| ffprobe on workers (server side, ADR 0055) | built | n/a (server does it) | n/a (server does it) | n/a (server does it) |
| A scanner on another machine works through the API with a worker key and holds no database connection (server side, ADR 0056). Name `scanner` in `--target` on a worker to turn it on | built | n/a (server does it) | n/a (same) | n/a (same) |
| Admin makes, downloads, uploads, deletes and restores backups, and sets how many the server keeps (ADR 0060; `/backups`, Admin > Server). Restore runs at start-up and restarts the server | built, awaiting check | n/a: admin tasks are on the web | no (no app yet) | n/a (no admin on TV) |
| Versions: the client's own version, the server's version and the API level shown in the app; the server refuses a client below its oldest API level with a message to update (ADR 0062) | built, awaiting check (User settings > About; Admin > Server) | built, awaiting TestFlight check (User settings > About); the app target is not built here | no (no app yet) | Roku: built, awaiting check (Menu > About) |
