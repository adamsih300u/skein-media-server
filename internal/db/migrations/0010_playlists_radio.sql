-- Playlists and internet radio.
--
-- A playlist belongs to one user. The owner can share it read-only with
-- everyone ('all'), or with chosen users, each read-only or as an editor.
-- Entries point at items, so a viewer's own library and tag rules apply to
-- them: a track hidden from someone is simply absent from their copy of the
-- list, and counts and durations are theirs too.
--
-- skein_user cannot read users. The few SECURITY DEFINER functions below are
-- the only way through, and each answers one narrow question.

CREATE TABLE playlists (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 1000),
    share       text NOT NULL DEFAULT 'private' CHECK (share IN ('private', 'all')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX playlists_owner ON playlists (owner_id);

CREATE TABLE playlist_shares (
    playlist_id uuid NOT NULL REFERENCES playlists (id) ON DELETE CASCADE,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    can_edit    boolean NOT NULL DEFAULT false,
    PRIMARY KEY (playlist_id, user_id)
);
CREATE INDEX playlist_shares_user ON playlist_shares (user_id);

CREATE TABLE playlist_entries (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    playlist_id uuid NOT NULL REFERENCES playlists (id) ON DELETE CASCADE,
    item_id     uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    position    integer NOT NULL,
    added_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX playlist_entries_order ON playlist_entries (playlist_id, position, id);
CREATE INDEX playlist_entries_item ON playlist_entries (item_id);

-- The owner of a playlist, read past row-level security so the share and
-- playlist policies can refer to each other without recursion.
CREATE FUNCTION playlist_owner(p_id uuid) RETURNS uuid
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT owner_id FROM playlists WHERE id = p_id $$;

-- Whether the caller may change the playlist's entries: its owner, or a user
-- it was shared with as an editor.
CREATE FUNCTION playlist_can_edit(p_id uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT EXISTS (
    SELECT 1 FROM playlists p
    WHERE p.id = p_id AND (p.owner_id = skein_user_id() OR EXISTS (
        SELECT 1 FROM playlist_shares s
        WHERE s.playlist_id = p.id AND s.user_id = skein_user_id() AND s.can_edit))
) $$;

-- The owner's name, only for a playlist the caller can see.
CREATE FUNCTION playlist_owner_name(p_id uuid) RETURNS text
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT u.name FROM playlists p JOIN users u ON u.id = p.owner_id
   WHERE p.id = p_id AND (p.owner_id = skein_user_id() OR p.share = 'all' OR EXISTS (
       SELECT 1 FROM playlist_shares s WHERE s.playlist_id = p.id AND s.user_id = skein_user_id())) $$;

-- Who a playlist is shared with, by name; for its owner only.
CREATE FUNCTION playlist_share_list(p_id uuid) RETURNS TABLE (user_id uuid, name text, can_edit boolean)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT s.user_id, u.name, s.can_edit
   FROM playlist_shares s JOIN users u ON u.id = s.user_id
   WHERE s.playlist_id = p_id AND playlist_owner(p_id) = skein_user_id()
   ORDER BY lower(u.name) $$;

-- The picker for sharing: id and name of every other enabled account.
CREATE FUNCTION shareable_users() RETURNS TABLE (id uuid, name text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT u.id, u.name FROM users u
   WHERE NOT u.disabled AND u.id <> skein_user_id() ORDER BY lower(u.name) $$;

REVOKE EXECUTE ON FUNCTION playlist_owner(uuid), playlist_can_edit(uuid), playlist_owner_name(uuid),
    playlist_share_list(uuid), shareable_users() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION playlist_owner(uuid), playlist_can_edit(uuid), playlist_owner_name(uuid),
    playlist_share_list(uuid), shareable_users() TO skein_user;

GRANT SELECT, INSERT, DELETE ON playlists, playlist_shares, playlist_entries TO skein_user;
GRANT UPDATE (name, description, share, updated_at) ON playlists TO skein_user;
GRANT UPDATE (can_edit) ON playlist_shares TO skein_user;
GRANT UPDATE (position) ON playlist_entries TO skein_user;

ALTER TABLE playlists ENABLE ROW LEVEL SECURITY;
CREATE POLICY playlists_read ON playlists FOR SELECT TO skein_user
    USING (owner_id = skein_user_id() OR share = 'all'
           OR EXISTS (SELECT 1 FROM playlist_shares s WHERE s.playlist_id = playlists.id AND s.user_id = skein_user_id()));
CREATE POLICY playlists_create ON playlists FOR INSERT TO skein_user WITH CHECK (owner_id = skein_user_id());
CREATE POLICY playlists_edit ON playlists FOR UPDATE TO skein_user
    USING (owner_id = skein_user_id()) WITH CHECK (owner_id = skein_user_id());
CREATE POLICY playlists_delete ON playlists FOR DELETE TO skein_user USING (owner_id = skein_user_id());

ALTER TABLE playlist_shares ENABLE ROW LEVEL SECURITY;
CREATE POLICY playlist_shares_read ON playlist_shares FOR SELECT TO skein_user
    USING (user_id = skein_user_id() OR playlist_owner(playlist_id) = skein_user_id());
CREATE POLICY playlist_shares_add ON playlist_shares FOR INSERT TO skein_user
    WITH CHECK (playlist_owner(playlist_id) = skein_user_id() AND user_id <> skein_user_id());
CREATE POLICY playlist_shares_edit ON playlist_shares FOR UPDATE TO skein_user
    USING (playlist_owner(playlist_id) = skein_user_id()) WITH CHECK (playlist_owner(playlist_id) = skein_user_id());
CREATE POLICY playlist_shares_remove ON playlist_shares FOR DELETE TO skein_user
    USING (playlist_owner(playlist_id) = skein_user_id() OR user_id = skein_user_id());

-- Entries are visible through both the playlist and the item, so each viewer
-- sees only the tracks they may see.
ALTER TABLE playlist_entries ENABLE ROW LEVEL SECURITY;
CREATE POLICY playlist_entries_read ON playlist_entries FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM playlists p WHERE p.id = playlist_entries.playlist_id)
           AND EXISTS (SELECT 1 FROM items i WHERE i.id = playlist_entries.item_id));
CREATE POLICY playlist_entries_add ON playlist_entries FOR INSERT TO skein_user
    WITH CHECK (playlist_can_edit(playlist_id) AND EXISTS (SELECT 1 FROM items i WHERE i.id = item_id AND i.kind = 'track'));
CREATE POLICY playlist_entries_move ON playlist_entries FOR UPDATE TO skein_user
    USING (playlist_can_edit(playlist_id)) WITH CHECK (playlist_can_edit(playlist_id));
CREATE POLICY playlist_entries_remove ON playlist_entries FOR DELETE TO skein_user
    USING (playlist_can_edit(playlist_id));

-- Internet radio. A station is personal (owner_id set: only its owner sees
-- it) or shared (owner_id NULL: curated by an admin, visible by the same
-- tag rules as music). Skein proxies the stream, so a client never needs to
-- reach the internet itself.
CREATE TABLE radio_stations (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id   uuid REFERENCES users (id) ON DELETE CASCADE,
    name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    stream_url text NOT NULL CHECK (char_length(stream_url) BETWEEN 1 AND 2000),
    homepage   text NOT NULL DEFAULT '' CHECK (char_length(homepage) <= 2000),
    tags       text[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX radio_stations_owner ON radio_stations (owner_id);

GRANT SELECT, INSERT, DELETE ON radio_stations TO skein_user;
GRANT UPDATE (name, stream_url, homepage) ON radio_stations TO skein_user;

ALTER TABLE radio_stations ENABLE ROW LEVEL SECURITY;
CREATE POLICY radio_read ON radio_stations FOR SELECT TO skein_user
    USING (owner_id = skein_user_id() OR (owner_id IS NULL AND skein_tags_ok(tags)));
CREATE POLICY radio_create ON radio_stations FOR INSERT TO skein_user WITH CHECK (owner_id = skein_user_id());
CREATE POLICY radio_edit ON radio_stations FOR UPDATE TO skein_user
    USING (owner_id = skein_user_id()) WITH CHECK (owner_id = skein_user_id());
CREATE POLICY radio_delete ON radio_stations FOR DELETE TO skein_user USING (owner_id = skein_user_id());
