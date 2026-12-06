# 0005. People and credits as tables

- Status: Accepted
- Date: 2026-12-06

## Context
Cast lived inside the `item_metadata` jsonb as name and role. It had no identity, so the same actor in two films was two unrelated strings. Portraits, person pages and Wrapped's most-watched star need one row per person. Music artists and book authors are already `items` (kinds `artist` and `author`) with row-level security, tags and images.

## Decision
- `people` holds one row per person, matched on a lowercase name key. Optional `tmdb_id`, `mbid`, `birth_year` and `bio` columns are reserved for provider matches.
- `item_credits` links an item to a person with a `role` (actor, director, writer, narrator), a character name and a billing `ord`.
- A trigger on `item_metadata` rebuilds an item's credits from its cast, so the scanner and any provider fetch feed it the same way. The jsonb cast stays as the source and as a read fallback.
- Credits follow item visibility through row-level security. A person is visible only while one of their credits is, so filmographies never reveal hidden titles.
- Portraits live in `person_images`, beside `item_images`.
- Artists and authors stay as items. A person who is both an actor and an author has two unlinked records until a nullable `person_id` link is added to those items.

## Consequences
Wrapped's star slide, person pages and portraits become plain joins. Two different people with the same name merge until a provider id splits them, which needs no schema change. Narrators move into credits in a later change.
