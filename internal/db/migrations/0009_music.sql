-- Music: artists, albums and tracks are items, so row-level security, tags,
-- per-user item data (plays, favorites), artwork and recommendations apply to
-- them with no second code path. One shared library serves every user; what
-- a user sees is decided by the same library and tag rules as video.
--
-- Hierarchy: artist <- album <- track via parent_id. series_id points every
-- album and track at its artist, so the existing tag refresh (item, parent,
-- series) covers a tag set on the artist, the album or the track.

ALTER TABLE libraries DROP CONSTRAINT libraries_kind_check;
ALTER TABLE libraries ADD CONSTRAINT libraries_kind_check
    CHECK (kind IN ('movies', 'shows', 'music'));

ALTER TABLE items DROP CONSTRAINT items_kind_check;
ALTER TABLE items ADD CONSTRAINT items_kind_check
    CHECK (kind IN ('movie', 'series', 'season', 'episode', 'artist', 'album', 'track'));

-- What tags say about an artist, album or track. Absent fields are empty or
-- NULL. Gains are in dB and peaks are linear, as in ReplayGain tags.
CREATE TABLE music_info (
    item_id           uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    library_id        uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    artist            text NOT NULL DEFAULT '',
    album_artist      text NOT NULL DEFAULT '',
    album             text NOT NULL DEFAULT '',
    genres            text[] NOT NULL DEFAULT '{}',
    compilation       boolean NOT NULL DEFAULT false,
    disc_total        integer,
    track_total       integer,
    mbid              text NOT NULL DEFAULT '',
    mbid_album        text NOT NULL DEFAULT '',
    mbid_artist       text NOT NULL DEFAULT '',
    rg_track_gain     real,
    rg_track_peak     real,
    rg_album_gain     real,
    rg_album_peak     real
);
CREATE INDEX music_info_library ON music_info (library_id);
CREATE INDEX music_info_genres ON music_info USING gin (genres);
CREATE INDEX music_info_mbid ON music_info (mbid) WHERE mbid <> '';

GRANT SELECT ON music_info TO skein_user;
ALTER TABLE music_info ENABLE ROW LEVEL SECURITY;
-- Follows the item: a blocked tag or hidden library hides its music info too.
CREATE POLICY music_info_visible ON music_info FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = music_info.item_id));

-- Tags an admin sets on an artist, album or track in the UI. They are merged
-- with NFO tags into items.tags by the scanner's tag refresh, so one rule
-- (skein_tags_ok) decides visibility whichever way a tag arrived. Admin-only:
-- no grant to skein_user.
CREATE TABLE item_admin_tags (
    item_id    uuid PRIMARY KEY REFERENCES items (id) ON DELETE CASCADE,
    library_id uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    tags       text[] NOT NULL
);
CREATE INDEX item_admin_tags_library ON item_admin_tags (library_id);
