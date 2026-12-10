-- Intro and credit markers (ADR 0057). One row per movie or episode: the queue
-- state, what a worker found and the fingerprint other episodes match against.
-- Server side only: no grant to skein_user.
CREATE SEQUENCE marker_queue_order;
CREATE TABLE marker_jobs (
    item_id          uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    state            text NOT NULL DEFAULT 'queued'
                     CHECK (state IN ('queued', 'running', 'done', 'failed')),
    position         bigint NOT NULL DEFAULT nextval('marker_queue_order'),
    attempt          integer NOT NULL DEFAULT 0,
    -- What a running job does now (fingerprint or credits) and on which machine.
    step             text NOT NULL DEFAULT '',
    node             text NOT NULL DEFAULT '',
    error            text NOT NULL DEFAULT '',
    -- The file that was analysed. A replaced file is analysed again.
    source_size      bigint NOT NULL DEFAULT 0,
    fingerprint      bytea,
    credits_done     boolean NOT NULL DEFAULT false,
    credits_start_ms bigint,
    intro_start_ms   bigint,
    intro_end_ms     bigint,
    created_at       timestamptz NOT NULL DEFAULT now(),
    heartbeat_at     timestamptz,
    finished_at      timestamptz
);
CREATE INDEX marker_jobs_queue ON marker_jobs (position) WHERE state IN ('queued', 'running');
