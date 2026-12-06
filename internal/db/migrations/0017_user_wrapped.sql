-- A user can opt out of Wrapped. The server enforces it, so every client
-- (web, future apps) behaves the same. Play history is still kept: mixes need it.
ALTER TABLE users ADD COLUMN wrapped_enabled boolean NOT NULL DEFAULT true;
