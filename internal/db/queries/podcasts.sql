-- Feed upkeep runs as the owner role (the worker); user queries run as the
-- caller under the policies of migration 0014.

-- name: UpsertPodcastFeedURL :one
INSERT INTO podcast_feeds (url) VALUES ($1)
ON CONFLICT (url) DO UPDATE SET url = EXCLUDED.url
RETURNING *;

-- name: DeleteFeedIfUnfollowed :exec
DELETE FROM podcast_feeds f WHERE f.id = $1
  AND NOT EXISTS (SELECT 1 FROM podcast_subscriptions s WHERE s.feed_id = f.id);

-- name: GetPodcastFeedByID :one
SELECT * FROM podcast_feeds WHERE id = $1;

-- name: ClaimDueFeeds :many
-- Claims by pushing the next fetch ahead, so two workers never take a feed
-- together and a crashed worker's feed comes back soon. Only followed feeds.
UPDATE podcast_feeds f SET next_fetch_at = now() + interval '15 minutes'
WHERE f.id IN (
    SELECT d.id FROM podcast_feeds d
    WHERE d.next_fetch_at <= now() AND EXISTS (SELECT 1 FROM podcast_subscriptions s WHERE s.feed_id = d.id)
    ORDER BY d.next_fetch_at LIMIT $1 FOR UPDATE SKIP LOCKED)
RETURNING f.*;

-- name: SaveFeedFetched :exec
UPDATE podcast_feeds SET title = @title::text, author = @author::text, description = @description::text,
    image_url = @image_url::text, etag = @etag::text, last_modified = @last_modified::text,
    fetched_at = now(), error = '', next_fetch_at = now() + make_interval(mins => @next_in_minutes::int)
WHERE id = @id::uuid;

-- name: SaveFeedNotModified :exec
UPDATE podcast_feeds SET fetched_at = now(), error = '',
    next_fetch_at = now() + make_interval(mins => @next_in_minutes::int)
WHERE id = @id::uuid;

-- name: SaveFeedError :exec
UPDATE podcast_feeds SET error = @error::text,
    next_fetch_at = now() + make_interval(mins => @retry_in_minutes::int)
WHERE id = @id::uuid;

-- name: UpsertPodcastEpisode :exec
-- A refetched item updates its text but keeps its downloaded file and date.
INSERT INTO podcast_episodes (feed_id, guid, title, description, published_at, duration_ms, enclosure_url, mime, size_bytes)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (feed_id, guid) DO UPDATE SET
    title = EXCLUDED.title, description = EXCLUDED.description, duration_ms = EXCLUDED.duration_ms,
    mime = EXCLUDED.mime, size_bytes = EXCLUDED.size_bytes,
    enclosure_url = EXCLUDED.enclosure_url,
    file_path = CASE WHEN podcast_episodes.enclosure_url = EXCLUDED.enclosure_url THEN podcast_episodes.file_path ELSE '' END,
    download_error = CASE WHEN podcast_episodes.enclosure_url = EXCLUDED.enclosure_url THEN podcast_episodes.download_error ELSE '' END;

-- name: EpisodesToDownload :many
-- The newest keep_latest episodes of each followed feed (the largest any
-- follower asked for) that have no file yet and haven't failed.
WITH keep AS (SELECT feed_id, max(keep_latest)::int AS n FROM podcast_subscriptions GROUP BY feed_id),
ranked AS (
    SELECT e.id, e.feed_id, e.enclosure_url, e.mime, e.file_path, e.download_error,
           row_number() OVER (PARTITION BY e.feed_id ORDER BY e.published_at DESC, e.id) AS rn
    FROM podcast_episodes e JOIN keep k ON k.feed_id = e.feed_id)
SELECT r.id, r.feed_id, r.enclosure_url, r.mime FROM ranked r JOIN keep k ON k.feed_id = r.feed_id
WHERE r.rn <= k.n AND r.file_path = '' AND r.download_error = ''
ORDER BY r.rn LIMIT $1;

-- name: EpisodesToExpire :many
-- Downloaded episodes no follower still wants: beyond every follower's
-- keep_latest, or in a feed nobody follows. An episode someone listened to in
-- the past week stays, so an old one fetched to play isn't removed mid-listen.
WITH keep AS (SELECT feed_id, max(keep_latest)::int AS n FROM podcast_subscriptions GROUP BY feed_id),
ranked AS (
    SELECT e.id, e.file_path, e.feed_id,
           row_number() OVER (PARTITION BY e.feed_id ORDER BY e.published_at DESC, e.id) AS rn
    FROM podcast_episodes e)
