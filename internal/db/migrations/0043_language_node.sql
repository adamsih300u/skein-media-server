-- Which machine hears a running title (ADR 0049). Empty unless the title is running.
ALTER TABLE language_jobs ADD COLUMN node text NOT NULL DEFAULT '';
