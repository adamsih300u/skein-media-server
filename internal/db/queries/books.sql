-- name: UpsertBookInfo :exec
-- A scan replaces what was stored: the book is planned from all its files.
INSERT INTO book_info (item_id, library_id, author, narrator, subtitle, publisher,
                       description, language, isbn, asin, genres)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (item_id) DO UPDATE SET
    author = EXCLUDED.author, narrator = EXCLUDED.narrator,
    subtitle = EXCLUDED.subtitle, publisher = EXCLUDED.publisher, description = EXCLUDED.description,
    language = EXCLUDED.language, isbn = EXCLUDED.isbn, asin = EXCLUDED.asin, genres = EXCLUDED.genres;

-- name: UpsertBookSeries :one
-- Series match by name, ignoring case, within a library.
INSERT INTO book_series (id, library_id, name, sort_name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (library_id, lower(name)) DO UPDATE SET sort_name = EXCLUDED.sort_name
RETURNING id;

-- name: DeleteBookSeriesLinks :exec
DELETE FROM book_series_links WHERE book_id = ANY (@book_ids::uuid[]);

-- name: InsertBookSeriesLink :batchexec
INSERT INTO book_series_links (book_id, series_id, library_id, sequence, sort_seq)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (book_id, series_id) DO UPDATE SET sequence = EXCLUDED.sequence, sort_seq = EXCLUDED.sort_seq;

-- name: DeleteEmptyBookSeries :execrows
DELETE FROM book_series s WHERE s.library_id = $1
  AND NOT EXISTS (SELECT 1 FROM book_series_links l WHERE l.series_id = s.id);

-- name: BookSeriesForBooks :many
-- Runs as the user's role.
SELECT l.book_id, s.id AS series_id, s.name, l.sequence, l.sort_seq
FROM book_series_links l JOIN book_series s ON s.id = l.series_id
WHERE l.book_id = ANY (@ids::uuid[])
ORDER BY s.sort_name;

-- name: DeleteBookChapters :exec
DELETE FROM book_chapters WHERE book_id = ANY (@book_ids::uuid[]);

-- name: InsertBookChapter :batchexec
INSERT INTO book_chapters (book_id, idx, library_id, part_id, title, start_ms, end_ms, book_start_ms)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: RefreshBookDurations :exec
-- A book is as long as its parts together.
UPDATE items b SET duration_ms = s.total
FROM (SELECT p.parent_id, sum(p.duration_ms)::bigint AS total
      FROM items p WHERE p.library_id = @library_id AND p.kind = 'part' GROUP BY p.parent_id) s
WHERE b.id = s.parent_id AND b.duration_ms IS DISTINCT FROM s.total;

-- name: BookInfoForItems :many
-- Runs as the user's role: a hidden book has no visible info row.
SELECT * FROM book_info WHERE item_id = ANY (@ids::uuid[]);

-- name: PartSpans :many
-- Where each part sits on its book's timeline. Runs as the user's role.
SELECT p.id, p.parent_id::uuid AS book_id, coalesce(p.duration_ms, 0)::bigint AS duration_ms,
       coalesce((SELECT sum(o.duration_ms) FROM items o
                 WHERE o.parent_id = p.parent_id AND o.kind = 'part' AND o.index_number < p.index_number), 0)::bigint AS offset_ms
FROM items p WHERE p.kind = 'part' AND p.id = ANY (@ids::uuid[]);

-- name: CurrentParts :many
-- The part each listed book is being played in, from the caller's resume
-- point. Runs as the user's role.
WITH spans AS (
    SELECT p.id, p.parent_id, p.index_number,
           sum(coalesce(p.duration_ms, 0)) OVER (PARTITION BY p.parent_id ORDER BY p.index_number)::bigint AS end_ms
    FROM items p WHERE p.kind = 'part' AND p.parent_id = ANY (@book_ids::uuid[])
)
SELECT DISTINCT ON (s.parent_id) s.parent_id::uuid AS book_id, s.id AS part_id
FROM spans s JOIN user_item_data d ON d.item_id = s.parent_id AND d.user_id = skein_user_id()
WHERE s.end_ms > d.position_ms
ORDER BY s.parent_id, s.index_number;

-- name: ListBookChapters :many
SELECT * FROM book_chapters WHERE book_id = $1 ORDER BY idx;


-- name: ListBookSeries :many
-- Runs as the user's role: only visible books are linked, so a series none of
-- them can see has no rows.
SELECT s.id, s.name, count(*)::bigint AS book_count,
       (SELECT l2.book_id FROM book_series_links l2 WHERE l2.series_id = s.id
        ORDER BY l2.sort_seq NULLS LAST, l2.book_id LIMIT 1)::uuid AS cover_book_id
FROM book_series s JOIN book_series_links l ON l.series_id = s.id
WHERE s.library_id = $1
GROUP BY s.id, s.name, s.sort_name
ORDER BY s.sort_name;

-- name: GetBookSeries :one
SELECT s.id, s.name, count(*)::bigint AS book_count,
       (SELECT l2.book_id FROM book_series_links l2 WHERE l2.series_id = s.id
        ORDER BY l2.sort_seq NULLS LAST, l2.book_id LIMIT 1)::uuid AS cover_book_id
FROM book_series s JOIN book_series_links l ON l.series_id = s.id
WHERE s.id = $1
GROUP BY s.id, s.name;
