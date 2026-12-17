-- The queue pane shows one view at a time (ADR 0084). Every query takes the
-- view's states, an optional group (a show id or 'movies') and an optional
-- error cause. An error cause is convert_jobs.error_cause (migration 0063).

-- name: ListConvertView :many
SELECT j.id, j.item_id, j.profile_id, p.name AS profile_name, j.state, j.progress, j.node, j.error,
       j.attempt, j.stage, j.encoder, j.hardware, j.quality, j.score, j.speed, j.started_at, j.heartbeat_at, j.heard_at,
       j.source_size, j.result_size, j.result_path, i.name, i.kind, i.index_number, i.parent_index_number, i.air_date,
       coalesce(s.name, '')::text AS series_name
FROM convert_jobs j
JOIN convert_profiles p ON p.id = j.profile_id
JOIN items i ON i.id = j.item_id
LEFT JOIN items s ON s.id = i.series_id
WHERE j.state = ANY(@states::text[])
  AND (@grp::text = '' OR (@grp = 'movies' AND i.series_id IS NULL) OR i.series_id::text = @grp)
  AND (@err::text = '' OR j.error_cause = @err)
ORDER BY (j.state = 'running') DESC, j.position, j.finished_at DESC NULLS LAST,
         coalesce(s.sort_name, ''), i.parent_index_number, i.index_number, i.air_date, i.sort_name
LIMIT @max_rows::int OFFSET @skip::int;

-- name: CountConvertView :one
SELECT count(*)::bigint
FROM convert_jobs j
JOIN items i ON i.id = j.item_id
WHERE j.state = ANY(@states::text[])
  AND (@grp::text = '' OR (@grp = 'movies' AND i.series_id IS NULL) OR i.series_id::text = @grp)
  AND (@err::text = '' OR j.error_cause = @err);

-- name: GroupConvertBySeries :many
-- Waiting and done jobs, one group per show. Movies share one group.
SELECT coalesce(i.series_id::text, 'movies')::text AS key, coalesce(s.name, 'Movies')::text AS label,
       count(*)::bigint AS n, count(*) OVER ()::bigint AS total
FROM convert_jobs j
JOIN items i ON i.id = j.item_id
LEFT JOIN items s ON s.id = i.series_id
WHERE j.state = ANY(@states::text[])
GROUP BY i.series_id, s.name, s.sort_name
ORDER BY min(j.position), coalesce(s.sort_name, '')
LIMIT @max_rows::int OFFSET @skip::int;

-- name: GroupConvertByError :many
-- Failed jobs, one group per cause. The label is one real message of the group.
SELECT j.error_cause::text AS key, min(j.error)::text AS label,
       count(*)::bigint AS n, count(*) OVER ()::bigint AS total
FROM convert_jobs j
WHERE j.state = 'failed'
GROUP BY 1
ORDER BY count(*) DESC, 1
LIMIT @max_rows::int OFFSET @skip::int;

-- name: RemoveConvertBulk :execrows
-- Never a running job: its machine is writing a file.
DELETE FROM convert_jobs d USING items i
WHERE i.id = d.item_id AND d.state = ANY(@states::text[]) AND d.state <> 'running'
  AND (@grp::text = '' OR (@grp = 'movies' AND i.series_id IS NULL) OR i.series_id::text = @grp)
  AND (@err::text = '' OR d.error_cause = @err);

-- name: RetryConvertBulk :execrows
-- One retry per title, and none for a title that has another open job.
UPDATE convert_jobs SET state = 'queued', error = '', position = nextval('convert_queue_order'), finished_at = NULL
WHERE convert_jobs.id IN (
    SELECT DISTINCT ON (j.item_id) j.id
    FROM convert_jobs j
    JOIN items i ON i.id = j.item_id
    WHERE j.state = 'failed'
      AND (@grp::text = '' OR (@grp = 'movies' AND i.series_id IS NULL) OR i.series_id::text = @grp)
      AND (@err::text = '' OR j.error_cause = @err)
      AND NOT EXISTS (SELECT 1 FROM convert_jobs o WHERE o.item_id = j.item_id AND o.state IN ('queued', 'running'))
    ORDER BY j.item_id, j.finished_at DESC NULLS LAST
);

-- name: TopConvertJobs :execrows
-- Waiting jobs of a group, or one waiting job, go ahead of every other
-- waiting job and keep their order among themselves (ADR 0087).
WITH pick AS (
    SELECT j.id, row_number() OVER (ORDER BY j.position) AS r, count(*) OVER () AS n
    FROM convert_jobs j
    JOIN items i ON i.id = j.item_id
    WHERE j.state = 'queued'
      AND (@grp::text = '' OR (@grp = 'movies' AND i.series_id IS NULL) OR i.series_id::text = @grp)
      AND (@one::text = '' OR j.id::text = @one)
), lo AS (
    SELECT coalesce(min(position), 0) AS p FROM convert_jobs WHERE state = 'queued'
)
UPDATE convert_jobs c SET position = lo.p - pick.n - 1 + pick.r
FROM pick, lo
WHERE c.id = pick.id;
