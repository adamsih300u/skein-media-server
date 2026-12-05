-- name: GetSubsonicSecret :one
SELECT secret FROM subsonic_secrets WHERE user_id = $1;

-- name: SetSubsonicSecret :exec
INSERT INTO subsonic_secrets (user_id, secret) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET secret = EXCLUDED.secret, created_at = now();

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: MusicGenres :many
-- Runs as the user's role: only genres of items they can see are counted.
SELECT g.name::text AS name,
       count(*) FILTER (WHERE i.kind = 'track')::bigint AS songs,
       count(*) FILTER (WHERE i.kind = 'album')::bigint AS albums
FROM music_info m
JOIN items i ON i.id = m.item_id
CROSS JOIN LATERAL unnest(m.genres) AS g(name)
GROUP BY g.name ORDER BY g.name;
