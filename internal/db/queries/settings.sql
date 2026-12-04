-- Server-wide settings kept in server_values. Run as the owning role:
-- callers check admin rights first.

-- name: SetServerValue :exec
INSERT INTO server_values (name, value) VALUES (@name, @value)
ON CONFLICT (name) DO UPDATE SET value = EXCLUDED.value;
