-- name: ListExtraStates :many
-- What the scanner needs to decide whether an extra changed since last scan.
SELECT id, parent_id, key, size_bytes, mtime FROM extras WHERE library_id = $1;

-- name: UpsertExtra :batchexec
INSERT INTO extras (id, library_id, parent_id, kind, key, path, name, size_bytes, mtime,
                    duration_ms, container, width, height, streams)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
ON CONFLICT (library_id, key) DO UPDATE SET
    parent_id = EXCLUDED.parent_id, kind = EXCLUDED.kind, path = EXCLUDED.path, name = EXCLUDED.name,
    size_bytes = EXCLUDED.size_bytes, mtime = EXCLUDED.mtime, duration_ms = EXCLUDED.duration_ms,
    container = EXCLUDED.container, width = EXCLUDED.width, height = EXCLUDED.height,
    streams = EXCLUDED.streams;

-- name: DeleteExtras :execrows
DELETE FROM extras WHERE id = ANY(@ids::uuid[]);

-- name: ListExtras :many
SELECT * FROM extras WHERE parent_id = $1 ORDER BY kind, name, id;

-- name: GetExtra :one
SELECT * FROM extras WHERE id = $1;

-- name: CountExtras :many
-- Trailers and other extras per movie, for a page of movies.
SELECT parent_id, count(*) FILTER (WHERE kind = 'trailer')::bigint AS trailers,
       count(*) FILTER (WHERE kind <> 'trailer')::bigint AS specials
FROM extras WHERE parent_id = ANY(@ids::uuid[]) GROUP BY parent_id;
