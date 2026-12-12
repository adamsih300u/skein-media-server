-- Credits keep the TMDB person id from the cast, so a lookup needs no name
-- search (ADR 0068). The first id seen for a name stays.
CREATE OR REPLACE FUNCTION skein_sync_credits(item uuid) RETURNS void LANGUAGE plpgsql AS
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

    INSERT INTO people (name, tmdb_id)
    SELECT DISTINCT ON (lower(btrim(e ->> 'name'))) btrim(e ->> 'name'), nullif(e ->> 'tmdbId', '')
    FROM jsonb_array_elements(layer) e
    WHERE btrim(coalesce(e ->> 'name', '')) <> ''
    ORDER BY lower(btrim(e ->> 'name')), (nullif(e ->> 'tmdbId', '') IS NULL)
    ON CONFLICT (name_key) DO UPDATE SET tmdb_id = EXCLUDED.tmdb_id
        WHERE people.tmdb_id IS NULL AND EXCLUDED.tmdb_id IS NOT NULL;

    INSERT INTO item_credits (item_id, person_id, role, character, ord)
    SELECT DISTINCT ON (p.id) item, p.id, 'actor', coalesce(e.value ->> 'role', ''), (e.ord - 1)::integer
    FROM jsonb_array_elements(layer) WITH ORDINALITY AS e (value, ord)
    JOIN people p ON p.name_key = lower(btrim(e.value ->> 'name'))
    ORDER BY p.id, e.ord;
END
$$;
