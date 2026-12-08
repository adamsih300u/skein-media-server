# 0021. Admins can write tags into music files

- Status: Accepted
- Date: 2026-12-07

## Context
Music is grouped by what the files' tags say, and other tools read the same
files, so a fix kept only in Skein's database would leave them wrong. Media is
mounted read-only by default, and a damaged original may be unrecoverable.

## Decision
Skein writes tags with TagLib (go-taglib, WebAssembly, no CGO) for albums and
tracks, as a queued job in the scanner role. Each file is copied beside the
original, tagged, checked to have identical audio, then renamed over it. Old
tags are kept in `tag_jobs.before`. Writing is possible only where the admin
mounts the folder read-write.

## Consequences
Fixes travel with the files. A rewritten file gets a new inode and the Skein
user as owner unless Skein may chown, and breaks hard links. Tools that manage
tags (Lidarr) may overwrite edits. There is no undo screen yet. Video files
are never written.
