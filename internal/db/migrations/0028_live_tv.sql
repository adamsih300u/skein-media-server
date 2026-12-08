-- Live TV (ADR 0022). Feeds, channels and the guide are server-wide and read
-- by the owner role after the API's permission check: no grant to skein_user,
-- because source addresses can hold passwords.
ALTER TABLE users ADD COLUMN live_tv_enabled boolean NOT NULL DEFAULT false;

CREATE TABLE live_feeds (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind       text NOT NULL CHECK (kind IN ('hdhomerun', 'm3u', 'xmltv')),
    name       text NOT NULL,
    url        text NOT NULL,
    -- Streams that may run at once; 0 means no limit.
    tuners     integer NOT NULL DEFAULT 0 CHECK (tuners >= 0),
    error      text NOT NULL DEFAULT '',
    refresh_at timestamptz NOT NULL DEFAULT now(),
    refreshed  timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE live_channels (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    feed_id     uuid NOT NULL REFERENCES live_feeds (id) ON DELETE CASCADE,
    -- What identifies the channel within its feed across refreshes.
    key         text NOT NULL,
    number      text NOT NULL DEFAULT '',
    name        text NOT NULL,
    grouping    text NOT NULL DEFAULT '',
    logo_url    text NOT NULL DEFAULT '',
    stream_url  text NOT NULL,
    tvg_id      text NOT NULL DEFAULT '',
    video_codec text NOT NULL DEFAULT '',
    position    integer NOT NULL DEFAULT 0,
    hidden      boolean NOT NULL DEFAULT false,
    guide_feed  uuid REFERENCES live_feeds (id) ON DELETE SET NULL,
    guide_key   text NOT NULL DEFAULT '',
    -- An admin chose the guide channel, so matching leaves it alone.
    guide_fixed boolean NOT NULL DEFAULT false,
    UNIQUE (feed_id, key)
);

CREATE TABLE live_guide_channels (
    feed_id uuid NOT NULL REFERENCES live_feeds (id) ON DELETE CASCADE,
    key     text NOT NULL,
    names   text[] NOT NULL DEFAULT '{}',
    icon    text NOT NULL DEFAULT '',
    PRIMARY KEY (feed_id, key)
);

CREATE TABLE live_programs (
    feed_id     uuid NOT NULL REFERENCES live_feeds (id) ON DELETE CASCADE,
    channel_key text NOT NULL,
    starts      timestamptz NOT NULL,
    stops       timestamptz NOT NULL,
    title       text NOT NULL,
    subtitle    text NOT NULL DEFAULT '',
    description text NOT NULL DEFAULT '',
    episode     text NOT NULL DEFAULT '',
    rating      text NOT NULL DEFAULT '',
    categories  text[] NOT NULL DEFAULT '{}'
);
CREATE INDEX live_programs_when ON live_programs (feed_id, channel_key, starts);
