-- Conversion profiles and queue (ADR 0074). Run as the owning role.

-- name: ListConvertProfiles :many
SELECT * FROM convert_profiles ORDER BY name;

-- name: GetConvertProfile :one
SELECT * FROM convert_profiles WHERE id = $1;

-- name: CreateConvertProfile :one
INSERT INTO convert_profiles (name, mode, codec, crf, vmaf, languages, output, software_only, source_codecs, max_height, min_saving_percent, audio, schedule, source, hdr)
VALUES (@name, @mode, @codec, @crf, @vmaf, @languages, @output, @software_only, @source_codecs, @max_height, @min_saving_percent, @audio, @schedule, @source, @hdr)
RETURNING *;

-- name: UpdateConvertProfile :one
UPDATE convert_profiles SET name = @name, mode = @mode, codec = @codec, crf = @crf, vmaf = @vmaf,
    languages = @languages, output = @output, software_only = @software_only, source_codecs = @source_codecs,
    max_height = @max_height, min_saving_percent = @min_saving_percent, audio = @audio, schedule = @schedule,
    source = @source, hdr = @hdr
WHERE id = @id RETURNING *;

-- name: DeleteConvertProfile :execrows
DELETE FROM convert_profiles WHERE id = $1;

-- name: QueueConvertItems :one
-- Every movie and episode under the given titles (a movie, a season, a show)
-- that has a file and no open job. A title already queued keeps its place. A
-- file whose video codec is not in the profile's source list is skipped and
-- counted (ADR 0081), and so is an HDR file on a profile without Convert HDR
-- (ADR 0088).
WITH eligible AS (
    SELECT i.id, i.parent_index_number, i.index_number, i.air_date, i.sort_name,
           ((cardinality(p.source_codecs) = 0 OR convert_video_codec(i.streams) = ANY(p.source_codecs))
            AND (p.hdr OR p.mode = 'copy' OR NOT convert_video_hdr(i.streams))) AS wanted
    FROM items i, convert_profiles p
    WHERE p.id = @profile_id AND i.kind IN ('movie', 'episode') AND i.path IS NOT NULL
      AND (i.id = ANY(@ids::uuid[]) OR i.parent_id = ANY(@ids::uuid[]) OR i.series_id = ANY(@ids::uuid[]))
), added AS (
    INSERT INTO convert_jobs (item_id, profile_id)
    SELECT id, @profile_id FROM eligible WHERE wanted
    ORDER BY parent_index_number, index_number, air_date, sort_name
    ON CONFLICT (item_id) WHERE state IN ('queued', 'running') DO NOTHING
    RETURNING 1
)
SELECT (SELECT count(*) FROM added)::bigint AS queued,
       (SELECT count(*) FROM eligible WHERE NOT wanted)::bigint AS skipped;

-- name: ClaimConvertJob :one
-- A job whose machine stopped is taken again. Nothing is claimed while paused,
-- and only jobs of the profiles in @open (those whose schedule is open now).
UPDATE convert_jobs j SET state = 'running', attempt = j.attempt + 1, node = '', error = '',
    progress = 0, heartbeat_at = now(), heard_at = now(), started_at = now(), stage = '', encoder = '', hardware = false,
    quality = 0, score = 0, speed = 0
WHERE NOT (SELECT paused FROM convert_state) AND j.id = (
    SELECT q.id FROM convert_jobs q
    WHERE (q.state = 'queued'
       OR (q.state = 'running' AND q.heartbeat_at < now() - interval '20 minutes'))
      AND q.profile_id = ANY(@open::uuid[])
    ORDER BY q.position FOR UPDATE OF q SKIP LOCKED LIMIT 1
)
RETURNING j.id, j.item_id, j.profile_id, j.attempt;

-- name: GetConvertPaused :one
SELECT paused FROM convert_state;

-- name: SetConvertPaused :exec
UPDATE convert_state SET paused = @paused;

-- name: BeatConvertJob :execrows
-- No row means the job was taken or removed: stop working on it.
UPDATE convert_jobs SET heartbeat_at = now(), progress = @progress,
    heard_at = CASE WHEN progress <> @progress THEN now() ELSE heard_at END
WHERE id = @id AND attempt = @attempt AND state = 'running';

-- name: SetConvertNode :exec
UPDATE convert_jobs SET node = @node WHERE id = @id AND attempt = @attempt AND state = 'running';

-- name: ReleaseConvertJob :exec
-- A file no machine took keeps its place. A file a machine started and gave
-- up goes to the back, so one that stops its machine cannot hold up the queue.
UPDATE convert_jobs SET state = 'queued', node = '', stage = '', speed = 0,
    position = CASE WHEN node = '' THEN position ELSE nextval('convert_queue_order') END
WHERE id = @id AND attempt = @attempt AND state = 'running';

