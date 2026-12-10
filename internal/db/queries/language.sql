-- The language filter. Run as the owning role: admin callers are checked
-- first, and playback asks only about a title the caller could already open.

-- name: QueueLanguageJobs :execrows
-- The title itself, or every episode of a season or series. Titles already
-- waiting or ready are left alone.
INSERT INTO language_jobs (item_id)
SELECT i.id FROM items i
WHERE i.kind IN ('movie', 'episode') AND i.path IS NOT NULL
  AND (i.id = @item_id OR i.parent_id = @item_id OR i.series_id = @item_id)
ORDER BY i.parent_index_number, i.index_number, i.sort_name
ON CONFLICT (item_id) DO UPDATE SET
    state = 'queued', error = '', progress = 0, position = nextval('language_queue_order')
WHERE language_jobs.state = 'failed';

-- name: ListLanguageJobs :many
SELECT j.item_id, j.state, j.progress, j.error, j.no_subtitles, j.node,
       (j.state = 'done' AND j.source_size IS DISTINCT FROM coalesce(i.size_bytes, 0))::boolean AS stale,
       i.name, i.kind, i.index_number, i.parent_index_number,
       coalesce(s.name, '')::text AS series_name
FROM language_jobs j
JOIN items i ON i.id = j.item_id
LEFT JOIN items s ON s.id = i.series_id
ORDER BY (j.state <> 'running'), (j.state <> 'queued'),
         CASE WHEN j.state = 'queued' THEN j.position END, j.finished_at DESC;

-- name: ClaimLanguageJob :one
-- A job whose worker stopped is taken again. A replaced file is heard again.
UPDATE language_jobs j SET state = 'running', attempt = j.attempt + 1, progress = 0, error = '', node = '', heartbeat_at = now()
WHERE j.item_id = (
    SELECT q.item_id FROM language_jobs q JOIN items i ON i.id = q.item_id
    WHERE q.state = 'queued'
       OR (q.state = 'running' AND q.heartbeat_at < now() - interval '5 minutes')
       OR (q.state = 'done' AND q.source_size IS DISTINCT FROM coalesce(i.size_bytes, 0))
    ORDER BY (q.state = 'done'), q.position FOR UPDATE OF q SKIP LOCKED LIMIT 1
)
RETURNING j.item_id, j.attempt, j.heard, j.source_size;

-- name: BeatLanguageJob :execrows
-- No row means an admin removed or restarted the job: stop working on it.
UPDATE language_jobs SET progress = @progress, heartbeat_at = now()
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: SetLanguageNode :exec
-- The machine that hears the title, for the admin to see.
UPDATE language_jobs SET node = @node
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: ReleaseLanguageJob :exec
-- The engine went away, not the title: keep the words and wait for another turn.
UPDATE language_jobs SET state = 'queued', node = '', progress = 0, heard = @heard, source_size = @source_size
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: SaveLanguageHeard :exec
-- What is heard so far, so a restart carries on from there.
UPDATE language_jobs SET heard = @heard, source_size = @source_size
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: FinishLanguageJob :exec
UPDATE language_jobs SET state = @state, error = @error, progress = 100, source_size = @source_size, node = '',
    heard = @heard, lines = @lines, no_subtitles = (@lines::jsonb = '[]'::jsonb), unmuted = '{}', muted_lines = '{}', finished_at = now()
WHERE item_id = @item_id AND attempt = @attempt AND state = 'running';

-- name: ListLanguageJobsWithoutLines :many
SELECT j.item_id, j.state, j.no_subtitles, i.path, i.streams
FROM language_jobs j JOIN items i ON i.id = j.item_id
WHERE j.lines = '[]'::jsonb AND j.state <> 'failed';

-- name: FlagLanguageSubtitles :exec
UPDATE language_jobs SET no_subtitles = @no_subtitles WHERE item_id = @item_id AND state <> 'done';

-- name: AddLanguageLines :exec
UPDATE language_jobs SET lines = @lines, no_subtitles = false
WHERE item_id = @item_id AND state = 'done' AND lines = '[]'::jsonb;

-- name: GetLanguageJob :one
SELECT j.*, coalesce(i.size_bytes, 0)::bigint AS size_now
FROM language_jobs j JOIN items i ON i.id = j.item_id WHERE j.item_id = $1;

-- name: MoveLanguageJobFirst :execrows
UPDATE language_jobs j SET position = (SELECT coalesce(min(o.position), 0) - 1 FROM language_jobs o)
WHERE j.item_id = $1 AND j.state = 'queued';

-- name: RestartLanguageJob :execrows
UPDATE language_jobs SET state = 'queued', error = '', progress = 0, attempt = attempt + 1, heard = '[]',
    position = nextval('language_queue_order')
WHERE item_id = $1;

-- name: DeleteLanguageJob :execrows
DELETE FROM language_jobs WHERE item_id = $1;

-- name: SetLanguageReview :execrows
UPDATE language_jobs SET unmuted = @unmuted::bigint[], muted_lines = @muted_lines::bigint[]
WHERE item_id = @item_id AND state = 'done';

-- name: UserLanguageFilter :one
SELECT language_filter FROM users WHERE id = $1;
