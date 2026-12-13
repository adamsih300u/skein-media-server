package native

import (
	"context"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// ItemLetters returns where each first letter starts in the name-ordered
// list that listItems returns for the same filters.
func (s *Server) ItemLetters(ctx context.Context, req apitypes.ItemLettersRequestObject) (apitypes.ItemLettersResponseObject, error) {
	p := req.Params
	q := catalog.Query{LibraryID: p.LibraryId, PersonID: p.PersonId, Played: p.Played, Favorite: p.Favorite}
	if p.Kinds != nil {
		for _, k := range *p.Kinds {
			q.Kinds = append(q.Kinds, media.ItemKind(k))
		}
	}
	q.TopLevel = p.LibraryId != nil && len(q.Kinds) == 0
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
