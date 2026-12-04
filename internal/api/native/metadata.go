package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// RescanLibraryMetadata queues a reread of .nfo files and a provider refetch.
func (s *Server) RescanLibraryMetadata(ctx context.Context, req apitypes.RescanLibraryMetadataRequestObject) (apitypes.RescanLibraryMetadataResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.RescanLibraryMetadata403JSONResponse(errBody(adminOnly)), nil
	}
	err := s.Catalog.RequestMetadataRescan(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.RescanLibraryMetadata404JSONResponse(errBody("library not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.RescanLibraryMetadata202Response{}, nil
}

// metadataBody maps resolved metadata; nil when there is nothing to show.
func metadataBody(m media.Metadata) *apitypes.ItemMetadata {
	if m.Empty() {
		return nil
	}
	b := apitypes.ItemMetadata{
		Overview: strp(m.Overview), Tagline: strp(m.Tagline), Studio: strp(m.Studio),
		ContentRating: strp(m.ContentRating), Premiered: strp(m.Premiered),
		Genres: append([]string{}, m.Genres...), Cast: make([]apitypes.Person, len(m.Cast)),
	}
	if m.Rating > 0 {
		r := float32(m.Rating)
		b.Rating = &r
	}
	for i, p := range m.Cast {
		b.Cast[i] = apitypes.Person{Name: p.Name, Role: strp(p.Role)}
	}
	return &b
}
