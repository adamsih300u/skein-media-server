# 0014. Now Playing: players report, the server records delivery

- Status: Accepted
- Date: 2026-12-07

## Context
Admins need to see who is playing what, and whether the server is converting
it, for every client: Skein web and phone apps, Jellyfin apps and Subsonic
apps. Direct play can fetch a whole song in seconds and then play it for
minutes, so watching requests alone cannot tell what is playing, or whether it
is paused. Several processes may serve one viewer (ADR 0011).

## Decision
Two facts, kept apart in Postgres and joined when read:

- **How it is delivered** is recorded by the server when it plans or serves a
  file. Clients are never asked.
- **What is playing** is reported by the player: Skein clients send a heartbeat
  about every ten seconds (`PUT /me/now-playing`), Jellyfin apps use their
  playback reports, Subsonic apps their now-playing notice or, failing that,
  the stream request.

A report lasts 45 seconds; one inferred from a stream request lasts as long as
the track, and never replaces a report the player made itself. There is one
entry per user and device. Only admins can read the list, and nothing is kept
as history.

## Consequences
- A player that stops reporting (a locked phone, paused) drops off the list.
- A Subsonic app that sends no now-playing notice and fetches the next song
  early may show that song a little before it starts.
- A client that loads two things at once shows only the last one reported.
- Admins see titles from libraries and tags they have hidden from themselves.
- Play history and Wrapped are unaffected; they have their own records.
