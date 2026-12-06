#!/bin/sh
# Copies the shared OpenAPI spec next to the generator config. The copy is
# gitignored; api/openapi/skein.yaml stays the only source of truth.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
cp "$here/../../api/openapi/skein.yaml" "$here/../Packages/SkeinKit/Sources/SkeinAPI/openapi.yaml"
echo "spec synced"
