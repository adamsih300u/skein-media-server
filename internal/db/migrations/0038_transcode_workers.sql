-- Transcode workers (ADR 0042). A worker row is a heartbeat; a session row says
-- which worker holds an HLS session. Server-side only: no grant to skein_user.
CREATE TABLE transcode_workers (
    id      text PRIMARY KEY,
    url     text NOT NULL,
    encoder text NOT NULL,
    active  integer NOT NULL DEFAULT 0,
    seen_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE transcode_sessions (
    id         text PRIMARY KEY,
    worker_id  text NOT NULL REFERENCES transcode_workers (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
