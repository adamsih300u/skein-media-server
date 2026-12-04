-- Multi-user: account state, library access, login throttle, per-user item
-- data, and row-level security for every user-facing read.
--
-- Tables stay owned by the connecting role, so the scanner and art worker
-- (which run as that role) see everything. User requests switch to the
-- NOLOGIN role skein_user inside a transaction and set skein.* settings;
-- the policies below then decide what that transaction can see.

ALTER TABLE users
    ADD COLUMN disabled      boolean NOT NULL DEFAULT false,
    ADD COLUMN all_libraries boolean NOT NULL DEFAULT true,
    ADD COLUMN auth_version  integer NOT NULL DEFAULT 1;

CREATE TABLE user_library_access (
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    library_id uuid NOT NULL REFERENCES libraries (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, library_id)
);

-- key is "user:<lower name>|ip:<addr>". One row per key and window.
CREATE TABLE login_failures (
    key          text PRIMARY KEY,
    count        integer NOT NULL,
    window_start timestamptz NOT NULL
);

-- One-time server values shared by every pod, such as the setup code that
-- guards first-admin creation (deleted once setup completes).
CREATE TABLE server_values (
    name       text PRIMARY KEY,
    value      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_item_data (
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    item_id        uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    played         boolean NOT NULL DEFAULT false,
    play_count     integer NOT NULL DEFAULT 0,
    position_ms    bigint NOT NULL DEFAULT 0,
    last_played_at timestamptz,
    is_favorite    boolean NOT NULL DEFAULT false,
    updated_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, item_id)
);
CREATE INDEX user_item_data_item ON user_item_data (item_id);
CREATE INDEX user_item_data_recent ON user_item_data (user_id, last_played_at DESC)
    WHERE last_played_at IS NOT NULL;

-- Scope helpers. STABLE so the planner evaluates them once per statement.
-- Missing settings read as "nobody, no libraries", so a forgotten scope
-- fails closed.
CREATE FUNCTION skein_user_id() RETURNS uuid LANGUAGE sql STABLE AS
$$ SELECT nullif(current_setting('skein.user_id', true), '')::uuid $$;

CREATE FUNCTION skein_all_libraries() RETURNS boolean LANGUAGE sql STABLE AS
$$ SELECT coalesce(current_setting('skein.all_libraries', true), '') = 'on' $$;

CREATE FUNCTION skein_libraries() RETURNS uuid[] LANGUAGE sql STABLE AS
$$ SELECT coalesce(string_to_array(nullif(current_setting('skein.libraries', true), ''), ',')::uuid[], '{}') $$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'skein_user') THEN
        CREATE ROLE skein_user NOLOGIN;
    END IF;
END $$;
-- The connecting role must be able to SET ROLE skein_user.
GRANT skein_user TO CURRENT_USER;

GRANT USAGE ON SCHEMA public TO skein_user;
GRANT EXECUTE ON FUNCTION skein_user_id(), skein_all_libraries(), skein_libraries() TO skein_user;
GRANT SELECT ON libraries, items, item_images, scan_jobs, art_jobs TO skein_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON user_item_data TO skein_user;

ALTER TABLE libraries ENABLE ROW LEVEL SECURITY;
CREATE POLICY libraries_visible ON libraries FOR SELECT TO skein_user
    USING (skein_all_libraries() OR id = ANY (skein_libraries()));

ALTER TABLE items ENABLE ROW LEVEL SECURITY;
CREATE POLICY items_visible ON items FOR SELECT TO skein_user
    USING (skein_all_libraries() OR library_id = ANY (skein_libraries()));

-- Images follow their item; the inner select is itself filtered by items_visible.
ALTER TABLE item_images ENABLE ROW LEVEL SECURITY;
CREATE POLICY item_images_visible ON item_images FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = item_images.item_id));

-- Users see and change only their own rows, and only for items they can see.
ALTER TABLE user_item_data ENABLE ROW LEVEL SECURITY;
CREATE POLICY user_item_data_own ON user_item_data FOR ALL TO skein_user
    USING (user_id = skein_user_id())
    WITH CHECK (user_id = skein_user_id()
                AND EXISTS (SELECT 1 FROM items i WHERE i.id = user_item_data.item_id));
