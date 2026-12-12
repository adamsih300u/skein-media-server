-- Episodes keep TMDB guest stars (ADR 0069). Episodes fetched before this
-- have no cast, so mark their fetched layer due; the metadata worker asks
-- TMDB again and the credits trigger fills item_credits.
UPDATE item_metadata m
   SET fetched_at = NULL
  FROM items i
 WHERE i.id = m.item_id AND i.kind = 'episode';
