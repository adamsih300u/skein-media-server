-- Long-lived keys (ADR 0015). Run as the owning role.

-- name: CreateAPIKey :one
INSERT INTO api_keys (id, user_id, name, scope, key_hash, key_sealed)
VALUES (@id, @user_id, @name, @scope, @key_hash, @key_sealed)
RETURNING *;

-- name: ListAPIKeys :many
-- The caller's own keys; an admin also sees every scan and server key.
SELECT k.id, k.name, k.scope, k.created_at, k.last_used_at, u.name AS user_name,
       (k.key_sealed IS NOT NULL)::boolean AS copyable
FROM api_keys k JOIN users u ON u.id = k.user_id
WHERE k.user_id = @user_id OR (@is_admin::boolean AND k.scope <> 'app')
ORDER BY k.created_at;

-- name: GetSealedAPIKey :one
SELECT key_sealed FROM api_keys
WHERE id = @id AND (user_id = @user_id OR (@is_admin::boolean AND scope <> 'app'));

-- name: DeleteAPIKey :one
DELETE FROM api_keys
WHERE id = @id AND (user_id = @user_id OR (@is_admin::boolean AND scope <> 'app'))
RETURNING key_hash;

-- name: GetAPIKeyUser :one
-- Keys of disabled users don't resolve, nor do the scan or server keys of
-- someone who is no longer an admin.
SELECT k.id AS key_id, k.name AS key_name, u.id AS user_id, u.name AS user_name,
       u.is_admin, u.all_libraries, u.allow_tags, u.block_tags
FROM api_keys k JOIN users u ON u.id = k.user_id
WHERE k.key_hash = @key_hash AND k.scope = @scope AND NOT u.disabled
  AND (k.scope = 'app' OR u.is_admin);

-- name: TouchAPIKey :exec
UPDATE api_keys SET last_used_at = now() WHERE id = $1;
