# 0084. The queue shows one view at a time, and episodes can carry an air date

- Status: Accepted (Failed grouping superseded by 0092)
- Date: 2026-12-15

## Context
A show of 200 episodes buries the running jobs in one flat list. The server sends every job every 5 seconds.

Talk shows and game shows name files by date ("Show - 2017-03-06 - Title"). The scanner finds no episode number, so the queue printed `E00`, and episodes sorted by name instead of by date.

## Decision
**Queue views.** `GET /convert/queue` takes `view` (`active`, `waiting`, `failed`, `done`), `group`, `error`, `limit` and `offset`. It always returns the count per state.
- `active` returns running jobs.
- `waiting` and `done` return groups by show (movies share one group). `failed` returns groups by cause. The server normalises numbers in an error, so "best is 89.1" and "best is 88.7" are one cause.
- A request with `group` or `error` returns that group's jobs, one page at a time.
- `POST /convert/bulk` retries or removes every job in a view or group. Running jobs are never touched.

**Air dates.** An item has an optional `air_date`. The scanner reads `YYYY-MM-DD`, `YYYY.MM.DD` and `YYYY MM DD` from an episode file name that has no `SxxExx` or `1x02`.
- The episode number stays empty. The season comes from the season folder, else the air year.
- Episodes order by season, number, air date, then name. "Next episode" uses the same order.
- The title shows the air date when there is no number.

## Consequences
- The web queue stays small at any length. Each view is one request.
- Clients show a dated episode as its date. The server sends `airDate`, and a client only formats it.
- A migration fills `air_date` for existing episodes from their path, so no rescan is needed.
- The grouping rules live on the server, so every client groups the same way.
