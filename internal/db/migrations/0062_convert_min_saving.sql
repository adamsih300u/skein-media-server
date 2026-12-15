-- The least a result must shrink for a profile to keep it, in percent. 0
-- accepts any size (ADR 0085).
ALTER TABLE convert_profiles ADD COLUMN min_saving_percent integer NOT NULL DEFAULT 0;
