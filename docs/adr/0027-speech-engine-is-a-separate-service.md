# 0027. The speech engine is a separate service

- Status: Accepted
- Date: 2026-12-08

## Context
The language filter (ADR 0026) needs the time of each spoken word. The chosen
engine, faster-whisper, is Python with native libraries and a 1.5 GB model.
Skein is one Go binary in one image, and most servers do not use the filter.

## Decision
The engine runs as its own optional container. Skein sends it 16 kHz mono audio
over HTTP at `SKEIN_SPEECH_URL` and reads back one JSON line per word. Skein
keeps the queue, the results and every rule.

## Consequences
- The Skein image stays small and has no Python.
- The engine can run on a faster machine, or be replaced, without a Skein change.
- You start one more container to use the filter.
- The service has no sign-in. Keep it on a private network.
- The speech image is built from the repository. It is not published yet.
