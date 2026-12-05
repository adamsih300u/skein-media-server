-- Recommendations: one user suggests an item to another.
--
-- A row is visible only to its sender and recipient, and only while the
-- caller can still see the item, so hiding a library from someone removes
-- the recommendations that point into it with no cleanup job.
--
-- skein_user cannot read users. Three narrow SECURITY DEFINER functions
-- are the only way through: who may receive an item, the picker built on
-- that, and the name of the other party on one of the caller's own rows.

ALTER TABLE users ADD COLUMN accept_recommendations boolean NOT NULL DEFAULT true;

-- One definition of the tag rule for any user's lists. The scope-based
-- check below and the recipient check both call it, so they cannot drift.
CREATE FUNCTION tags_permit(tags text[], allow text[], block text[]) RETURNS boolean
LANGUAGE sql IMMUTABLE AS
$$ SELECT NOT (tags && block) AND (cardinality(allow) = 0 OR tags && allow) $$;

CREATE OR REPLACE FUNCTION skein_tags_ok(tags text[]) RETURNS boolean LANGUAGE sql STABLE AS
$$ SELECT tags_permit(tags, skein_allow_tags(), skein_block_tags()) $$;

CREATE TABLE recommendations (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id      uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    from_user    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    to_user      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    note         text NOT NULL DEFAULT '' CHECK (char_length(note) <= 280),
    created_at   timestamptz NOT NULL DEFAULT now(),
    dismissed_at timestamptz,
    UNIQUE (item_id, from_user, to_user),
    CHECK (from_user <> to_user)
);
CREATE INDEX recommendations_inbox ON recommendations (to_user, created_at DESC)
    WHERE dismissed_at IS NULL;
CREATE INDEX recommendations_sent ON recommendations (from_user, created_at DESC);

-- Whether target may be sent the item: an enabled account that accepts
-- recommendations and can see the item by library and tags. The caller must
-- be able to see the item too, so ids can't be probed for hidden items.
CREATE FUNCTION can_receive_recommendation(p_target uuid, p_item uuid) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT EXISTS (
    SELECT 1 FROM users u JOIN items i ON i.id = p_item
    WHERE u.id = p_target AND p_target <> skein_user_id()
      AND NOT u.disabled AND u.accept_recommendations
      AND (skein_all_libraries() OR i.library_id = ANY (skein_libraries()))
      AND skein_tags_ok(i.tags)
      AND (u.all_libraries OR EXISTS (
            SELECT 1 FROM user_library_access a WHERE a.user_id = u.id AND a.library_id = i.library_id))
      AND tags_permit(i.tags, u.allow_tags, u.block_tags)
) $$;

-- The picker: id and name of everyone who may be sent the item.
CREATE FUNCTION recommendable_users(p_item uuid) RETURNS TABLE (id uuid, name text)
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT u.id, u.name FROM users u
   WHERE can_receive_recommendation(u.id, p_item)
   ORDER BY lower(u.name) $$;

-- The other party's name, only for someone the caller shares a row with.
CREATE FUNCTION recommendation_name(p_user uuid) RETURNS text
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT u.name FROM users u
   WHERE u.id = p_user AND EXISTS (
       SELECT 1 FROM recommendations r
       WHERE (r.from_user = p_user AND r.to_user = skein_user_id())
          OR (r.to_user = p_user AND r.from_user = skein_user_id())) $$;

REVOKE EXECUTE ON FUNCTION can_receive_recommendation(uuid, uuid), recommendable_users(uuid),
    recommendation_name(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION can_receive_recommendation(uuid, uuid), recommendable_users(uuid),
    recommendation_name(uuid), tags_permit(text[], text[], text[]) TO skein_user;

GRANT SELECT, INSERT, DELETE ON recommendations TO skein_user;
GRANT UPDATE (note, dismissed_at) ON recommendations TO skein_user;

ALTER TABLE recommendations ENABLE ROW LEVEL SECURITY;
CREATE POLICY recommendations_read ON recommendations FOR SELECT TO skein_user
    USING ((from_user = skein_user_id() OR to_user = skein_user_id())
           AND EXISTS (SELECT 1 FROM items i WHERE i.id = recommendations.item_id));
CREATE POLICY recommendations_send ON recommendations FOR INSERT TO skein_user
    WITH CHECK (from_user = skein_user_id() AND can_receive_recommendation(to_user, item_id));
CREATE POLICY recommendations_edit ON recommendations FOR UPDATE TO skein_user
    USING (from_user = skein_user_id() OR to_user = skein_user_id())
    WITH CHECK (from_user = skein_user_id() OR to_user = skein_user_id());
CREATE POLICY recommendations_withdraw ON recommendations FOR DELETE TO skein_user
    USING (from_user = skein_user_id());
