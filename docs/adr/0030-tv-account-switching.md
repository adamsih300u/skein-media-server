# 0030. A TV switches between the accounts that approved it, with no PIN

- Status: Accepted
- Date: 2026-12-08

## Context
A TV is shared. Asking for a new code at each change of person is too slow. Open switching lets a filtered viewer pick an unfiltered account.

## Decision
A TV keeps one session for each account that approved it by code (ADR 0019). Anyone holding the remote can switch between them without a PIN.

## Consequences
- The server does not change. Sessions are already per account and device, and each can be revoked alone.
- Language filters and viewing limits follow the account in use, so they do not bind the TV. You control them by choosing which accounts approve it.
- A PIN can be added later. It needs a new ADR if it is enforced by the server.
