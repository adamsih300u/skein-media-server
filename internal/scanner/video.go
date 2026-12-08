package scanner

import (
	"regexp"
	"strconv"

	"github.com/adamsih300u/skein/internal/media"
)

// fileDate finds a date in a file name: 2004-12-25, 20041225, 2004.12.25.
var fileDate = regexp.MustCompile(`(?:^|\D)((?:19|20)\d\d)[-_. ]?(?:0[1-9]|1[0-2])[-_. ]?(?:0[1-9]|[12]\d|3[01])(?:\D|$)`)

// videoEntry names a video exactly as its file is named. Movie-style cleanup
// would drop brackets and words that are part of these titles.
func videoEntry(f file) entry {
	name := media.FileTitle(f.path)
	var year *int32
	if m := fileDate.FindStringSubmatch(name); m != nil {
		year = parseYear(m[1])
	}
	return entry{file: f, kind: media.Movie, name: name, year: year}
}

// createdYear reads the recording year from the container's tags. Tools write
// 1904 or 1970 when they do not know, so those count as unknown.
func createdYear(tags map[string]string) *int32 {
	v := tags["creation_time"]
	if len(v) < 4 {
		return nil
	}
	if y := parseYear(v[:4]); y != nil && *y > 1970 {
		return y
	}
	return nil
}

func parseYear(s string) *int32 {
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	y := int32(n)
	return &y
}
