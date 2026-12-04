-- Extras: trailers, featurettes and other bonus videos attached to a movie.
-- A separate table, so no item listing, count, search or "latest" row can
-- ever include one by accident.

CREATE TABLE extras (
    id            uuid PRIMARY KEY,
    library_id    uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    parent_id     uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    kind          text NOT NULL CHECK (kind IN ('trailer', 'behindthescenes', 'deletedscene', 'featurette',
                                                'interview', 'scene', 'short', 'clip', 'other')),
    key           text NOT NULL,
    path          text NOT NULL,
    name          text NOT NULL,
    size_bytes    bigint,
    mtime         timestamptz,
    duration_ms   bigint,
    container     text,
    width         integer,
    height        integer,
    streams       jsonb NOT NULL DEFAULT '[]',
    date_added    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (library_id, key)
);
CREATE INDEX extras_parent ON extras (parent_id, kind, name);

GRANT SELECT ON extras TO skein_user;
ALTER TABLE extras ENABLE ROW LEVEL SECURITY;
CREATE POLICY extras_visible ON extras FOR SELECT TO skein_user
    USING (skein_all_libraries() OR library_id = ANY (skein_libraries()));
