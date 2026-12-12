# 0069. Episodes take TMDB guest stars as cast

- Status: Accepted
- Date: 2026-12-12

## Context
ADR 0068 fills people from TMDB. Movies and series have cast. Episodes have none, so a guest star has no credit and no person page entry.

TMDB's season response lists `guest_stars` for each episode. Skein already fetches that response once per season.

## Decision
- **Guest stars.** The episode lookup keeps `guest_stars` as the episode's cast, with each TMDB person id. The credits trigger and the lookup job from ADR 0068 handle them unchanged.
- **Regulars.** The series' cast stays on the series page. An episode lists its guest stars only.
- **Existing episodes.** Migration 0051 marks every episode's fetched metadata as due. The metadata worker fetches it again.
- **Job scope.** The two-credit rule from ADR 0053 stays. A guest with one credit has no photo or bio.
- **Not in this change.** TMDB crew (directors and writers).

## Consequences
Clients need no change: they show `metadata.cast` for any item. The refetch makes about one TMDB call per season. It runs in the background at the metadata worker's pace.
