-- The admin's subtitle delay per title. Run as the owning role: admin callers
-- are checked first, and playback asks only about a title the caller could open.

-- name: GetSubtitleDelay :one
SELECT delay_ms FROM subtitle_delays WHERE item_id = @item_id;

-- name: SetSubtitleDelay :exec
INSERT INTO subtitle_delays (item_id, delay_ms) VALUES (@item_id, @delay_ms)
ON CONFLICT (item_id) DO UPDATE SET delay_ms = EXCLUDED.delay_ms;

-- name: ClearSubtitleDelay :exec
DELETE FROM subtitle_delays WHERE item_id = @item_id;
