# 0070. One native Kotlin app serves Fire TV, Android TV and Google TV

- Status: Accepted
- Date: 2026-12-12

## Context
Skein has web, iOS and Roku clients. It has no Android client.

Fire TV runs Fire OS, which is Android underneath, and installs APKs. Onn streaming boxes run Google TV, which is Android TV. One APK runs on both.

Amazon's newer devices run Vega OS, which needs a React Native app. No device the owner has runs it.

Phones and tablets share the Android platform but need other layouts. They wait.

## Decision
1. One Android app, written in Kotlin, serves Fire TV, Android TV and Google TV. It lives in `android/`.
2. The UI uses Jetpack Compose with the TV libraries (`androidx.tv`). Playback uses Media3 ExoPlayer.
3. The API client is generated from `api/openapi/skein.yaml` by `make gen`. The app writes no request or response shape by hand.
4. Behaviour stays on the server. The app shows what the server decides, as the other clients do.
5. The TV app is the first target. A phone layout is a later ADR.
6. The app version comes from the `android/vX.Y.Z` tag (ADR 0062). The `tv/` tag stays unused.
7. A first build installs by ADB over the network. A store listing is a later ADR.
8. The build runs in Docker from a published Android SDK image, as Go does. The repository builds no toolchain image.
9. Vega OS is not supported.

## Consequences
- One codebase fills the Android and TV columns of `docs/parity.md` for these devices. Roku keeps its own entries in the TV column.
- Fire Stick 4K and Onn devices need no developer account for ADB installs.
- A store release needs an Amazon or Google developer account and a review. Each is a new ADR.
- A phone layout later reuses the API client, models and player code.
- Vega OS devices cannot run Skein until a React Native client exists.
- Nothing runs on a device from the dev machine. Each build needs a check on the Fire Stick and the Onn.
