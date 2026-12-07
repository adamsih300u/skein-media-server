# 0010. Two transcode settings; the scratch space divides itself

- Status: Accepted
- Date: 2026-12-07
- Supersedes: 0009

## Context
ADR 0009 gave admins five settings. Three of them (rewind window, per-stream
cap, shared cap) asked them to do arithmetic the server can do itself.

## Decision
Admins set how far ahead to convert and which encoder to use; both are stored
in the database, with the environment supplying defaults until saved. The
server keeps one minute behind the viewer and gives each stream an equal share
of the scratch filesystem. The size of that filesystem is a deployment setting.

## Consequences
- Giving Skein more or less space is one change, `SKEIN_TRANSCODE_SIZE`.
- A scratch directory on a large shared disk is shared out as if it were all
  Skein's; the time window still bounds what each stream keeps.
- A tenth of the space is left free. When a viewer joins a nearly full space,
  others shrink only as they play on, so use can briefly overshoot.
- Previously saved values for the removed settings are ignored.
