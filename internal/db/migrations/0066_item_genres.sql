-- One row per title and genre, so a list can filter and count by genre
-- (ADR 0093). A trigger fills it from item_metadata, like item_credits.

CREATE TABLE item_genres (
    item_id uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    genre   text NOT NULL,
    PRIMARY KEY (item_id, genre)
);
CREATE INDEX item_genres_genre ON item_genres (genre, item_id);

GRANT SELECT ON item_genres TO skein_user;
ALTER TABLE item_genres ENABLE ROW LEVEL SECURITY;
CREATE POLICY item_genres_visible ON item_genres FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = item_genres.item_id));

-- The names people see for a genre as a file or provider spells it.
CREATE FUNCTION skein_genre_names(raw text) RETURNS text[] LANGUAGE sql IMMUTABLE AS
$$ SELECT CASE lower(btrim(raw))
       WHEN '' THEN '{}'::text[]
       WHEN 'kids' THEN ARRAY['Children']
       WHEN 'action & adventure' THEN ARRAY['Action', 'Adventure']
       WHEN 'sci-fi' THEN ARRAY['Science Fiction']
       WHEN 'sci-fi & fantasy' THEN ARRAY['Science Fiction', 'Fantasy']
       WHEN 'war & politics' THEN ARRAY['War', 'Politics']
       ELSE ARRAY[btrim(raw)] END $$;

-- An item's genres: the edited layer, else the NFO's, else the provider's.
CREATE FUNCTION skein_item_genres(nfo jsonb, fetched jsonb, edited jsonb) RETURNS SETOF text
LANGUAGE sql IMMUTABLE AS
$$ SELECT DISTINCT n.name
   FROM jsonb_array_elements_text(CASE
            WHEN jsonb_typeof(edited -> 'genres') = 'array' THEN edited -> 'genres'
            WHEN jsonb_typeof(nfo -> 'genres') = 'array' AND nfo -> 'genres' <> '[]' THEN nfo -> 'genres'
            WHEN jsonb_typeof(fetched -> 'genres') = 'array' THEN fetched -> 'genres'
            ELSE '[]' END) AS g (raw),
        unnest(skein_genre_names(g.raw)) AS n (name) $$;

CREATE FUNCTION skein_genres_meta_trg() RETURNS trigger LANGUAGE plpgsql AS
$$ BEGIN
    DELETE FROM item_genres WHERE item_id = NEW.item_id;
    INSERT INTO item_genres (item_id, genre)
    SELECT NEW.item_id, skein_item_genres(NEW.nfo, NEW.fetched, NEW.edited);
    RETURN NULL;
END $$;

CREATE TRIGGER item_metadata_genres AFTER INSERT OR UPDATE OF nfo, fetched, edited ON item_metadata
    FOR EACH ROW EXECUTE FUNCTION skein_genres_meta_trg();

INSERT INTO item_genres (item_id, genre)
SELECT m.item_id, g FROM item_metadata m, skein_item_genres(m.nfo, m.fetched, m.edited) AS g;
