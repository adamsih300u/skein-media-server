-- Audiobooks: authors, books and parts are items, so row-level security, tags,
-- per-user item data and artwork apply with no second code path. One shared
-- library serves every user; tags decide who sees what, as for music.
--
-- Hierarchy: author <- book <- part (one audio file) via parent_id. series_id
-- points books and parts at their author so the tag refresh covers a tag set
-- on the author, the book or the part. A book's length is items.duration_ms
-- (the sum of its parts). Series are their own entities, as in Audiobookshelf:
-- a book can sit in several series, each with a sequence such as "2", "2.5"
-- or "1-3".

ALTER TABLE libraries DROP CONSTRAINT libraries_kind_check;
ALTER TABLE libraries ADD CONSTRAINT libraries_kind_check
    CHECK (kind IN ('movies', 'shows', 'music', 'audiobooks'));

ALTER TABLE items DROP CONSTRAINT items_kind_check;
ALTER TABLE items ADD CONSTRAINT items_kind_check
    CHECK (kind IN ('movie', 'series', 'season', 'episode', 'artist', 'album', 'track',
                    'author', 'book', 'part'));

-- What metadata says about a book. Absent fields are empty.
CREATE TABLE book_info (
    item_id     uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    library_id  uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    author      text NOT NULL DEFAULT '',
    narrator    text NOT NULL DEFAULT '',
    subtitle    text NOT NULL DEFAULT '',
    publisher   text NOT NULL DEFAULT '',
    description text NOT NULL DEFAULT '',
    language    text NOT NULL DEFAULT '',
    isbn        text NOT NULL DEFAULT '',
    asin        text NOT NULL DEFAULT '',
    genres      text[] NOT NULL DEFAULT '{}'
);
CREATE INDEX book_info_library ON book_info (library_id);

-- A named series within a library. Names match case-insensitively.
CREATE TABLE book_series (
    id         uuid PRIMARY KEY,
    library_id uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    name       text NOT NULL,
    sort_name  text NOT NULL
);
CREATE UNIQUE INDEX book_series_name ON book_series (library_id, lower(name));

-- Which series a book is in. sequence is what the file or metadata said;
-- sort_seq is its numeric reading (first number of a range), NULL if none.
CREATE TABLE book_series_links (
    book_id    uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    series_id  uuid NOT NULL REFERENCES book_series (id) ON DELETE CASCADE,
    library_id uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    sequence   text NOT NULL DEFAULT '',
    sort_seq   double precision,
    PRIMARY KEY (book_id, series_id)
);
CREATE INDEX book_series_links_series ON book_series_links (series_id, sort_seq);

-- A book's chapters in order. start_ms and end_ms are offsets inside the part
-- (file) the chapter lives in; book_start_ms is the offset from the start of
-- the whole book, which is what a client shows and saves as its position.
CREATE TABLE book_chapters (
    book_id       uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    idx           integer NOT NULL,
    library_id    uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    part_id       uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    title         text NOT NULL,
    start_ms      bigint NOT NULL,
    end_ms        bigint NOT NULL,
    book_start_ms bigint NOT NULL,
    PRIMARY KEY (book_id, idx)
);
CREATE INDEX book_chapters_part ON book_chapters (part_id);

GRANT SELECT ON book_info, book_chapters, book_series, book_series_links TO skein_user;
ALTER TABLE book_info ENABLE ROW LEVEL SECURITY;
ALTER TABLE book_chapters ENABLE ROW LEVEL SECURITY;
ALTER TABLE book_series ENABLE ROW LEVEL SECURITY;
ALTER TABLE book_series_links ENABLE ROW LEVEL SECURITY;
-- A series is visible while a book in it is.
CREATE POLICY book_series_links_visible ON book_series_links FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = book_series_links.book_id));
CREATE POLICY book_series_visible ON book_series FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM book_series_links l WHERE l.series_id = book_series.id));
-- Both follow the book: a blocked tag or hidden library hides its details too.
CREATE POLICY book_info_visible ON book_info FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = book_info.item_id));
CREATE POLICY book_chapters_visible ON book_chapters FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = book_chapters.book_id));
