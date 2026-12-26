-- name: UpsertLocalImage :batchexec
-- A sidecar the scanner found. Never replaces a locked image, keeps a row
-- that already points at the same file (Skein's own media-side writes), and
-- replaces provider art only when the library prefers local art.
INSERT INTO item_images (item_id, kind, idx, source, location, path)
VALUES ($1, $2, $3, 'local', 'local', $4)
ON CONFLICT (item_id, kind, idx) DO UPDATE SET
    source = 'local', location = 'local', path = EXCLUDED.path, remote_url = '',
    width = NULL, height = NULL, updated_at = now()
WHERE NOT item_images.locked
  AND item_images.path <> EXCLUDED.path
  AND (item_images.source = 'local' OR @prefer_local::boolean);

-- name: DeleteStaleLocalImages :execrows
-- Sidecars that disappeared from disk since the last scan.
DELETE FROM item_images ii
USING items i
WHERE ii.item_id = i.id AND i.library_id = $1
  AND ii.location = 'local' AND NOT ii.locked
  AND NOT (ii.path = ANY(@keep::text[]));

-- name: UpsertImage :exec
-- Provider art saved by the art worker. Locked images are never replaced.
INSERT INTO item_images (item_id, kind, idx, source, location, path, remote_url, width, height)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (item_id, kind, idx) DO UPDATE SET
    source = EXCLUDED.source, location = EXCLUDED.location, path = EXCLUDED.path,
    remote_url = EXCLUDED.remote_url, width = EXCLUDED.width, height = EXCLUDED.height,
    updated_at = now()
WHERE NOT item_images.locked;

-- name: GetImage :one
SELECT * FROM item_images WHERE item_id = $1 AND kind = $2 AND idx = $3;

-- name: ListImages :many
SELECT * FROM item_images WHERE item_id = $1 ORDER BY kind, idx;

-- name: ImagesForItems :many
SELECT * FROM item_images WHERE item_id = ANY(@ids::uuid[]) ORDER BY item_id, kind, idx;

-- name: SetImageLock :execrows
UPDATE item_images SET locked = $4 WHERE item_id = $1 AND kind = $2 AND idx = $3;

-- name: MediaImageAt :one
-- Whether Skein itself wrote a file at path, so it may overwrite it.
SELECT count(*)::bigint FROM item_images WHERE path = $1 AND location = 'media';

-- name: PosterPicks :many
-- A few random covers of one library's top-level items (movies, series,
-- albums, books), for its home tile.
-- Runs as the user's role, so row-level security limits it to what they see.
SELECT ii.*
FROM items i
JOIN item_images ii ON ii.item_id = i.id AND ii.kind = 'primary' AND ii.idx = 0
WHERE i.library_id = @library_id AND i.kind IN ('movie', 'series', 'album', 'book')
ORDER BY random()
LIMIT @pick_count::int;

-- name: TagPosterPicks :many
-- A few random covers of the movies and shows with one of these tags, for a
-- collection's tile. Runs as the user's role, like PosterPicks.
SELECT ii.*
FROM items i
JOIN item_images ii ON ii.item_id = i.id AND ii.kind = 'primary' AND ii.idx = 0
WHERE i.tags && @tags::text[] AND i.kind IN ('movie', 'series')
ORDER BY random()
LIMIT @pick_count::int;

-- name: WarmImageCandidates :many
-- Covers and posters worth resizing ahead of the first visit. Movies and
-- shows come first, then the rest, each newest first.
SELECT ii.item_id, i.kind AS item_kind
FROM item_images ii
JOIN items i ON i.id = ii.item_id
WHERE ii.kind = 'primary' AND ii.idx = 0
  AND i.kind IN ('album', 'artist', 'author', 'book', 'movie', 'series')
ORDER BY (i.kind IN ('movie', 'series')) DESC, ii.updated_at DESC;
