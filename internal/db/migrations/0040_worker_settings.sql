-- Per-worker transcode overrides (ADR 0045). A worker is known by the ID it
-- saves in its scratch volume. An empty or zero field inherits the global
-- setting from Admin > Transcode.
CREATE TABLE worker_settings (
    worker_id     text PRIMARY KEY,
    name          text NOT NULL,
    encoder       text NOT NULL DEFAULT '',
    ahead_seconds integer NOT NULL DEFAULT 0,
    max_sessions  integer NOT NULL DEFAULT 0,
    disabled      boolean NOT NULL DEFAULT false,
    seen_at       timestamptz NOT NULL DEFAULT now()
);
