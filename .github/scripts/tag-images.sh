#!/usr/bin/env bash
# Joins the per-architecture digests under $1 into the published tags, and
# writes each target's index digest to $1/index-<target> for signing.
set -euo pipefail
. "$(dirname "$0")/image-name.sh"
digests=$1
short=${GITHUB_SHA::7}

# publish TARGET TAG...: one multi-arch manifest under every tag.
publish() {
	local target=$1 file tag
	local refs=() tags=()
	shift
	for file in "$digests"/digest-"$target"-*/digest; do
		refs+=("$image@$(cat "$file")")
	done
	for tag in "$@"; do tags+=(-t "$image:$tag"); done
	docker buildx imagetools create "${tags[@]}" "${refs[@]}"
	docker buildx imagetools inspect "$image:$1" --format '{{json .Manifest.Digest}}' |
		tr -d '"' > "$digests/index-$target"
}

publish default latest "sha-$short"
publish rockchip rockchip "rockchip-sha-$short"
publish speech speech "speech-sha-$short"
