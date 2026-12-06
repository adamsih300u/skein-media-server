-- Podcasts: feeds and episodes are shared, so a feed two users follow is
-- fetched and downloaded once. What each user follows, and how far they got,
-- is per user. Podcasts are off unless an admin turns them on for a user;
-- the policies enforce that, so a disabled user sees nothing even by a bug.

ALTER TABLE users ADD COLUMN podcasts_enabled boolean NOT NULL DEFAULT false;

-- True when the caller's account may use podcasts. Definer rights let it
-- read users, which skein_user cannot.
CREATE FUNCTION skein_podcasts_enabled() RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public AS
$$ SELECT coalesce((SELECT podcasts_enabled AND NOT disabled FROM users WHERE id = skein_user_id()), false) $$;
GRANT EXECUTE ON FUNCTION skein_podcasts_enabled() TO skein_user;

CREATE TABLE podcast_feeds (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    url           text NOT NULL UNIQUE,
    title         text NOT NULL DEFAULT '',
    author        text NOT NULL DEFAULT '',
    description   text NOT NULL DEFAULT '',
    image_url     text NOT NULL DEFAULT '',
    etag          text NOT NULL DEFAULT '',
    last_modified text NOT NULL DEFAULT '',
    fetched_at    timestamptz,
    next_fetch_at timestamptz NOT NULL DEFAULT now(),
    error         text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX podcast_feeds_due ON podcast_feeds (next_fetch_at);

CREATE TABLE podcast_episodes (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    feed_id       uuid NOT NULL REFERENCES podcast_feeds (id) ON DELETE CASCADE,
    guid          text NOT NULL,
    title         text NOT NULL DEFAULT '',
    description   text NOT NULL DEFAULT '',
    published_at  timestamptz NOT NULL DEFAULT now(),
    duration_ms   bigint NOT NULL DEFAULT 0,
    enclosure_url text NOT NULL,
    mime          text NOT NULL DEFAULT '',
    size_bytes    bigint NOT NULL DEFAULT 0,
    file_path     text NOT NULL DEFAULT '', -- empty until downloaded
    download_error text NOT NULL DEFAULT '',
    UNIQUE (feed_id, guid)
);
CREATE INDEX podcast_episodes_feed ON podcast_episodes (feed_id, published_at DESC);

CREATE TABLE podcast_subscriptions (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    feed_id     uuid NOT NULL REFERENCES podcast_feeds (id) ON DELETE CASCADE,
    keep_latest integer NOT NULL DEFAULT 10 CHECK (keep_latest BETWEEN 1 AND 500),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, feed_id)
);
CREATE INDEX podcast_subscriptions_feed ON podcast_subscriptions (feed_id);

CREATE TABLE podcast_progress (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    episode_id  uuid NOT NULL REFERENCES podcast_episodes (id) ON DELETE CASCADE,
    position_ms bigint NOT NULL DEFAULT 0 CHECK (position_ms >= 0),
    played      boolean NOT NULL DEFAULT false,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, episode_id)
);

GRANT SELECT ON podcast_feeds, podcast_episodes TO skein_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON podcast_subscriptions TO skein_user;
GRANT SELECT, INSERT, UPDATE ON podcast_progress TO skein_user;
-- Feeds are created by the server, after the caller subscribes; the owner
-- role does that, so skein_user needs no INSERT here.

ALTER TABLE podcast_subscriptions ENABLE ROW LEVEL SECURITY;
CREATE POLICY podcast_subscriptions_own ON podcast_subscriptions FOR ALL TO skein_user
    USING (user_id = skein_user_id() AND skein_podcasts_enabled())
    WITH CHECK (user_id = skein_user_id() AND skein_podcasts_enabled());

-- A feed and its episodes are visible to a user who follows the feed.
ALTER TABLE podcast_feeds ENABLE ROW LEVEL SECURITY;
CREATE POLICY podcast_feeds_followed ON podcast_feeds FOR SELECT TO skein_user
    USING (skein_podcasts_enabled()
           AND EXISTS (SELECT 1 FROM podcast_subscriptions s WHERE s.feed_id = podcast_feeds.id));

ALTER TABLE podcast_episodes ENABLE ROW LEVEL SECURITY;
CREATE POLICY podcast_episodes_followed ON podcast_episodes FOR SELECT TO skein_user
    USING (skein_podcasts_enabled()
           AND EXISTS (SELECT 1 FROM podcast_subscriptions s WHERE s.feed_id = podcast_episodes.feed_id));

ALTER TABLE podcast_progress ENABLE ROW LEVEL SECURITY;
CREATE POLICY podcast_progress_own ON podcast_progress FOR ALL TO skein_user
    USING (user_id = skein_user_id() AND skein_podcasts_enabled())
    WITH CHECK (user_id = skein_user_id() AND skein_podcasts_enabled()
                AND EXISTS (SELECT 1 FROM podcast_episodes e WHERE e.id = podcast_progress.episode_id));
