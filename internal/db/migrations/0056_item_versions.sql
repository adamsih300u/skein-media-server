-- One title, many file versions (ADR 0080). A title's extra files point to the
-- lead item. User data, edits and Continue watching live on the lead.
ALTER TABLE items ADD COLUMN version_of uuid REFERENCES items (id) ON DELETE SET NULL;
CREATE INDEX items_version_of ON items (version_of) WHERE version_of IS NOT NULL;

-- Which slot a file fills: an episode by series, season and number, a movie by
-- folder, name and year. NULL means the file is its own title.
CREATE FUNCTION skein_version_slot(i items) RETURNS text LANGUAGE sql STABLE AS
$$
    SELECT CASE
        WHEN i.kind = 'episode' AND i.series_id IS NOT NULL
             AND i.parent_index_number IS NOT NULL AND i.index_number IS NOT NULL
            THEN i.series_id::text || '|' || i.parent_index_number || '|' || i.index_number
        WHEN i.kind = 'movie' AND i.path IS NOT NULL AND l.kind = 'movies'
             AND NOT (regexp_replace(i.path, '/[^/]*$', '') = ANY (l.paths))
            THEN regexp_replace(i.path, '/[^/]*$', '') || '|' || lower(i.name) || '|' || coalesce(i.year, 0)
    END
    FROM libraries l WHERE l.id = i.library_id
$$;

-- Moves one title's user data to a new lead. Rows the new lead already has win.
CREATE FUNCTION skein_move_title_data(old_id uuid, new_id uuid) RETURNS void LANGUAGE plpgsql AS
$$
BEGIN
    -- Merge each user's watch state: played if any version was, the furthest
    -- recent position, favorite if any version is.
    INSERT INTO user_item_data AS t (user_id, item_id, played, play_count, position_ms, last_played_at, is_favorite)
    SELECT user_id, new_id, played, play_count, position_ms, last_played_at, is_favorite
    FROM user_item_data WHERE item_id = old_id
    ON CONFLICT (user_id, item_id) DO UPDATE SET
        played = t.played OR EXCLUDED.played,
        play_count = greatest(t.play_count, EXCLUDED.play_count),
        position_ms = CASE WHEN coalesce(EXCLUDED.last_played_at, '-infinity') > coalesce(t.last_played_at, '-infinity')
                           THEN EXCLUDED.position_ms ELSE t.position_ms END,
        last_played_at = greatest(t.last_played_at, EXCLUDED.last_played_at),
        is_favorite = t.is_favorite OR EXCLUDED.is_favorite,
        updated_at = now();
    DELETE FROM user_item_data WHERE item_id = old_id;

    UPDATE item_edits SET item_id = new_id
    WHERE item_id = old_id AND NOT EXISTS (SELECT 1 FROM item_edits WHERE item_id = new_id);
    UPDATE subtitle_delays SET item_id = new_id
    WHERE item_id = old_id AND NOT EXISTS (SELECT 1 FROM subtitle_delays WHERE item_id = new_id);
    UPDATE continue_dismissals d SET subject_id = new_id
    WHERE subject_id = old_id
      AND NOT EXISTS (SELECT 1 FROM continue_dismissals e WHERE e.subject_id = new_id AND e.user_id = d.user_id);
END
$$;

-- Joins a library's files to their slot's lead. The oldest item leads, and a
-- lead stays the lead. Data on a demoted lead moves to the new one.
CREATE FUNCTION skein_group_versions(lib uuid) RETURNS integer LANGUAGE plpgsql AS
$$
DECLARE
    changed integer := 0;
    r record;
BEGIN
    FOR r IN
        WITH slots AS (
            SELECT i.id, skein_version_slot(i) AS slot,
                   row_number() OVER (PARTITION BY skein_version_slot(i)
                                      ORDER BY (i.version_of IS NOT NULL), i.date_added, i.id) AS rn
            FROM items i
            WHERE i.library_id = lib AND i.kind IN ('movie', 'episode')
        ), leads AS (
            SELECT slot, id AS lead_id FROM slots WHERE rn = 1 AND slot IS NOT NULL
        )
        SELECT s.id, CASE WHEN s.rn = 1 THEN NULL ELSE l.lead_id END AS lead_id
        FROM slots s JOIN leads l USING (slot)
        JOIN items i ON i.id = s.id
        WHERE i.version_of IS DISTINCT FROM CASE WHEN s.rn = 1 THEN NULL ELSE l.lead_id END
    LOOP
        IF r.lead_id IS NOT NULL THEN
            PERFORM skein_move_title_data(r.id, r.lead_id);
            UPDATE items SET version_of = r.lead_id WHERE version_of = r.id;
        END IF;
        UPDATE items SET version_of = r.lead_id WHERE id = r.id;
        changed := changed + 1;
    END LOOP;
    RETURN changed;
END
$$;

-- A deleted lead hands its place and its data to the oldest other version.
CREATE FUNCTION skein_promote_version() RETURNS trigger LANGUAGE plpgsql AS
$$
DECLARE
    heir uuid;
BEGIN
    SELECT id INTO heir FROM items WHERE version_of = OLD.id ORDER BY date_added, id LIMIT 1;
    IF heir IS NULL THEN
        RETURN OLD;
    END IF;
    UPDATE items SET version_of = NULL WHERE id = heir;
    UPDATE items SET version_of = heir WHERE version_of = OLD.id AND id <> heir;
    PERFORM skein_move_title_data(OLD.id, heir);
    RETURN OLD;
END
$$;
CREATE TRIGGER items_promote_version BEFORE DELETE ON items
    FOR EACH ROW WHEN (OLD.version_of IS NULL) EXECUTE FUNCTION skein_promote_version();

-- Group what the library holds now.
SELECT skein_group_versions(id) FROM libraries;
