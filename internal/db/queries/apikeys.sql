-- Long-lived keys (ADR 0015). Run as the owning role.

-- name: CreateAPIKey :one
INSERT INTO api_keys (id, user_id, name, scope, key_hash, key_sealed)
VALUES (@id, @user_id, @name, @scope, @key_hash, @key_sealed)
RETURNING *;

-- name: ListAPIKeys :many
SELECT k.id, k.name, k.scope, k.created_at, k.last_used_at, u.name AS user_name,
       (k.key_sealed IS NOT NULL)::boolean AS copyable,
       (SELECT count(*) FROM worker_settings w WHERE w.key_id = k.id)::int AS workers
FROM api_keys k JOIN users u ON u.id = k.user_id
ORDER BY k.created_at;

-- name: GetSealedAPIKey :one
SELECT key_sealed FROM api_keys WHERE id = @id;

-- name: DeleteAPIKey :one
DELETE FROM api_keys WHERE id = @id RETURNING key_hash;

-- name: GetAPIKeyUser :one
-- Keys of disabled users don't resolve, nor do the keys of someone who is no
-- longer an admin.
SELECT k.id AS key_id, k.name AS key_name, u.id AS user_id, u.name AS user_name,
       u.is_admin, u.all_libraries, u.allow_tags, u.block_tags
FROM api_keys k JOIN users u ON u.id = k.user_id
WHERE k.key_hash = @key_hash AND k.scope = @scope AND NOT u.disabled
  AND u.is_admin;

-- name: TouchAPIKey :exec
UPDATE api_keys SET last_used_at = now() WHERE id = $1;
