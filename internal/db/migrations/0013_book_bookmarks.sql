-- Bookmarks: a named place in a book, private to the user who made it.
-- Position counts from the start of the whole book, like the resume point.
-- A bookmark is visible only to its owner and only while its book is visible
-- to them, so a tag change that hides the book hides the bookmarks too.

CREATE TABLE book_bookmarks (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    book_id     uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    position_ms bigint NOT NULL CHECK (position_ms >= 0),
    title       text NOT NULL DEFAULT '' CHECK (char_length(title) <= 200),
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX book_bookmarks_owner ON book_bookmarks (user_id, book_id, position_ms);

GRANT SELECT, INSERT, DELETE ON book_bookmarks TO skein_user;
ALTER TABLE book_bookmarks ENABLE ROW LEVEL SECURITY;
CREATE POLICY book_bookmarks_read ON book_bookmarks FOR SELECT TO skein_user
    USING (user_id = skein_user_id() AND EXISTS (SELECT 1 FROM items i WHERE i.id = book_bookmarks.book_id));
CREATE POLICY book_bookmarks_create ON book_bookmarks FOR INSERT TO skein_user
    WITH CHECK (user_id = skein_user_id() AND EXISTS (SELECT 1 FROM items i WHERE i.id = book_bookmarks.book_id));
CREATE POLICY book_bookmarks_delete ON book_bookmarks FOR DELETE TO skein_user
    USING (user_id = skein_user_id());
