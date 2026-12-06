# 0003. Per-user isolation: app checks over Postgres RLS

- Status: Accepted
- Date: 2026-12-06

## Context
Watch history and per-user data must never leak between users.

## Decision
Argon2id passwords and hashed session tokens. App-level access checks, with Postgres row-level security underneath where it scales. Hidden items return 404, not 403. Privacy-affecting preferences (such as the Wrapped opt-out) are enforced by the server.

## Consequences
A bug in app code is caught by RLS. Clients cannot bypass an opt-out. Details in `docs/plans/secure-multi-user.md`.
