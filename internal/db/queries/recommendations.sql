-- Recommendations between users. Every query runs as skein_user inside
-- db.Read or db.Write; the policies in migration 0007 decide what is
-- visible, and the user_id filters say the same thing here.

-- name: RecommendableUsers :many
SELECT r.id::uuid AS id, r.name::text AS name FROM recommendable_users(@item_id::uuid) AS r(id, name);

-- name: CountRecentRecommendations :one
SELECT count(*) FROM recommendations
WHERE from_user = skein_user_id() AND created_at > now() - interval '1 day';

-- name: SendRecommendation :one
-- Sending again updates the note, unless the recipient already dismissed it
-- (then no row comes back, and the sender can't nag).
INSERT INTO recommendations (item_id, from_user, to_user, note, party_id)
VALUES (@item_id::uuid, skein_user_id(), @to_user::uuid, @note::text, sqlc.narg(party_id)::text)
ON CONFLICT (item_id, from_user, to_user) DO UPDATE SET note = EXCLUDED.note,
    party_id = EXCLUDED.party_id,
    dismissed_at = CASE WHEN EXCLUDED.party_id IS DISTINCT FROM recommendations.party_id THEN NULL
                        ELSE recommendations.dismissed_at END
WHERE recommendations.dismissed_at IS NULL
   OR EXCLUDED.party_id IS DISTINCT FROM recommendations.party_id
RETURNING id;

-- name: SentRecommendations :many
SELECT r.id, r.to_user, recommendation_name(r.to_user)::text AS to_name, r.note, r.created_at
FROM recommendations r
WHERE r.from_user = skein_user_id() AND r.item_id = @item_id::uuid
ORDER BY r.created_at DESC;

-- name: ReceivedRecommendations :many
-- Open recommendations for the caller, newest first. A watched title drops
-- out; so does one the caller can no longer see (the join on items).
SELECT sqlc.embed(i), r.id AS recommendation_id, r.note,
       r.created_at AS recommended_at, recommendation_name(r.from_user)::text AS from_name,
       r.party_id
FROM recommendations r
JOIN items i ON i.id = r.item_id
WHERE r.to_user = skein_user_id() AND r.dismissed_at IS NULL
  AND (r.party_id IS NULL OR party_open(r.party_id))
  AND (r.party_id IS NOT NULL OR NOT EXISTS (SELECT 1 FROM user_item_data d
                  WHERE d.user_id = skein_user_id() AND d.item_id = r.item_id AND d.played))
ORDER BY r.created_at DESC
LIMIT @max_rows::int;

-- name: DismissRecommendation :execrows
UPDATE recommendations SET dismissed_at = now()
WHERE id = @id::uuid AND to_user = skein_user_id() AND dismissed_at IS NULL;

-- name: WithdrawRecommendation :execrows
DELETE FROM recommendations WHERE id = @id::uuid AND from_user = skein_user_id();
