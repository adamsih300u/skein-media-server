# 0006. iOS player: AVPlayer, server-planned playback, power-aware by rule

- Status: Accepted
- Date: 2026-12-06

## Context
The iOS app must play everything the server holds, in portrait and landscape,
without wasting battery. Apple devices decode H.264, HEVC and (newer chips) AV1
in hardware through VideoToolbox, but only inside containers AVPlayer opens
(MP4, MOV, HLS). Other clients (Android, TV) will face the same questions and
must not drift from iOS.

## Decision
- Playback uses AVPlayer, so decoding stays on the device's media engine. No
  software player is bundled.
- The server decides how to play each item (`POST /items/{id}/playback`). The
  app sends what the device decodes in hardware (`DeviceCapabilities`) and the
  server converts only the stream that is not supported: remux for the
  container, encode for a codec or audio the device lacks.
- Power rules live in SkeinCore (`PowerPolicy`), not in views. They take Low
  Power Mode, thermal state, expensive and constrained networks and return
  buffer length, bit-rate cap, picture-height cap, progress interval and
  whether to prefetch the next item. The same rules can be reused by tvOS.
- Progress reports (`ProgressReporter`), subtitle cues (`CueTimeline`) and
  track labels (`TrackOption`) are also in SkeinCore, with tests that run on
  Linux. SwiftUI views stay thin.
- Video draws through AVPlayerLayer, and the layer releases the player while
  the app is in the background. Audio continues, with lock screen controls.
- Layout: portrait stacks picture over controls; landscape is full screen with
  controls that hide while playing.

## Consequences
- Matroska, WebM and other containers always go through the server (remux is
  cheap, no re-encode).
- Any new power rule is a change to SkeinCore with a test, and applies to every
  Apple client at once.
- SwiftUI code cannot be compiled on the Linux dev box; it is checked by the
  Codemagic build and on a device.
- Picture-in-Picture and AirPlay route pickers are not included yet.
