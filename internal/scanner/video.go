package scanner

import "github.com/adamsih300u/skein/internal/media"

// videoEntry names a video exactly as its file is named. Movie-style cleanup
// would drop brackets and words that are part of these titles.
func videoEntry(f file) entry {
	return entry{file: f, kind: media.Movie, name: media.FileTitle(f.path), year: media.FileYear(f.path)}
}
