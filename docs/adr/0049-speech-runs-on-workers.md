# 0049. Speech analysis runs on workers

- Status: Accepted
- Date: 2026-12-09

## Context
The language filter (ADR 0026) hears each title with a speech engine (ADR 0027). That engine runs on the Devbox, which also runs the server, Postgres and the ledger job. Speech competes with everything else there.

Workers already hold a connection to the server (ADR 0044), read the media from their own mounts and have idle CPU. The AMD64 worker has the fastest CPU in the cluster.

The language job already saves what it has heard every minute and carries on from there after a restart (`resume.go`). A job needs no chunking or lease to survive a lost node.

## Decision
- A worker that has a speech engine beside it offers speech. It reads `SKEIN_SPEECH_URL`, and reports `speech` and its CPU `arch` in its status.
- The server keeps the queue, the heartbeat and the saving of heard words. It sends one request down the worker connection: file path, audio track, and the millisecond to start from. The worker reads the file from its own mount, extracts the audio into its scratch folder and streams it to its engine. It sends each word back as one line.
- The server picks a worker that has speech, is enabled and holds no transcode session. AMD64 workers come first, then others, then the one with the shortest name.
- This server's own speech engine runs a job only when no worker with speech is connected. When workers with speech are connected but busy, the job waits.
- Transcodes come first. When a worker starts a session, the server stops speech on that worker. The job keeps its words, goes back to the queue and carries on from the last saved word on the next free worker.
- The admin sets nothing. Admin > Language filter shows which node runs each title. Admin > Workers shows each worker's CPU and whether it offers speech. Disabling a worker stops speech there too.
- Storage on the worker: the extracted audio goes to a disk-backed `emptyDir`, since a two-hour film is about 230 MB. The model cache is an `emptyDir` on the speech container. The model downloads once each time the pod starts. The transcode scratch stays an in-memory `emptyDir`, as before.

## Consequences
- The Devbox sheds the speech load once a worker with speech joins. Nothing changes until then.
- A pod start downloads the model again. If that takes too long, bake the model into the speech image in a new ADR.
- A job that moves loses at most the last minute of words, plus a 5 second overlap.
- A worker needs the same media mounts as the server. A worker without them fails the job and the server queues it again.
- ARM64 workers offer speech when a speech container runs beside them. The manifests do not add one.
- Chunked jobs and leases (proposed in chat, 2026-12-09) are not built. Saved words do the same work with no new state.
- Intro and credits analysis will reuse this path and gets its own ADR.
