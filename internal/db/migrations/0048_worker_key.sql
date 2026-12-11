-- The key a worker last connected with, so Admin > API keys can count the
-- workers behind each key. Revoking the key clears the link.
ALTER TABLE worker_settings
    ADD COLUMN key_id uuid REFERENCES api_keys(id) ON DELETE SET NULL;
