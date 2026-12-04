-- Descriptive metadata (plot, genres, cast...). Two layers per item, kept
-- apart so a library can change which one wins without rereading anything:
-- nfo is what the .nfo file says, fetched is what the online provider says.
-- nfo_at / fetched_at say when each layer was last read; NULL means due.

CREATE TABLE item_metadata (
    item_id    uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    library_id uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    nfo        jsonb NOT NULL DEFAULT '{}',
    fetched    jsonb NOT NULL DEFAULT '{}',
    nfo_at     timestamptz,
    fetched_at timestamptz
);
CREATE INDEX item_metadata_library ON item_metadata (library_id);

GRANT SELECT ON item_metadata TO skein_user;
ALTER TABLE item_metadata ENABLE ROW LEVEL SECURITY;
CREATE POLICY item_metadata_visible ON item_metadata FOR SELECT TO skein_user
    USING (skein_all_libraries() OR library_id = ANY (skein_libraries()));
