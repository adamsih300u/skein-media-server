-- name: UpsertMusicFolder :one
-- Artists and albums. Keeps the id and date_added on rescans. The year only
-- ever moves earlier, so a rescan that sees a partial track list cannot
-- push an album's year forward.
INSERT INTO items (id, library_id, parent_id, series_id, kind, key, path, name, sort_name, year)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (library_id, key) DO UPDATE SET
    parent_id = EXCLUDED.parent_id, series_id = EXCLUDED.series_id, path = EXCLUDED.path,
    name = EXCLUDED.name, sort_name = EXCLUDED.sort_name,
    year = LEAST(items.year, EXCLUDED.year)
RETURNING id;

-- name: UpsertTrackInfo :batchexec
-- A track's tags replace what was stored.
INSERT INTO music_info (item_id, library_id, artist, album_artist, album, genres, compilation,
                        disc_total, track_total, mbid, mbid_album, mbid_artist,
                        rg_track_gain, rg_track_peak, rg_album_gain, rg_album_peak)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
ON CONFLICT (item_id) DO UPDATE SET
    artist = EXCLUDED.artist, album_artist = EXCLUDED.album_artist, album = EXCLUDED.album,
    genres = EXCLUDED.genres, compilation = EXCLUDED.compilation,
    disc_total = EXCLUDED.disc_total, track_total = EXCLUDED.track_total,
    mbid = EXCLUDED.mbid, mbid_album = EXCLUDED.mbid_album, mbid_artist = EXCLUDED.mbid_artist,
    rg_track_gain = EXCLUDED.rg_track_gain, rg_track_peak = EXCLUDED.rg_track_peak,
    rg_album_gain = EXCLUDED.rg_album_gain, rg_album_peak = EXCLUDED.rg_album_peak;

-- name: UpsertGroupInfo :exec
-- An artist's or album's info is merged: what a rescan did not see stays.
INSERT INTO music_info (item_id, library_id, artist, album_artist, album, genres, compilation,
                        mbid_album, mbid_artist, rg_album_gain, rg_album_peak)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (item_id) DO UPDATE SET
    artist = EXCLUDED.artist, album_artist = EXCLUDED.album_artist, album = EXCLUDED.album,
    genres = (SELECT coalesce(array_agg(DISTINCT g), '{}') FROM unnest(music_info.genres || EXCLUDED.genres) AS g),
    compilation = music_info.compilation OR EXCLUDED.compilation,
    mbid_album = coalesce(nullif(EXCLUDED.mbid_album, ''), music_info.mbid_album),
    mbid_artist = coalesce(nullif(EXCLUDED.mbid_artist, ''), music_info.mbid_artist),
    rg_album_gain = coalesce(EXCLUDED.rg_album_gain, music_info.rg_album_gain),
    rg_album_peak = coalesce(EXCLUDED.rg_album_peak, music_info.rg_album_peak);

-- name: SetAdminTags :exec
INSERT INTO item_admin_tags (item_id, library_id, tags)
SELECT id, library_id, @tags::text[] FROM items WHERE id = @item_id
ON CONFLICT (item_id) DO UPDATE SET tags = EXCLUDED.tags;

-- name: ClearAdminTags :exec
DELETE FROM item_admin_tags WHERE item_id = $1;

-- name: GetAdminTags :one
SELECT tags FROM item_admin_tags WHERE item_id = $1;

-- name: FileOwners :many
-- Which album (or book) and artist (or author) each audio file belongs to,
-- for sidecar matching. kind is 'track' or 'part'.
SELECT key, parent_id, series_id FROM items WHERE library_id = $1 AND kind = $2;

-- name: MusicInfoForItems :many
-- Runs as the user's role: a hidden item has no visible info row.
SELECT * FROM music_info WHERE item_id = ANY (@ids::uuid[]);

-- name: AlbumsWithoutCover :many
SELECT i.id FROM items i
WHERE i.id = ANY (@ids::uuid[])
  AND NOT EXISTS (SELECT 1 FROM item_images ii WHERE ii.item_id = i.id AND ii.kind = 'primary' AND ii.idx = 0);

-- name: InsertEmbeddedCover :exec
-- Cover art pulled from a track's tags. It is stored in the central store,
-- never replaces anything, and a folder image found later takes its place.
INSERT INTO item_images (item_id, kind, idx, source, location, path)
VALUES ($1, 'primary', 0, 'local', 'central', $2)
ON CONFLICT (item_id, kind, idx) DO NOTHING;

-- name: PlayedAlbums :many
-- The caller's albums by listening: the most recently played first, or the
-- most played. Runs as the user's role, so hidden albums never appear.
SELECT i.parent_id::uuid AS album_id
FROM user_item_data d
JOIN items i ON i.id = d.item_id
WHERE i.kind = 'track' AND i.parent_id IS NOT NULL
  AND d.user_id = skein_user_id() AND d.last_played_at IS NOT NULL
GROUP BY i.parent_id
ORDER BY CASE WHEN @by_count::boolean THEN sum(d.play_count) END DESC NULLS LAST,
         max(d.last_played_at) DESC
LIMIT @page_size::int OFFSET @page_offset::int;
