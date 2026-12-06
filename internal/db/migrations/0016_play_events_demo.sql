-- Marks play events made up to show Wrapped off, so they can be removed:
--   DELETE FROM play_events WHERE demo;
-- Real plays are never flagged.
ALTER TABLE play_events ADD COLUMN demo boolean NOT NULL DEFAULT false;
