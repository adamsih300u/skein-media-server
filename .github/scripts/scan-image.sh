#!/usr/bin/env bash
# Scans the image whose digest is in $1/digest (ADR 0090). Fails on a critical
# vulnerability that has a fix, and writes its CycloneDX SBOM to $1/sbom.json.
# Needs ARCH and a registry login.
set -euo pipefail
. "$(dirname "$0")/image-name.sh"
dir=$1
ref="$image@$(cat "$dir/digest")"
# Trivy 0.77.0, pinned by digest.
trivy=aquasec/trivy@sha256:6c905f47039ccead7e05e9c452b9a880e02d5a410d7eb6b70fa71fd9f7f54a36

run() {
	docker run --rm \
		-v "$HOME/.docker/config.json:/root/.docker/config.json:ro" \
		-v "$RUNNER_TEMP/trivy:/root/.cache/trivy" \
		-v "$dir:/out" \
		"$trivy" image --quiet --platform "linux/$ARCH" "$@" "$ref"
}

mkdir -p "$RUNNER_TEMP/trivy"
run --scanners vuln --severity CRITICAL --ignore-unfixed --exit-code 1
run --format cyclonedx --output /out/sbom.json
