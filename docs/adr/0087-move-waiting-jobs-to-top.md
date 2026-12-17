# 0087. Waiting conversion jobs move to the top

- Status: Accepted
- Date: 2026-12-17

## Context
Workers take the waiting job with the lowest `position` (ADR 0074). A job gets
its position when it is queued, so the Waiting view is first in, first out.
With hundreds of jobs waiting, the admin cannot get one title converted first.

## Decision
The admin moves a waiting job, or every waiting job of one show or of Movies,
ahead of every other waiting job. The server gives the moved jobs positions
below the lowest waiting position and keeps their order among themselves.
`POST /convert/queue/{id}/top` moves one job. `POST /convert/bulk` with action
`top`, view `waiting` and a group moves a group. The claim query does not
change. There is no drag to reorder and no priority level.

## Consequences
- A moved show runs in episode order, before everything queued earlier.
- The last move wins: moving a second group puts it ahead of the first.
- Retry still sends a job to the back.
- Positions can go below zero. The column is a `bigint`, so this is harmless.
- Admin stays on web (ADR 0074). The other clients get no button.
