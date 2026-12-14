-- Auto-queue takes episodes added after the switch went on, not the back catalog.
ALTER TABLE convert_auto ADD COLUMN since timestamptz NOT NULL DEFAULT now();
