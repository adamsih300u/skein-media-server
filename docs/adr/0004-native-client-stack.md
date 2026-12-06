# 0004. iOS client: native SwiftUI, built and shipped with Codemagic

- Status: Accepted
- Date: 2026-12-06

## Context
The iOS app needs first-class playback (AVPlayer, HLS, Picture in Picture, AirPlay, background audio) and must reach TestFlight without a Mac dev machine (the dev box is Linux).

## Decision
Build the iOS app in SwiftUI with AVFoundation. Use Codemagic for builds, signing and TestFlight upload. The API client is generated from `api/openapi/skein.yaml`. Design tokens come from one shared source.

## Consequences
Best playback behaviour and App Store fit. Costs a separate codebase, so `docs/parity.md` guards against drift. Revisit if a shared-UI toolkit can match native playback.
