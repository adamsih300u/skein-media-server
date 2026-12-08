-- Facts behind the Wrapped inferences. Like the rest of Wrapped they run as
-- skein_user, so only the caller's plays of visible items come back.

-- name: WrappedFacts :many
-- One row per play. Episodes borrow genres and rating from their series.
SELECT e.kind, e.item_id, i.name, e.played_at,
       coalesce(CASE WHEN i.kind = 'track' THEN i.parent_id END, i.series_id, i.id)::uuid AS art_id,
       coalesce(r.id, i.id)::uuid AS root_id,
       coalesce(r.name, '')::text AS root_name,
       coalesce(
           substring(coalesce(m.edited ->> 'premiered', m.nfo ->> 'premiered', m.fetched ->> 'premiered') FROM '^[0-9]{4}')::int,
           i.year, CASE WHEN i.kind = 'track' THEN p.year END, 0)::int AS released,
       coalesce(mu.genres, ARRAY(SELECT jsonb_array_elements_text(
           coalesce(g.edited -> 'genres', g.nfo -> 'genres', g.fetched -> 'genres', '[]'::jsonb))))::text[] AS genres,
       coalesce(g.edited ->> 'content_rating', g.nfo ->> 'content_rating', g.fetched ->> 'content_rating', '')::text AS content_rating,
       coalesce(g.edited ->> 'rating', g.nfo ->> 'rating', g.fetched ->> 'rating', '0')::float8 AS score
FROM play_events e
JOIN items i ON i.id = e.item_id
LEFT JOIN items p ON p.id = i.parent_id
LEFT JOIN items r ON r.id = i.series_id
LEFT JOIN item_metadata m ON m.item_id = i.id
LEFT JOIN item_metadata g ON g.item_id = CASE WHEN i.kind = 'episode' THEN i.series_id ELSE i.id END
LEFT JOIN music_info mu ON mu.item_id = i.id
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz;

-- name: WrappedStars :many
-- Leading actors by how many different movies and shows the caller watched.
SELECT pe.name, count(DISTINCT c.item_id)::bigint AS titles
FROM play_events e
JOIN items i ON i.id = e.item_id AND i.kind IN ('movie', 'episode')
JOIN item_credits c ON c.item_id = CASE WHEN i.kind = 'episode' THEN i.series_id ELSE i.id END
    AND c.role = 'actor' AND c.ord < 10
JOIN people pe ON pe.id = c.person_id
WHERE e.user_id = skein_user_id() AND e.played_at >= @since::timestamptz AND e.played_at < @until::timestamptz
GROUP BY pe.id, pe.name
ORDER BY titles DESC, pe.name
LIMIT 2;
