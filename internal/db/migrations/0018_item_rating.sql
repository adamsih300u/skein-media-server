-- A per-user star rating, 1 to 5. Zero means not rated. It lives with the
-- rest of the user's item data, so RLS already keeps it private.
ALTER TABLE user_item_data
    ADD COLUMN rating smallint NOT NULL DEFAULT 0 CHECK (rating BETWEEN 0 AND 5);
