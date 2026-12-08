-- name: EnqueueScan :exec
-- Coalesces with an already queued job for the same library. A delayed request
-- pushes that job back, so a burst of imports is scanned once, but never past
-- five minutes after it was first asked for. An immediate request runs it now.
INSERT INTO scan_jobs (library_id, run_after)
VALUES (@library_id, now() + make_interval(secs => @delay_seconds::int))
ON CONFLICT (library_id) WHERE state = 'queued' DO UPDATE SET run_after = CASE
    WHEN @delay_seconds::int = 0 THEN now()
    ELSE least(greatest(scan_jobs.run_after, excluded.run_after), scan_jobs.created_at + interval '5 minutes')
END;

-- name: EnqueueDueScans :execrows
-- The timed scan: every library with the timer on, not scanned within its
-- interval and with no scan waiting or running. Safe to run from several
-- processes.
INSERT INTO scan_jobs (library_id)
SELECT l.id FROM libraries l
WHERE coalesce((l.options->>'scan_interval_minutes')::int, @default_minutes::int) > 0
  AND NOT EXISTS (
    SELECT 1 FROM scan_jobs j
    WHERE j.library_id = l.id
      AND (j.state IN ('queued', 'running')
           OR coalesce(j.finished_at, j.created_at) > now() - make_interval(mins => coalesce((l.options->>'scan_interval_minutes')::int, @default_minutes::int))))
ON CONFLICT (library_id) WHERE state = 'queued' DO NOTHING;

-- name: ClaimScan :one
-- Takes the oldest queued job whose library is not already being scanned,
-- or a running job whose scanner stopped sending heartbeats.
UPDATE scan_jobs SET state = 'running', started_at = now(), heartbeat_at = now()
WHERE id = (
    SELECT j.id FROM scan_jobs j
    WHERE (j.state = 'queued' AND j.run_after <= now() AND NOT EXISTS (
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
