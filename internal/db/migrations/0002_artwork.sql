-- Artwork: per-library options, provider ids, chosen images, art job queue.

ALTER TABLE libraries ADD COLUMN options jsonb NOT NULL DEFAULT '{}';

-- provider_ids holds {"tmdb": "...", "imdb": "...", "tvdb": "..."} for exact
-- provider matches. art_checked_at throttles provider lookups per item.
ALTER TABLE items ADD COLUMN provider_ids jsonb NOT NULL DEFAULT '{}';
ALTER TABLE items ADD COLUMN art_checked_at timestamptz;

-- One row per chosen image. location says where the file lives: 'local' is a
-- sidecar Skein found (Radarr/Sonarr own it), 'central' is under /config,
-- 'media' is a file Skein wrote next to the media.
CREATE TABLE item_images (
    item_id    uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('primary', 'backdrop', 'logo', 'thumb', 'banner', 'art', 'disc')),
    idx        integer NOT NULL DEFAULT 0,
    source     text NOT NULL CHECK (source IN ('local', 'tmdb', 'fanarttv')),
    location   text NOT NULL CHECK (location IN ('local', 'central', 'media')),
    path       text NOT NULL,
    remote_url text NOT NULL DEFAULT '',
    width      integer,
    height     integer,
    locked     boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (item_id, kind, idx)
);

-- Work queue for the art worker, claimed with SKIP LOCKED like scan_jobs.
-- force re-checks providers for every item, not only the unchecked ones.
CREATE TABLE art_jobs (
    id           bigserial PRIMARY KEY,
    library_id   uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    state        text NOT NULL DEFAULT 'queued' CHECK (state IN ('queued', 'running', 'done', 'failed')),
    force        boolean NOT NULL DEFAULT false,
    error        text NOT NULL DEFAULT '',
    items_done   integer NOT NULL DEFAULT 0,
    images_saved integer NOT NULL DEFAULT 0,
    created_at   timestamptz NOT NULL DEFAULT now(),
    started_at   timestamptz,
    heartbeat_at timestamptz,
    finished_at  timestamptz
);
CREATE UNIQUE INDEX art_jobs_one_queued ON art_jobs (library_id) WHERE state = 'queued';
CREATE UNIQUE INDEX art_jobs_one_running ON art_jobs (library_id) WHERE state = 'running';
