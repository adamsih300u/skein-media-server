-- Runs as the user's role: RLS limits every query here to the caller's own
-- bookmarks on books they can see. The user_id filters say the same in SQL.

-- name: ListBookmarks :many
SELECT * FROM book_bookmarks
WHERE book_id = $1 AND user_id = skein_user_id()
ORDER BY position_ms, id;

-- name: CountBookmarks :one
SELECT count(*)::bigint FROM book_bookmarks
WHERE book_id = $1 AND user_id = skein_user_id();

-- name: InsertBookmark :one
INSERT INTO book_bookmarks (user_id, book_id, position_ms, title)
VALUES (skein_user_id(), @book_id::uuid, @position_ms::bigint, @title::text)
RETURNING *;

-- name: DeleteBookmark :execrows
DELETE FROM book_bookmarks WHERE id = $1 AND user_id = skein_user_id();
