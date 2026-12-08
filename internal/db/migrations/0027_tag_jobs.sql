-- Writing tags into music files (ADR 0021). The scanner role does the file
-- work, so jobs are queued here. before keeps every file's old tags, the way
-- back if an edit was wrong. Admin-only: no grant to skein_user.
CREATE TABLE tag_jobs (
    id           bigserial PRIMARY KEY,
    item_id      uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    library_id   uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    changes      jsonb NOT NULL,
    state        text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'running', 'done', 'failed')),
    error        text NOT NULL DEFAULT '',
    files_total  integer NOT NULL DEFAULT 0,
    files_done   integer NOT NULL DEFAULT 0,
    before       jsonb NOT NULL DEFAULT '[]',
    created_at   timestamptz NOT NULL DEFAULT now(),
    heartbeat_at timestamptz,
    finished_at  timestamptz
);
CREATE UNIQUE INDEX tag_jobs_one_pending ON tag_jobs (item_id) WHERE state IN ('queued', 'running');
CREATE INDEX tag_jobs_item ON tag_jobs (item_id, id DESC);
