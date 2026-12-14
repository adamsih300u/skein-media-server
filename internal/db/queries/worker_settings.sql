-- Per-worker transcode overrides (ADR 0045). Run as the owning role:
-- callers check admin rights first.

-- name: TouchWorker :exec
INSERT INTO worker_settings (worker_id, name, key_id) VALUES (@worker_id, @name, @key_id)
ON CONFLICT (worker_id) DO UPDATE
SET name = EXCLUDED.name, key_id = EXCLUDED.key_id, seen_at = now();

-- name: GetWorkerSettings :one
SELECT * FROM worker_settings WHERE worker_id = @worker_id;

-- name: ListWorkerSettings :many
SELECT * FROM worker_settings ORDER BY name, worker_id;

-- name: SaveWorkerSettings :execrows
UPDATE worker_settings
SET encoder = @encoder, ahead_seconds = @ahead_seconds,
    max_sessions = @max_sessions, background_jobs = @background_jobs, disabled = @disabled
WHERE worker_id = @worker_id;

-- name: DeleteWorkerSettings :execrows
DELETE FROM worker_settings WHERE worker_id = @worker_id;
