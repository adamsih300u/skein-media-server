# 0094. A collection is a named tag, shown in a Collections library

- Status: Accepted
- Date: 2026-12-26

## Context
People want to browse by theme, such as Christmas, across libraries. Items already carry tags. Most tags are access rules, so showing tags directly would expose them. A list kept by hand would go stale.

## Decision
An admin makes a collection from one tag and a name. Its titles are the movies and shows that carry the tag now, so it needs no upkeep.

- `collections` stores the name and the tag. A tag has at most one collection.
- `GET /libraries` adds one library of kind `collections` when the caller can see at least one collection. It has a fixed id, no folders and no scan. It follows the caller's layout like any library (ADR 0034). `manage=true` leaves it out.
- `GET /collections` lists what the library holds. `listItems` with `collectionId` lists one collection.
- A collection is visible when one of its titles is. The database enforces this, so a name never reveals hidden titles.
- The server draws the tiles of the library and of each collection (ADR 0033).
- Only admins see the tag behind a collection.

`collections` is a new value of `LibraryKind`. A client built before it can fail on an unknown value, so this raises the API level to 2 (ADR 0062). The server leaves the Collections library out for a client that sends level 1. The minimum client level stays 1.

## Consequences
- Tagging a title adds it to the collection at once, on every client.
- Tags with no collection stay hidden from people.
- Hand-picked collections and movie sets need a second kind of rule in this table.
- Jellyfin apps do not get collections yet.
