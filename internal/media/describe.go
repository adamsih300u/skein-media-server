package media

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// Facts is what Describe needs to know about an item. A track's parent is the
// album and a book part's is the book; the grandparent is the artist or author.
type Facts struct {
	Kind                              ItemKind
	ID                                uuid.UUID
	Name                              string
	Year, Index, ParentIndex          *int32
	SeriesID, ParentID                *uuid.UUID
	SeriesName, ParentName, GrandName string
}

// Describe is the headline for an item, the line under it and the item that
// has its picture. Now Playing and watch history share it.
func Describe(f Facts) (title, subtitle string, art *uuid.UUID) {
	switch f.Kind {
	case Episode:
		code := ""
		if f.ParentIndex != nil {
			code = "S" + strconv.Itoa(int(*f.ParentIndex))
		}
		if f.Index != nil {
			code += "E" + strconv.Itoa(int(*f.Index))
		}
		return f.SeriesName, JoinLine(code, f.Name), f.SeriesID
	case Track:
		return f.Name, JoinLine(f.GrandName, f.ParentName), f.ParentID
	case Part:
		return f.ParentName, f.GrandName, f.ParentID
	}
	if f.Year != nil {
		subtitle = strconv.Itoa(int(*f.Year))
	}
	return f.Name, subtitle, &f.ID
}

// JoinLine joins the non-empty parts of a subtitle.
func JoinLine(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " · ")
}
