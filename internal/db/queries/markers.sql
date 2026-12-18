-- Intro and credit markers (ADR 0057). Run as the owning role: playback asks
-- only about a title the caller could already open.

-- name: QueueMarkerJobs :execrows
-- Every movie and episode that has a file and no job yet, in libraries with
-- intro and credit detection on. A library without the key has it on.
INSERT INTO marker_jobs (item_id)
SELECT i.id FROM items i JOIN libraries l ON l.id = i.library_id
WHERE i.kind IN ('movie', 'episode') AND i.path IS NOT NULL
  AND coalesce((l.options->>'markers')::boolean, true)
  AND NOT EXISTS (SELECT 1 FROM marker_jobs j WHERE j.item_id = i.id)
ORDER BY i.parent_index_number, i.index_number, i.sort_name
ON CONFLICT (item_id) DO NOTHING;

-- name: DropMarkerJobsOff :execrows
-- Waiting, failed and stalled jobs in libraries with detection off. Marks
-- already found stay; a job a machine is still running finishes.
DELETE FROM marker_jobs j USING items i, libraries l
WHERE i.id = j.item_id AND l.id = i.library_id
  AND (j.state IN ('queued', 'failed') OR (j.state = 'running' AND j.heartbeat_at < now() - interval '5 minutes'))
  AND NOT coalesce((l.options->>'markers')::boolean, true);

-- name: ClaimMarkerJob :one
-- A job whose machine stopped is taken again, a replaced file is analysed
-- again, and a failure gets another try after an hour.
UPDATE marker_jobs j SET state = 'running', attempt = j.attempt + 1, step = '', node = '', error = '', heartbeat_at = now()
WHERE j.item_id = (
    SELECT q.item_id FROM marker_jobs q JOIN items i ON i.id = q.item_id JOIN libraries l ON l.id = i.library_id
    WHERE coalesce((l.options->>'markers')::boolean, true) AND (q.state = 'queued'
       OR (q.state = 'running' AND q.heartbeat_at < now() - interval '5 minutes')
       OR (q.state = 'done' AND q.source_size IS DISTINCT FROM coalesce(i.size_bytes, 0))
       OR (q.state = 'failed' AND q.finished_at < now() - interval '1 hour'))
    ORDER BY (q.state = 'done'), (q.state = 'failed'), q.position FOR UPDATE OF q SKIP LOCKED LIMIT 1
)
RETURNING j.item_id, j.attempt, j.source_size, (j.fingerprint IS NOT NULL)::boolean AS has_fingerprint, j.credits_done;

-- name: GetMarkerSource :one
-- What a job needs to know about its title.
SELECT i.kind, i.path, i.duration_ms, i.parent_id, i.index_number, coalesce(i.size_bytes, 0)::bigint AS size_bytes
FROM items i WHERE i.id = $1;

-- name: BeatMarkerJob :execrows
-- No row means the job was taken or removed: stop working on it.
UPDATE marker_jobs SET heartbeat_at = now()
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: SetMarkerStep :exec
UPDATE marker_jobs SET step = @step, node = @node
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: StartMarkerFile :exec
-- A new or replaced file: forget what was found in the old one.
UPDATE marker_jobs SET fingerprint = NULL, credits_done = false, credits_start_ms = NULL,
    intro_start_ms = NULL, intro_end_ms = NULL, source_size = @source_size
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: SaveMarkerFingerprint :exec
UPDATE marker_jobs SET fingerprint = @fingerprint
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: ReleaseMarkerJob :exec
-- No machine could take the file now: keep what is found and wait for a turn.
UPDATE marker_jobs SET state = 'queued', step = '', node = '', position = nextval('marker_queue_order')
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: FinishMarkerJob :exec
UPDATE marker_jobs SET state = @state, error = @error, step = '', node = '',
    credits_done = @credits_done, credits_start_ms = @credits_start_ms, finished_at = now()
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: ListSeasonFingerprints :many
-- The nearest other episodes of a season that have a fingerprint.
SELECT j.item_id, j.fingerprint
FROM marker_jobs j JOIN items i ON i.id = j.item_id
WHERE i.parent_id = @season AND j.item_id <> @item_id AND j.fingerprint IS NOT NULL
ORDER BY abs(coalesce(i.index_number, 0) - @index_number), i.index_number
LIMIT 5;

-- name: ListSeasonFingerprinted :many
-- Every episode of a season that has a fingerprint.
SELECT j.item_id FROM marker_jobs j JOIN items i ON i.id = j.item_id
WHERE i.parent_id = @season AND j.fingerprint IS NOT NULL;

-- name: GetMarkerFingerprint :one
SELECT fingerprint FROM marker_jobs WHERE item_id = $1;

-- name: SetMarkerIntro :exec
UPDATE marker_jobs SET intro_start_ms = @intro_start_ms, intro_end_ms = @intro_end_ms WHERE item_id = @item_id;

-- name: GetItemMarkers :one
SELECT intro_start_ms, intro_end_ms, credits_start_ms FROM marker_jobs WHERE item_id = $1;

-- name: ListMarkerJobs :many
-- The admin's view: running first, then waiting, then the rest.
SELECT j.item_id, j.state, j.step, j.node, j.error,
       i.name, i.kind, i.index_number, i.parent_index_number,
       coalesce(s.name, '')::text AS series_name
FROM marker_jobs j
JOIN items i ON i.id = j.item_id
LEFT JOIN items s ON s.id = i.series_id
WHERE j.state <> 'done'
ORDER BY (j.state <> 'running'), (j.state <> 'queued'),
         CASE WHEN j.state = 'queued' THEN j.position END, j.finished_at DESC
LIMIT 200;

-- name: CountMarkerJobs :many
SELECT state, count(*)::bigint AS n FROM marker_jobs GROUP BY state;

-- name: InheritMarkers :execrows
-- A file version of the same cut (duration within one second) takes the
-- lead's finished marks instead of analysing again (ADR 0080).
UPDATE marker_jobs v SET state = 'done', error = '', step = '', node = '',
    intro_start_ms = l.intro_start_ms, intro_end_ms = l.intro_end_ms,
    credits_start_ms = l.credits_start_ms, credits_done = true,
    source_size = coalesce(vi.size_bytes, 0), finished_at = now()
FROM items vi
JOIN items li ON li.id = vi.version_of
JOIN marker_jobs l ON l.item_id = li.id
WHERE v.item_id = vi.id AND v.state = 'queued'
  AND l.state = 'done' AND l.credits_done
  AND vi.duration_ms IS NOT NULL AND li.duration_ms IS NOT NULL
  AND abs(vi.duration_ms - li.duration_ms) <= 1000;
