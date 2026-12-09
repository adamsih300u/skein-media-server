-- Each person's theme, library chooser and Home layout (ADR 0034), as JSON.
ALTER TABLE users ADD COLUMN look jsonb NOT NULL DEFAULT '{}';
