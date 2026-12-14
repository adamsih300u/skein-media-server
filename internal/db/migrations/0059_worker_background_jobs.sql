-- How many background jobs a worker runs at once. 0 inherits the server's
-- setting in Admin > Transcode (ADR 0083).
ALTER TABLE worker_settings ADD COLUMN background_jobs integer NOT NULL DEFAULT 0;
