-- Continue watching (ADR 0048). Runs as skein_user inside db.Read or db.Write.

-- name: ContinueItems :many
-- Unfinished movies and episodes plus the next episode of each followed show,
-- most recent activity first. A show appears once, as its unfinished episode
-- when it has one. days = 0 looks back without limit. A dismissed subject stays
-- out until the caller watches it after the dismissal.
WITH resumed AS (
    SELECT DISTINCT ON (coalesce(i.series_id, i.id))
           i.id, coalesce(i.series_id, i.id) AS subject, d.last_played_at AS at
    FROM items i
    JOIN user_item_data d ON d.item_id = i.id AND d.user_id = skein_user_id()
    WHERE i.kind IN ('movie', 'episode') AND d.position_ms > 0
    ORDER BY coalesce(i.series_id, i.id), d.last_played_at DESC NULLS LAST
), watched AS (
    SELECT e.series_id, e.parent_index_number AS season, e.index_number AS number, e.air_date AS aired,
           max(d.last_played_at) OVER (PARTITION BY e.series_id) AS last_at,
           row_number() OVER (PARTITION BY e.series_id
               ORDER BY coalesce(e.parent_index_number, 0) DESC, coalesce(e.index_number, 0) DESC, coalesce(e.air_date, DATE '1900-01-01') DESC) AS rn
    FROM items e
    JOIN user_item_data d ON d.item_id = e.id AND d.user_id = skein_user_id()
    WHERE e.kind = 'episode' AND d.played AND e.series_id IS NOT NULL
), upnext AS (
    SELECT nx.id, w.series_id AS subject, w.last_at AS at
    FROM watched w
    JOIN LATERAL (
        SELECT n.id FROM items n
        LEFT JOIN user_item_data nd ON nd.item_id = n.id AND nd.user_id = skein_user_id()
        WHERE n.series_id = w.series_id AND n.kind = 'episode' AND NOT coalesce(nd.played, false)
          AND (coalesce(n.parent_index_number, 0), coalesce(n.index_number, 0), coalesce(n.air_date, DATE '1900-01-01'))
            > (coalesce(w.season, 0), coalesce(w.number, 0), coalesce(w.aired, DATE '1900-01-01'))
        ORDER BY coalesce(n.parent_index_number, 0), coalesce(n.index_number, 0), coalesce(n.air_date, DATE '1900-01-01')
        LIMIT 1
    ) nx ON true
    WHERE w.rn = 1
      AND NOT EXISTS (SELECT 1 FROM resumed r WHERE r.subject = w.series_id)
), merged AS (
    SELECT id, subject, at FROM resumed
    UNION ALL
    SELECT id, subject, at FROM upnext
)
SELECT i.* FROM merged m
JOIN items i ON i.id = m.id
WHERE (@days::int = 0 OR m.at >= now() - make_interval(days => @days::int))
  AND NOT EXISTS (
      SELECT 1 FROM continue_dismissals x
      WHERE x.user_id = skein_user_id() AND x.subject_id = m.subject
        AND x.dismissed_at >= coalesce(m.at, '-infinity'::timestamptz))
ORDER BY m.at DESC NULLS LAST, i.id
LIMIT @max_rows::int;

-- name: DismissContinue :execrows
-- Sets a visible movie, or the show an episode belongs to, aside.
INSERT INTO continue_dismissals (user_id, subject_id)
SELECT skein_user_id(), coalesce(i.series_id, i.id) FROM items i
WHERE i.id = @item_id::uuid AND i.kind IN ('movie', 'episode')
ON CONFLICT (user_id, subject_id) DO UPDATE SET dismissed_at = now();
