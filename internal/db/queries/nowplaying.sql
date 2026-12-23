-- Now Playing (ADR 0014). Run as the owning role.

-- name: SaveDelivery :exec
INSERT INTO playback_deliveries (user_id, device, media_id, mode, video, audio, reasons, encoder, node)
VALUES (@user_id, @device, @media_id, @mode, @video, @audio, @reasons, @encoder, @node)
ON CONFLICT (user_id, device, media_id) DO UPDATE SET
    mode = EXCLUDED.mode, video = EXCLUDED.video, audio = EXCLUDED.audio,
    reasons = EXCLUDED.reasons, encoder = EXCLUDED.encoder, node = EXCLUDED.node, planned_at = clock_timestamp();

-- name: PruneDeliveries :exec
DELETE FROM playback_deliveries WHERE user_id = @user_id AND planned_at < clock_timestamp() - interval '2 days';

-- name: SaveNowPlaying :exec
-- A report inferred from a stream never replaces a live one from the player.
INSERT INTO now_playing AS n (user_id, device, media_id, media_kind, device_name, client, away,
    position_ms, duration_ms, paused, inferred, expires_at)
VALUES (@user_id, @device, @media_id, @media_kind, @device_name, @client, @away,
    @position_ms, @duration_ms, @paused, @inferred,
    clock_timestamp() + make_interval(secs => @ttl_seconds::double precision))
ON CONFLICT (user_id, device) DO UPDATE SET
    media_id = EXCLUDED.media_id, media_kind = EXCLUDED.media_kind,
    device_name = EXCLUDED.device_name, client = EXCLUDED.client, away = EXCLUDED.away,
    position_ms = EXCLUDED.position_ms, duration_ms = EXCLUDED.duration_ms,
    paused = EXCLUDED.paused, inferred = EXCLUDED.inferred, expires_at = EXCLUDED.expires_at,
    started_at = CASE WHEN n.media_id = EXCLUDED.media_id AND n.expires_at > clock_timestamp()
        THEN n.started_at ELSE clock_timestamp() END
WHERE NOT EXCLUDED.inferred OR n.inferred OR n.expires_at <= clock_timestamp();

-- name: StopNowPlaying :exec
-- Only the named media, so a late stop can't clear what started after it.
DELETE FROM now_playing WHERE user_id = @user_id AND device = @device AND media_id = @media_id;

-- name: ListNowPlaying :many
SELECT u.name AS user_name, n.media_id, n.media_kind, n.device_name, n.client, n.away,
    n.position_ms, n.duration_ms, n.paused, n.started_at,
    d.mode, d.video, d.audio, d.reasons, d.encoder, d.node,
    coalesce(i.kind, '')::text AS item_kind, i.name AS item_name, i.year, i.index_number, i.parent_index_number,
    i.duration_ms AS item_duration_ms, i.series_id, i.parent_id,
    p.name AS parent_name, g.name AS grand_name, s.name AS series_name,
    x.name AS extra_name, x.parent_id AS extra_parent_id, xp.name AS extra_parent_name,
    e.title AS episode_title, f.title AS feed_title,
    r.name AS station_name
FROM now_playing n
JOIN users u ON u.id = n.user_id
LEFT JOIN playback_deliveries d ON d.user_id = n.user_id AND d.device = n.device AND d.media_id = n.media_id
LEFT JOIN items i ON n.media_kind = 'item' AND i.id = n.media_id
LEFT JOIN items p ON p.id = i.parent_id
LEFT JOIN items g ON g.id = p.parent_id
LEFT JOIN items s ON s.id = i.series_id
LEFT JOIN extras x ON n.media_kind = 'item' AND x.id = n.media_id
LEFT JOIN items xp ON xp.id = x.parent_id
LEFT JOIN podcast_episodes e ON n.media_kind = 'episode' AND e.id = n.media_id
LEFT JOIN podcast_feeds f ON f.id = e.feed_id
LEFT JOIN radio_stations r ON n.media_kind = 'station' AND r.id = n.media_id
WHERE n.expires_at > clock_timestamp()
ORDER BY n.started_at, u.name;

-- name: PlayingTitles :many
-- The library titles being played by one user, or by everyone, for sync tools
-- that must not write over a live position.
SELECT n.user_id, u.name AS user_name, n.media_id, i.name, i.kind, n.device, n.device_name, n.client,
    n.position_ms, n.paused
FROM now_playing n JOIN items i ON i.id = n.media_id JOIN users u ON u.id = n.user_id
WHERE (@everyone::boolean OR n.user_id = @user_id) AND n.media_kind = 'item' AND n.expires_at > clock_timestamp();

-- name: VideoPlaying :one
-- Whether anyone is watching a movie or an episode right now.
SELECT EXISTS (
    SELECT 1 FROM now_playing n JOIN items i ON i.id = n.media_id
    WHERE n.media_kind = 'item' AND i.kind IN ('movie', 'episode')
      AND NOT n.paused AND n.expires_at > clock_timestamp());
