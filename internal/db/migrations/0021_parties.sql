-- Watch-together rooms, shared by every api process (ADR 0011). The
-- database is the room's clock. Only the owning role reads these tables:
-- the caller's right to the room's item is checked before.

CREATE TABLE parties (
    id          text PRIMARY KEY,
    item_id     uuid NOT NULL, -- an item or an extra
    playing     boolean NOT NULL DEFAULT false,
    position_ms bigint NOT NULL DEFAULT 0,       -- at changed_at
    changed_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
    rev         bigint NOT NULL DEFAULT 0,       -- goes up with every change
    empty_since timestamptz DEFAULT clock_timestamp()
);

-- One row per open connection, so the viewers of a process that died age out.
CREATE TABLE party_members (
    conn_id  uuid PRIMARY KEY,
    party_id text NOT NULL REFERENCES parties (id) ON DELETE CASCADE,
    user_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name     text NOT NULL,
    seen_at  timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX party_members_party ON party_members (party_id);
