-- name: GetItemEdit :one
SELECT * FROM item_edits WHERE item_id = $1;

-- name: UpsertItemEdit :exec
-- On the first edit the item's current values are what the scanner read.
INSERT INTO item_edits (item_id, library_id, name, sort_name, year, scanned_name, scanned_sort, scanned_year)
SELECT i.id, i.library_id, sqlc.narg('name'), sqlc.narg('sort_name'), sqlc.narg('year'), i.name, i.sort_name, i.year
FROM items i WHERE i.id = @item_id
ON CONFLICT (item_id) DO UPDATE SET
    name = EXCLUDED.name, sort_name = EXCLUDED.sort_name, year = EXCLUDED.year, updated_at = now();

-- name: ApplyItemEdit :exec
UPDATE items i SET
    name = coalesce(e.name, e.scanned_name), sort_name = coalesce(e.sort_name, e.scanned_sort),
    year = coalesce(e.year, e.scanned_year), date_modified = now()
FROM item_edits e WHERE e.item_id = i.id AND i.id = $1;

-- name: SetEditedMetadata :exec
INSERT INTO item_metadata (item_id, library_id, edited)
SELECT i.id, i.library_id, @edited FROM items i WHERE i.id = @item_id
ON CONFLICT (item_id) DO UPDATE SET edited = EXCLUDED.edited;
