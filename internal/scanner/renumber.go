package scanner

import "github.com/adamsih300u/skein/internal/media"

// renumbered reports whether an unchanged episode file now parses to a
// different season or episode than the catalog holds, as after a parser fix.
// Such a file is written again. A store that reports no season (an older
// server) never triggers a rewrite, so mixed versions do not rescan everything.
func renumbered(old existing, e entry) bool {
	if e.kind != media.Episode || old.season == nil {
		return false
	}
	return !sameInt(old.season, e.season) || !sameInt(old.index, e.episode)
}

func sameInt(a, b *int32) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
