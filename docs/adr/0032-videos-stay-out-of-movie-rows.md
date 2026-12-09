# 0032. Videos stay out of movie rows

- Status: Accepted
- Date: 2026-12-08

## Context
A Videos library's items are stored as movies (ADR 0029). Home videos and shorts crowd "Recently added movies" and count as movies in Wrapped and watch history.

## Decision
The server keeps Videos libraries out of any "recently added" list that does not name a library, and counts them apart from movies in Wrapped and watch history. An admin can give each Videos library its own "Recently added" row on Home.

## Consequences
- Every client and Jellyfin app follows the same rule.
- Storage is unchanged. Videos still appear in search, Continue watching, favorites and recommendations.
- The row setting is per library, not per user.
