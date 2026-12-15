-- Per-user item data. Every query here runs as skein_user inside db.Read or
-- db.Write, so RLS limits it to the caller's rows and visible items. The
-- explicit user_id filters say the same thing in the SQL itself.

-- name: UserDataForItems :many
SELECT * FROM user_item_data
WHERE user_id = skein_user_id() AND item_id = ANY(@ids::uuid[]);

-- name: SetPlayed :execrows
-- Marks a movie, episode or track, or everything under a series, season,
-- artist or album.
-- Items come from a SELECT on items, so hidden items are never touched.
INSERT INTO user_item_data (user_id, item_id, played, play_count, last_played_at)
SELECT skein_user_id(), e.id, @played::boolean,
       CASE WHEN @played::boolean THEN 1 ELSE 0 END,
       CASE WHEN @played::boolean THEN coalesce(sqlc.narg('played_at')::timestamptz, now()) END
FROM items e
WHERE e.kind IN ('movie', 'episode', 'track')
  AND (e.id = @root::uuid OR e.series_id = @root::uuid OR e.parent_id = @root::uuid)
ON CONFLICT (user_id, item_id) DO UPDATE SET
    played = EXCLUDED.played,
    play_count = CASE
        WHEN NOT EXCLUDED.played THEN 0
        WHEN user_item_data.played THEN user_item_data.play_count
        ELSE user_item_data.play_count + 1 END,
    last_played_at = EXCLUDED.last_played_at,
    position_ms = 0,
    updated_at = now();

-- name: SetUserState :execrows
-- Writes the parts given, for sync tools that bring their own dates. A play
-- is counted once, when the title goes from unwatched to watched.
INSERT INTO user_item_data (user_id, item_id, played, play_count, position_ms, last_played_at, is_favorite)
SELECT skein_user_id(), i.id,
       coalesce(sqlc.narg('played')::boolean, false),
       CASE WHEN sqlc.narg('played')::boolean THEN 1 ELSE 0 END,
       coalesce(sqlc.narg('position_ms')::bigint, 0),
       coalesce(sqlc.narg('played_at')::timestamptz, CASE WHEN sqlc.narg('played')::boolean THEN now() END),
       coalesce(sqlc.narg('favorite')::boolean, false)
FROM items i WHERE i.id = @item_id::uuid
ON CONFLICT (user_id, item_id) DO UPDATE SET
    played = coalesce(sqlc.narg('played')::boolean, user_item_data.played),
    play_count = CASE
        WHEN NOT sqlc.narg('played')::boolean THEN 0
        WHEN sqlc.narg('played')::boolean AND NOT user_item_data.played THEN user_item_data.play_count + 1
        ELSE user_item_data.play_count END,
    position_ms = coalesce(sqlc.narg('position_ms')::bigint, user_item_data.position_ms),
    last_played_at = coalesce(sqlc.narg('played_at')::timestamptz,
        CASE WHEN sqlc.narg('played')::boolean AND NOT user_item_data.played THEN now()
             ELSE user_item_data.last_played_at END),
    is_favorite = coalesce(sqlc.narg('favorite')::boolean, user_item_data.is_favorite),
    updated_at = now();

-- name: SetFavorite :execrows
INSERT INTO user_item_data (user_id, item_id, is_favorite)
SELECT skein_user_id(), i.id, @favorite::boolean FROM items i WHERE i.id = @item_id::uuid
ON CONFLICT (user_id, item_id) DO UPDATE SET
    is_favorite = EXCLUDED.is_favorite, updated_at = now();

-- name: EpisodeCounts :many
-- Watched roll-up for series and seasons: total and unplayed episodes.
SELECT r.id AS folder_id,
       count(e.id)::bigint AS total,
       count(e.id) FILTER (WHERE NOT coalesce(d.played, false))::bigint AS unplayed
FROM items r
JOIN items e ON e.kind = 'episode' AND (e.series_id = r.id OR e.parent_id = r.id)
LEFT JOIN user_item_data d ON d.item_id = e.id AND d.user_id = skein_user_id()
WHERE r.id = ANY(@ids::uuid[])
GROUP BY r.id;

-- name: SaveProgress :exec
-- Stores where the caller stopped. A watched title also bumps play_count,
-- once: re-reporting a played title leaves the count alone.
INSERT INTO user_item_data (user_id, item_id, position_ms, last_played_at, played, play_count)
VALUES (skein_user_id(), @item_id::uuid, @position_ms::bigint, now(), @watched::boolean,
        CASE WHEN @watched::boolean THEN 1 ELSE 0 END)
