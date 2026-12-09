# Skein project rules

Goal: a best-of-breed media server and client system, on par with Plex, Emby and Jellyfin.

## Code
- Keep files small.
- Type everything, following each language's best practices (strict TypeScript, Go types, Swift types).
- Anything that may be reused is shared, not copied, so clients and server cannot drift.
- New endpoints go into `api/openapi/skein.yaml` first; clients are generated from it (`make gen`).
- Licence is AGPL-3.0. Borrowed code carries its notice in `NOTICE`.

## Writing
For all text people read: screens, errors, API descriptions and docs.
- Say what it does, then what the reader must do. Cut background and reassurance.
- Short sentences, one idea each. Present tense, active voice, "you".
- Help under a heading is at most two sentences. Put settings in a list of label and value, and steps in a numbered list.
- State a risk once, where the reader acts on it.
- One term per thing everywhere. Match another app's labels exactly when telling the reader what to click there.
- Errors say what failed and what to do next.

## Decisions (ADRs)
- Every decision that is costly to reverse gets an ADR in `docs/adr/`. Copy `0000-template.md`.
- Number ADRs in order. Never edit an accepted ADR's decision: write a new one that supersedes it and mark the old one `Superseded by NNNN`.
- Write the ADR in the same commit as the change, or before it.
- Before reopening a settled question, read the ADR index in `docs/adr/README.md`.

## Client parity
- `docs/parity.md` is the feature matrix: one row per feature, one column per client (web, iOS, Android, TV).
- A feature is not done until its row is filled in for every client, either shipped or marked with a reason and an issue.
- Behaviour lives on the server where possible (opt-outs, rules, ranking), so clients stay thin and agree by construction.
- Clients use the generated API types and share design tokens; none hand-writes request or response shapes.
- Library tiles are drawn by the server (ADR 0033). A client shows the picture from `Library.imageTag` and adds only the library name. No client draws, crops or colors a tile.
