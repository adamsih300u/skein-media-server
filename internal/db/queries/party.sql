-- Watch-together rooms. Run as the owning role: callers check item access
-- first. A connection not seen for 30 seconds no longer counts.

-- name: CountParties :one
SELECT count(*) FROM parties;

-- name: InsertParty :exec
INSERT INTO parties (id, item_id) VALUES (@id, @item_id);

-- name: GetParty :one
SELECT item_id, playing, rev,
    (position_ms + CASE WHEN playing
        THEN (extract(epoch FROM clock_timestamp() - changed_at) * 1000)::bigint ELSE 0 END)::bigint AS now_ms
FROM parties WHERE id = @id;

-- name: LockParty :one
SELECT id FROM parties WHERE id = @id FOR UPDATE;

-- name: PartyMembers :many
SELECT DISTINCT user_id, name FROM party_members
WHERE party_id = @party_id AND seen_at > clock_timestamp() - interval '30 seconds';

-- name: SeePartyConn :exec
INSERT INTO party_members (conn_id, party_id, user_id, name)
VALUES (@conn_id, @party_id, @user_id, @name)
ON CONFLICT (conn_id) DO UPDATE SET seen_at = clock_timestamp();

-- name: DropPartyConn :exec
DELETE FROM party_members WHERE conn_id = @conn_id;

-- name: SteerParty :exec
UPDATE parties SET playing = coalesce(sqlc.narg(playing), playing), position_ms = @position_ms,
    changed_at = clock_timestamp(), rev = rev + 1
WHERE id = @id;

-- name: TouchParty :exec
UPDATE parties SET rev = rev + 1, empty_since = NULL WHERE id = @id;

-- name: EmptyParty :exec
UPDATE parties SET
    position_ms = position_ms + CASE WHEN playing
        THEN (extract(epoch FROM clock_timestamp() - changed_at) * 1000)::bigint ELSE 0 END,
    playing = false, changed_at = clock_timestamp(), rev = rev + 1, empty_since = clock_timestamp()
WHERE id = @id;

-- Rooms whose viewers all went silent (their process died) stop where the
-- last one was seen. Without an id, every such room.
-- name: FreezeParties :exec
UPDATE parties p SET
    position_ms = p.position_ms + CASE WHEN p.playing THEN greatest(0, (extract(epoch FROM coalesce(
        (SELECT max(seen_at) FROM party_members s WHERE s.party_id = p.id), p.changed_at)
        - p.changed_at) * 1000)::bigint) ELSE 0 END,
    playing = false, changed_at = clock_timestamp(), rev = p.rev + 1, empty_since = clock_timestamp()
WHERE (sqlc.narg(id)::text IS NULL OR p.id = sqlc.narg(id)) AND p.empty_since IS NULL AND NOT EXISTS (
    SELECT 1 FROM party_members m
    WHERE m.party_id = p.id AND m.seen_at > clock_timestamp() - interval '30 seconds');

-- name: SweepParties :exec
WITH gone AS (
    DELETE FROM party_members WHERE seen_at < clock_timestamp() - interval '30 seconds'
)
DELETE FROM parties WHERE empty_since < clock_timestamp() - interval '30 minutes';

-- name: NotifyParty :exec
SELECT pg_notify('skein_party', @id::text);
