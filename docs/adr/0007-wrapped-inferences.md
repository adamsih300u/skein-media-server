# 0007. Wrapped inferences are worded and ranked by the server

- Status: Accepted
- Date: 2026-12-06

## Context
Wrapped should say fun things about a year of plays, such as a listening age. There are many possible statements, most do not apply to a given person, and every client has to agree.

## Decision
- Each inference is a rule in `internal/insights`, pure Go over the year's plays.
- A rule offers nothing, or a card with a strength from 0 to 1: how pronounced the pattern is, scaled down when there is little evidence.
- The server returns the strongest six, at most two per group, in `Wrapped.insights`.
- A card is plain text (title, headline, detail) plus an optional picture. Clients draw it and never branch on its `id`.
- Ages come from the middle release year of what was played, assuming taste sets at 18. It is a game, and the card says how it was worked out.

## Consequences
A new inference is a server change only, and shipped clients show it. Wording is English only until the server learns the caller's language. Nothing is stored: cards are recomputed on each request from the caller's own history under row-level security.
