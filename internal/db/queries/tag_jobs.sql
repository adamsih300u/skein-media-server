-- name: CreateTagJob :one
INSERT INTO tag_jobs (item_id, library_id, changes) VALUES ($1, $2, $3) RETURNING *;

-- name: LatestTagJob :one
SELECT * FROM tag_jobs WHERE item_id = $1 ORDER BY id DESC LIMIT 1;

-- name: ClaimTagJob :one
-- A job whose worker stopped is taken again; rewriting the same tags is safe.
UPDATE tag_jobs SET state = 'running', heartbeat_at = now()
WHERE id = (
    SELECT id FROM tag_jobs
    WHERE state = 'queued' OR (state = 'running' AND heartbeat_at < now() - interval '5 minutes')
    ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1
)
RETURNING *;

-- name: TagJobProgress :exec
UPDATE tag_jobs SET files_total = $2, files_done = $3, heartbeat_at = now() WHERE id = $1;

-- name: AppendTagBefore :exec
UPDATE tag_jobs SET before = before || @entry::jsonb WHERE id = @id;

-- name: FinishTagJob :exec
UPDATE tag_jobs SET state = $2, error = $3, finished_at = now() WHERE id = $1;

-- name: TagTargets :many
-- The files an edit covers: the track itself, or every track of the album.
SELECT i.id, i.path, coalesce(m.artist, '')::text AS artist, coalesce(m.album_artist, '')::text AS album_artist
FROM items i LEFT JOIN music_info m ON m.item_id = i.id
WHERE i.kind = 'track' AND i.path IS NOT NULL AND (i.id = @item_id OR i.parent_id = @item_id)
ORDER BY i.parent_index_number, i.index_number, i.path;

-- name: GetMusicInfoRow :one
SELECT * FROM music_info WHERE item_id = $1;

-- name: DropItemEdits :exec
-- The files now say it, so an older database edit must not mask them.
UPDATE item_edits SET name = NULL, sort_name = NULL, year = NULL WHERE item_id = ANY (@ids::uuid[]);

-- name: RenameAlbum :exec
-- Keeps the album's id (favorites, tags, history) under its new tag identity,
-- unless another album already has that identity and the tracks will join it.
UPDATE items i SET
    key = CASE WHEN EXISTS (SELECT 1 FROM items o WHERE o.library_id = i.library_id AND o.key = @new_key AND o.id <> i.id)
               THEN i.key ELSE @new_key END,
    name = @name, sort_name = @sort_name, year = sqlc.narg('year'), date_modified = now()
WHERE i.id = @id;

-- name: SetAlbumInfo :exec
UPDATE music_info SET album = @album, genres = @genres::text[], compilation = @compilation WHERE item_id = @item_id;
