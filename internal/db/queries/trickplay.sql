-- Trickplay sheets (ADR 0059). Run as the owning role: playback asks only
-- about a title the caller could already open.

-- name: QueueTrickplayJobs :execrows
-- Every movie and episode that has a file and no job yet, in libraries with
-- trickplay on. A library without the key has it on.
INSERT INTO trickplay_jobs (item_id)
SELECT i.id FROM items i JOIN libraries l ON l.id = i.library_id
WHERE i.kind IN ('movie', 'episode') AND i.path IS NOT NULL
  AND coalesce((l.options->>'trickplay')::boolean, true)
  AND NOT EXISTS (SELECT 1 FROM trickplay_jobs j WHERE j.item_id = i.id)
ORDER BY i.parent_index_number, i.index_number, i.sort_name
ON CONFLICT (item_id) DO NOTHING;

-- name: DropTrickplayJobsOff :execrows
-- Waiting, failed and stalled jobs in libraries with trickplay off. Finished
-- sheets stay; a job a machine is still cutting finishes.
DELETE FROM trickplay_jobs j USING items i, libraries l
WHERE i.id = j.item_id AND l.id = i.library_id
  AND (j.state IN ('queued', 'failed') OR (j.state = 'running' AND j.heartbeat_at < now() - interval '20 minutes'))
  AND NOT coalesce((l.options->>'trickplay')::boolean, true);

-- name: ClaimTrickplayJob :one
-- A job whose machine stopped is taken again, a replaced file is cut again,
-- and a failure gets another try after an hour.
UPDATE trickplay_jobs j SET state = 'running', attempt = j.attempt + 1, node = '', error = '', heartbeat_at = now()
WHERE j.item_id = (
    SELECT q.item_id FROM trickplay_jobs q JOIN items i ON i.id = q.item_id JOIN libraries l ON l.id = i.library_id
    WHERE coalesce((l.options->>'trickplay')::boolean, true) AND (q.state = 'queued'
       OR (q.state = 'running' AND q.heartbeat_at < now() - interval '20 minutes')
       OR (q.state = 'done' AND q.source_size IS DISTINCT FROM coalesce(i.size_bytes, 0))
       OR (q.state = 'failed' AND q.finished_at < now() - interval '1 hour'))
    ORDER BY (q.state = 'done'), (q.state = 'failed'), q.position FOR UPDATE OF q SKIP LOCKED LIMIT 1
)
RETURNING j.item_id, j.attempt;

-- name: BeatTrickplayJob :execrows
-- No row means the job was taken or removed: stop working on it.
UPDATE trickplay_jobs SET heartbeat_at = now()
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: SetTrickplayNode :exec
UPDATE trickplay_jobs SET node = @node
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: ReleaseTrickplayJob :exec
-- No machine could take the file now: wait for a turn.
UPDATE trickplay_jobs SET state = 'queued', node = '', position = nextval('trickplay_queue_order')
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: FinishTrickplayJob :exec
UPDATE trickplay_jobs SET state = @state, error = @error, node = '', source_size = @source_size,
    sheets = @sheets, frames = @frames, thumb_width = @thumb_width, thumb_height = @thumb_height,
    bytes = @bytes, finished_at = now()
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: GetTrickplay :one
SELECT sheets, frames, thumb_width, thumb_height FROM trickplay_jobs WHERE item_id = $1 AND state = 'done' AND sheets > 0;

-- name: CountTrickplayJobs :many
SELECT state, count(*)::bigint AS n, coalesce(sum(bytes), 0)::bigint AS total_bytes FROM trickplay_jobs GROUP BY state;

-- name: ListTrickplayRunning :many
SELECT j.item_id, j.node, i.name, i.kind, i.index_number, i.parent_index_number, coalesce(s.name, '')::text AS series_name
FROM trickplay_jobs j JOIN items i ON i.id = j.item_id LEFT JOIN items s ON s.id = i.series_id
WHERE j.state = 'running' ORDER BY j.heartbeat_at DESC LIMIT 50;

-- name: ListTrickplayDone :many
SELECT item_id FROM trickplay_jobs WHERE state = 'done' AND sheets > 0;

-- name: RequeueTrickplayJobs :execrows
-- Titles whose sheets are gone from the derived store, for example after a
-- restore from a backup (ADR 0060): cut them again.
UPDATE trickplay_jobs SET state = 'queued', node = '', sheets = 0, frames = 0, bytes = 0,
    position = nextval('trickplay_queue_order'), finished_at = NULL
WHERE item_id = ANY(@ids::uuid[]) AND state = 'done';
