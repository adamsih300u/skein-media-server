-- A title with no text subtitles is analysed from its audio alone. The flag
-- warns the admin. Titles that stopped for want of subtitles are queued again.
ALTER TABLE language_jobs ADD COLUMN no_subtitles boolean NOT NULL DEFAULT false;
UPDATE language_jobs SET state = 'queued', progress = 0, no_subtitles = true,
    position = nextval('language_queue_order')
WHERE state = 'no_subtitles';
ALTER TABLE language_jobs DROP CONSTRAINT language_jobs_state_check;
ALTER TABLE language_jobs ADD CONSTRAINT language_jobs_state_check
    CHECK (state IN ('queued', 'running', 'done', 'failed'));
