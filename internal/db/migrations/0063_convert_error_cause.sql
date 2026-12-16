-- The cause of a failed job: its message without the worker name, memory
-- addresses and numbers. The queue groups, retries and removes failed jobs by
-- this one value, so the three cannot drift. A stored column keeps it current
-- for every write and fills the jobs that already failed.
CREATE FUNCTION convert_error_cause(message text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT regexp_replace(
        regexp_replace(
            regexp_replace(message, '^worker [^:]+: ', ''),
            '0x[0-9a-fA-F]+', '#', 'g'),
        '[0-9]+(\.[0-9]+)?', '#', 'g')
$$;

ALTER TABLE convert_jobs
    ADD COLUMN error_cause text GENERATED ALWAYS AS (convert_error_cause(error)) STORED;
