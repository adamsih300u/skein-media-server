-- Server keys: one admin key for every user's watched marks (ADR 0017).
ALTER TABLE api_keys DROP CONSTRAINT api_keys_scope_check;
ALTER TABLE api_keys ADD CONSTRAINT api_keys_scope_check CHECK (scope IN ('app', 'scan', 'server'));
