-- name: ListCollections :many
-- As the user's role, row-level security leaves out collections and titles
-- the caller can't see.
SELECT c.id, c.name, c.tag,
       (SELECT count(*) FROM items i
         WHERE i.tags @> ARRAY[c.tag] AND i.kind IN ('movie', 'series') AND i.version_of IS NULL)::bigint AS item_count
FROM collections c
ORDER BY lower(c.name);

-- name: CreateCollection :one
INSERT INTO collections (name, tag) VALUES ($1, $2) RETURNING id;

-- name: UpdateCollection :execrows
UPDATE collections SET name = $2, tag = $3 WHERE id = $1;

-- name: DeleteCollection :execrows
DELETE FROM collections WHERE id = $1;

-- name: ListTitleTags :many
SELECT t.tag::text AS tag, count(*)::bigint AS item_count
FROM items i, unnest(i.tags) AS t (tag)
WHERE i.kind IN ('movie', 'series') AND i.version_of IS NULL
GROUP BY t.tag
ORDER BY t.tag;
