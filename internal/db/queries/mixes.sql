-- Smart mixes. Everything runs as skein_user: only music the caller can see
-- is ever picked, and the taste comes from the caller's own plays and
-- favorites. Randomness is seeded per user, day and mix by the caller, so a
-- daily mix holds still all day.

-- name: SeedMix :exec
SELECT setseed(@seed::float8);

-- name: MixTasteGenres :many
-- What the caller listens to: plays in the last six months count once, and
-- favorites twice.
WITH liked AS (
    SELECT e.item_id, 1.0::float8 AS w FROM play_events e
    WHERE e.user_id = skein_user_id() AND e.kind = 'track' AND e.played_at > now() - interval '180 days'
    UNION ALL
    SELECT d.item_id, 2.0::float8 FROM user_item_data d
    JOIN items i ON i.id = d.item_id AND i.kind = 'track'
    WHERE d.user_id = skein_user_id() AND d.is_favorite
)
SELECT g.genre::text AS name, sum(l.w)::float8 AS weight
FROM liked l
JOIN music_info m ON m.item_id = l.item_id
CROSS JOIN LATERAL unnest(m.genres) AS g(genre)
GROUP BY g.genre
ORDER BY weight DESC, g.genre
LIMIT @max_rows::int;

-- name: MixLibraryGenres :many
-- Where to start with no history: the biggest genres of music the caller can see.
SELECT g.genre::text AS name, count(*)::float8 AS weight
FROM music_info m
JOIN items i ON i.id = m.item_id AND i.kind = 'track'
CROSS JOIN LATERAL unnest(m.genres) AS g(genre)
GROUP BY g.genre
ORDER BY weight DESC, g.genre
LIMIT @max_rows::int;

-- name: MixByGenre :many
-- Tracks of one genre: favorites and well-played ones lean up, unplayed ones
-- get a nudge, anything heard in the last two days is left out, and no artist
-- fills more than three places.
WITH scored AS (
    SELECT i.id, i.series_id,
           random() * (1 + CASE WHEN d.is_favorite THEN 1.0 ELSE 0 END
                         + least(coalesce(d.play_count, 0), 5) * 0.2
                         + CASE WHEN coalesce(d.play_count, 0) = 0 THEN 0.4 ELSE 0 END) AS score
    FROM items i
    JOIN music_info m ON m.item_id = i.id
    LEFT JOIN user_item_data d ON d.item_id = i.id AND d.user_id = skein_user_id()
    WHERE i.kind = 'track' AND @genre::text = ANY (m.genres)
      AND (d.last_played_at IS NULL OR d.last_played_at < now() - interval '2 days')
), ranked AS (
    SELECT id, score, row_number() OVER (PARTITION BY series_id ORDER BY score DESC) AS rn FROM scored
)
SELECT i.* FROM items i JOIN ranked r ON r.id = i.id
WHERE r.rn <= 3
ORDER BY r.score DESC
LIMIT @max_rows::int;

-- name: MixRediscover :many
-- Favorites and music played at least twice, not heard for three months.
SELECT i.* FROM items i
JOIN user_item_data d ON d.item_id = i.id AND d.user_id = skein_user_id()
WHERE i.kind = 'track' AND (d.is_favorite OR d.play_count >= 2)
  AND (d.last_played_at IS NULL OR d.last_played_at < now() - interval '90 days')
ORDER BY random()
LIMIT @max_rows::int;

-- name: MixFresh :many
-- Never-played tracks in the caller's genres, newest additions first in the
-- running, then shuffled.
WITH recent AS (
    SELECT i.id FROM items i
    JOIN music_info m ON m.item_id = i.id
    LEFT JOIN user_item_data d ON d.item_id = i.id AND d.user_id = skein_user_id()
    WHERE i.kind = 'track' AND m.genres && @genres::text[] AND coalesce(d.play_count, 0) = 0
    ORDER BY i.date_added DESC
    LIMIT 400
)
SELECT i.* FROM items i JOIN recent r ON r.id = i.id
ORDER BY random()
LIMIT @max_rows::int;

-- name: MixRadio :many
-- Music like a track, album or artist: the same artist counts most, then
-- shared genres. Never the seed itself, and no artist fills more than four places.
WITH seed AS (
    SELECT s.id, CASE WHEN s.kind = 'artist' THEN s.id ELSE s.series_id END AS artist_id
    FROM items s WHERE s.id = @seed::uuid AND s.kind IN ('track', 'album', 'artist')
), seed_genres AS (
    SELECT DISTINCT g.genre
    FROM seed
    JOIN items t ON t.kind = 'track' AND (t.id = seed.id OR t.parent_id = seed.id OR t.series_id = seed.id)
    JOIN music_info m ON m.item_id = t.id
    CROSS JOIN LATERAL unnest(m.genres) AS g(genre)
), scored AS (
    SELECT i.id, i.series_id,
           (CASE WHEN i.series_id = seed.artist_id THEN 2 ELSE 0 END
            + (SELECT count(*) FROM unnest(m.genres) x WHERE x IN (SELECT genre FROM seed_genres))) * random() AS score
    FROM seed, items i
    JOIN music_info m ON m.item_id = i.id
    WHERE i.kind = 'track' AND i.id <> seed.id AND i.parent_id IS DISTINCT FROM seed.id
      AND (i.series_id = seed.artist_id OR m.genres && ARRAY(SELECT genre FROM seed_genres))
), ranked AS (
    SELECT id, score, row_number() OVER (PARTITION BY series_id ORDER BY score DESC) AS rn FROM scored
)
SELECT i.* FROM items i JOIN ranked r ON r.id = i.id
WHERE r.rn <= 4
ORDER BY r.score DESC
LIMIT @max_rows::int;
