#!/usr/bin/env bash
# Signs the published images with cosign keyless signing (ADR 0090). Each
# multi-arch index that tag-images.sh wrote to $1/index-<target> gets a
# signature. Each per-architecture image gets its SBOM as a signed attestation.
set -euo pipefail
. "$(dirname "$0")/image-name.sh"
digests=$1

for file in "$digests"/index-*; do
	cosign sign --yes "$image@$(cat "$file")"
done

for dir in "$digests"/digest-*; do
	cosign attest --yes --type cyclonedx --predicate "$dir/sbom.json" "$image@$(cat "$dir/digest")"
done
