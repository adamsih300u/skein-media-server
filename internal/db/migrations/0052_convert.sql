-- Conversion profiles and queue (ADR 0074). Server side only: no grant to
-- skein_user. Workers never reach these tables; they claim jobs through the API.
CREATE TABLE convert_profiles (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text NOT NULL UNIQUE,
    mode          text NOT NULL CHECK (mode IN ('copy', 'crf', 'vmaf')),
    codec         text NOT NULL DEFAULT '' CHECK (codec IN ('', 'h264', 'h265', 'av1')),
    crf           integer NOT NULL DEFAULT 0 CHECK (crf BETWEEN 0 AND 51),
    vmaf          double precision NOT NULL DEFAULT 0,
    -- Empty keeps every audio and subtitle stream.
    languages     text[] NOT NULL DEFAULT '{}',
    output        text NOT NULL CHECK (output IN ('replace', 'both')),
    software_only boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE SEQUENCE convert_queue_order;
CREATE TABLE convert_jobs (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id      uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    profile_id   uuid NOT NULL REFERENCES convert_profiles (id) ON DELETE CASCADE,
    state        text NOT NULL DEFAULT 'queued'
                 CHECK (state IN ('queued', 'running', 'done', 'failed', 'matched')),
    position     bigint NOT NULL DEFAULT nextval('convert_queue_order'),
    attempt      integer NOT NULL DEFAULT 0,
    node         text NOT NULL DEFAULT '',
    error        text NOT NULL DEFAULT '',
    progress     real NOT NULL DEFAULT 0,
    -- Sizes before and after, and the file the job wrote.
    source_size  bigint NOT NULL DEFAULT 0,
    result_size  bigint NOT NULL DEFAULT 0,
    result_path  text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    heartbeat_at timestamptz,
    finished_at  timestamptz
);
-- One open job per title.
CREATE UNIQUE INDEX convert_jobs_open ON convert_jobs (item_id) WHERE state IN ('queued', 'running');
CREATE INDEX convert_jobs_queue ON convert_jobs (position) WHERE state IN ('queued', 'running');
CREATE INDEX convert_jobs_profile ON convert_jobs (profile_id);

-- A show whose new episodes queue themselves under a profile.
CREATE TABLE convert_auto (
    series_id  uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    profile_id uuid NOT NULL REFERENCES convert_profiles (id) ON DELETE CASCADE
);
