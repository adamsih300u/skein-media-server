# 0067. The all-libraries Recently added row is a setting

- Status: Accepted
- Date: 2026-12-12

## Context
Home showed a Recently added row for all libraries and one more for each library that asks for its own (ADR 0034). The same titles appeared twice.

## Decision
The all-libraries row is part of the person's look, next to the per-library rows. It is off by default.

- `recentlyAddedAll` in `GET /account/appearance` and `PUT /account/appearance` holds it.
- A saved look without the field reads as off. No migration is needed.
- Web and iOS draw the row only when it is on. Web covers both of its rows, "Recently added movies" and "New episodes".
- Roku has no all-libraries row, so the setting changes nothing there.
- Settings label: "Recently added row (all libraries)", under Appearance.

## Consequences
- The duplicate row goes away for everyone. A person who wants it turns it on once, and every app follows.
- This amends ADR 0034: the layout now also holds this row.
- A client that saves a look without the field turns the row off.
