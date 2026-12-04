-- Core schema: users, sessions, libraries, items, scan jobs.

CREATE TABLE users (
    id            uuid PRIMARY KEY,
    name          text NOT NULL,
    password_hash text NOT NULL,
    is_admin      boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_name_lower ON users (lower(name));

-- Tokens are stored hashed; the raw token only ever lives on the client.
CREATE TABLE sessions (
    id             uuid PRIMARY KEY,
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash     bytea NOT NULL UNIQUE,
    device_id      text NOT NULL DEFAULT '',
    device_name    text NOT NULL DEFAULT '',
    client         text NOT NULL DEFAULT '',
    client_version text NOT NULL DEFAULT '',
    created_at     timestamptz NOT NULL DEFAULT now(),
    last_seen      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user ON sessions (user_id);

CREATE TABLE libraries (
    id         uuid PRIMARY KEY,
    name       text NOT NULL,
    kind       text NOT NULL CHECK (kind IN ('movies', 'shows')),
    paths      text[] NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- key is the scanner's identity for an item: the file or folder path, or a
-- synthetic key for virtual items such as seasons without a folder.
CREATE TABLE items (
    id                  uuid PRIMARY KEY,
    library_id          uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    parent_id           uuid REFERENCES items (id) ON DELETE CASCADE,
    series_id           uuid REFERENCES items (id) ON DELETE CASCADE,
    kind                text NOT NULL CHECK (kind IN ('movie', 'series', 'season', 'episode')),
    key                 text NOT NULL,
    path                text,
    name                text NOT NULL,
    sort_name           text NOT NULL,
    year                integer,
    index_number        integer,
    parent_index_number integer,
    size_bytes          bigint,
    mtime               timestamptz,
    duration_ms         bigint,
    container           text,
    width               integer,
    height              integer,
    streams             jsonb NOT NULL DEFAULT '[]',
    date_added          timestamptz NOT NULL DEFAULT now(),
    date_modified       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (library_id, key)
);
CREATE INDEX items_library_kind_sort ON items (library_id, kind, sort_name);
CREATE INDEX items_parent_sort ON items (parent_id, index_number, sort_name);
CREATE INDEX items_series ON items (series_id, parent_index_number, index_number);
CREATE INDEX items_kind_added ON items (kind, date_added DESC);

-- Work queue for scanners. Claimed with FOR UPDATE SKIP LOCKED so any
-- number of scanner processes can share it.
CREATE TABLE scan_jobs (
    id            bigserial PRIMARY KEY,
    library_id    uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    state         text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'running', 'done', 'failed')),
    error         text NOT NULL DEFAULT '',
    files_seen    integer NOT NULL DEFAULT 0,
    files_probed  integer NOT NULL DEFAULT 0,
    items_removed integer NOT NULL DEFAULT 0,
    created_at    timestamptz NOT NULL DEFAULT now(),
    started_at    timestamptz,
    heartbeat_at  timestamptz,
    finished_at   timestamptz
);
CREATE INDEX scan_jobs_active ON scan_jobs (created_at) WHERE state IN ('queued', 'running');
-- One queued job per library, so repeated "scan" clicks coalesce, and one
-- running job per library, so two scanners never walk the same tree.
CREATE UNIQUE INDEX scan_jobs_one_queued ON scan_jobs (library_id) WHERE state = 'queued';
CREATE UNIQUE INDEX scan_jobs_one_running ON scan_jobs (library_id) WHERE state = 'running';
