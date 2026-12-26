# 0093. A Genre panel narrows a library list

- Status: Accepted
- Date: 2026-12-26

## Context
Movies and TV shows can be sorted and jumped through by letter, but not narrowed. Genres sit in three metadata layers as JSON, so a list cannot filter on them quickly. Each client would otherwise build its own genre list.

## Decision
Each client gets a Genre panel that opens from the letter side of a Movies or TV shows list. The server builds what it holds.

- `GET /items/filters` returns the genres of a list, A to Z with counts, and the collections with titles in it (ADR 0094). It counts only titles the caller may see.
- `listItems` and `itemLetters` take `genre` and `collectionId`. Letters, total and sort order apply to the shorter list.
- The panel offers All, then genres, then collections. One choice applies at a time.
- `item_genres` holds one row per title and genre. A trigger fills it from `item_metadata`: the edited layer wins, then the NFO, then the provider.
- `skein_genre_names` folds other spellings into one name, such as Kids into Children and Action & Adventure into both genres. The NFO file keeps its own text.
- A client hides the panel when the server returns no genres and no collections.

## Consequences
- Every client shows the same names, order and counts.
- A new spelling needs a new migration that replaces the function and refills the table.
- Picking several genres at once needs a change to the API.
- Jellyfin apps do not get genre filters from this.
