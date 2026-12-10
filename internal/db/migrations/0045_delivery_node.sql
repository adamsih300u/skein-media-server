-- Which node runs a session, so Now Playing can name it (admin view).
ALTER TABLE playback_deliveries ADD COLUMN node text NOT NULL DEFAULT '';