SELECT r.id, r.file_path FROM ranked r LEFT JOIN keep k ON k.feed_id = r.feed_id
WHERE r.file_path <> '' AND (k.n IS NULL OR r.rn > k.n)
  AND NOT EXISTS (SELECT 1 FROM podcast_progress p WHERE p.episode_id = r.id AND p.updated_at > now() - interval '7 days')
LIMIT $1;

-- name: SetEpisodeFile :exec
UPDATE podcast_episodes SET file_path = @file_path::text, download_error = '' WHERE id = @id::uuid;

-- name: SetEpisodeDownloadError :exec
UPDATE podcast_episodes SET download_error = @error::text WHERE id = @id::uuid;

-- name: PodcastsEnabled :one
SELECT skein_podcasts_enabled();

-- name: SubscribePodcast :exec
INSERT INTO podcast_subscriptions (user_id, feed_id, keep_latest)
VALUES (skein_user_id(), @feed_id::uuid, @keep_latest::int)
ON CONFLICT (user_id, feed_id) DO UPDATE SET keep_latest = EXCLUDED.keep_latest;

-- name: SetPodcastKeep :execrows
UPDATE podcast_subscriptions SET keep_latest = @keep_latest::int
WHERE feed_id = @feed_id::uuid AND user_id = skein_user_id();

-- name: UnsubscribePodcast :execrows
DELETE FROM podcast_subscriptions WHERE feed_id = $1 AND user_id = skein_user_id();

-- name: ListMyPodcasts :many
SELECT f.id, f.url, f.title, f.author, f.description, f.image_url, f.error, f.fetched_at, s.keep_latest,
       (SELECT count(*) FROM podcast_episodes e WHERE e.feed_id = f.id AND NOT EXISTS (
            SELECT 1 FROM podcast_progress p WHERE p.episode_id = e.id AND p.user_id = skein_user_id() AND p.played))::bigint AS unplayed
FROM podcast_feeds f JOIN podcast_subscriptions s ON s.feed_id = f.id AND s.user_id = skein_user_id()
ORDER BY lower(f.title), f.url;

-- name: GetMyPodcast :one
SELECT f.id, f.url, f.title, f.author, f.description, f.image_url, f.error, f.fetched_at, s.keep_latest,
       (SELECT count(*) FROM podcast_episodes e WHERE e.feed_id = f.id AND NOT EXISTS (
            SELECT 1 FROM podcast_progress p WHERE p.episode_id = e.id AND p.user_id = skein_user_id() AND p.played))::bigint AS unplayed
FROM podcast_feeds f JOIN podcast_subscriptions s ON s.feed_id = f.id AND s.user_id = skein_user_id()
WHERE f.id = $1;

-- name: ListPodcastEpisodes :many
SELECT e.id, e.feed_id, e.title, e.description, e.published_at, e.duration_ms, e.mime, e.size_bytes,
       (e.file_path <> '') AS downloaded,
       coalesce(p.position_ms, 0)::bigint AS position_ms, coalesce(p.played, false) AS played
FROM podcast_episodes e LEFT JOIN podcast_progress p ON p.episode_id = e.id AND p.user_id = skein_user_id()
WHERE e.feed_id = @feed_id::uuid
ORDER BY e.published_at DESC, e.id
LIMIT @page_size::int OFFSET @page_offset::int;

-- name: GetPodcastEpisode :one
SELECT e.id, e.feed_id, e.title, e.description, e.published_at, e.duration_ms, e.mime, e.size_bytes,
       e.enclosure_url, e.file_path,
       coalesce(p.position_ms, 0)::bigint AS position_ms, coalesce(p.played, false) AS played
FROM podcast_episodes e LEFT JOIN podcast_progress p ON p.episode_id = e.id AND p.user_id = skein_user_id()
WHERE e.id = $1;

-- name: UpsertPodcastProgress :exec
INSERT INTO podcast_progress (user_id, episode_id, position_ms, played)
VALUES (skein_user_id(), @episode_id::uuid, @position_ms::bigint, @played::boolean)
ON CONFLICT (user_id, episode_id) DO UPDATE SET
    position_ms = EXCLUDED.position_ms, played = EXCLUDED.played, updated_at = now();
