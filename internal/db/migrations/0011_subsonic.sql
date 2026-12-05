-- Subsonic app passwords.
--
-- Subsonic's token login sends md5(secret + salt), so the server must know
-- the secret itself; login passwords are hashed one way and can't serve.
-- Each user gets a separate generated secret for Subsonic clients. The table
-- has no grant to skein_user: only the auth service, running as the owner,
-- reads it, and never through a user-scoped transaction.

CREATE TABLE subsonic_secrets (
    user_id    uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    secret     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
