-- User administration, login throttle and setup code. These run as the
-- owning role: callers check admin rights first.

-- name: UpdateUser :one
UPDATE users SET name = @name, is_admin = @is_admin, disabled = @disabled,
    all_libraries = @all_libraries, allow_tags = @allow_tags::text[], block_tags = @block_tags::text[],
    podcasts_enabled = @podcasts_enabled::boolean,
    live_tv_enabled = @live_tv_enabled::boolean,
    language_filter = @language_filter::boolean,
    auth_version = auth_version + 1
WHERE id = @id
RETURNING *;

-- name: SetPassword :execrows
UPDATE users SET password_hash = @password_hash, auth_version = auth_version + 1 WHERE id = @id;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;

-- name: CountActiveAdmins :one
SELECT count(*) FROM users WHERE is_admin AND NOT disabled;

-- name: ListLibraryAccess :many
SELECT user_id, library_id FROM user_library_access;

-- name: UserLibraries :many
SELECT library_id FROM user_library_access WHERE user_id = $1;

-- name: ClearLibraryAccess :exec
DELETE FROM user_library_access WHERE user_id = $1;

-- name: AddLibraryAccess :exec
INSERT INTO user_library_access (user_id, library_id)
SELECT @user_id::uuid, l.id FROM libraries l WHERE l.id = ANY(@library_ids::uuid[])
ON CONFLICT DO NOTHING;

-- name: DeleteUserSessions :execrows
-- Ends every session of a user except keep (uuid.Nil keeps none).
DELETE FROM sessions WHERE user_id = @user_id AND id <> @keep::uuid;

-- name: LoginFailures :one
SELECT count, window_start FROM login_failures WHERE key = $1;

-- name: RecordLoginFailure :one
-- Counts a failure, starting a new window when the old one has expired.
INSERT INTO login_failures (key, count, window_start) VALUES (@key, 1, now())
ON CONFLICT (key) DO UPDATE SET
    count = CASE WHEN login_failures.window_start < now() - make_interval(secs => @window_secs::float8)
                 THEN 1 ELSE login_failures.count + 1 END,
    window_start = CASE WHEN login_failures.window_start < now() - make_interval(secs => @window_secs::float8)
                        THEN now() ELSE login_failures.window_start END
RETURNING count, window_start;

-- name: ClearLoginFailures :exec
DELETE FROM login_failures WHERE key = $1;

-- name: PruneLoginFailures :exec
DELETE FROM login_failures WHERE window_start < now() - interval '1 day';

-- name: EnsureServerValue :one
-- Stores value under name unless one exists, and returns the stored value,
-- so every pod agrees on it.
WITH ins AS (
    INSERT INTO server_values (name, value) VALUES (@name, @value)
    ON CONFLICT (name) DO NOTHING
    RETURNING value
)
SELECT value FROM ins
UNION ALL
SELECT value FROM server_values WHERE name = @name
LIMIT 1;

-- name: GetServerValue :one
SELECT value FROM server_values WHERE name = $1;

-- name: DeleteServerValue :exec
DELETE FROM server_values WHERE name = $1;
