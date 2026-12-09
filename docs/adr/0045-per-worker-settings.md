# 0045. Each worker reports its encoders and takes its own settings

- Status: Accepted; first decision bullet superseded by 0046
- Date: 2026-12-09

## Context
ADR 0044 shows the admin a worker's name, current encoder and session count. The admin cannot see what a worker's hardware can encode. One encoder setting applies to every worker, so an Orange Pi and the Devbox cannot differ. A worker is known only by its host name, which can change.

## Decision
- A worker saves a random ID in `worker-id` in its scratch folder and sends it on connect. The ID survives restarts and renames. A wiped scratch folder makes a new worker.
- A worker serves its encoder report (`GET /cluster/v1/report`) over the connection. The server fetches it when the worker joins and every 5 minutes.
- Migration 0040 adds `worker_settings`: the worker's ID, last name, last seen time and an override. The override has an encoder, a look-ahead, a session cap and a disabled flag. An empty or zero field uses the setting from Admin > Transcode.
- The server pushes the global settings with the override laid over them. A change reaches a worker within 5 seconds.
- The router skips a disabled worker and a worker at its cap. On equal load, a worker on a hardware encoder goes first. The server's own transcoder is still the last candidate.
- The server refuses an encoder that the worker's own report does not show as ready. A worker that has not reported yet is not checked.
- Admin > Workers shows one card per worker, offline ones included. Each card has the override form and the worker's encoder report. The admin can forget an offline worker.
- `PUT /workers/{workerId}` saves an override. `DELETE /workers/{workerId}` forgets a worker that is offline.

## Consequences
- Each worker's hardware is visible, so a broken Rockchip device shows as Failed with its reason instead of a silent fall back to software.
- A worker cap or a disabled flag stops new videos only. Videos in progress finish on that worker.
- The server writes one row per worker when it connects. It writes nothing else for workers.
- A worker whose scratch folder is not kept appears as a new worker after each restart. Mount the scratch folder on a volume that lasts.
