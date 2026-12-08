package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// GetMusicTags returns an album's or track's file tags.
func (s *Server) GetMusicTags(ctx context.Context, req apitypes.GetMusicTagsRequestObject) (apitypes.GetMusicTagsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetMusicTags403JSONResponse(errBody(adminOnly)), nil
	}
	st, err := s.Catalog.MusicTags(manage(ctx), req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetMusicTags404JSONResponse(errBody("album or track not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetMusicTags200JSONResponse(musicTagBody(st)), nil
}

// WriteMusicTags queues a tag write.
func (s *Server) WriteMusicTags(ctx context.Context, req apitypes.WriteMusicTagsRequestObject) (apitypes.WriteMusicTagsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.WriteMusicTags403JSONResponse(errBody(adminOnly)), nil
	}
	b := req.Body
	st, err := s.Catalog.WriteMusicTags(manage(ctx), req.Id, media.MusicEdit{
		Title: b.Title, Artist: b.Artist, AlbumArtist: b.AlbumArtist, Album: b.Album,
		TitleSort: b.TitleSort, AlbumSort: b.AlbumSort,
		Track: int32p(b.TrackNumber), Disc: int32p(b.DiscNumber), Year: int32p(b.Year),
		Genres: b.Genres, Compilation: b.Compilation,
	})
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.WriteMusicTags404JSONResponse(errBody("album or track not found")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.WriteMusicTags400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, catalog.ErrConflict):
		return apitypes.WriteMusicTags409JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.WriteMusicTags202JSONResponse(musicTagBody(st)), nil
}

func int32p(v *int) *int32 {
	if v == nil {
		return nil
	}
	n := int32(*v)
	return &n
}

func musicTagBody(st catalog.MusicTagState) apitypes.MusicTagState {
	c := st.Current
	out := apitypes.MusicTagState{
		Tracks: st.Tracks, Writable: st.Blocked == "", Reason: st.Blocked,
		Current: apitypes.MusicTagEdit{
			Title: c.Title, Artist: c.Artist, AlbumArtist: c.AlbumArtist, Album: c.Album,
			TitleSort: c.TitleSort, AlbumSort: c.AlbumSort,
			TrackNumber: intp(c.Track), DiscNumber: intp(c.Disc), Year: intp(c.Year),
			Genres: c.Genres, Compilation: c.Compilation,
		},
	}
	if j := st.Job; j != nil {
		out.Job = &apitypes.MusicTagJob{
			State: apitypes.MusicTagJobState(j.State), Error: j.Error,
			FilesTotal: int(j.FilesTotal), FilesDone: int(j.FilesDone),
		}
	}
	return out
}
