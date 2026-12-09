-- When each account last signed in and was last active. Sessions are deleted
-- at sign-out, so the account keeps its own times.
ALTER TABLE users ADD COLUMN last_sign_in_at timestamptz;
ALTER TABLE users ADD COLUMN last_active_at timestamptz;

-- Start from the sessions that still exist.
UPDATE users u SET last_sign_in_at = s.signed_in, last_active_at = s.seen
FROM (SELECT user_id, max(created_at) AS signed_in, max(last_seen) AS seen FROM sessions GROUP BY user_id) s
WHERE s.user_id = u.id;
