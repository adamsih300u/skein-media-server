-- name: CountUsers :one
SELECT count(*) FROM users;

-- name: CreateUser :one
INSERT INTO users (id, name, password_hash, is_admin)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByName :one
SELECT * FROM users WHERE lower(name) = lower(@name::text);

-- name: ListUsers :many
SELECT * FROM users ORDER BY lower(name);

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, token_hash, device_id, device_name, client, client_version)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetSessionByToken :one
-- Disabled users have no valid sessions. libraries is empty when the user
-- sees all libraries.
SELECT s.id AS session_id, s.device_id, s.device_name, s.client, s.client_version,
       u.id AS user_id, u.name AS user_name, u.is_admin, u.all_libraries,
       u.allow_tags, u.block_tags,
       coalesce((SELECT array_agg(a.library_id) FROM user_library_access a WHERE a.user_id = u.id),
                '{}')::uuid[] AS libraries
FROM sessions s JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND NOT u.disabled;

-- name: TouchSession :exec
UPDATE sessions SET last_seen = now() WHERE id = $1;

-- name: DeleteSessionByToken :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteDeviceSessions :exec
-- A device signing in again replaces its old session instead of piling up.
DELETE FROM sessions WHERE user_id = $1 AND device_id = $2 AND device_id <> '';

-- name: SetPreferences :execrows
-- Preferences, not access changes, so sessions stay valid.
UPDATE users SET accept_recommendations = @accept::boolean, wrapped_enabled = @wrapped::boolean
WHERE id = @id::uuid;
