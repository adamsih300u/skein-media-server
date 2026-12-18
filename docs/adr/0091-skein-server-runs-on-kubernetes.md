# 0091. The Skein server runs on Kubernetes

- Status: Accepted
- Date: 2026-12-18

## Context
The server and Postgres run on Devbox with Docker Compose. Devbox is a single VM, and the transcode workers already run in the cluster (ADR 0044). The cluster has Longhorn storage, the media NFS exports and the Contour proxy that serves `skein.pilbeams.net`.

## Decision
The server and Postgres run in namespace `media-handling` from the manifests in `deploy/k8s/server/`. Devbox stays as the development server at `skein-dev.pilbeams.net`. We move data from Devbox with a backup and `skein restore` (ADR 0060), then move `skein.pilbeams.net` to the cluster.

- Server: one Deployment, any node, strategy Recreate. It mounts the media exports at the same paths as Devbox, because library paths are stored as absolute paths.
- Postgres: one StatefulSet with a Longhorn volume (3 replicas).
- Config and backups: Longhorn volumes (3 replicas). Backups have no NFS target yet; Longhorn's own backup target copies them off the cluster.
- Derived files and cache: one 100 Gi volume on storage class `longhorn-2r` (2 replicas). Both can be rebuilt, so they take fewer replicas.
- Transcode segments: memory, 2 Gi.
- Trusted proxies: the pod network, 10.5.0.0/16, where the Envoy pods run.

## Consequences
- The server survives a node loss; Devbox no longer carries production.
- Changing the server's paths, ports or storage now means editing manifests, not `.env`.
- Workers keep `SKEIN_API_URL=https://skein.pilbeams.net`, so the cutover needs no worker change.
- Speech analysis is out of scope. Language jobs wait until a speech worker joins.
- A new node needs no change to trusted proxies. On Devbox, each new node's address has to be added.
