-- Continue watching (ADR 0048): how far back it looks, and what each person
-- set aside.
-- 0 means any time.
ALTER TABLE users ADD COLUMN continue_days integer NOT NULL DEFAULT 90;

-- subject_id is a movie, or the show an episode belongs to. A title returns
-- when the person watches it after dismissed_at.
CREATE TABLE continue_dismissals (
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    subject_id   uuid NOT NULL REFERENCES items (id) ON DELETE CASCADE,
    dismissed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, subject_id)
);

GRANT SELECT, INSERT, UPDATE, DELETE ON continue_dismissals TO skein_user;
ALTER TABLE continue_dismissals ENABLE ROW LEVEL SECURITY;
CREATE POLICY continue_dismissals_own ON continue_dismissals FOR ALL TO skein_user
    USING (user_id = skein_user_id())
    WITH CHECK (user_id = skein_user_id()
                AND EXISTS (SELECT 1 FROM items i WHERE i.id = continue_dismissals.subject_id));
