-- A scanner on another machine connects with an admin-made key and holds no
-- database connection (ADR 0056).
ALTER TABLE api_keys DROP CONSTRAINT api_keys_scope_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_scope_check CHECK (scope IN ('scan', 'server', 'worker', 'scanner'));
