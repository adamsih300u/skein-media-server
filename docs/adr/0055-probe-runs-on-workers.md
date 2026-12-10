# 0055. ffprobe runs on workers

- Status: Accepted
- Date: 2026-12-10

## Context
A scan walks the library, runs ffprobe on each new or changed file and writes rows. ffprobe is the CPU cost. The walk and the row writes are light. ADR 0054 moves the whole scanner into its own container, but that container still needs Postgres and `/config`, so it can't leave the API node's network.

Workers hold no database (ADR 0044). They read media from their own mounts at the same paths as the server. ADR 0049 already sends one request down the worker connection and streams the answer back.

## Decision
- ffprobe becomes an engine with one method: file path in, probe result out. `internal/probe` holds the request, the result type and the local engine. The scanner calls the engine and no longer runs ffprobe itself.
- The server sends a probe request down a worker connection. The worker runs ffprobe on its own mount and returns the result as typed JSON. The server writes the rows.
- The walk, the comparison with the database, tag writing and artwork stay on the scanner. Artwork never crosses the wire, so `/config` stays on the API node and Postgres stays closed.
- The server picks the enabled worker with no transcode session and the fewest probes in flight. Probes never wait on speech.
- The local engine runs a probe when no worker is idle, or when a worker fails the request. A scan never stalls on a busy cluster.
- The admin sets nothing.
- A request holds one file. A worker lost mid-probe fails that file only, and the local engine reads it instead.

## Consequences
- ffprobe CPU moves off the API node once a worker joins. Nothing changes until then.
- A worker needs the same media mounts as the server. A worker without them fails the probe and the file is cataloged without details.
- Marker analysis (ADR 0051) will use the same path and gets its own ADR.
- Workers dial the API process. Probes reach workers only when the scanner role runs in that process, as under `--target=all` or `api,scanner`. The separate scanner container of ADR 0054 has no workers, so it probes locally. Pick one: an isolated scanner container, or probes on workers.
- A scanner on a separate machine is out of scope. It would need an API path for rows and artwork.
