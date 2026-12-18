package native

import (
	"context"
	"errors"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/artwork"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// GetLibraryOptions returns a library's scan, metadata and artwork settings.
func (s *Server) GetLibraryOptions(ctx context.Context, req apitypes.GetLibraryOptionsRequestObject) (apitypes.GetLibraryOptionsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetLibraryOptions403JSONResponse(errBody(adminOnly)), nil
	}
	o, err := s.Catalog.LibraryOptions(manage(ctx), req.Id)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.GetLibraryOptions404JSONResponse(errBody("library not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetLibraryOptions200JSONResponse(optionsBody(o)), nil
}

// UpdateLibraryOptions patches a library's settings.
func (s *Server) UpdateLibraryOptions(ctx context.Context, req apitypes.UpdateLibraryOptionsRequestObject) (apitypes.UpdateLibraryOptionsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.UpdateLibraryOptions403JSONResponse(errBody(adminOnly)), nil
	}
	o, err := s.Catalog.UpdateLibraryOptions(manage(ctx), req.Id, optionsPatch(*req.Body), artwork.CheckWritable)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return apitypes.UpdateLibraryOptions404JSONResponse(errBody("library not found")), nil
	case errors.Is(err, catalog.ErrInvalid):
		return apitypes.UpdateLibraryOptions400JSONResponse{ErrorJSONResponse: apitypes.ErrorJSONResponse(errBody(err.Error()))}, nil
	case errors.Is(err, catalog.ErrConflict):
		return apitypes.UpdateLibraryOptions409JSONResponse(errBody(err.Error())), nil
	case err != nil:
		return nil, err
	}
	return apitypes.UpdateLibraryOptions200JSONResponse(optionsBody(o)), nil
}

// RefreshLibraryArt queues an art job.
func (s *Server) RefreshLibraryArt(ctx context.Context, req apitypes.RefreshLibraryArtRequestObject) (apitypes.RefreshLibraryArtResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.RefreshLibraryArt403JSONResponse(errBody(adminOnly)), nil
	}
	force := req.Params.Force != nil && *req.Params.Force
	err := s.Catalog.RequestArtRefresh(manage(ctx), req.Id, force)
	if errors.Is(err, catalog.ErrNotFound) {
		return apitypes.RefreshLibraryArt404JSONResponse(errBody("library not found")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.RefreshLibraryArt202Response{}, nil
}

func optionsBody(o media.LibraryOptions) apitypes.LibraryOptions {
	ps := make([]apitypes.ArtProvider, len(o.Providers))
	for i, p := range o.Providers {
		ps[i] = apitypes.ArtProvider(p)
	}
	return apitypes.LibraryOptions{
		PreferLocalArt: o.PreferLocalArt, FetchMissingArt: o.FetchMissingArt,
		ImageStore: apitypes.ImageStore(o.ImageStore), Providers: ps, Language: o.Language, ReadNfo: o.ReadNFO,
		MetadataSource: apitypes.MetadataSource(o.MetadataSource), ScanIntervalMinutes: o.ScanIntervalMinutes,
		HomeRow: o.HomeRow, Trickplay: o.Trickplay, Markers: o.Markers,
	}
}

func optionsPatch(b apitypes.LibraryOptionsPatch) media.OptionsPatch {
	p := media.OptionsPatch{
		PreferLocalArt: b.PreferLocalArt, FetchMissingArt: b.FetchMissingArt, Language: b.Language, ReadNFO: b.ReadNfo,
		ScanIntervalMinutes: b.ScanIntervalMinutes, HomeRow: b.HomeRow, Trickplay: b.Trickplay, Markers: b.Markers,
	}
	if b.MetadataSource != nil {
		ms := media.MetadataSource(*b.MetadataSource)
		p.MetadataSource = &ms
	}
	if b.ImageStore != nil {
		st := media.ImageStore(*b.ImageStore)
		p.ImageStore = &st
	}
	if b.Providers != nil {
		ps := make([]media.ImageSource, len(*b.Providers))
		for i, s := range *b.Providers {
			ps[i] = media.ImageSource(s)
		}
		p.Providers = &ps
	}
	return p
}
