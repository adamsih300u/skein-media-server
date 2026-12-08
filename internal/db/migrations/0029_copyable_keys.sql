-- An encrypted copy of each key, so it can be copied again (ADR 0025). Keys
-- made before this have none.
ALTER TABLE api_keys ADD COLUMN key_sealed bytea;
