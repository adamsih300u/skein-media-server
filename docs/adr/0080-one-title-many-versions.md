# 0080. One title keeps many file versions

- Status: Accepted
- Date: 2026-12-14

## Context
One file is one item. Conversion in Keep both mode, or a second release dropped beside the first, makes a second item for the same episode or movie. That item has no watch state, favorite, edits or markers. Lists show the title twice.

User data hangs off `item_id` in many tables. Copying it to each sibling can drift.

## Decision
A title with several files has one lead item. Every other file's item points to the lead in `items.version_of`. The lead has `version_of` empty.

- **Slot:** files share a slot when they are the same episode (series, season, episode number) or the same movie (folder, name, year).
- **Lead:** the oldest item in the slot (`date_added`, then id). A lead never points to another item.
- **User data and edits:** they live on the lead only. Clients always play and report through the lead, so every version agrees by construction.
- **Browse:** lists, search, counts and Continue watching skip items with `version_of` set.
- **Per-file work:** trickplay, language filter and intro detection stay per item. Each describes one file.
- **Marks:** a new version copies the lead's intro and credit marks when the durations match within 1 s. Otherwise it analyses itself.
- **Playback:** the server ranks the lead's versions by direct play for the device, then by smaller file (`playback.Decide`). Jellyfin clients receive every version as `MediaSources`.
- **Grouping:** the server runs the grouping after each scan, in SQL. Scanners stay unaware of versions.
- **Lead removal:** when the lead's file is deleted, the next oldest version takes over. Its user data, edits and children move with the lead's identity.

A migration groups the duplicates that exist now and merges their user data onto the lead.

## Consequences
- Keep both and Replace keep one history, one favorite and one set of edits.
- Scanner, Sonarr swap handling and conversion need no change.
- Every new browse query must skip `version_of` items. A test lists every browse path with a three-version title.
- A deleted lead needs a promotion step.
- Rejected: copying user data to every sibling on each write. It can drift.