ON CONFLICT (user_id, item_id) DO UPDATE SET
    position_ms = EXCLUDED.position_ms,
    last_played_at = now(),
    played = user_item_data.played OR EXCLUDED.played,
    play_count = CASE WHEN EXCLUDED.played AND NOT user_item_data.played
                      THEN user_item_data.play_count + 1 ELSE user_item_data.play_count END,
    updated_at = now();

-- name: NextUpItems :many
-- For each series the caller has watched, the first unwatched episode after
-- the furthest one they have watched, most recently watched series first.
WITH watched AS (
    SELECT e.series_id, e.parent_index_number AS season, e.index_number AS number, e.air_date AS aired,
           max(d.last_played_at) OVER (PARTITION BY e.series_id) AS last_at,
           row_number() OVER (PARTITION BY e.series_id
               ORDER BY coalesce(e.parent_index_number, 0) DESC, coalesce(e.index_number, 0) DESC, coalesce(e.air_date, DATE '1900-01-01') DESC) AS rn
    FROM items e
    JOIN user_item_data d ON d.item_id = e.id AND d.user_id = skein_user_id()
    WHERE e.kind = 'episode' AND d.played AND e.series_id IS NOT NULL
      AND (sqlc.narg('series_id')::uuid IS NULL OR e.series_id = sqlc.narg('series_id')::uuid)
)
SELECT i.* FROM watched w
JOIN LATERAL (
    SELECT n.id FROM items n
    LEFT JOIN user_item_data nd ON nd.item_id = n.id AND nd.user_id = skein_user_id()
    WHERE n.series_id = w.series_id AND n.kind = 'episode' AND NOT coalesce(nd.played, false)
      AND (coalesce(n.parent_index_number, 0), coalesce(n.index_number, 0), coalesce(n.air_date, DATE '1900-01-01'))
        > (coalesce(w.season, 0), coalesce(w.number, 0), coalesce(w.aired, DATE '1900-01-01'))
    ORDER BY coalesce(n.parent_index_number, 0), coalesce(n.index_number, 0), coalesce(n.air_date, DATE '1900-01-01')
    LIMIT 1
) nx ON true
JOIN items i ON i.id = nx.id
WHERE w.rn = 1
ORDER BY w.last_at DESC NULLS LAST, i.id
LIMIT @max_rows::int;

-- name: FollowingEpisode :many
-- The episode after this one in the same show. A special is followed only by
-- another special, so the last special does not start the first season.
SELECT n.* FROM items c
JOIN items n ON n.series_id = c.series_id AND n.kind = 'episode'
WHERE c.id = @item_id AND c.kind = 'episode'
  AND (coalesce(c.parent_index_number, 0) > 0 OR coalesce(n.parent_index_number, 0) = 0)
  AND (coalesce(n.parent_index_number, 0), coalesce(n.index_number, 0), coalesce(n.air_date, DATE '1900-01-01'), n.sort_name, n.id)
    > (coalesce(c.parent_index_number, 0), coalesce(c.index_number, 0), coalesce(c.air_date, DATE '1900-01-01'), c.sort_name, c.id)
ORDER BY coalesce(n.parent_index_number, 0), coalesce(n.index_number, 0), coalesce(n.air_date, DATE '1900-01-01'), n.sort_name, n.id
LIMIT 1;

-- name: ResumeItems :many
-- The caller's unfinished titles, most recently watched first.
SELECT i.* FROM items i
JOIN user_item_data d ON d.item_id = i.id AND d.user_id = skein_user_id()
WHERE d.position_ms > 0
ORDER BY d.last_played_at DESC NULLS LAST, i.id
LIMIT @max_rows::int;

-- name: ScrobbleTrack :execrows
-- One play of a track: count and time only. Music has no resume point.
INSERT INTO user_item_data (user_id, item_id, played, play_count, last_played_at)
SELECT skein_user_id(), i.id, true, 1, now() FROM items i WHERE i.id = @item_id::uuid AND i.kind = 'track'
ON CONFLICT (user_id, item_id) DO UPDATE SET
    played = true, play_count = user_item_data.play_count + 1, last_played_at = now(), updated_at = now();

-- name: SetRating :execrows
-- Rates a visible item for the caller; 0 clears the rating.
INSERT INTO user_item_data (user_id, item_id, rating)
SELECT skein_user_id(), i.id, @rating::smallint FROM items i WHERE i.id = @item_id::uuid
ON CONFLICT (user_id, item_id) DO UPDATE SET
    rating = EXCLUDED.rating, updated_at = now();
