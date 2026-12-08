-- Videos libraries (ADR 0029): files with little metadata, browsed by folder.
ALTER TABLE libraries DROP CONSTRAINT libraries_kind_check;
ALTER TABLE libraries ADD CONSTRAINT libraries_kind_check
    CHECK (kind IN ('movies', 'shows', 'music', 'audiobooks', 'videos'));

-- Tags an admin puts on a folder. Everything under it carries them, including
-- files added later. Admin-only: no grant to skein_user.
CREATE TABLE library_folder_tags (
    library_id uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    dir        text NOT NULL,
    tags       text[] NOT NULL,
    PRIMARY KEY (library_id, dir)
);

-- A new file has its folder's tags from its first moment, so a block rule
-- never misses it between the insert and the scan's tag refresh.
CREATE FUNCTION skein_folder_tags() RETURNS trigger LANGUAGE plpgsql AS
$$
BEGIN
    SELECT coalesce(array_agg(DISTINCT t), '{}') INTO NEW.tags
    FROM (
        SELECT unnest(NEW.tags) AS t
        UNION ALL
        SELECT unnest(f.tags) FROM library_folder_tags f
        WHERE f.library_id = NEW.library_id AND starts_with(NEW.path, f.dir || '/')
    ) x;
    RETURN NEW;
END
$$;

CREATE TRIGGER items_folder_tags BEFORE INSERT ON items
    FOR EACH ROW WHEN (NEW.path IS NOT NULL) EXECUTE FUNCTION skein_folder_tags();

-- An .nfo as it was before Skein first wrote it, so "Undo my edit" can
-- put its values back.
CREATE TABLE item_nfo_originals (
    item_id uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    body    text NOT NULL
);
