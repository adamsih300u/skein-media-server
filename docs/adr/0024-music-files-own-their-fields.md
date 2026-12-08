# 0024. Music files own their names, years and genres

- Status: Accepted
- Date: 2026-12-08

## Context
Albums and tracks had two editors that overlapped (ADR 0020 and 0021). A title
or year set in Skein hid what the file said, any tag save discarded those
edits, and a genre set in Skein never reached Jellyfin apps, Subsonic apps or
mixes, which read the files' genres.

## Decision
Each field has one editor. Where an album's or track's files are writable,
title, sort title and year are changed only in the file tags. Music genres are
always the files'. The server lists these fields (`ItemEditor.fromFiles`) and
refuses to set them. Synopsis, tagline, premiered date, studio, age rating,
score and visibility tags stay in Skein. This narrows ADR 0020 for music.

A tag save drops only the edits of the fields it wrote, and rereads the
written files' folders before it reports done. A library scan follows.

## Consequences
What Skein shows for these fields is what other tools read. Genres in a
read-only folder cannot be changed. An edit made earlier stays visible until
it is undone or its field is written. Sort tags (TITLESORT, ALBUMSORT) are now
read; files that already carry them take effect when next reread.
