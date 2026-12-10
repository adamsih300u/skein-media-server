# 0051. Intro and credit markers run on workers

- Status: Accepted
- Date: 2026-12-09

## Context
Clients need to offer "Skip intro" and "Next episode" near the credits. Finding those times reads whole files. The Devbox is the slowest node, and transcode workers already read the same media (ADR 0044, 0049).

## Decision
Marker detection runs on transcode workers through the router that ADR 0049 added for speech.
- The server sends a file path and a kind (intro or credits). The worker reads the file from its own mount and returns times. The server writes Postgres. Workers hold no database.
- Order: AMD64 workers, then other workers, then the Devbox only when no worker is connected. A transcode on a node stops its marker job. The job resumes on the next free worker.
- Intro: Chromaprint fingerprints of the first minutes of each episode in a season. The longest run that matches across episodes is the intro. Audio only, so every worker can do it.
- Credits: `blackdetect` and `silencedetect` over the last part of the file. Video decode, so VAAPI helps on AMD64.
- FFmpeg gains `--enable-chromaprint`. The one pinned build script adds it for both images, so they cannot drift. The default image grows by the library, about 1 MB.
- The server derives markers for every client. Clients show a button from the generated API types and draw nothing themselves.
- The admin sets nothing. Markers show in the same job list as language jobs, with the node.

## Consequences
- Both images carry detection. Only workers with a free slot run it.
- A new FFmpeg build is needed on both targets before the first marker job runs.
- A season needs at least three analysed episodes before intro matching is reliable. Fewer episodes give no marker and no guess.
- Clients wait for the generated types. Each client row in `docs/parity.md` is filled before this is done.
