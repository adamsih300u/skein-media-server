-- name: GetItem :one
SELECT * FROM items WHERE id = $1;

-- name: ListItemStates :many
-- What the scanner needs to decide whether a file changed since last scan.
SELECT id, kind, key, size_bytes, mtime, parent_index_number, index_number FROM items WHERE library_id = $1;

-- name: UpsertFolder :one
-- Series and seasons. Keeps the original id and date_added on rescans.
INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name, year, index_number)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (library_id, key) DO UPDATE SET
    parent_id = EXCLUDED.parent_id, series_id = EXCLUDED.series_id,
    name = EXCLUDED.name, sort_name = EXCLUDED.sort_name,
    year = EXCLUDED.year, index_number = EXCLUDED.index_number
RETURNING id;

-- name: UpsertMedia :batchexec
-- Movies and episodes, sent in pgx batches by the scanner.
INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name,
                   year, index_number, parent_index_number, size_bytes, mtime, duration_ms,
                   container, width, height, streams, air_date)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
ON CONFLICT (library_id, key) DO UPDATE SET
    parent_id = EXCLUDED.parent_id, series_id = EXCLUDED.series_id, path = EXCLUDED.path,
    name = EXCLUDED.name, sort_name = EXCLUDED.sort_name, year = EXCLUDED.year,
    index_number = EXCLUDED.index_number, parent_index_number = EXCLUDED.parent_index_number,
    size_bytes = EXCLUDED.size_bytes, mtime = EXCLUDED.mtime, duration_ms = EXCLUDED.duration_ms,
    container = EXCLUDED.container, width = EXCLUDED.width, height = EXCLUDED.height,
    streams = EXCLUDED.streams, air_date = EXCLUDED.air_date, date_modified = now();

-- name: DeleteItems :execrows
DELETE FROM items WHERE id = ANY(@ids::uuid[]);

-- name: DeleteEmptyFolders :execrows
DELETE FROM items i
WHERE i.library_id = $1 AND i.kind = $2
  AND NOT EXISTS (SELECT 1 FROM items c WHERE c.parent_id = i.id);

-- name: CountChildren :many
SELECT parent_id, count(*)::bigint AS n
FROM items WHERE parent_id = ANY(@ids::uuid[]) AND version_of IS NULL
GROUP BY parent_id;

-- name: MoveItem :exec
-- A title whose file was swapped for another keeps its row.
UPDATE items SET key = @key, path = @key WHERE id = @id;

-- name: ItemIDsByKeys :many
-- Folders that a scan batch names and an earlier batch saved.
SELECT key, id FROM items WHERE library_id = $1 AND key = ANY($2::text[]);
