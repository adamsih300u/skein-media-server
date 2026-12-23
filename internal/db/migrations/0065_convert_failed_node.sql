-- A failed job keeps the machine it failed on (ADR 0092). Jobs that failed
-- before this get it from the log of their last attempt.
UPDATE convert_jobs j SET node = e.node
FROM (
    SELECT DISTINCT ON (job_id, attempt) job_id, attempt,
           regexp_replace(text, '^Machine (.+) took the file\.$', '\1') AS node
    FROM convert_events
    WHERE text ~ '^Machine .+ took the file\.$'
    ORDER BY job_id, attempt, id DESC
) e
WHERE e.job_id = j.id AND e.attempt = j.attempt AND j.state = 'failed' AND j.node = '';
