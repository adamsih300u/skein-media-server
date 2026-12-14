-- When a profile may start work: a JSON list of windows, empty for always
-- (ADR 0083).
ALTER TABLE convert_profiles ADD COLUMN schedule jsonb NOT NULL DEFAULT '[]';
