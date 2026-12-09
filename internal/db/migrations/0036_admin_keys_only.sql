-- Only admins hold keys (ADR 0035). App keys are gone.
DELETE FROM api_keys WHERE scope = 'app';
ALTER TABLE api_keys DROP CONSTRAINT api_keys_scope_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_scope_check CHECK (scope IN ('scan', 'server'));
