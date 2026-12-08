-- Admin edits (ADR 0020). They are their own layer: items.name, sort_name
-- and year hold the edited value so every reader agrees, while item_edits
-- remembers what the scanner read, and item_metadata.edited holds the
-- descriptive fields that beat both the .nfo and the provider.

CREATE TABLE item_edits (
    item_id      uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    library_id   uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    name         text,
    sort_name    text,
    year         integer,
    scanned_name text NOT NULL,
    scanned_sort text NOT NULL,
    scanned_year integer,
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- A rescan writes what it read; keep that aside and keep the admin's value.
CREATE FUNCTION skein_keep_edits() RETURNS trigger LANGUAGE plpgsql AS
$$
DECLARE
    e item_edits%ROWTYPE;
BEGIN
    SELECT * INTO e FROM item_edits WHERE item_id = NEW.id;
    IF NOT FOUND THEN
        RETURN NEW;
    END IF;
    UPDATE item_edits SET
        scanned_name = CASE WHEN e.name IS NULL OR NEW.name IS DISTINCT FROM e.name THEN NEW.name ELSE scanned_name END,
        scanned_sort = CASE WHEN e.sort_name IS NULL OR NEW.sort_name IS DISTINCT FROM e.sort_name THEN NEW.sort_name ELSE scanned_sort END,
        scanned_year = CASE WHEN e.year IS NULL OR NEW.year IS DISTINCT FROM e.year THEN NEW.year ELSE scanned_year END
    WHERE item_id = NEW.id;
    NEW.name := coalesce(e.name, NEW.name);
    NEW.sort_name := coalesce(e.sort_name, NEW.sort_name);
    NEW.year := coalesce(e.year, NEW.year);
    RETURN NEW;
END
$$;

CREATE TRIGGER items_keep_edits BEFORE UPDATE OF name, sort_name, year ON items
    FOR EACH ROW EXECUTE FUNCTION skein_keep_edits();

ALTER TABLE item_metadata ADD COLUMN edited jsonb NOT NULL DEFAULT '{}';

-- Search reads the edited layer too; an edited field replaces the others.
CREATE OR REPLACE FUNCTION skein_refresh_search(item uuid) RETURNS void
LANGUAGE sql AS
$$ INSERT INTO item_search (item_id, library_id, doc)
   SELECT i.id, i.library_id,
          setweight(to_tsvector('english', i.name), 'A')
       || setweight(to_tsvector('english', coalesce(m.tagline, '') || ' '
              || array_to_string(i.tags, ' ') || ' ' || coalesce(m.genres, '')), 'B')
       || setweight(to_tsvector('english', coalesce(m.overview, '')), 'C')
       || setweight(to_tsvector('english', coalesce(m.cast_names, '') || ' ' || coalesce(m.studio, '')), 'D')
   FROM items i
   LEFT JOIN LATERAL (
       SELECT coalesce(edited ->> 'tagline', concat_ws(' ', nfo ->> 'tagline', fetched ->> 'tagline')) AS tagline,
              coalesce(edited ->> 'overview', concat_ws(' ', nfo ->> 'overview', fetched ->> 'overview')) AS overview,
              coalesce(edited ->> 'studio', concat_ws(' ', nfo ->> 'studio', fetched ->> 'studio')) AS studio,
              CASE WHEN edited ? 'genres' THEN skein_meta_words(edited, 'genres')
                   ELSE concat_ws(' ', skein_meta_words(nfo, 'genres'), skein_meta_words(fetched, 'genres')) END AS genres,
              concat_ws(' ', skein_meta_words(nfo, 'cast'), skein_meta_words(fetched, 'cast')) AS cast_names
       FROM item_metadata WHERE item_id = i.id) m ON true
   WHERE i.id = item
   ON CONFLICT (item_id) DO UPDATE SET library_id = EXCLUDED.library_id, doc = EXCLUDED.doc $$;

DROP TRIGGER item_metadata_search ON item_metadata;
CREATE TRIGGER item_metadata_search AFTER INSERT OR UPDATE OF nfo, fetched, edited ON item_metadata
    FOR EACH ROW EXECUTE FUNCTION skein_search_meta_trg();
