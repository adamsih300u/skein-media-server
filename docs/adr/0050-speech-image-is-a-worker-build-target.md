# 0050. The speech engine ships in a worker image target

- Status: Accepted
- Date: 2026-12-09

## Context
ADR 0049 ran the speech engine as a second container beside the AMD64 worker. That needs a second image repository, a second CI job and a package that must be public before the pod starts.

Adding Python and the engine to the default image would add about 470 MB to every role and every Pi, which cannot use it.

## Decision
- The Dockerfile gets a `speech` target built on `default`. It adds Python 3.12, the engine packages and `docker/speech/server.py`. The Go binary does not change. The engine files are the ones the Devbox sidecar builds, so the two cannot drift.
- The entrypoint `worker-entry` starts the engine on `127.0.0.1:8000`, restarts it when it stops and runs `skein` as the main process. The image sets `SKEIN_SPEECH_URL`, so the worker offers speech with no setting.
- CI builds `speech` for AMD64 only and publishes it as `skein-media-server:speech` and `speech-sha-<short>`. The separate speech repository and its CI job go away.
- The `default` and `rockchip` images stay as they are. A build without `--target` still builds `default`.
- The AMD64 worker manifest has one container and uses the `speech` tag.
- ADR 0027's separate service stays for the Devbox fallback (`compose.yaml`).

## Consequences
- An admin applies one manifest. There is no second image to publish or make public.
- The speech image is about 470 MB larger than `default`. Only AMD64 workers pull it.
- If the engine crashes, the worker keeps serving transcodes. A speech request fails while the engine restarts and the server queues the title again.
- The model still downloads on each pod start (ADR 0049).
- Supersedes the two-container layout in ADR 0049 and ADR 0027's separate service for workers.
