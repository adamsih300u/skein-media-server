# 0062. The server and each client have their own version, and the API has a level

- Status: Accepted
- Date: 2026-12-11

## Context
Nothing links a client to the server it needs. The server version comes from `git describe` on a repository with no tags. `skein.yaml` says `0.5.0` and nothing reads it. The iOS version is edited by hand. Web and Roku have no version a person can see.

## Decision
Three kinds of version, each with one owner.

1. **Server.** SemVer. A git tag `server/vX.Y.Z` sets it. The build reads the tag and no file is edited by hand. The server image, workers, scanner and web client ship together and share this number.
2. **Client.** Each client has its own SemVer, set by a tag: `ios/vX.Y.Z`, `android/vX.Y.Z`, `tv/vX.Y.Z`, `roku/vX.Y.Z`. App-store build numbers come from CI and only rise. Web is part of the server image and carries the server version.
3. **API level.** One integer, `x-api-level` in `skein.yaml`. `make gen` writes it into every client and the server, so none hand-writes it. Adding an endpoint or an optional field keeps the level. A breaking change raises it and needs an ADR.

Compatibility is declared and the server enforces it.
- `GET /system/info` returns `version`, `apiLevel` and `minClientApiLevel`.
- A client sends `X-Skein-Client: <name>/<version>` and `X-Skein-Api-Level: <n>` on every call.
- The server answers 426 when `n` is below `minClientApiLevel`. The body tells the person to update the app. `GET /system/info` is exempt, so the client can show the message.
- A call with no header is allowed. Scripts and Jellyfin or Subsonic clients send none.
- A client that reads a higher `apiLevel` than it knows still works. A client that reads a lower level than it needs hides the features the server lacks.
- The server supports the current level and the one before it.

Bump rules.
- **MAJOR:** the API level rises, or an upgrade needs a manual step. A Postgres major upgrade counts (ADR 0061).
- **MINOR:** a new feature or endpoint.
- **PATCH:** fixes only.

Builds without a tag read `X.Y.Z-N-gHASH`, so a development build is never taken for a release. CI publishes release images from a tag only.

Every surface shows its version. Each client shows its own version, the server version and the API level in its About screen. Admin > Workers shows the version of each worker.

The server starts at `0.6.0`. `1.0.0` comes when API level 1 is frozen and parity is complete. iOS keeps `1.0.1`.

## Consequences
- A person can tell which client and server pair they run, and support can read it from any screen.
- An old client gets a clear message instead of a broken screen.
- Releases need a tag. The tag and the push are one act, so the push window (8 AM to 5 PM) applies.
- Raising `x-min-client-api-level` locks out old app builds. Do it only with an ADR.
- Web cannot be released apart from the server.
