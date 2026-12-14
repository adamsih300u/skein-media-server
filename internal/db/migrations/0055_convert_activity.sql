-- What a conversion job does while it runs (ADR 0079).
ALTER TABLE convert_jobs
    ADD COLUMN stage      text             NOT NULL DEFAULT '',
    ADD COLUMN encoder    text             NOT NULL DEFAULT '',
    ADD COLUMN hardware   boolean          NOT NULL DEFAULT false,
    ADD COLUMN quality    integer          NOT NULL DEFAULT 0,
    ADD COLUMN score      double precision NOT NULL DEFAULT 0,
    ADD COLUMN speed      double precision NOT NULL DEFAULT 0,
    ADD COLUMN started_at timestamptz,
    -- The last time the machine reported progress or status. heartbeat_at only
    -- shows the server is waiting on it.
    ADD COLUMN heard_at   timestamptz;

CREATE TABLE convert_events (
    id      bigserial PRIMARY KEY,
    job_id  uuid        NOT NULL REFERENCES convert_jobs (id) ON DELETE CASCADE,
    attempt integer     NOT NULL,
    at      timestamptz NOT NULL DEFAULT now(),
    text    text        NOT NULL
);
CREATE INDEX convert_events_job ON convert_events (job_id, id);
