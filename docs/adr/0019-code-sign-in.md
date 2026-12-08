# 0019. Code sign-in for devices without a keyboard

- Status: Accepted
- Date: 2026-12-07

## Context
Typing a password with a TV remote is slow, and a Roku app is next. Jellyfin
apps already have a flow for this, Quick Connect.

## Decision
A device asks for a six-digit code and keeps a secret. Someone already signed
in looks the code up, sees the device and its address, and approves it. The
device then trades its secret, once, for an ordinary session. One service
serves both `/api/v1/auth/code` and Jellyfin's Quick Connect endpoints.

- Codes expire after 10 minutes and live in Postgres, so any pod can serve
  any step (ADR 0011).
- Only a signed-in person can approve, never an API key, and only for their
  own account.
- Wrong codes are throttled per user like wrong passwords. At most 5 codes
  wait per address and 500 in all.
- Changing a password or disabling an account drops approvals not yet used.

## Consequences
TVs never see a password. Jellyfin apps get Quick Connect too. Anyone who can
reach the server can ask for a code, so the limits above matter. Someone could
also try to talk a user into approving their code, which is why the device and
address are shown first. Quick Connect has no admin off switch.
