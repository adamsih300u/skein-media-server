// Package media holds the domain vocabulary shared by the scanner, the
// catalog, the native API and every compat adapter, so none of them invent
// their own spelling of an item kind or stream.
package media

// ItemKind is the type of a catalog item. Values match the items.kind column.
type ItemKind string

const (
	Movie   ItemKind = "movie"
	Series  ItemKind = "series"
	Season  ItemKind = "season"
	Episode ItemKind = "episode"
)

// Playable reports whether items of this kind map to a media file.
func (k ItemKind) Playable() bool { return k == Movie || k == Episode }

// Valid reports whether k is a known kind.
func (k ItemKind) Valid() bool {
	switch k {
	case Movie, Series, Season, Episode:
		return true
	}
	return false
}

// LibraryKind decides how the scanner interprets a library's folders.
type LibraryKind string

const (
	Movies LibraryKind = "movies"
	Shows  LibraryKind = "shows"
)

// Valid reports whether k is a known library kind.
func (k LibraryKind) Valid() bool { return k == Movies || k == Shows }
