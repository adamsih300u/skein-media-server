# 0053. One person page with fetched photos and bios

- Status: Accepted
- Date: 2026-12-10

## Context
`people` has 19,756 rows. `person_images` is empty and no person has a bio. `getPerson` returns an id and a name. Music artists and book authors are items, not people (ADR 0005), so an actor who also records albums has two unlinked records.

Fetching sends a person's name to a third party. TMDB and fanart.tv are already in use. MusicBrainz, Wikipedia and Open Library are new.

## Decision
- **One page.** Actors, directors, writers, narrators, artists and authors open the same `PersonDetail`: photo, bio and titles. Titles come from `listItems` with `personId`.
- **Link.** Items of kind `artist` and `author` get a nullable `person_id`. `listItems` with `personId` returns credited titles and the person's own artist or author items.
- **Sources.** The server fills `people` in a background job.
  - TMDB: photo, bio, birth year and `tmdb_id` for film and TV people.
  - MusicBrainz: `mbid` for musicians. fanart.tv: the photo by `mbid`. Wikipedia: the bio, found through the MusicBrainz link.
  - Open Library: photo and bio for authors.
- **Admin control.** Each source has its own switch in the admin provider settings. TMDB and fanart.tv keep their current state. MusicBrainz, Wikipedia and Open Library start off.
- **Scope.** The job starts with people who have two or more credits and people who appear in Wrapped. An admin setting widens it to everyone.
- **Edits.** An admin can edit the bio and replace the photo. An edit sets a lock, and the job skips locked fields (ADR 0020).
- **Credit line.** A Wikipedia bio carries its source name, link and licence (CC BY-SA 4.0) in `PersonDetail.bioSource`. Clients show it under the bio. `NOTICE` lists the licence.
- **Wrapped.** The top artist and top star entries carry `imageTag`. A client shows the photo when the tag is set and the text alone when it is not.

## Consequences
A person's page, photo and bio come from the server, so web, iOS and Roku agree by construction. A person with the same name as another still merges until a provider id splits them (ADR 0005). The job adds outbound calls to three hosts, each behind the `netguard` address guard and its own switch. Roku needs a person page. Its parity row is filled with an issue until then.
