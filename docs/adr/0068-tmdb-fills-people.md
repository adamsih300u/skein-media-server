# 0068. TMDB fills actor photos and bios

- Status: Accepted
- Date: 2026-12-12

## Context
ADR 0053 sets the person page and the sources. Nothing calls the sources yet. People have a name and credits, and no photo or bio. The cast fetch keeps only a name and a role, so a lookup must search by name.

## Decision
- **Id kept.** The cast fetch keeps TMDB's person id in the cast entry (`tmdbId`). The credits trigger copies it to `people.tmdb_id` when that is empty.
- **Job.** A background job on the catalog role looks up one person at a time.
  - It uses `people.tmdb_id`, or a name search that accepts only an exact name match.
  - It writes the bio, birth year and photo, and skips a locked bio or locked photo.
  - It sets `lookup_state` to `done`, or to `none` when TMDB has no match.
  - A network or server error leaves the person pending. The lease expires after ten minutes.
- **Order.** People with the most credits come first. The scope setting from ADR 0053 decides who is eligible.
- **Photo.** The job stores TMDB's 500 px photo under `<data>/metadata/people/`. `GET /people/{id}/image` serves it and needs no token, like item images. `PersonDetail.imageTag` is the cache tag.
- **Bio credit.** A TMDB bio carries `bioSource` with the name `TMDB` and the link to the person's TMDB page.
- **Not in this change.** Photos in Wrapped (the top star is a text insight with no person id), TMDB crew (directors, writers), MusicBrainz, Wikipedia, Open Library, fanart.tv and the admin photo replace.

## Consequences
Web, iOS and Roku show the same photo and bio from one endpoint. The job sends a person's name to TMDB only when the TMDB switch is on. Two people with the same name still share one row. The `tmdb_id` of the first match wins.
