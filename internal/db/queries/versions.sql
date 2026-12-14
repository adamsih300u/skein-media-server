-- Version groups (ADR 0080). Run as the owning role, after a scan.

-- name: GroupVersions :one
SELECT skein_group_versions(@library_id::uuid)::int;

-- name: ListVersions :many
-- The lead and its other files, lead first. Playback ranks them per device.
SELECT * FROM items
WHERE id = @lead_id OR version_of = @lead_id
ORDER BY (id <> @lead_id), date_added, id;
