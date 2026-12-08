-- name: PruneSignInCodes :exec
DELETE FROM sign_in_codes WHERE expires_at <= now();

-- name: DropDeviceSignInCodes :exec
-- A device asking again replaces its earlier code.
DELETE FROM sign_in_codes WHERE device_id = $1 AND client_ip = $2;

-- name: CountSignInCodes :one
SELECT count(*) AS total, count(*) FILTER (WHERE client_ip = @client_ip::text) AS from_ip
FROM sign_in_codes;

-- name: CreateSignInCode :execrows
INSERT INTO sign_in_codes (code, secret_hash, device_id, device_name, client, client_version, client_ip, expires_at)
VALUES (@code, @secret_hash, @device_id, @device_name, @client, @client_version, @client_ip,
        now() + make_interval(secs => @ttl_secs::float8))
ON CONFLICT (code) DO NOTHING;

-- name: PendingSignInCode :one
SELECT * FROM sign_in_codes WHERE code = $1 AND user_id IS NULL AND expires_at > now();

-- name: SignInCodeBySecret :one
SELECT * FROM sign_in_codes WHERE secret_hash = $1 AND expires_at > now();

-- name: ApproveSignInCode :execrows
UPDATE sign_in_codes SET user_id = @user_id::uuid
WHERE code = @code AND user_id IS NULL AND expires_at > now();

-- name: ClaimSignInCode :one
-- Deleting as it reads makes an approval good for exactly one session.
DELETE FROM sign_in_codes
WHERE secret_hash = $1 AND user_id IS NOT NULL AND expires_at > now()
RETURNING *;

-- name: DropUserSignInCodes :exec
DELETE FROM sign_in_codes WHERE user_id = @user_id::uuid;
