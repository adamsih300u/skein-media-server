# Architecture decision records

| # | Title | Status |
|---|-------|--------|
| 0001 | Go, one static binary, role flags | Accepted |
| 0002 | Jellyfin API first, Emby best effort | Accepted |
| 0003 | Per-user isolation: app checks over Postgres RLS | Accepted |
| 0004 | iOS client: native SwiftUI, built and shipped with Codemagic | Accepted |
| 0005 | People and credits as tables | Accepted |
| 0006 | iOS player: AVPlayer, server-planned playback, power-aware by rule | Accepted |
| 0007 | Wrapped inferences are worded and ranked by the server | Accepted |
| 0008 | HLS: full playlist up front, converter paced to the player | Accepted |
| 0009 | Transcode settings are admin-set; viewers share the scratch space | Superseded by 0010 |
| 0010 | Two transcode settings; the scratch space divides itself | Accepted |
| 0011 | Transcode workers behind one URL; shared state in Postgres | Accepted |
| 0012 | Watch-together members share conversions, with no forced downgrade | Accepted |
| 0013 | Local networks and a per-stream limit for everyone else | Accepted |
| 0014 | Now Playing: players report, the server records delivery | Accepted |
| 0015 | Narrow API keys; watched-state sync through the Jellyfin API | Superseded by 0016 |
| 0016 | Scan keys also work as Sonarr's Emby / Jellyfin connection | Superseded by 0017 |
| 0017 | Server keys: one admin key that syncs every user | Superseded by 0025 |
| 0018 | Public images on ghcr.io, built by GitHub Actions on main | Accepted |
| 0019 | Code sign-in for devices without a keyboard | Accepted |
| 0020 | Admin edits are their own layer over files and providers | Accepted |
| 0021 | Admins can write tags into music files | Accepted |
| 0022 | Live TV is relayed and converted by the server | Superseded by 0023 |
| 0023 | Live TV is granted like a library | Accepted |
| 0024 | Music files own their names, years and genres | Accepted |
| 0025 | API keys can be copied again | Superseded by 0035 |
| 0026 | The language filter mutes during playback | Accepted |
| 0027 | The speech engine is a separate service | Accepted |
| 0028 | The Roku app is typed BrighterScript on the native API | Accepted |
| 0029 | Videos libraries show folders and save edits to .nfo files | Accepted |
| 0030 | A TV switches between the accounts that approved it, with no PIN | Accepted |
| 0031 | Admins see each account's watch history | Accepted |
| 0032 | Videos stay out of movie rows | Accepted |
| 0033 | The server draws the library tile | Accepted |
| 0034 | Each person chooses their look and Home layout | Accepted |
| 0035 | Only admins make API keys | Accepted |
| 0036 | Skein does not import from Audiobookshelf | Accepted |
| 0037 | Each person chooses how subtitles look | Superseded by 0040 (default position only) |
| 0038 | Subtitles blank the words the filter mutes | Accepted |
| 0039 | The admin sets a subtitle delay per title | Accepted |
| 0040 | Subtitles default to 14 percent above the bottom | Accepted |
| 0041 | Captions stay on, and the web player draws them | Accepted |
| 0042 | Transcode workers share Postgres and the media; api forwards sessions | Superseded by 0044 (transport, reporting and naming) |
| 0043 | Workers report to the api over HTTP and hold no database connection | Superseded by 0044 |
| 0044 | Workers dial in with an admin key and hold one connection | Accepted (key location superseded by 0063) |
| 0045 | Each worker reports its encoders and takes its own settings | Accepted (ID rule superseded by 0046) |
| 0046 | A worker's ID comes from its name | Accepted |
| 0047 | A preferred audio language, chosen by the server | Accepted |
| 0048 | One Continue watching row, built by the server | Accepted |
| 0049 | Speech analysis runs on workers | Accepted (packaging superseded by 0050) |
| 0050 | The speech engine ships in a worker image target | Accepted |
| 0051 | Intro and credit markers run on workers | Accepted |
| 0052 | Workers report hardware decode, and the router prefers it | Accepted |
| 0053 | One person page with fetched photos and bios | Accepted |
| 0054 | The scanner can run in its own container | Accepted |
| 0055 | ffprobe runs on workers | Accepted |
| 0056 | A remote scanner works through the API | Accepted |
| 0057 | Marker jobs, intro matching and the analysis slot | Accepted |
| 0058 | The server draws the Continue watching card | Accepted |
| 0059 | Separate cache and derived stores, and trickplay on workers | Accepted |
| 0060 | Backup is an archive the server makes; restore runs at start-up before the database opens | Accepted |
| 0061 | Postgres 18, and a major upgrade goes through backup and restore | Accepted |
| 0062 | The server and each client have their own version, and the API has a level | Accepted |
| 0063 | Worker keys are made in Admin > API keys | Accepted |
| 0064 | The server builds a BIF scrub preview for TV clients | Accepted |
| 0065 | Watch-together invites ride on recommendations, and a client without a live stream polls | Accepted |
| 0066 | Roku ships as a beta app, signed with one dev key | Accepted |
| 0067 | The all-libraries Recently added row is a setting, off by default | Accepted |
| 0068 | TMDB fills actor photos and bios | Accepted |
| 0069 | Episodes take TMDB guest stars as cast | Accepted |
| 0070 | One native Kotlin app serves Fire TV, Android TV and Google TV | Accepted |
| 0071 | Library folders come from a server-side picker | Accepted |
| 0072 | The client names its HLS segment container, and Roku asks for MPEG-TS | Accepted |
| 0073 | The server draws images at fixed widths | Accepted |
| 0074 | Admins queue files for conversion by profile | Accepted |
| 0075 | Conversion extracts embedded subtitles | Proposed |
| 0076 | A VMAF search picks the quality number | Accepted |
| 0077 | Conversion encodes on Rockchip hardware | Accepted |
| 0078 | Admins pause conversion | Accepted |
| 0079 | Conversion shows its work | Accepted |
| 0080 | One title keeps many file versions | Accepted |
| 0081 | Profiles name the source codecs they convert | Accepted |
| 0082 | A finished Keep both file asks for a scan | Accepted |
| 0083 | Profiles scale down, re-encode audio and keep a schedule | Accepted (decision 2 superseded by 0086, decision 4 narrowed by 0096) |
| 0084 | The queue shows one view at a time, and episodes can carry an air date | Accepted (Failed grouping superseded by 0092) |
| 0085 | Profiles set a minimum saving | Accepted |
| 0086 | VMAF samples estimate the saving, and there are more of them | Accepted (CRF consequence superseded by 0089) |
| 0087 | Waiting conversion jobs move to the top | Accepted |
| 0088 | Profiles set a source type and HDR; interlaced video is deinterlaced | Accepted |
| 0089 | CRF profiles with a minimum saving estimate it from samples | Accepted |
| 0090 | Containers run least-privilege | Accepted |
| 0091 | The Skein server runs on Kubernetes | Accepted |
| 0092 | Failed conversions group by show | Accepted |
| 0093 | A Genre panel narrows a library list | Accepted |
| 0094 | A collection is a named tag, shown in a Collections library | Accepted |
| 0095 | Workers decode in hardware on Rockchip, for every video job | Accepted |
| 0096 | A worker converts one file at a time | Accepted |
| 0097 | Rockchip decodes AV1 that its container labels interlaced | Accepted |

New ADR: copy `0000-template.md`, take the next number, add a row here.
