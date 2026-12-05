-- name: CreateLibrary :one
INSERT INTO libraries (id, name, kind, paths)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetLibrary :one
SELECT * FROM libraries WHERE id = $1;

-- name: ListLibraries :many
SELECT l.*,
       (SELECT count(*) FROM items i
         WHERE i.library_id = l.id AND i.kind IN ('movie', 'series', 'album', 'book'))::bigint AS item_count
FROM libraries l
ORDER BY lower(l.name);

-- name: UpdateLibraryOptions :execrows
UPDATE libraries SET options = $2 WHERE id = $1;

-- name: DeleteLibrary :execrows
DELETE FROM libraries WHERE id = $1;
