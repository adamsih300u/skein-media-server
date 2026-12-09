# 0036. Skein does not import from Audiobookshelf

- Status: Accepted
- Date: 2026-12-09

## Context
Milestone 4 added a one-time import of Audiobookshelf progress and bookmarks.
It needs an export from Audiobookshelf, a path match between two servers and a
panel on every person's page. Its rules are hard to keep right for a job done
once.

## Decision
Skein drops the import: the endpoint, the panel and the export reader. Books
already imported keep their progress and bookmarks.

## Consequences
- A person who wants their Audiobookshelf progress later sets it by hand.
- Skein still reads Audiobookshelf's folder names and `metadata.json`.
- A future import returns as a server-side task for admins, with its own ADR.
