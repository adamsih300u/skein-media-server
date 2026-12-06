-- Full-text search over what an item says about itself: name, tagline,
-- genres, tags, plot and cast, from both metadata layers. One row per item,
-- kept current by triggers so every writer (scanner, NFO, provider fetch)
-- feeds it the same way. A separate table keeps items.* stable for the
-- row scans that read it.

CREATE TABLE item_search (
    item_id    uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    library_id uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    doc        tsvector NOT NULL
);
CREATE INDEX item_search_doc ON item_search USING gin (doc);

GRANT SELECT ON item_search TO skein_user;
ALTER TABLE item_search ENABLE ROW LEVEL SECURITY;
CREATE POLICY item_search_visible ON item_search FOR SELECT TO skein_user
    USING (skein_all_libraries() OR library_id = ANY (skein_libraries()));

-- Words from one metadata layer's list field (genres, tags) or cast names.
CREATE FUNCTION skein_meta_words(layer jsonb, field text) RETURNS text
LANGUAGE sql IMMUTABLE AS
$$ SELECT coalesce(string_agg(coalesce(e ->> 'name', e #>> '{}'), ' '), '')
   FROM jsonb_array_elements(CASE WHEN jsonb_typeof(layer -> field) = 'array'
                                  THEN layer -> field ELSE '[]' END) e $$;

CREATE FUNCTION skein_refresh_search(item uuid) RETURNS void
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
       SELECT concat_ws(' ', nfo ->> 'tagline', fetched ->> 'tagline') AS tagline,
              concat_ws(' ', nfo ->> 'overview', fetched ->> 'overview') AS overview,
              concat_ws(' ', nfo ->> 'studio', fetched ->> 'studio') AS studio,
              concat_ws(' ', skein_meta_words(nfo, 'genres'), skein_meta_words(fetched, 'genres')) AS genres,
              concat_ws(' ', skein_meta_words(nfo, 'cast'), skein_meta_words(fetched, 'cast')) AS cast_names
       FROM item_metadata WHERE item_id = i.id) m ON true
   WHERE i.id = item
   ON CONFLICT (item_id) DO UPDATE SET library_id = EXCLUDED.library_id, doc = EXCLUDED.doc $$;

CREATE FUNCTION skein_search_item_trg() RETURNS trigger LANGUAGE plpgsql AS
$$ BEGIN PERFORM skein_refresh_search(NEW.id); RETURN NULL; END $$;

CREATE FUNCTION skein_search_meta_trg() RETURNS trigger LANGUAGE plpgsql AS
$$ BEGIN PERFORM skein_refresh_search(NEW.item_id); RETURN NULL; END $$;

CREATE TRIGGER items_search AFTER INSERT OR UPDATE OF name, tags, library_id ON items
    FOR EACH ROW EXECUTE FUNCTION skein_search_item_trg();
CREATE TRIGGER item_metadata_search AFTER INSERT OR UPDATE OF nfo, fetched ON item_metadata
    FOR EACH ROW EXECUTE FUNCTION skein_search_meta_trg();

-- The same words as a query: every term must match.
CREATE FUNCTION skein_query_all(q text) RETURNS tsquery LANGUAGE sql IMMUTABLE AS
$$ SELECT websearch_to_tsquery('english', q) $$;

-- Looser fallback for sentence-like searches: any term may match, and the
-- ranking puts items that match most terms first.
CREATE FUNCTION skein_query_any(q text) RETURNS tsquery LANGUAGE sql IMMUTABLE AS
$$ SELECT replace(websearch_to_tsquery('english', q)::text, ' & ', ' | ')::tsquery $$;

-- How many of the search words an item's text holds, for ranking any-word
-- results: matching more of the sentence beats one strong word.
CREATE FUNCTION skein_terms_matched(doc tsvector, q text) RETURNS integer LANGUAGE sql IMMUTABLE AS
$$ SELECT count(*)::integer FROM unnest(tsvector_to_array(to_tsvector('english', q))) t
   WHERE t = ANY (tsvector_to_array(doc)) $$;

GRANT EXECUTE ON FUNCTION skein_query_all(text), skein_query_any(text),
    skein_terms_matched(tsvector, text) TO skein_user;

SELECT skein_refresh_search(id) FROM items;
