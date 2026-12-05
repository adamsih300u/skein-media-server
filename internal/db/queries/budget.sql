-- Viewing-time budgets. The first group runs as the caller under RLS; the
-- admin group runs as the owning role after an admin check.

-- name: MyBudget :one
SELECT max_minutes, window_hours FROM watch_budgets WHERE user_id = skein_user_id();

-- name: WatchBuckets :many
-- The caller's viewing inside the window, oldest first.
SELECT minute, seconds FROM watch_log
WHERE user_id = skein_user_id() AND minute > now() - make_interval(hours => @window_hours::int)
ORDER BY minute;

-- name: WatchCursor :one
SELECT at, position_ms FROM watch_cursor WHERE user_id = skein_user_id() AND item_id = @item_id::uuid;

-- name: SaveWatchCursor :exec
INSERT INTO watch_cursor (user_id, item_id, at, position_ms)
VALUES (skein_user_id(), @item_id::uuid, @at::timestamptz, @position_ms::bigint)
ON CONFLICT (user_id, item_id) DO UPDATE SET at = EXCLUDED.at, position_ms = EXCLUDED.position_ms;

-- name: AddWatchSeconds :exec
INSERT INTO watch_log (user_id, minute, seconds)
VALUES (skein_user_id(), @minute::timestamptz, @seconds::int)
ON CONFLICT (user_id, minute) DO UPDATE SET seconds = watch_log.seconds + EXCLUDED.seconds;

-- name: PruneWatchLog :exec
DELETE FROM watch_log WHERE user_id = skein_user_id() AND minute < now() - interval '8 days';

-- name: PruneWatchCursors :exec
DELETE FROM watch_cursor WHERE user_id = skein_user_id() AND at < now() - interval '1 day';

-- name: ListBudgets :many
SELECT user_id, max_minutes, window_hours FROM watch_budgets;

-- name: UserBudget :one
SELECT max_minutes, window_hours FROM watch_budgets WHERE user_id = $1;

-- name: SetBudget :exec
INSERT INTO watch_budgets (user_id, max_minutes, window_hours)
VALUES (@user_id, @max_minutes, @window_hours)
ON CONFLICT (user_id) DO UPDATE SET max_minutes = EXCLUDED.max_minutes, window_hours = EXCLUDED.window_hours;

-- name: ClearBudget :exec
DELETE FROM watch_budgets WHERE user_id = $1;
