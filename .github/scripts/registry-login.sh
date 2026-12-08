#!/usr/bin/env bash
# Signs Docker in to GitHub's registry with the workflow token in $TOKEN.
set -euo pipefail
echo "$TOKEN" | docker login ghcr.io -u "$GITHUB_ACTOR" --password-stdin
