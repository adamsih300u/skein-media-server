-- One-time import of Audiobookshelf progress and bookmarks. Runs as the
-- caller (skein_user), so only their own rows and visible books are touched.

-- name: BooksForPaths :many
-- Books by folder, or by the file of a single-file book. A hidden book has no
-- visible row, so it simply doesn't match.
SELECT b.id, b.path::text AS path FROM items b WHERE b.kind = 'book' AND b.path = ANY (@paths::text[])
UNION ALL
SELECT p.parent_id::uuid, p.path::text FROM items p WHERE p.kind = 'part' AND p.path = ANY (@paths::text[]);

-- name: ImportBookProgress :execrows
-- Only fills a book the caller hasn't started, so a re-import or a book
-- played here since never loses newer progress.
INSERT INTO user_item_data (user_id, item_id, position_ms, last_played_at, played, play_count)
VALUES (skein_user_id(), @item_id::uuid, @position_ms::bigint, @last_played_at::timestamptz, @played::boolean,
        CASE WHEN @played::boolean THEN 1 ELSE 0 END)
ON CONFLICT (user_id, item_id) DO UPDATE SET
    position_ms = EXCLUDED.position_ms, last_played_at = EXCLUDED.last_played_at,
    played = EXCLUDED.played, play_count = EXCLUDED.play_count, updated_at = now()
WHERE user_item_data.position_ms = 0 AND NOT user_item_data.played;

-- name: ImportBookmark :execrows
-- Skips a place that is already bookmarked, so importing twice adds nothing.
INSERT INTO book_bookmarks (user_id, book_id, position_ms, title)
SELECT skein_user_id(), @book_id::uuid, @position_ms::bigint, @title::text
WHERE NOT EXISTS (SELECT 1 FROM book_bookmarks
                  WHERE user_id = skein_user_id() AND book_id = @book_id::uuid AND position_ms = @position_ms::bigint);
