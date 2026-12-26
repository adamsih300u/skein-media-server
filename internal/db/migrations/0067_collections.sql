-- A collection is a tag with a name people see (ADR 0094). Its titles are the
-- movies and shows that carry the tag.

CREATE TABLE collections (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL CHECK (name <> ''),
    tag        text NOT NULL UNIQUE CHECK (tag <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX collections_name ON collections (lower(name));

GRANT SELECT ON collections TO skein_user;
ALTER TABLE collections ENABLE ROW LEVEL SECURITY;
-- Visible while one of its titles is, so a name never reveals hidden titles.
CREATE POLICY collections_visible ON collections FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i
                   WHERE i.tags @> ARRAY[collections.tag] AND i.kind IN ('movie', 'series') AND i.version_of IS NULL));
