-- Sign-in codes for devices with no keyboard (ADR 0019). A row lives until
-- the device collects its session or the code expires. Only a hash of the
-- device's secret is kept. Like sessions, only the owning role reads this.
CREATE TABLE sign_in_codes (
    code           text PRIMARY KEY,
    secret_hash    bytea NOT NULL UNIQUE,
    device_id      text NOT NULL,
    device_name    text NOT NULL,
    client         text NOT NULL,
    client_version text NOT NULL,
    client_ip      text NOT NULL,
    created_at     timestamptz NOT NULL DEFAULT now(),
    expires_at     timestamptz NOT NULL,
    user_id        uuid REFERENCES users (id) ON DELETE CASCADE -- set on approval
);
