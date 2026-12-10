#!/usr/bin/env bash
# Builds the speech engine image (ADR 0027) for amd64 and pushes it as
# <image>-speech:latest. Workers run it beside them (ADR 0049).
set -euo pipefail
. "$(dirname "$0")/image-name.sh"
docker buildx create --use >/dev/null
docker buildx build docker/speech \
	--label "org.opencontainers.image.revision=$GITHUB_SHA" \
	--provenance=false \
	--tag "$image-speech:latest" \
	--push
