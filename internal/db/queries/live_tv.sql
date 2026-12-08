-- Live TV (ADR 0022). All of these run as the owning role; the API checks
-- who may call them.

-- name: ListLiveFeeds :many
SELECT f.*, (SELECT count(*) FROM live_channels c WHERE c.feed_id = f.id) AS channels,
    (SELECT count(*) FROM live_programs p WHERE p.feed_id = f.id) AS programs
FROM live_feeds f ORDER BY f.kind, f.name;

-- name: GetLiveFeed :one
SELECT * FROM live_feeds WHERE id = $1;

-- name: CreateLiveFeed :one
INSERT INTO live_feeds (kind, name, url, tuners) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateLiveFeed :execrows
UPDATE live_feeds SET name = $2, url = $3, tuners = $4, refresh_at = now() WHERE id = $1;

-- name: DeleteLiveFeed :execrows
DELETE FROM live_feeds WHERE id = $1;

-- name: RefreshLiveFeeds :exec
UPDATE live_feeds SET refresh_at = now();

-- name: ClaimLiveFeed :one
-- Moves the next due feed's time ahead, so no other process takes it.
UPDATE live_feeds SET refresh_at = now() + interval '6 hours'
WHERE id = (
    SELECT id FROM live_feeds WHERE refresh_at <= now()
    ORDER BY refresh_at FOR UPDATE SKIP LOCKED LIMIT 1
)
RETURNING *;

-- name: FinishLiveFeed :exec
UPDATE live_feeds SET error = @error, tuners = @tuners,
    -- A tuner that was switched off is tried again soon.
    refresh_at = CASE WHEN @error::text = '' THEN refresh_at ELSE now() + interval '15 minutes' END,
    refreshed = CASE WHEN @error::text = '' THEN now() ELSE refreshed END
WHERE id = @id;

-- name: UpsertLiveChannel :exec
INSERT INTO live_channels (feed_id, key, number, name, grouping, logo_url, stream_url, tvg_id, video_codec, position)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (feed_id, key) DO UPDATE SET number = EXCLUDED.number, name = EXCLUDED.name,
    grouping = EXCLUDED.grouping, logo_url = EXCLUDED.logo_url, tvg_id = EXCLUDED.tvg_id, position = EXCLUDED.position,
    -- A probed codec is kept while the address is the same.
    video_codec = CASE WHEN EXCLUDED.video_codec <> '' THEN EXCLUDED.video_codec
        WHEN live_channels.stream_url = EXCLUDED.stream_url THEN live_channels.video_codec ELSE '' END,
    stream_url = EXCLUDED.stream_url;

-- name: PruneLiveChannels :exec
DELETE FROM live_channels WHERE feed_id = @feed_id AND NOT (key = ANY (@keep::text[]));

-- name: ListLiveChannels :many
-- The logo is the channel's own, else the guide's.
SELECT c.*, f.name AS feed_name, coalesce(nullif(c.logo_url, ''), g.icon, '')::text AS logo
FROM live_channels c JOIN live_feeds f ON f.id = c.feed_id
LEFT JOIN live_guide_channels g ON g.feed_id = c.guide_feed AND g.key = c.guide_key
ORDER BY f.name, c.position;

-- name: GetLiveChannel :one
SELECT c.*, f.tuners, coalesce(nullif(c.logo_url, ''), g.icon, '')::text AS logo
FROM live_channels c JOIN live_feeds f ON f.id = c.feed_id
LEFT JOIN live_guide_channels g ON g.feed_id = c.guide_feed AND g.key = c.guide_key
WHERE c.id = $1;

-- name: SetLiveChannelHidden :execrows
UPDATE live_channels SET hidden = $2 WHERE id = $1;

-- name: SetLiveChannelCodec :exec
UPDATE live_channels SET video_codec = $2 WHERE id = $1;

-- name: SetLiveChannelGuide :execrows
UPDATE live_channels SET guide_feed = sqlc.narg('guide_feed'), guide_key = @guide_key, guide_fixed = @guide_fixed
WHERE id = @id;

-- name: ListLiveGuideChannels :many
SELECT * FROM live_guide_channels ORDER BY feed_id, key;

-- name: ClearLiveGuide :exec
DELETE FROM live_guide_channels WHERE feed_id = $1;

-- name: ClearLivePrograms :exec
DELETE FROM live_programs WHERE feed_id = $1;

-- name: AddLiveGuideChannel :exec
INSERT INTO live_guide_channels (feed_id, key, names, icon) VALUES ($1, $2, $3, $4)
ON CONFLICT (feed_id, key) DO NOTHING;

-- name: AddLivePrograms :copyfrom
INSERT INTO live_programs (feed_id, channel_key, starts, stops, title, subtitle, description, episode, rating, categories)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: LiveProgramsBetween :many
-- What airs on the shown channels in a stretch of time.
SELECT c.id AS channel_id, p.starts, p.stops, p.title, p.subtitle, p.description, p.episode, p.rating, p.categories
FROM live_channels c JOIN live_programs p ON p.feed_id = c.guide_feed AND p.channel_key = c.guide_key
WHERE NOT c.hidden AND p.stops > @since::timestamptz AND p.starts < @until::timestamptz
ORDER BY c.id, p.starts;

-- name: LiveProgramEnd :one
SELECT p.stops FROM live_channels c
JOIN live_programs p ON p.feed_id = c.guide_feed AND p.channel_key = c.guide_key
WHERE c.id = $1 AND p.starts <= now() AND p.stops > now()
ORDER BY p.stops LIMIT 1;

-- name: LiveTvEnabled :one
SELECT live_tv_enabled OR all_libraries OR is_admin FROM users WHERE id = $1 AND NOT disabled;
