package scanner

import (
	"regexp"
	"strings"
)

// extraSuffixRe matches the Plex/Jellyfin/Emby naming for bonus content that
// sits beside a feature: "Heat (1995)-trailer.mkv", "Heat-behindthescenes.mkv".
// The hyphen is required, so titles like "The.Big.Short" are never mistaken
// for extras.
var extraSuffixRe = regexp.MustCompile(`(?i)-(trailer|sample|scene|clip|interview|behindthescenes|deleted|deletedscene|featurette|short|other|bloopers|gag ?reel|outtakes|extra)$`)

// isExtra reports whether a file name (without extension) is bonus content
// rather than a main feature or episode.
func isExtra(base string) bool {
	return extraSuffixRe.MatchString(strings.TrimSpace(base)) || strings.Contains(strings.ToLower(base), "sample")
}
