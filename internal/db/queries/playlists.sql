-- Playlists. Every query runs as the caller under row-level security: a
-- playlist is visible to its owner, to users it is shared with and, when
-- shared with all, to everyone; its entries only where the item is visible.

-- name: CreatePlaylist :one
INSERT INTO playlists (owner_id, name, description)
VALUES (skein_user_id(), @name, @description)
RETURNING *;

-- name: ListPlaylists :many
-- Counts and durations cover the tracks this caller can see.
SELECT p.id, p.owner_id, p.name, p.description, p.share, p.created_at, p.updated_at,
       (p.owner_id = skein_user_id()) AS mine,
       playlist_can_edit(p.id) AS can_edit,
       coalesce(playlist_owner_name(p.id), '')::text AS owner_name,
       (SELECT count(*) FROM playlist_entries e WHERE e.playlist_id = p.id)::bigint AS track_count,
       (SELECT coalesce(sum(i.duration_ms), 0) FROM playlist_entries e
          JOIN items i ON i.id = e.item_id WHERE e.playlist_id = p.id)::bigint AS duration_ms
FROM playlists p
ORDER BY lower(p.name), p.id;

-- name: GetPlaylist :one
SELECT p.id, p.owner_id, p.name, p.description, p.share, p.created_at, p.updated_at,
       (p.owner_id = skein_user_id()) AS mine,
       playlist_can_edit(p.id) AS can_edit,
       coalesce(playlist_owner_name(p.id), '')::text AS owner_name,
       (SELECT count(*) FROM playlist_entries e WHERE e.playlist_id = p.id)::bigint AS track_count,
       (SELECT coalesce(sum(i.duration_ms), 0) FROM playlist_entries e
          JOIN items i ON i.id = e.item_id WHERE e.playlist_id = p.id)::bigint AS duration_ms
FROM playlists p WHERE p.id = @id;

-- name: UpdatePlaylist :execrows
UPDATE playlists SET
    name = coalesce(sqlc.narg('name'), name),
    description = coalesce(sqlc.narg('description'), description),
    share = coalesce(sqlc.narg('share'), share),
    updated_at = now()
WHERE id = @id;

-- name: DeletePlaylist :execrows
DELETE FROM playlists WHERE id = $1;

-- name: PlaylistTracks :many
SELECT sqlc.embed(i), e.id AS entry_id
FROM playlist_entries e JOIN items i ON i.id = e.item_id
WHERE e.playlist_id = $1
ORDER BY e.position, e.id;

-- name: AddPlaylistEntries :execrows
-- Appends the visible tracks among item_ids, in the order given.
INSERT INTO playlist_entries (playlist_id, item_id, position)
SELECT @playlist_id::uuid, u.item_id, base.next + u.ord::int - 1
FROM unnest(@item_ids::uuid[]) WITH ORDINALITY AS u(item_id, ord)
CROSS JOIN (SELECT coalesce(max(position), -1) + 1 AS next FROM playlist_entries
            WHERE playlist_id = @playlist_id::uuid) base
JOIN items i ON i.id = u.item_id AND i.kind = 'track';

-- name: RemovePlaylistEntry :execrows
DELETE FROM playlist_entries WHERE playlist_id = $1 AND id = $2;

-- name: OrderPlaylistEntries :execrows
-- Entries not named keep their place after the named ones.
UPDATE playlist_entries e SET position = u.ord::int
FROM unnest(@entry_ids::uuid[]) WITH ORDINALITY AS u(id, ord)
WHERE e.id = u.id AND e.playlist_id = @playlist_id::uuid;

-- name: TouchPlaylist :exec
UPDATE playlists SET updated_at = now() WHERE id = $1 AND playlist_can_edit(id);

-- name: PlaylistShares :many
SELECT s.user_id::uuid AS user_id, s.name::text AS name, s.can_edit::boolean AS can_edit
FROM playlist_share_list($1::uuid) AS s(user_id, name, can_edit);

-- name: ClearPlaylistShares :exec
DELETE FROM playlist_shares WHERE playlist_id = $1;

-- name: AddPlaylistShare :exec
INSERT INTO playlist_shares (playlist_id, user_id, can_edit)
SELECT @playlist_id::uuid, u.id, @can_edit::boolean FROM shareable_users() AS u(id, name) WHERE u.id = @user_id::uuid;

-- name: ShareableUsers :many
SELECT s.id::uuid AS id, s.name::text AS name FROM shareable_users() AS s(id, name);

-- Internet radio.

-- name: ListStations :many
SELECT id, owner_id, name, stream_url, homepage, tags, created_at, (owner_id IS NULL)::boolean AS shared
FROM radio_stations ORDER BY lower(name), id;

-- name: GetStation :one
SELECT id, owner_id, name, stream_url, homepage, tags, created_at, (owner_id IS NULL)::boolean AS shared
FROM radio_stations WHERE id = $1;

-- name: CountMyStations :one
SELECT count(*) FROM radio_stations WHERE owner_id = skein_user_id();

-- name: CreateStation :one
INSERT INTO radio_stations (owner_id, name, stream_url, homepage)
VALUES (skein_user_id(), @name, @stream_url, @homepage)
RETURNING id;

-- name: UpdateStation :execrows
UPDATE radio_stations SET name = @name, stream_url = @stream_url, homepage = @homepage WHERE id = @id;

-- name: DeleteStation :execrows
DELETE FROM radio_stations WHERE id = $1;

-- name: CreateSharedStation :one
-- Admin only: runs as the owning role, so the caller checks rights first.
INSERT INTO radio_stations (owner_id, name, stream_url, homepage, tags)
VALUES (NULL, @name, @stream_url, @homepage, @tags::text[])
RETURNING id;

-- name: UpdateSharedStation :execrows
UPDATE radio_stations SET name = @name, stream_url = @stream_url, homepage = @homepage, tags = @tags::text[]
WHERE id = @id AND owner_id IS NULL;

-- name: DeleteSharedStation :execrows
DELETE FROM radio_stations WHERE id = $1 AND owner_id IS NULL;
