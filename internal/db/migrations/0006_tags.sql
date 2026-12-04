-- Tags: NFO <tag> values that let an admin allow or block content per user.
--
-- items.tags is the effective set (lowercase): an item's own NFO tags plus
-- those of its season and series, so a tag on a show covers its episodes.
-- The scanner keeps it current. users.allow_tags / block_tags are the lists;
-- block wins, and an empty allow list means no restriction.

ALTER TABLE items ADD COLUMN tags text[] NOT NULL DEFAULT '{}';
CREATE INDEX items_tags ON items USING gin (tags);

ALTER TABLE users
    ADD COLUMN allow_tags text[] NOT NULL DEFAULT '{}',
    ADD COLUMN block_tags text[] NOT NULL DEFAULT '{}';

-- Lists travel in transaction settings joined by the ASCII unit separator,
-- which cannot appear in XML text.
CREATE FUNCTION skein_allow_tags() RETURNS text[] LANGUAGE sql STABLE AS
$$ SELECT coalesce(string_to_array(nullif(current_setting('skein.allow_tags', true), ''), chr(31)), '{}') $$;

CREATE FUNCTION skein_block_tags() RETURNS text[] LANGUAGE sql STABLE AS
$$ SELECT coalesce(string_to_array(nullif(current_setting('skein.block_tags', true), ''), chr(31)), '{}') $$;

CREATE FUNCTION skein_tags_ok(tags text[]) RETURNS boolean LANGUAGE sql STABLE AS
$$ SELECT NOT (tags && skein_block_tags())
      AND (cardinality(skein_allow_tags()) = 0 OR tags && skein_allow_tags()) $$;

GRANT EXECUTE ON FUNCTION skein_allow_tags(), skein_block_tags(), skein_tags_ok(text[]) TO skein_user;

DROP POLICY items_visible ON items;
CREATE POLICY items_visible ON items FOR SELECT TO skein_user
    USING ((skein_all_libraries() OR library_id = ANY (skein_libraries())) AND skein_tags_ok(tags));

-- Metadata follows its item, so a blocked item's text is hidden too.
DROP POLICY item_metadata_visible ON item_metadata;
CREATE POLICY item_metadata_visible ON item_metadata FOR SELECT TO skein_user
    USING (EXISTS (SELECT 1 FROM items i WHERE i.id = item_metadata.item_id));
