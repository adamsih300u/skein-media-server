-- A profile caps the video height and says what to do with audio (ADR 0083).
-- max_height 0 keeps the size. audio is a JSON object; {} copies every track.
ALTER TABLE convert_profiles
    ADD COLUMN max_height integer NOT NULL DEFAULT 0,
    ADD COLUMN audio jsonb NOT NULL DEFAULT '{}';
