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
	Artist  ItemKind = "artist"
	Album   ItemKind = "album"
	Track   ItemKind = "track"
	Author  ItemKind = "author"
	Book    ItemKind = "book"
	Part    ItemKind = "part" // one audio file of a book
)

// Playable reports whether items of this kind map to a media file.
func (k ItemKind) Playable() bool { return k == Movie || k == Episode || k == Track || k == Part }

// IsMusic reports whether the kind belongs to a music library.
func (k ItemKind) IsMusic() bool { return k == Artist || k == Album || k == Track }

// IsAudio reports whether the kind is an audio file played on its own terms:
// a track or a book's part. Neither is subject to the viewing-time budget.
func (k ItemKind) IsAudio() bool { return k == Track || k == Part }

// IsBook reports whether the kind belongs to an audiobook library.
func (k ItemKind) IsBook() bool { return k == Author || k == Book || k == Part }

// Valid reports whether k is a known kind.
func (k ItemKind) Valid() bool {
	switch k {
	case Movie, Series, Season, Episode, Artist, Album, Track, Author, Book, Part:
		return true
	}
	return false
}

// LibraryKind decides how the scanner interprets a library's folders.
type LibraryKind string

const (
	Movies LibraryKind = "movies"
	Shows  LibraryKind = "shows"
	Music  LibraryKind = "music"

	Audiobooks LibraryKind = "audiobooks"
	// Videos are files with little metadata, such as home movies and web
	// shorts. Their items are movies, browsed by folder (ADR 0029).
	Videos LibraryKind = "videos"
	// Collections is the library the server adds to hold collections (ADR
	// 0094). It is never stored or scanned, so Valid leaves it out.
	Collections LibraryKind = "collections"
)

// Valid reports whether k is a kind an admin can create.
func (k LibraryKind) Valid() bool { return k == Movies || k == Shows || k == Music || k == Audiobooks || k == Videos }
