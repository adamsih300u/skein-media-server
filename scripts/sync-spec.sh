#!/bin/sh
# Copy the shared OpenAPI spec into the iOS SkeinAPI target, where the
# swift-openapi-generator plugin reads it. The copy is gitignored.
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
cp "$root/api/openapi/skein.yaml" "$root/ios/Packages/SkeinKit/Sources/SkeinAPI/openapi.yaml"
