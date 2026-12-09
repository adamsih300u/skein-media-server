-- Wrapped: what the caller played in a period. Every query runs as skein_user,
-- so play_events is the caller's own and items they cannot see drop out.
-- Periods are [since, until).

-- name: WrappedTotals :many
-- A Videos library's items are stored as movies and counted as videos.
SELECT (CASE WHEN l.kind = 'videos' THEN 'video' ELSE e.kind END)::text AS kind,
       count(*)::bigint AS plays, count(DISTINCT e.item_id)::bigint AS items,
       coalesce(sum(e.duration_ms), 0)::bigint AS total_ms
FROM play_events e
JOIN items i ON i.id = e.item_id
JOIN libraries l ON l.id = i.library_id
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY 1;

-- name: WrappedTopTracks :many
SELECT t.id, t.name, coalesce(t.parent_id, t.id)::uuid AS art_id, coalesce(m.artist, '')::text AS detail,
       count(*)::bigint AS plays
FROM play_events e
JOIN items t ON t.id = e.item_id AND t.kind = 'track'
LEFT JOIN music_info m ON m.item_id = t.id
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY t.id, t.name, t.parent_id, m.artist
ORDER BY plays DESC, t.name
LIMIT @max_rows::int;

-- name: WrappedTopAlbums :many
SELECT a.id, a.name, a.id AS art_id, coalesce(m.album_artist, m.artist, '')::text AS detail, count(*)::bigint AS plays
FROM play_events e
JOIN items t ON t.id = e.item_id AND t.kind = 'track'
JOIN items a ON a.id = t.parent_id AND a.kind = 'album'
LEFT JOIN music_info m ON m.item_id = a.id
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY a.id, a.name, m.album_artist, m.artist
ORDER BY plays DESC, a.name
LIMIT @max_rows::int;

-- name: WrappedTopArtists :many
SELECT a.id, a.name, a.id AS art_id, ''::text AS detail, count(*)::bigint AS plays
FROM play_events e
JOIN items t ON t.id = e.item_id AND t.kind = 'track'
JOIN items a ON a.id = t.series_id AND a.kind = 'artist'
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY a.id, a.name
ORDER BY plays DESC, a.name
LIMIT @max_rows::int;

-- name: WrappedTopGenres :many
SELECT g.genre::text AS name, count(*)::bigint AS plays
FROM play_events e
JOIN music_info m ON m.item_id = e.item_id
CROSS JOIN LATERAL unnest(m.genres) AS g(genre)
WHERE e.user_id = skein_user_id() AND e.kind = 'track'
  AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY g.genre
ORDER BY plays DESC, g.genre
LIMIT @max_rows::int;

-- name: WrappedTopScreen :many
-- Movies, and shows with their episodes counted together.
SELECT r.id, r.name, r.id AS art_id, r.kind::text AS detail, count(*)::bigint AS plays
FROM play_events e
JOIN items i ON i.id = e.item_id AND i.kind IN ('movie', 'episode')
JOIN items r ON r.id = CASE WHEN i.kind = 'episode' THEN i.series_id ELSE i.id END
JOIN libraries l ON l.id = r.library_id AND l.kind <> 'videos'
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY r.id, r.name, r.kind
ORDER BY plays DESC, r.name
LIMIT @max_rows::int;

-- name: WrappedBooks :many
-- Books finished in the period, most recent first.
SELECT b.id, b.name, b.id AS art_id, ''::text AS detail, count(*)::bigint AS plays
FROM play_events e
JOIN items b ON b.id = e.item_id AND b.kind = 'book'
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY b.id, b.name
ORDER BY max(e.played_at) DESC
LIMIT @max_rows::int;

-- name: WrappedDays :many
-- Plays per local day, for the busiest day and the longest streak.
SELECT (played_at AT TIME ZONE @tz::text)::date AS day, count(*)::bigint AS plays
FROM play_events
WHERE user_id = skein_user_id() AND played_at >= @since::timestamptz AND played_at < @until::timestamptz
GROUP BY day
ORDER BY day;

-- name: WrappedYears :many
SELECT DISTINCT extract(year FROM played_at AT TIME ZONE @tz::text)::int AS year
FROM play_events WHERE user_id = skein_user_id()
ORDER BY year DESC;