-- name: FinishConvertJob :exec
-- A failed job keeps its node, so the queue shows where it failed (ADR 0092).
UPDATE convert_jobs SET state = @state, error = @error, node = CASE WHEN @state = 'failed' THEN node ELSE '' END, stage = '', speed = 0, progress = CASE WHEN @state = 'done' THEN 1 ELSE progress END,
    source_size = @source_size, result_size = @result_size, result_path = @result_path, finished_at = now()
WHERE id = @id AND attempt = @attempt AND state = 'running';

-- name: RetryConvertJob :execrows
UPDATE convert_jobs SET state = 'queued', error = '', node = '', position = nextval('convert_queue_order'), finished_at = NULL
WHERE convert_jobs.id = @id AND convert_jobs.state = 'failed'
  AND NOT EXISTS (SELECT 1 FROM convert_jobs o WHERE o.item_id = convert_jobs.item_id AND o.state IN ('queued', 'running'));

-- name: RemoveConvertJob :execrows
-- A running job cannot be removed: its machine is writing a file.
DELETE FROM convert_jobs WHERE id = $1 AND state <> 'running';

-- name: ClearConvertFinished :execrows
DELETE FROM convert_jobs WHERE state IN ('done', 'failed', 'matched');

-- name: CountConvertJobs :many
SELECT state, count(*)::bigint AS n, coalesce(sum(source_size - result_size) FILTER (WHERE state = 'done'), 0)::bigint AS saved
FROM convert_jobs GROUP BY state;

-- name: SetConvertStatus :exec
-- A zero or empty field keeps what the job already shows.
UPDATE convert_jobs SET heard_at = now(), stage = coalesce(nullif(@stage::text, ''), stage),
    encoder = CASE WHEN @encoder::text = '' THEN encoder ELSE @encoder::text END,
    hardware = CASE WHEN @encoder::text = '' THEN hardware ELSE @hardware::boolean END,
    quality = CASE WHEN @quality::integer > 0 THEN @quality::integer ELSE quality END,
    score = CASE WHEN @score::double precision > 0 THEN @score::double precision ELSE score END,
    speed = CASE WHEN @speed::double precision > 0 THEN @speed::double precision ELSE speed END
WHERE id = @id AND attempt = @attempt AND state = 'running';

-- name: AddConvertEvent :exec
-- One log line. The delete does not see the insert, so it keeps 199 old lines
-- and the job ends with its last 200.
WITH ins AS (
    INSERT INTO convert_events (job_id, attempt, text) VALUES (@job_id, @attempt, @text)
)
DELETE FROM convert_events old WHERE old.job_id = @job_id AND old.id < (
    SELECT coalesce(min(newest.id), 0) FROM (
        SELECT e.id FROM convert_events e WHERE e.job_id = @job_id ORDER BY e.id DESC LIMIT 199
    ) newest
);

-- name: ListConvertEvents :many
SELECT attempt, at, text FROM convert_events WHERE job_id = $1 ORDER BY id LIMIT 200;

-- name: GetConvertAuto :one
SELECT profile_id FROM convert_auto WHERE series_id = $1;

-- name: SetConvertAuto :exec
INSERT INTO convert_auto (series_id, profile_id) VALUES (@series_id, @profile_id)
ON CONFLICT (series_id) DO UPDATE SET profile_id = EXCLUDED.profile_id;

-- name: QueueConvertAuto :execrows
-- New episodes of an auto-queue show: added since the switch went on, with a
-- file and no job yet. A finished or failed episode is not queued again.
INSERT INTO convert_jobs (item_id, profile_id)
SELECT i.id, a.profile_id FROM convert_auto a
JOIN convert_profiles p ON p.id = a.profile_id
JOIN items i ON i.series_id = a.series_id AND i.kind = 'episode' AND i.path IS NOT NULL
WHERE i.date_added > a.since
  AND (cardinality(p.source_codecs) = 0 OR convert_video_codec(i.streams) = ANY(p.source_codecs))
  AND (p.hdr OR p.mode = 'copy' OR NOT convert_video_hdr(i.streams))
  AND NOT EXISTS (SELECT 1 FROM convert_jobs j WHERE j.item_id = i.id)
ORDER BY i.date_added
ON CONFLICT (item_id) WHERE state IN ('queued', 'running') DO NOTHING;

-- name: ClearConvertAuto :exec
DELETE FROM convert_auto WHERE series_id = $1;

-- name: GetConvertJobState :one
SELECT state FROM convert_jobs WHERE id = $1;

-- name: ApplyConvertedItem :exec
-- A converted title keeps its row, its history and its markers: only the file
-- facts change. The scanner's key is the path, so it moves with the file.
UPDATE items SET key = @path, path = @path, size_bytes = @size_bytes, duration_ms = @duration_ms,
    container = 'mkv', streams = @streams, mtime = now(), date_modified = now()
WHERE id = @id;

