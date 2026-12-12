package media

import "slices"

// Person is one credited cast member.
type Person struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
	// TMDBID is the person's id at TMDB, kept so a lookup needs no name search (ADR 0068).
	TMDBID string `json:"tmdbId,omitempty"`
}

// Metadata is the descriptive text of an item. The same shape holds what an
// .nfo file says and what an online provider returns, so the two merge field
// by field.
type Metadata struct {
	// Title, SortTitle and Year name a video (ADR 0029). Other libraries
	// take names from paths and ignore them.
	Title     string `json:"title,omitempty"`
	SortTitle string `json:"sort_title,omitempty"`
	Year      int32  `json:"year,omitempty"`

	Overview      string   `json:"overview,omitempty"`
	Tagline       string   `json:"tagline,omitempty"`
	Genres        []string `json:"genres,omitempty"`
	Studio        string   `json:"studio,omitempty"`
	Rating        float64  `json:"rating,omitempty"` // community score, 0-10
	ContentRating string   `json:"content_rating,omitempty"`
	Premiered     string   `json:"premiered,omitempty"` // YYYY-MM-DD
	Cast          []Person `json:"cast,omitempty"`
	// Tags are lowercase NFO <tag> values; they drive per-user allow/block.
	Tags []string `json:"tags,omitempty"`
}

// Empty reports whether nothing is known.
func (m Metadata) Empty() bool {
	return m.Overview == "" && m.Tagline == "" && len(m.Genres) == 0 && m.Studio == "" &&
		m.Rating == 0 && m.ContentRating == "" && m.Premiered == "" && len(m.Cast) == 0 && len(m.Tags) == 0
}

// Merge fills m's empty fields from o. A field m already has is never replaced.
func (m Metadata) Merge(o Metadata) Metadata {
	fill(&m.Title, o.Title)
	fill(&m.SortTitle, o.SortTitle)
	if m.Year == 0 {
		m.Year = o.Year
	}
	fill(&m.Overview, o.Overview)
	fill(&m.Tagline, o.Tagline)
	fill(&m.Studio, o.Studio)
	fill(&m.ContentRating, o.ContentRating)
	fill(&m.Premiered, o.Premiered)
	if m.Rating == 0 {
		m.Rating = o.Rating
	}
	if len(m.Genres) == 0 {
		m.Genres = slices.Clone(o.Genres)
	}
	if len(m.Cast) == 0 {
		m.Cast = slices.Clone(o.Cast)
	}
	if len(m.Tags) == 0 {
		m.Tags = slices.Clone(o.Tags)
	}
	return m
}

func fill(dst *string, v string) {
	if *dst == "" {
		*dst = v
	}
}

// MetadataSource says which side wins when both an .nfo file and an online
// provider describe an item. The loser still fills fields the winner lacks,
// except in the *only modes, which ignore the other side entirely.
type MetadataSource string

const (
	MetaNFOFirst   MetadataSource = "nfo_first"
	MetaFetchFirst MetadataSource = "fetch_first"
	MetaNFOOnly    MetadataSource = "nfo_only"
	MetaFetchOnly  MetadataSource = "fetch_only"
)

// Valid reports whether s is a known choice.
func (s MetadataSource) Valid() bool {
	switch s {
	case MetaNFOFirst, MetaFetchFirst, MetaNFOOnly, MetaFetchOnly:
		return true
	}
	return false
}

// UsesFetch reports whether this choice ever asks an online provider.
func (s MetadataSource) UsesFetch() bool { return s != MetaNFOOnly }

// UsesNFO reports whether this choice ever reads an .nfo file's text.
func (s MetadataSource) UsesNFO() bool { return s != MetaFetchOnly }

// Resolve picks what to show for an item from its two layers.
func (s MetadataSource) Resolve(nfo, fetched Metadata) Metadata {
	switch s {
	case MetaFetchFirst:
		return fetched.Merge(nfo)
	case MetaNFOOnly:
		return nfo
	case MetaFetchOnly:
		return fetched
	default:
		return nfo.Merge(fetched)
	}
}
