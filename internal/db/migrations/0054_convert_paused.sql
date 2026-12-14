-- Conversion pause (ADR 0078). One row. While paused, no worker claims a job.
CREATE TABLE convert_state (
    only_row boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    paused   boolean NOT NULL DEFAULT false
);
INSERT INTO convert_state DEFAULT VALUES;
