package native

import (
	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// bookBody maps a book's metadata and series.
func bookBody(b catalog.BookDetail) *apitypes.BookInfo {
	series := make([]apitypes.BookSeriesRef, len(b.Series))
	for i, s := range b.Series {
		series[i] = apitypes.BookSeriesRef{Id: s.ID, Name: s.Name, Sequence: s.Sequence}
	}
	return &apitypes.BookInfo{
		Narrator: b.Narrator, Subtitle: strp(b.Subtitle), Publisher: strp(b.Publisher),
		Description: b.Description, Language: strp(b.Language),
		Genres: append([]string{}, b.Genres...), Series: series,
	}
}
