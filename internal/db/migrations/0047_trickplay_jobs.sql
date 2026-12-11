-- Trickplay sheets (ADR 0059). One row per movie or episode: the queue state
-- and the layout of the sheets the server holds in the derived store.
-- Server side only: no grant to skein_user.
CREATE SEQUENCE trickplay_queue_order;
CREATE TABLE trickplay_jobs (
    item_id      uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    state        text NOT NULL DEFAULT 'queued'
                 CHECK (state IN ('queued', 'running', 'done', 'failed')),
    position     bigint NOT NULL DEFAULT nextval('trickplay_queue_order'),
    attempt      integer NOT NULL DEFAULT 0,
    node         text NOT NULL DEFAULT '',
    error        text NOT NULL DEFAULT '',
    -- The file that was cut. A replaced file is cut again.
    source_size  bigint NOT NULL DEFAULT 0,
    -- The layout of the stored sheets.
    sheets       integer NOT NULL DEFAULT 0,
    frames       integer NOT NULL DEFAULT 0,
    thumb_width  integer NOT NULL DEFAULT 0,
    thumb_height integer NOT NULL DEFAULT 0,
    bytes        bigint NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    heartbeat_at timestamptz,
    finished_at  timestamptz
);
CREATE INDEX trickplay_jobs_queue ON trickplay_jobs (position) WHERE state IN ('queued', 'running');
