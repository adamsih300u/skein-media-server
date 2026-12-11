# Release

A tag sets each version (ADR 0062). Tagging and pushing are one act, so the push window (8 AM to 5 PM) applies.

## Server

1. Move the `Unreleased` entries in `CHANGELOG.md` under the new version. Commit.
2. Check that `make vet`, `make test` and `make test-db` pass.
3. Run `git tag server/vX.Y.Z`.
4. Push the commit and the tag after 5 PM.

CI builds and publishes the images. The version in the image is `X.Y.Z`.

## Client

1. Check the client's row in `docs/parity.md`.
2. Run `git tag ios/vX.Y.Z` or `git tag roku/vX.Y.Z`.
3. Push the tag after 5 PM.

Codemagic builds iOS from its tag. Roku reads its tag in `make roku`.

## API level

1. Raise `x-api-level` in `api/openapi/skein.yaml` for a breaking change. Write an ADR first.
2. Run `make gen`.
3. Raise `x-min-client-api-level` only when you must lock out old apps. Write an ADR first.

Check a build with `sh scripts/version.sh`.
