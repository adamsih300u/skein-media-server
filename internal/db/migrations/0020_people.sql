-- People and credits (ADR 0005). One row per person, linked to items by
-- credits. Credits are rebuilt from item_metadata's cast by a trigger, so
-- every writer (NFO scan, provider fetch) feeds them the same way.

CREATE TABLE people (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       text NOT NULL,
    name_key   text GENERATED ALWAYS AS (lower(btrim(name))) STORED,
    tmdb_id    text,
    mbid       text,
    birth_year integer,
    bio        text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX people_name_key ON people (name_key);

CREATE TABLE item_credits (
    item_id   uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    person_id uuid NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    role      text NOT NULL CHECK (role IN ('actor', 'director', 'writer', 'narrator')),
    character text NOT NULL DEFAULT '',
    ord       integer NOT NULL DEFAULT 0,
    PRIMARY KEY (item_id, person_id, role)
);
CREATE INDEX item_credits_person ON item_credits (person_id);

CREATE TABLE person_images (
    person_id  uuid NOT NULL REFERENCES people (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('primary', 'backdrop')),
    idx        integer NOT NULL DEFAULT 0,
    source     text NOT NULL CHECK (source IN ('local', 'tmdb', 'fanarttv')),
    location   text NOT NULL CHECK (location IN ('local', 'central', 'media')),
    path       text NOT NULL,
    remote_url text NOT NULL DEFAULT '',
    locked     boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (person_id, kind, idx)
);

GRANT SELECT ON people, item_credits, person_images TO skein_user;
ALTER TABLE item_credits ENABLE ROW LEVEL SECURITY;
ALTER TABLE people ENABLE ROW LEVEL SECURITY;
ALTER TABLE person_images ENABLE ROW LEVEL SECURITY;

-- A credit is visible when its item is.
CREATE POLICY item_credits_visible ON item_credits FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = item_credits.item_id));
-- A person is visible while one of their credits is (the subquery runs under
-- the credits policy above), so hidden titles never expose a name.
CREATE POLICY people_visible ON people FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM item_credits c WHERE c.person_id = people.id));
CREATE POLICY person_images_visible ON person_images FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM people p WHERE p.id = person_images.person_id));

-- Rebuild an item's actor credits from its cast: the NFO layer when it has
-- one, otherwise the fetched layer. Billing order is the list order.
CREATE FUNCTION skein_sync_credits(item uuid) RETURNS void LANGUAGE plpgsql AS
$$
DECLARE
    layer jsonb;
BEGIN
    SELECT CASE WHEN jsonb_array_length(CASE WHEN jsonb_typeof(nfo -> 'cast') = 'array' THEN nfo -> 'cast' ELSE '[]' END) > 0
                THEN nfo -> 'cast' ELSE fetched -> 'cast' END
      INTO layer FROM item_metadata WHERE item_id = item;
    IF layer IS NULL OR jsonb_typeof(layer) <> 'array' THEN
        layer := '[]';
    END IF;

    DELETE FROM item_credits WHERE item_id = item AND role = 'actor';

    INSERT INTO people (name)
    SELECT DISTINCT ON (lower(btrim(e ->> 'name'))) btrim(e ->> 'name')
    FROM jsonb_array_elements(layer) e
    WHERE btrim(coalesce(e ->> 'name', '')) <> ''
    ON CONFLICT (name_key) DO NOTHING;

    INSERT INTO item_credits (item_id, person_id, role, character, ord)
    SELECT DISTINCT ON (p.id) item, p.id, 'actor', coalesce(e.value ->> 'role', ''), (e.ord - 1)::integer
    FROM jsonb_array_elements(layer) WITH ORDINALITY AS e (value, ord)
    JOIN people p ON p.name_key = lower(btrim(e.value ->> 'name'))
    ORDER BY p.id, e.ord;
END
$$;

CREATE FUNCTION skein_credits_meta_trg() RETURNS trigger LANGUAGE plpgsql AS
$$ BEGIN PERFORM skein_sync_credits(NEW.item_id); RETURN NULL; END $$;

CREATE TRIGGER item_metadata_credits AFTER INSERT OR UPDATE OF nfo, fetched ON item_metadata
    FOR EACH ROW EXECUTE FUNCTION skein_credits_meta_trg();

SELECT skein_sync_credits(item_id) FROM item_metadata;
