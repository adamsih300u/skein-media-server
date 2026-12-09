-- Watch history as an admin sees it (ADR 0031). Run as the owning role.

-- name: ListWatchHistory :many
-- Finished plays, and titles stopped partway, newest first.
WITH h AS (
    SELECT e.item_id, e.played_at AS at, 0::bigint AS position_ms, true AS finished
    FROM play_events e WHERE e.user_id = @user_id
    UNION ALL
    SELECT d.item_id, d.last_played_at, d.position_ms, false
    FROM user_item_data d
    WHERE d.user_id = @user_id AND d.position_ms > 0 AND d.last_played_at IS NOT NULL
)
SELECT h.item_id, h.at::timestamptz AS at, h.position_ms::bigint AS position_ms, h.finished::boolean AS finished,
    i.kind, i.name, i.year, i.index_number, i.parent_index_number, i.duration_ms, i.series_id, i.parent_id,
    p.name AS parent_name, g.name AS grand_name, s.name AS series_name
FROM h
JOIN items i ON i.id = h.item_id
JOIN libraries l ON l.id = i.library_id
LEFT JOIN items p ON p.id = i.parent_id
LEFT JOIN items g ON g.id = p.parent_id
LEFT JOIN items s ON s.id = i.series_id
WHERE i.kind = ANY (@kinds::text[]) AND (l.kind = 'videos') = @from_videos::boolean
ORDER BY h.at DESC, h.item_id
LIMIT @page_size::int OFFSET @skip::int;
