package media

import (
	"path/filepath"
	"strconv"
	"strings"
)

// FileTitle is a file's name without folder or extension.
func FileTitle(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// VideoName is how a video is listed: what its .nfo says, else its file name
// and the year already known. The scanner and the editor both use it.
func VideoName(path string, year *int32, nfo Metadata) (name, sortName string, outYear *int32) {
	name = nfo.Title
	if name == "" {
		name = FileTitle(path)
	}
	sortName = SortName(name)
	if nfo.SortTitle != "" {
		sortName = strings.ToLower(nfo.SortTitle)
	}
	switch {
	case nfo.Year > 0:
		year = &nfo.Year
	case len(nfo.Premiered) >= 4:
		if n, err := strconv.Atoi(nfo.Premiered[:4]); err == nil {
			y := int32(n)
			year = &y
		}
	}
	return name, sortName, year
}
