-- The language filter (ADR 0026). A job holds everything heard in one title and
-- its subtitle lines; mutes are worked out from them and the word list when
-- needed. Server-side only: no grant to skein_user.
ALTER TABLE users ADD COLUMN language_filter boolean NOT NULL DEFAULT false;

CREATE SEQUENCE language_queue_order;
CREATE TABLE language_jobs (
    item_id      uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    state        text NOT NULL DEFAULT 'queued'
                 CHECK (state IN ('queued', 'running', 'done', 'failed', 'no_subtitles')),
    position     bigint NOT NULL DEFAULT nextval('language_queue_order'),
    attempt      integer NOT NULL DEFAULT 0,
    progress     integer NOT NULL DEFAULT 0,
    error        text NOT NULL DEFAULT '',
    -- The file that was heard. A replaced file has other times.
    source_size  bigint NOT NULL DEFAULT 0,
    heard        jsonb NOT NULL DEFAULT '[]',
    lines        jsonb NOT NULL DEFAULT '[]',
    -- The admin's review: mutes undone and lines muted by hand, by start time.
    unmuted      bigint[] NOT NULL DEFAULT '{}',
    muted_lines  bigint[] NOT NULL DEFAULT '{}',
    created_at   timestamptz NOT NULL DEFAULT now(),
    heartbeat_at timestamptz,
    finished_at  timestamptz
);
CREATE INDEX language_jobs_queue ON language_jobs (position) WHERE state IN ('queued', 'running');
