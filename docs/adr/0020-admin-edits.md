# 0020. Admin edits are their own layer over files and providers

- Status: Accepted
- Date: 2026-12-07

## Context
Wrong titles and synopses need fixing, and a fix must survive rescans,
provider fetches and "reread metadata". Media is mounted read-only by default,
and search, sorting, Jellyfin and Subsonic all read the same columns.

## Decision
Edits are stored apart from what was read: `item_edits` for name, sort name
and year (a trigger keeps `items` showing the edited value and remembers the
scanned one) and `item_metadata.edited` for descriptive fields. An edited
field beats both .nfo and provider until the admin undoes it.

## Consequences
Every client agrees with no client code, and undo restores the latest scanned
value. Edits live only in Postgres, so they need a database backup. Cast and
artwork choice are not editable yet. Writing music tags into files is a
separate decision (0021).
