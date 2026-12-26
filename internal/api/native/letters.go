package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
)

// ItemLetters returns where each first letter starts in the name-ordered
// list that listItems returns for the same filters.
func (s *Server) ItemLetters(ctx context.Context, req apitypes.ItemLettersRequestObject) (apitypes.ItemLettersResponseObject, error) {
	p := req.Params
	q := listFilter{Library: p.LibraryId, Person: p.PersonId, Collection: p.CollectionId, Genre: p.Genre,
		Kinds: p.Kinds, Played: p.Played, Favorite: p.Favorite}.query()
	list, err := s.Catalog.Letters(ctx, q)
	if err != nil {
		return nil, err
	}
	out := apitypes.ItemLetters200JSONResponse{Letters: make([]apitypes.LetterEntry, len(list))}
	for i, l := range list {
		out.Letters[i] = apitypes.LetterEntry{Letter: l.Letter, Offset: l.Offset}
	}
	return out, nil
}
