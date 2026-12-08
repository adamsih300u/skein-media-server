# 0029. Videos libraries show folders and save edits to .nfo files

- Status: Accepted
- Date: 2026-12-08

## Context
Home movies, web shorts and similar files have little metadata, and an online
lookup matches them to strangers. Their folders carry the meaning. An admin's
edits should travel with the files.

## Decision
A `videos` library's items are movies named after their files, browsed by
folder, and never looked up online. Edits are saved in Postgres as before
(ADR 0020) and copied to `<filename>.nfo` in the Kodi format.

## Consequences
Playback, resume, search and the language filter work with no new code. Videos
also show up wherever movies are searched or recommended.

- The .nfo is rewritten in place. Elements Skein does not edit are kept. The
  first version is stored, so "Undo my edit" restores it.
- Writing needs a read-write mount. Without one the edit stays in Skein and the
  admin is told.
- Folder tags are stored in Skein only. A new file in the folder has them from
  the moment it is added.
- A year comes from the .nfo, else from the file name. Creation tags in the
  file are ignored.
- A renamed file is a new video: its history and edits do not follow.
- A poster is an image with the video's name, else a frame from the video.
