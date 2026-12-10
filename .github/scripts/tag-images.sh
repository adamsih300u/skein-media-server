#!/usr/bin/env bash
# Joins the per-architecture digests under $1 into the published tags.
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
}

publish default latest "sha-$short"
publish rockchip rockchip "rockchip-sha-$short"
publish speech speech "speech-sha-$short"
