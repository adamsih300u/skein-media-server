#!/usr/bin/env bash
# Builds one target for this runner's architecture through `make image` (the
# same key handling as a local build), pushes it untagged and writes its
# digest to $1/digest. Needs TARGET and ARCH.
set -euo pipefail
. "$(dirname "$0")/image-name.sh"
out=$1
cache="$image:cache-$TARGET-$ARCH"
meta=$(mktemp)

docker buildx create --use >/dev/null
flags=(
	--target "$TARGET"
	--label "org.opencontainers.image.revision=$GITHUB_SHA"
	--cache-from "type=registry,ref=$cache"
	--cache-to "type=registry,ref=$cache,mode=max"
	--provenance=false
	--output "type=image,name=$image,push-by-digest=true,name-canonical=true,push=true"
	--metadata-file "$meta"
)
make image DOCKER_BUILD="docker buildx build" IMAGE= BUILD_FLAGS="${flags[*]}"

mkdir -p "$out"
jq -er '."containerimage.digest"' "$meta" > "$out/digest"
