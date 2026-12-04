-- name: ItemNames :many
-- Resolves parent/series names for a page of items in one round trip.
SELECT id, name FROM items WHERE id = ANY(@ids::uuid[]);
