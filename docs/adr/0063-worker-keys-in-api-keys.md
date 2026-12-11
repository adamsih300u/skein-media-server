# 0063. Worker keys are made in Admin > API keys

- Status: Accepted
- Date: 2026-12-11

## Context
ADR 0044 had the admin make worker keys in Admin > Workers. The list sat under two long queues and was easy to miss. It also split API keys across two screens. The admin asked for keys in one place.

## Decision
- Admin > API keys makes, copies and revokes every key, worker keys included.
- A worker records the key it connected with (`worker_settings.key_id`, migration 0048). Revoking the key clears the link and keeps the worker.
- Each key row shows how many workers last connected with it and how many are connected now. Revoke asks once and names that count.
- Each worker card names its key.
- Admin > Workers has no key form. Deployment docs say where to make the key.

## Consequences
- Keys live in one place. The Workers page is about machines.
- A worker that connected before migration 0048 shows no key until it reconnects.
- The server cannot tell which key an offline worker used if that key is revoked.
- Amends ADR 0044 on where the key is made. The rest of 0044 stands.
