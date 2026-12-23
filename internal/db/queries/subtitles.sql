-- name: ListSubtitledVideos :many
-- Movies and episodes with subtitles inside the file, for reading them ahead
-- of the first viewer. Runs as the owning role. Movies come first: they are
-- the largest files, so their viewers would wait longest.
SELECT path::text AS path, streams FROM items
WHERE kind IN ('movie', 'episode') AND path IS NOT NULL AND streams @> '[{"type": "subtitle"}]'
ORDER BY (kind = 'movie') DESC, date_added DESC;
