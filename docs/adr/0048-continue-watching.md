# 0048. One Continue watching row, built by the server

- Status: Accepted
- Date: 2026-12-09

## Context
Home showed "Continue watching" for unfinished titles. The next episode of a show lived only in `/items/next-up`, which no row used. Neither list had a time limit, so a show from two years ago still appeared.

## Decision
- `GET /items/continue` returns one list: unfinished movies and episodes, plus the next episode of each show you follow. A show appears once. An unfinished episode wins over the next one.
- The list is ordered by most recent activity. Each title carries a caption from the server: "S2E4 · 23 min left" or "Next: S2E5".
- Each person has one setting, `continueDays`: 14, 30, 90 (default), 180, 365, or 0 for any time. It applies to both kinds of card. The server sends the choices with the preferences.
- A person sets a movie or show aside with `POST /items/{id}/continue/dismiss`. The entry is stored per person, keyed by the movie or the show. It returns when the person watches that title again. Clients offer it in the title's context menu, never as a button drawn on the poster.
- `/items/resume` and `/items/next-up` stay as they are, for Jellyfin clients.

## Consequences
- Every client draws the same row and agrees on its rules.
- A show you stop watching leaves the row after `continueDays` with no action.
- Changing the choices or the default needs a new ADR.
