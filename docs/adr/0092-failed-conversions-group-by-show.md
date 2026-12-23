# 0092. Failed conversions group by show

- Status: Accepted
- Date: 2026-12-23
- Supersedes: 0084 (grouping of the Failed view)

## Context
Waiting and Done group by show. Failed groups by cause (ADR 0084), so one show
is spread over many groups and each heading is a long error message. The server
also clears the worker name when a job ends, so only some errors say where the
job failed.

## Decision
`failed` returns groups by show, in the same order as `waiting` and `done`.
Movies share one group. A failed job keeps the worker it failed on in `node`,
and its row shows the worker and the error. Retry clears `node`.

## Consequences
- All three grouped views read the same way and share one query.
- Retry all and Remove all in Failed act on one show, or on Movies.
- The queue no longer lists causes or counts them. `error` still filters the
  queue and bulk actions by cause for API callers.
- A migration fills `node` for earlier failures from their logs.
