-- Play history: one row each time a user's play count of an item goes up.
-- Wrapped and the smart mixes read it. Recording happens here, in the
-- database, on user_item_data, so every way of playing (web, Jellyfin,
-- Subsonic, imports) is counted by the same rule and cannot drift.
--
-- Private to the user, and only for items they can still see. Users cannot
-- write it; the trigger runs with the table owner's rights.

CREATE TABLE play_events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    item_id     uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    kind        text NOT NULL,
    duration_ms bigint NOT NULL DEFAULT 0,
    played_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX play_events_user_time ON play_events (user_id, played_at DESC);
CREATE INDEX play_events_user_item ON play_events (user_id, item_id);

GRANT SELECT ON play_events TO skein_user;
ALTER TABLE play_events ENABLE ROW LEVEL SECURITY;
CREATE POLICY play_events_own ON play_events FOR SELECT TO skein_user
    USING (user_id = skein_user_id() AND EXISTS (SELECT 1 FROM items i WHERE i.id = play_events.item_id));

CREATE FUNCTION record_play() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path = public AS
$$
BEGIN
    INSERT INTO play_events (user_id, item_id, kind, duration_ms, played_at)
    SELECT NEW.user_id, i.id, i.kind, coalesce(i.duration_ms, 0), coalesce(NEW.last_played_at, now())
    FROM items i WHERE i.id = NEW.item_id;
    RETURN NULL;
END
$$;

CREATE TRIGGER user_item_data_play_insert AFTER INSERT ON user_item_data
    FOR EACH ROW WHEN (NEW.play_count > 0) EXECUTE FUNCTION record_play();
CREATE TRIGGER user_item_data_play_update AFTER UPDATE ON user_item_data
    FOR EACH ROW WHEN (NEW.play_count > OLD.play_count) EXECUTE FUNCTION record_play();

-- Plays from before this table existed: one event at the last play, because
-- earlier dates were never kept. Wrapped for past years will be thin.
INSERT INTO play_events (user_id, item_id, kind, duration_ms, played_at)
SELECT d.user_id, i.id, i.kind, coalesce(i.duration_ms, 0), d.last_played_at
FROM user_item_data d JOIN items i ON i.id = d.item_id
WHERE d.play_count > 0 AND d.last_played_at IS NOT NULL;
