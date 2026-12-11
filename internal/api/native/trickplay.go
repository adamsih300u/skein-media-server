package native

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/catalog"
)

// GetTrickplay returns the layout of a title's preview sheets.
func (s *Server) GetTrickplay(ctx context.Context, req apitypes.GetTrickplayRequestObject) (apitypes.GetTrickplayResponseObject, error) {
	if err := s.openable(ctx, req.Id); err != nil {
		return apitypes.GetTrickplay404JSONResponse(errBody("no such item")), nil
	}
	info, ok, err := s.Trickplay.ForItem(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if !ok {
		return apitypes.GetTrickplay404JSONResponse(errBody("no preview yet")), nil
	}
	return apitypes.GetTrickplay200JSONResponse{
		IntervalMs: info.IntervalMs, Width: info.Width, Height: info.Height,
		Columns: info.Columns, Rows: info.Rows, Frames: info.Frames, Sheets: info.Sheets,
	}, nil
}

// GetTrickplaySheet streams one sheet.
func (s *Server) GetTrickplaySheet(ctx context.Context, req apitypes.GetTrickplaySheetRequestObject) (apitypes.GetTrickplaySheetResponseObject, error) {
	if err := s.openable(ctx, req.Id); err != nil {
		return apitypes.GetTrickplaySheet404JSONResponse(errBody("no such item")), nil
	}
	path, err := s.Trickplay.SheetPath(req.Id, req.Sheet)
	if err != nil {
		return apitypes.GetTrickplaySheet404JSONResponse(errBody("no such sheet")), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return apitypes.GetTrickplaySheet404JSONResponse(errBody("no such sheet")), nil
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	return sheetResponse{apitypes.GetTrickplaySheet200ImagejpegResponse{Body: f, ContentLength: st.Size()}, f}, nil
}

// sheetResponse closes the file and lets a client keep the sheet: a new file
// gets a new sheet list, and the layout route says when.
type sheetResponse struct {
	apitypes.GetTrickplaySheet200ImagejpegResponse
	f *os.File
}

func (r sheetResponse) VisitGetTrickplaySheetResponse(w http.ResponseWriter) error {
	defer r.f.Close()
	w.Header().Set("Cache-Control", "private, max-age=3600")
	return r.GetTrickplaySheet200ImagejpegResponse.VisitGetTrickplaySheetResponse(w)
}

// openable reports whether the caller may open the title.
func (s *Server) openable(ctx context.Context, id uuid.UUID) error {
	if s.Trickplay == nil {
		return catalog.ErrNotFound
	}
	f, err := s.Catalog.File(ctx, id)
	if err != nil {
		return err
	}
	if f.Extra {
		return errors.New("no preview for extras")
	}
	return nil
}

// GetTrickplayJobs is the admin's view of the trickplay queue.
func (s *Server) GetTrickplayJobs(ctx context.Context, _ apitypes.GetTrickplayJobsRequestObject) (apitypes.GetTrickplayJobsResponseObject, error) {
	if !isAdmin(ctx) {
		return apitypes.GetTrickplayJobs403JSONResponse(errBody(adminOnly)), nil
	}
	out := apitypes.GetTrickplayJobs200JSONResponse{Jobs: []apitypes.TrickplayRunning{}}
	if s.Trickplay == nil {
		return out, nil
	}
	sum, err := s.Trickplay.Summary(ctx)
	if err != nil {
		return nil, err
	}
	out.Queued, out.Running, out.Done, out.Failed, out.StoredBytes = sum.Queued, sum.RunningCount, sum.Done, sum.Failed, sum.StoredBytes
	out.LowSpace = sum.LowSpace
	for _, r := range sum.Running {
		out.Jobs = append(out.Jobs, apitypes.TrickplayRunning{ItemId: r.ItemID, Name: r.Name, Node: r.Node})
	}
	return out, nil
}

// GetTrickplayBif returns the preview as one BIF file.
func (s *Server) GetTrickplayBif(ctx context.Context, req apitypes.GetTrickplayBifRequestObject) (apitypes.GetTrickplayBifResponseObject, error) {
	if err := s.openable(ctx, req.Id); err != nil {
		return apitypes.GetTrickplayBif404JSONResponse(errBody("no such item")), nil
	}
	b, err := s.Trickplay.BIF(ctx, req.Id)
	if errors.Is(err, os.ErrNotExist) {
		return apitypes.GetTrickplayBif404JSONResponse(errBody("no preview yet")), nil
	}
	if err != nil {
		return nil, err
	}
	return apitypes.GetTrickplayBif200ApplicationoctetStreamResponse{Body: bytes.NewReader(b), ContentLength: int64(len(b))}, nil
}
