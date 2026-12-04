-- Per-user item data. Every query here runs as skein_user inside db.Read or
-- db.Write, so RLS limits it to the caller's rows and visible items. The
-- explicit user_id filters say the same thing in the SQL itself.

-- name: UserDataForItems :many
SELECT * FROM user_item_data
WHERE user_id = skein_user_id() AND item_id = ANY(@ids::uuid[]);

-- name: SetPlayed :execrows
-- Marks a movie or episode, or every episode under a series or season.
-- Items come from a SELECT on items, so hidden items are never touched.
INSERT INTO user_item_data (user_id, item_id, played, play_count, last_played_at)
SELECT skein_user_id(), e.id, @played::boolean,
       CASE WHEN @played::boolean THEN 1 ELSE 0 END,
       CASE WHEN @played::boolean THEN now() END
FROM items e
WHERE e.kind IN ('movie', 'episode')
  AND (e.id = @root::uuid OR e.series_id = @root::uuid OR e.parent_id = @root::uuid)
ON CONFLICT (user_id, item_id) DO UPDATE SET
    played = EXCLUDED.played,
    play_count = CASE
        WHEN NOT EXCLUDED.played THEN 0
        WHEN user_item_data.played THEN user_item_data.play_count
        ELSE user_item_data.play_count + 1 END,
    last_played_at = CASE WHEN EXCLUDED.played THEN now() END,
    position_ms = 0,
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

-- name: ResumeItems :many
-- The caller's unfinished titles, most recently watched first.
SELECT i.* FROM items i
JOIN user_item_data d ON d.item_id = i.id AND d.user_id = skein_user_id()
WHERE d.position_ms > 0
ORDER BY d.last_played_at DESC NULLS LAST, i.id
LIMIT @max_rows::int;
