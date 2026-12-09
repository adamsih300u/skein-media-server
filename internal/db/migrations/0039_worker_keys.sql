-- Workers connect with an admin-made key and hold their state in memory
-- (ADR 0044), so the tables of ADR 0042 go.
DROP TABLE transcode_sessions;
DROP TABLE transcode_workers;
ALTER TABLE api_keys DROP CONSTRAINT api_keys_scope_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_scope_check CHECK (scope IN ('scan', 'server', 'worker'));
