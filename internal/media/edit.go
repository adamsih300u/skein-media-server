package media

import "slices"

// MetadataEdit is what an admin changed of an item's descriptive text. A set
// field replaces both the .nfo and the provider value, even when empty.
type MetadataEdit struct {
	Overview      *string   `json:"overview,omitempty"`
	Tagline       *string   `json:"tagline,omitempty"`
	Genres        *[]string `json:"genres,omitempty"`
	Studio        *string   `json:"studio,omitempty"`
	Rating        *float64  `json:"rating,omitempty"`
	ContentRating *string   `json:"content_rating,omitempty"`
	Premiered     *string   `json:"premiered,omitempty"`
}

// Apply lays the edited fields over m.
func (e MetadataEdit) Apply(m Metadata) Metadata {
	set(&m.Overview, e.Overview)
	set(&m.Tagline, e.Tagline)
	set(&m.Studio, e.Studio)
	set(&m.Rating, e.Rating)
	set(&m.ContentRating, e.ContentRating)
	set(&m.Premiered, e.Premiered)
	if e.Genres != nil {
		m.Genres = slices.Clone(*e.Genres)
	}
	return m
}

// ItemEdit is everything an admin can change about one item.
type ItemEdit struct {
	Name     *string
	SortName *string
	Year     *int32
	MetadataEdit
}
