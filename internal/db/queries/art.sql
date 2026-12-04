-- name: SetProviderIDs :batchexec
UPDATE items SET provider_ids = $2 WHERE id = $1;

-- name: ArtCandidates :many
-- One page of items of one kind that are due for an art check or, when meta
-- is set, a metadata fetch, with the image kinds they already have.
SELECT i.id, i.kind, i.parent_id, i.series_id, i.path, i.name, i.year,
       i.index_number, i.parent_index_number, i.provider_ids,
       i.art_checked_at, m.fetched_at AS meta_fetched_at,
       COALESCE((SELECT array_agg(ii.kind ORDER BY ii.kind) FROM item_images ii WHERE ii.item_id = i.id),
                '{}')::text[] AS have
FROM items i
LEFT JOIN item_metadata m ON m.item_id = i.id
WHERE i.library_id = @library_id AND i.kind = @kind AND i.id > @after
  AND (@force::boolean OR i.art_checked_at IS NULL OR i.art_checked_at < @checked_before
       OR (@meta::boolean AND (m.fetched_at IS NULL OR m.fetched_at < @checked_before)))
ORDER BY i.id
LIMIT @page_size;

-- name: MarkArtChecked :exec
UPDATE items SET art_checked_at = now() WHERE id = $1;

-- name: EnqueueArt :exec
-- Coalesces with a queued job; a forced request upgrades it.
INSERT INTO art_jobs (library_id, force) VALUES ($1, $2)
ON CONFLICT (library_id) WHERE state = 'queued'
DO UPDATE SET force = art_jobs.force OR EXCLUDED.force;

-- name: ClaimArt :one
UPDATE art_jobs SET state = 'running', started_at = now(), heartbeat_at = now()
WHERE id = (
    SELECT j.id FROM art_jobs j
    WHERE (j.state = 'queued' AND NOT EXISTS (
              SELECT 1 FROM art_jobs r WHERE r.library_id = j.library_id AND r.state = 'running'))
       OR (j.state = 'running' AND j.heartbeat_at < now() - interval '2 minutes')
    ORDER BY j.created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;

-- name: HeartbeatArt :exec
UPDATE art_jobs SET heartbeat_at = now(), items_done = $2, images_saved = $3
WHERE id = $1 AND state = 'running';

-- name: FinishArt :exec
UPDATE art_jobs
SET state = $2, error = $3, items_done = $4, images_saved = $5, finished_at = now()
WHERE id = $1;

-- name: LatestArtJobs :many
SELECT DISTINCT ON (library_id) *
FROM art_jobs
ORDER BY library_id, id DESC;
