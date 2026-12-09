-- The admin's subtitle delay for one title (ADR 0039), in milliseconds.
-- Positive means the subtitles show later. Server-side only: no grant to skein_user.
CREATE TABLE subtitle_delays (
    item_id  uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    delay_ms integer NOT NULL CHECK (delay_ms BETWEEN -60000 AND 60000 AND delay_ms <> 0)
);
