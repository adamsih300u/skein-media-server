package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// GetAdminTags returns the tags an admin set on an artist, album or track.
func (s *Server) GetAdminTags(ctx context.Context, req apitypes.GetAdminTagsRequestObject) (apitypes.GetAdminTagsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetAdminTags403JSONResponse(errBody(adminOnly)), nil
	}
	tags, err := s.Catalog.AdminTags(ctx, req.Id)
	switch {
	case errors.Is(err, catalog.ErrNotFound), errors.Is(err, catalog.ErrInvalid):
		return apitypes.GetAdminTags404JSONResponse(errBody("music item not found")), nil
	case err != nil:
		return nil, err
	}
	return apitypes.GetAdminTags200JSONResponse{Tags: tags}, nil
}

// SetAdminTags replaces the admin-set tags of an artist, album or track.
func (s *Server) SetAdminTags(ctx context.Context, req apitypes.SetAdminTagsRequestObject) (apitypes.SetAdminTagsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.SetAdminTags403JSONResponse(errBody(adminOnly)), nil
	}
	tags, err := s.Catalog.SetAdminTags(ctx, req.Id, req.Body.Tags)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.SetAdminTags404JSONResponse(errBody("music item not found")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.SetAdminTags400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.SetAdminTags200JSONResponse{Tags: tags}, nil
}

// musicBody maps tag info; nil for an item without any.
func musicBody(m catalog.MusicInfo, ok bool) *apitypes.MusicInfo {
	if !ok {
		return nil
	}
	b := apitypes.MusicInfo{
		Artist: m.Artist, AlbumArtist: m.AlbumArtist, Album: m.Album,
		Genres: append([]string{}, m.Genres...), Compilation: m.Compilation,
		DiscTotal: intp(m.DiscTotal), TrackTotal: intp(m.TrackTotal), Mbid: strp(m.Mbid),
	}
	if g := (apitypes.ReplayGain{
		TrackGain: m.RgTrackGain, TrackPeak: m.RgTrackPeak,
		AlbumGain: m.RgAlbumGain, AlbumPeak: m.RgAlbumPeak,
	}); g != (apitypes.ReplayGain{}) {
		b.ReplayGain = &g
	}
	return &b
}
