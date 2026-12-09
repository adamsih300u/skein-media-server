# 0031. Admins see each account's watch history

- Status: Accepted
- Date: 2026-12-08

## Context
Play history was private to its account (migration 0015). The server owner asks to see what each account plays and when it was last used. Admins already see live playback in Now Playing (ADR 0014).

## Decision
Admins can read any account's watch history and its last sign-in and last active times. The server reads them as the owning role, after an admin check. Users still see only their own.

## Consequences
- An admin sees every title an account played, including music and audiobooks.
- Turning off Wrapped does not hide history from an admin.
- Podcasts and internet radio are not listed. Skein keeps no play history for them.
- A watched mark set by hand or by a sync tool looks the same as a play.
