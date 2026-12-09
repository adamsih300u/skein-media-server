# 0046. A worker's ID comes from its name

- Status: Accepted
- Date: 2026-12-09

## Context
ADR 0045 has a worker save a random ID in its scratch folder. The scratch folder is RAM on Kubernetes, so each restart made a new worker and orphaned its overrides. A fix with a disk volume ties each worker to storage.

## Decision
- A worker derives its ID from its name: the first 8 bytes of a SHA-256 hash, in hex. The name is `SKEIN_SERVER_NAME`, which defaults to the host name.
- A worker writes no file. The scratch folder holds only temporary segments.
- The Kubernetes manifest is a DaemonSet that sets `SKEIN_SERVER_NAME` from `spec.nodeName`. Each node keeps one ID across restarts, reschedules and image updates.
- A worker with no name does not start. It prints what to set.
- This replaces the first bullet of ADR 0045. The rest of ADR 0045 stands.

## Consequences
- A worker needs no storage. A new node gets a worker and an ID with no extra step.
- Two live workers with one name share an ID. The newer connection replaces the older one. Give each worker its own name.
- A renamed worker is a new worker. The old card stays offline until the admin forgets it.
