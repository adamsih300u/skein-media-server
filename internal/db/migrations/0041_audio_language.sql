-- The audio language a person wants every title to start in (ADR 0047).
-- Empty plays the file's default track.
ALTER TABLE users ADD COLUMN audio_language text NOT NULL DEFAULT '';
