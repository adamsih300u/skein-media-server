# 0057. Marker jobs, intro matching and the analysis slot

- Status: Accepted
- Date: 2026-12-10

## Context
ADR 0051 sends intro and credit detection to workers through the path that speech uses (ADR 0049). It leaves open how the work is split, where results live and how a worker shares its CPU between speech, markers and transcodes.

## Decision
- A worker has one analysis slot. Speech and marker work both take it, so a worker runs one analysis at a time. A transcode on the worker stops the analysis in the slot. The job goes back to the queue and keeps what it saved.
- The worker does two things for markers, each on one file:
  - Fingerprint: Chromaprint over the first 10 minutes of the first audio track.
  - Credits: `blackdetect` and `silencedetect` over the last 5 minutes of an episode, or the last 12 minutes of a longer film.
- The server matches fingerprints. It compares an episode with up to five others in the same season and takes the run of matching audio that most comparisons agree on. A run is a marker only when it lasts 15 to 180 seconds. A season needs three fingerprinted episodes. Fewer give no marker.
- Movies get credits only. Episodes get both.
- Jobs are queued by the server for every movie and episode that has a file. A replaced file (a new size) is analysed again. The admin sets nothing.
- Postgres holds one row per title in `marker_jobs`: state, node, fingerprint and the found times. Workers hold no database.
- `Item.markers` lists `intro` and `credits` spans in milliseconds. The server writes it. Clients show a button and draw nothing else.
- A job runs on this server's own FFmpeg only when no worker is connected.

## Consequences
- A worker with a speech job in its slot does no marker work until the title is done or a transcode moves it. A long film holds the slot for hours.
- The credits rule is a heuristic. A show with no black frame or silence before the credits gets no marker. The server never guesses.
- The default image and the worker image both need an FFmpeg with Chromaprint (ADR 0051). Without it, fingerprint jobs fail with a message that says so, and credits jobs still run.
- A fingerprint is about 20 KB per title. The table keeps it so a new episode can match without reading old files again.
