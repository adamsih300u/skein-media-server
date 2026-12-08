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
-- The files now say it, so an older database edit must not mask it. Only the
-- fields that were written are dropped.
UPDATE item_edits SET
    name = CASE WHEN @drop_name::boolean THEN NULL ELSE name END,
    sort_name = CASE WHEN @drop_sort::boolean THEN NULL ELSE sort_name END,
    year = CASE WHEN @drop_year::boolean THEN NULL ELSE year END
WHERE item_id = ANY (@ids::uuid[]);

-- name: DropGenreEdits :exec
UPDATE item_metadata SET edited = edited - 'genres'
WHERE item_id = ANY (@ids::uuid[]) AND edited ? 'genres';

-- name: TrackGroups :many
-- The albums and artists these tracks sit under.
SELECT g.id FROM items g
WHERE EXISTS (SELECT 1 FROM items t WHERE t.id = ANY (@ids::uuid[]) AND g.id IN (t.parent_id, t.series_id));

-- name: RefreshGroupGenres :exec
-- A rescan only adds to an album's or artist's genres; after a tag write they
-- are what the tracks now say.
UPDATE music_info m SET genres = ARRAY(
    SELECT DISTINCT g.genre FROM items t
    JOIN music_info tm ON tm.item_id = t.id
    CROSS JOIN LATERAL unnest(tm.genres) AS g(genre)
    WHERE t.kind = 'track' AND (t.parent_id = m.item_id OR t.series_id = m.item_id))
WHERE m.item_id = ANY (@ids::uuid[]);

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
