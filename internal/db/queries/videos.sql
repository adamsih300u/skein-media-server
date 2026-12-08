-- name: VideoNames :many
-- What the scanner needs to name videos from their .nfo files.
SELECT i.id, i.path::text AS path, i.name, i.sort_name, i.year, coalesce(m.nfo, '{}'::jsonb)::jsonb AS nfo
FROM items i LEFT JOIN item_metadata m ON m.item_id = i.id
WHERE i.library_id = $1 AND i.kind = 'movie' AND i.path IS NOT NULL;

-- name: SetScannedName :exec
-- The items_keep_edits trigger keeps an admin's value on top.
UPDATE items SET name = @name, sort_name = @sort_name, year = sqlc.narg('year') WHERE id = @id;

-- name: VideosWithoutPoster :many
SELECT i.id, i.path::text AS path, i.duration_ms FROM items i
WHERE i.library_id = $1 AND i.kind = 'movie' AND i.path IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM item_images ii WHERE ii.item_id = i.id AND ii.kind = 'primary' AND ii.idx = 0);

-- name: GetFolderTags :one
SELECT tags FROM library_folder_tags WHERE library_id = $1 AND dir = $2;

-- name: SetFolderTags :exec
INSERT INTO library_folder_tags (library_id, dir, tags) VALUES (@library_id, @dir, @tags::text[])
ON CONFLICT (library_id, dir) DO UPDATE SET tags = EXCLUDED.tags;

-- name: ClearFolderTags :exec
DELETE FROM library_folder_tags WHERE library_id = $1 AND dir = $2;

-- name: SaveNFOOriginal :exec
INSERT INTO item_nfo_originals (item_id, body) VALUES ($1, $2) ON CONFLICT (item_id) DO NOTHING;

-- name: GetNFOOriginal :one
SELECT body FROM item_nfo_originals WHERE item_id = $1;
