# 0028. The Roku app is typed BrighterScript on the native API

- Status: Accepted
- Date: 2026-12-08

## Context
Skein needs its own TV client. Roku apps are written in BrightScript, which
has no useful type checking. Jellyfin's Roku app is GPL-2.0, so Skein does
not copy from it.

## Decision
`roku/` holds a SceneGraph app written in BrighterScript, using the native API
and code sign-in (ADR 0019). Its API types and paths are generated from
`skein.yaml`, and its colors from the web client.

- BrighterScript is pinned to a 1.0 alpha: the 0.x releases do not check
  field names or types against interfaces.
- You sideload the app on a Roku in developer mode. It is not in the Roku
  Channel Store.
- The session token goes in the `Authorization` header, including for video.

## Consequences
A wrong field name or request body fails the build. An alpha compiler may
change under us, so the version moves only on purpose. Each Roku needs
developer mode and holds one sideloaded app at a time.
