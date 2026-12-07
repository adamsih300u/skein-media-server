-- Automatic scanning and long-lived keys (ADR 0015).

-- A queued scan can wait a little, so a burst of imports becomes one scan and
-- a network share has time to show the new files.
ALTER TABLE scan_jobs ADD COLUMN run_after timestamptz NOT NULL DEFAULT now();

-- Keys for tools that can't sign in. Only a hash is kept. Like sessions, only
-- the owning role reads this table; the app checks who may.
CREATE TABLE api_keys (
    id           uuid PRIMARY KEY,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text NOT NULL,
    scope        text NOT NULL CHECK (scope IN ('app', 'scan')),
    key_hash     bytea NOT NULL UNIQUE,
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz
);
CREATE INDEX api_keys_user ON api_keys (user_id);
