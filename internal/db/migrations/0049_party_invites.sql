-- Watch-together invites ride on recommendations (ADR 0065). A row with a
-- party_id is an invite to that room.
ALTER TABLE recommendations ADD COLUMN party_id text;

-- Whether a room still exists. skein_user cannot read parties, and an invite
-- to a room that was swept away has nothing to open.
CREATE FUNCTION party_open(p_id text) RETURNS boolean
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS
$$ SELECT EXISTS (SELECT 1 FROM parties WHERE id = p_id) $$;

REVOKE EXECUTE ON FUNCTION party_open(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION party_open(text) TO skein_user;
GRANT UPDATE (party_id) ON recommendations TO skein_user;
