-- name: EnqueueScan :exec
-- Coalesces with an already queued job for the same library.
INSERT INTO scan_jobs (library_id) VALUES ($1)
ON CONFLICT (library_id) WHERE state = 'queued' DO NOTHING;

-- name: ClaimScan :one
-- Takes the oldest queued job whose library is not already being scanned,
-- or a running job whose scanner stopped sending heartbeats.
UPDATE scan_jobs SET state = 'running', started_at = now(), heartbeat_at = now()
WHERE id = (
    SELECT j.id FROM scan_jobs j
    WHERE (j.state = 'queued' AND NOT EXISTS (
              SELECT 1 FROM scan_jobs r WHERE r.library_id = j.library_id AND r.state = 'running'))
       OR (j.state = 'running' AND j.heartbeat_at < now() - interval '2 minutes')
    ORDER BY j.created_at
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING *;

-- name: HeartbeatScan :exec
UPDATE scan_jobs SET heartbeat_at = now(), files_seen = $2, files_probed = $3
WHERE id = $1 AND state = 'running';

-- name: FinishScan :exec
UPDATE scan_jobs
SET state = $2, error = $3, files_seen = $4, files_probed = $5, items_removed = $6, finished_at = now()
WHERE id = $1;

-- name: LatestScans :many
SELECT DISTINCT ON (library_id) *
FROM scan_jobs
ORDER BY library_id, id DESC;
