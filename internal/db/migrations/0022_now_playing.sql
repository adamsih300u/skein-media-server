-- Who is playing what right now (ADR 0014). Only the owning role reads these
-- tables: players are checked before writing, and only admins are shown them.

-- How the server delivers one file to one device, recorded when it plans or
-- serves it.
CREATE TABLE playback_deliveries (
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    device     text NOT NULL,
    media_id   uuid NOT NULL,
    mode       text NOT NULL CHECK (mode IN ('direct', 'remux', 'transcode')),
    video      text NOT NULL,
    audio      text NOT NULL,
    reasons    text[] NOT NULL DEFAULT '{}',
    encoder    text NOT NULL DEFAULT '', -- set when video is converted
    planned_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (user_id, device, media_id)
);

-- What each device last said it is playing.
CREATE TABLE now_playing (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    device      text NOT NULL,
    media_id    uuid NOT NULL, -- an item, extra, podcast episode or station
    media_kind  text NOT NULL CHECK (media_kind IN ('item', 'episode', 'station')),
    device_name text NOT NULL,
    client      text NOT NULL,
    away        boolean NOT NULL,
    position_ms bigint NOT NULL,
    duration_ms bigint NOT NULL, -- 0: not known from the player
    paused      boolean NOT NULL,
    inferred    boolean NOT NULL, -- from a stream request, not from the player
    started_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
    expires_at  timestamptz NOT NULL,
    PRIMARY KEY (user_id, device)
);
