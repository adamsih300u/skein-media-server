-- The timed scan is set per library. Every library keeps the server-wide
-- interval an admin had chosen.
UPDATE libraries SET options = jsonb_set(options, '{scan_interval_minutes}', to_jsonb(v.value::int))
FROM server_values v
WHERE v.name = 'scan_interval_minutes' AND v.value ~ '^[0-9]+$';
DELETE FROM server_values WHERE name = 'scan_interval_minutes';
