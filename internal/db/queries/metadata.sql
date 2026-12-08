-- name: ItemsNFOState :many
-- The given items of a library with when their .nfo was last read (NULL =
-- not since the last reset), so a scan can re-read files edited since.
SELECT i.id, i.key, i.provider_ids, m.nfo_at
FROM items i
LEFT JOIN item_metadata m ON m.item_id = i.id
WHERE i.library_id = @library_id AND i.key = ANY (@keys::text[]);

-- name: UpsertNFOMetadata :batchexec
INSERT INTO item_metadata (item_id, library_id, nfo, nfo_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (item_id) DO UPDATE SET nfo = EXCLUDED.nfo, nfo_at = now();

-- name: UpsertFetchedMetadata :exec
INSERT INTO item_metadata (item_id, library_id, fetched, fetched_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (item_id) DO UPDATE SET fetched = EXCLUDED.fetched, fetched_at = now();

-- name: MetadataForItems :many
SELECT item_id, library_id, nfo, fetched, edited FROM item_metadata WHERE item_id = ANY (@ids::uuid[]);

-- name: RefreshItemTags :exec
-- Sets items.tags to the NFO tags and admin-set tags of the item, its parent
-- and its series (for music: track, album, artist). Only rows that changed
-- are written. With a root item it covers only that item and what hangs
-- under it, so one tag edit does not walk a whole library.
UPDATE items i SET tags = n.tags
FROM (
    SELECT x.id, coalesce(array_agg(DISTINCT lower(t.tag)) FILTER (WHERE t.tag IS NOT NULL), '{}')::text[] AS tags
    FROM items x
    LEFT JOIN LATERAL (
        SELECT jsonb_array_elements_text(coalesce(m.nfo -> 'tags', '[]'::jsonb)) AS tag
        FROM item_metadata m WHERE m.item_id IN (x.id, x.parent_id, x.series_id)
        UNION ALL
        SELECT unnest(a.tags) FROM item_admin_tags a WHERE a.item_id IN (x.id, x.parent_id, x.series_id)
        UNION ALL
        SELECT unnest(f.tags) FROM library_folder_tags f
        WHERE f.library_id = x.library_id AND starts_with(x.path, f.dir || '/')
    ) t ON true
    WHERE x.library_id = @library_id
      AND (sqlc.narg('root_id')::uuid IS NULL OR x.id = sqlc.narg('root_id') OR x.parent_id = sqlc.narg('root_id') OR x.series_id = sqlc.narg('root_id'))
    GROUP BY x.id
) n
WHERE i.id = n.id AND i.tags IS DISTINCT FROM n.tags;

-- name: ResetLibraryMetadata :exec
-- Marks both layers of every item in a library as due again.
UPDATE item_metadata SET nfo_at = NULL, fetched_at = NULL WHERE library_id = $1;
