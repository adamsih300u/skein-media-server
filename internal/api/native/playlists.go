package native

import (
	"context"
	"errors"


	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

const (
	msgNoPlaylist = "playlist not found"
	msgReadOnly   = "you can see this playlist but not change it"
)

func playlistBody(p catalog.Playlist) apitypes.Playlist {
	return apitypes.Playlist{
		Id: p.ID, Name: p.Name, Description: p.Description, Share: apitypes.PlaylistShare(p.Share),
		Mine: p.Mine, CanEdit: p.CanEdit, OwnerName: p.OwnerName,
		TrackCount: p.TrackCount, DurationMs: p.DurationMs, UpdatedAt: p.UpdatedAt,
	}
}

// ListPlaylists lists the caller's playlists and those shared with them.
func (s *Server) ListPlaylists(ctx context.Context, _ apitypes.ListPlaylistsRequestObject) (apitypes.ListPlaylistsResponseObject, error) {
	list, err := s.Catalog.Playlists(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListPlaylists200JSONResponse, len(list))
	for i, p := range list {
		out[i] = playlistBody(p)
	}
	return out, nil
}

// CreatePlaylist makes a playlist for the caller.
func (s *Server) CreatePlaylist(ctx context.Context, req apitypes.CreatePlaylistRequestObject) (apitypes.CreatePlaylistResponseObject, error) {
	b := req.Body
	p, err := s.Catalog.CreatePlaylist(ctx, b.Name, val(b.Description), val(b.ItemIds))
	if errors.Is(err, catalog.ErrInvalid) {
		return apitypes.CreatePlaylist400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.CreatePlaylist201JSONResponse(playlistBody(p)), nil
}

// GetPlaylist returns a playlist with the tracks the caller may see.
func (s *Server) GetPlaylist(ctx context.Context, req apitypes.GetPlaylistRequestObject) (apitypes.GetPlaylistResponseObject, error) {
	v, err := s.Catalog.PlaylistByID(ctx, req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetPlaylist404JSONResponse(errBody(msgNoPlaylist)), nil
	}
	if err != nil {
		return nil, err
	}
	items := make([]catalog.Item, len(v.Tracks))
	for i, t := range v.Tracks {
		items[i] = t.Item
	}
	tags, err := s.Art.Tags(ctx, items)
	if err != nil {
		return nil, err
	}
	out := apitypes.PlaylistDetail{Playlist: playlistBody(v.Playlist), Entries: make([]apitypes.PlaylistEntry, len(v.Tracks))}
	for i, t := range v.Tracks {
		out.Entries[i] = apitypes.PlaylistEntry{EntryId: t.EntryID, Item: itemBody(t.Item, tags[t.Item.ID], v.UserData[t.Item.ID])}
	}
	return apitypes.GetPlaylist200JSONResponse(out), nil
}

// UpdatePlaylist renames, describes or shares a playlist; owner only.
func (s *Server) UpdatePlaylist(ctx context.Context, req apitypes.UpdatePlaylistRequestObject) (apitypes.UpdatePlaylistResponseObject, error) {
	b := req.Body
	var share *string
	if b.Share != nil {
		v := string(*b.Share)
		share = &v
	}
	p, err := s.Catalog.UpdatePlaylist(ctx, req.Id, b.Name, b.Description, share)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.UpdatePlaylist404JSONResponse(errBody(msgNoPlaylist)), nil
	case errors.Is(err, catalog.ErrReadOnly):
		return apitypes.UpdatePlaylist403JSONResponse(errBody(msgReadOnly)), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.UpdatePlaylist400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.UpdatePlaylist200JSONResponse(playlistBody(p)), nil
}

// DeletePlaylist deletes a playlist; owner only.
func (s *Server) DeletePlaylist(ctx context.Context, req apitypes.DeletePlaylistRequestObject) (apitypes.DeletePlaylistResponseObject, error) {
	switch err := s.Catalog.DeletePlaylist(ctx, req.Id); {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.DeletePlaylist404JSONResponse(errBody(msgNoPlaylist)), nil
	case errors.Is(err, catalog.ErrReadOnly):
		return apitypes.DeletePlaylist403JSONResponse(errBody(msgReadOnly)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.DeletePlaylist204Response{}, nil
}

// AddPlaylistEntries appends the tracks the caller can see.
func (s *Server) AddPlaylistEntries(ctx context.Context, req apitypes.AddPlaylistEntriesRequestObject) (apitypes.AddPlaylistEntriesResponseObject, error) {
	n, err := s.Catalog.AddToPlaylist(ctx, req.Id, req.Body.ItemIds)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.AddPlaylistEntries404JSONResponse(errBody(msgNoPlaylist)), nil
	case errors.Is(err, catalog.ErrReadOnly):
		return apitypes.AddPlaylistEntries403JSONResponse(errBody(msgReadOnly)), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.AddPlaylistEntries400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.AddPlaylistEntries200JSONResponse{Added: int(n)}, nil
}

// OrderPlaylistEntries moves the named entries to the front.
func (s *Server) OrderPlaylistEntries(ctx context.Context, req apitypes.OrderPlaylistEntriesRequestObject) (apitypes.OrderPlaylistEntriesResponseObject, error) {
	switch err := s.Catalog.OrderPlaylist(ctx, req.Id, req.Body.EntryIds); {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.OrderPlaylistEntries404JSONResponse(errBody(msgNoPlaylist)), nil
	case errors.Is(err, catalog.ErrReadOnly):
		return apitypes.OrderPlaylistEntries403JSONResponse(errBody(msgReadOnly)), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.OrderPlaylistEntries400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.OrderPlaylistEntries204Response{}, nil
}

// RemovePlaylistEntry deletes one entry.
func (s *Server) RemovePlaylistEntry(ctx context.Context, req apitypes.RemovePlaylistEntryRequestObject) (apitypes.RemovePlaylistEntryResponseObject, error) {
	switch err := s.Catalog.RemoveFromPlaylist(ctx, req.Id, req.EntryId); {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.RemovePlaylistEntry404JSONResponse(errBody(msgNoPlaylist)), nil
	case errors.Is(err, catalog.ErrReadOnly):
		return apitypes.RemovePlaylistEntry403JSONResponse(errBody(msgReadOnly)), nil
	case err != nil:
		return nil, err
	}
	return apitypes.RemovePlaylistEntry204Response{}, nil
}

// GetPlaylistShares lists who a playlist is shared with; owner only.
func (s *Server) GetPlaylistShares(ctx context.Context, req apitypes.GetPlaylistSharesRequestObject) (apitypes.GetPlaylistSharesResponseObject, error) {
	list, err := s.Catalog.PlaylistShares(ctx, req.Id)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.GetPlaylistShares404JSONResponse(errBody(msgNoPlaylist)), nil
	case errors.Is(err, catalog.ErrReadOnly):
		return apitypes.GetPlaylistShares403JSONResponse(errBody("only the owner sees who it is shared with")), nil
	case err != nil:
		return nil, err
	}
	out := make(apitypes.GetPlaylistShares200JSONResponse, len(list))
	for i, sh := range list {
		out[i] = apitypes.PlaylistGrant{UserId: sh.UserID, Name: sh.Name, CanEdit: sh.CanEdit}
	}
	return out, nil
}

// SetPlaylistShares replaces who a playlist is shared with; owner only.
func (s *Server) SetPlaylistShares(ctx context.Context, req apitypes.SetPlaylistSharesRequestObject) (apitypes.SetPlaylistSharesResponseObject, error) {
	shares := make([]catalog.Share, len(*req.Body))
	for i, g := range *req.Body {
		shares[i] = catalog.Share{UserID: g.UserId, CanEdit: val(g.CanEdit)}
	}
	switch err := s.Catalog.SetPlaylistShares(ctx, req.Id, shares); {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.SetPlaylistShares404JSONResponse(errBody(msgNoPlaylist)), nil
	case errors.Is(err, catalog.ErrReadOnly):
		return apitypes.SetPlaylistShares403JSONResponse(errBody("only the owner can share a playlist")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.SetPlaylistShares400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case err != nil:
		return nil, err
	}
	return apitypes.SetPlaylistShares204Response{}, nil
}

// ListShareableUsers lists the other accounts a playlist can go to.
func (s *Server) ListShareableUsers(ctx context.Context, _ apitypes.ListShareableUsersRequestObject) (apitypes.ListShareableUsersResponseObject, error) {
	list, err := s.Catalog.ShareableUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make(apitypes.ListShareableUsers200JSONResponse, len(list))
	for i, u := range list {
		out[i] = apitypes.PlaylistGrantInput{UserId: u.UserID, Name: &u.Name}
	}
	return out, nil
}


