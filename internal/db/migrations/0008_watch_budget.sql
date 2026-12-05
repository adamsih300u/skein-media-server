-- Viewing-time budgets: "N minutes per H hours" for an account.
--
-- The limit is set by admins (owner role) and readable by its user, who can
-- see what they have left but cannot change it. The ledger of watched time
-- and the per-title cursor it is built from belong to the user.

CREATE TABLE watch_budgets (
    user_id      uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    max_minutes  integer NOT NULL CHECK (max_minutes BETWEEN 1 AND 10080),
    window_hours integer NOT NULL CHECK (window_hours BETWEEN 1 AND 168)
);

-- Where a user was at their last progress report of a title; the difference
-- between two reports is the time watched. No item FK: extras count too.
CREATE TABLE watch_cursor (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    item_id     uuid NOT NULL,
    at          timestamptz NOT NULL,
    position_ms bigint NOT NULL,
    PRIMARY KEY (user_id, item_id)
);

-- Seconds watched, summed per clock minute. Rows older than the longest
-- window are pruned as new ones are written.
CREATE TABLE watch_log (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    minute  timestamptz NOT NULL,
    seconds integer NOT NULL CHECK (seconds > 0),
    PRIMARY KEY (user_id, minute)
);

GRANT SELECT ON watch_budgets TO skein_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON watch_cursor, watch_log TO skein_user;

ALTER TABLE watch_budgets ENABLE ROW LEVEL SECURITY;
ALTER TABLE watch_cursor ENABLE ROW LEVEL SECURITY;
ALTER TABLE watch_log ENABLE ROW LEVEL SECURITY;

CREATE POLICY watch_budgets_own ON watch_budgets FOR SELECT TO skein_user
    USING (user_id = skein_user_id());
CREATE POLICY watch_cursor_own ON watch_cursor FOR ALL TO skein_user
    USING (user_id = skein_user_id()) WITH CHECK (user_id = skein_user_id());
CREATE POLICY watch_log_own ON watch_log FOR ALL TO skein_user
    USING (user_id = skein_user_id()) WITH CHECK (user_id = skein_user_id());
