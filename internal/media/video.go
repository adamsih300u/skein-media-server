package media

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// fileYears are the ways a file name states a year, most certain first: a
// full date, "(1955)", or a leading "1965 - ". A file's own creation tag is
// not used: for rips and downloads it is the day the copy was made.
var fileYears = []*regexp.Regexp{
	regexp.MustCompile(`(?:^|\D)((?:19|20)\d\d)[-_. ]?(?:0[1-9]|1[0-2])[-_. ]?(?:0[1-9]|[12]\d|3[01])(?:\D|$)`),
	regexp.MustCompile(`\(((?:19|20)\d\d)\)`),
	regexp.MustCompile(`^((?:19|20)\d\d)(?: |$)`),
}

// FileYear is the year a video's file name states, or nil.
func FileYear(path string) *int32 {
	name := FileTitle(path)
	for _, re := range fileYears {
		if m := re.FindStringSubmatch(name); m != nil {
			return atoyear(m[1])
		}
	}
	return nil
}

func atoyear(s string) *int32 {
	n, err := strconv.Atoi(s)
	if err != nil {
		return nil
	}
	y := int32(n)
	return &y
}

// FileTitle is a file's name without folder or extension.
func FileTitle(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// VideoName is how a video is listed: what its .nfo says, else what its file
// name says. The scanner and the editor both use it.
func VideoName(path string, nfo Metadata) (name, sortName string, year *int32) {
	name = nfo.Title
	if name == "" {
		name = FileTitle(path)
	}
	sortName = SortName(name)
	if nfo.SortTitle != "" {
		sortName = strings.ToLower(nfo.SortTitle)
	}
	year = FileYear(path)
	switch {
	case nfo.Year > 0:
		year = &nfo.Year
	case len(nfo.Premiered) >= 4:
		year = atoyear(nfo.Premiered[:4])
	}
	return name, sortName, year
}
