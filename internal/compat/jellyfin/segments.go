package jellyfin

import (
	"errors"
	"net/http"
	"slices"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/markerjobs"
	"github.com/adamsih300u/skein/internal/markers"
)

// MediaSegmentDto is one stretch of a video that apps can skip (Jellyfin 10.10).
type MediaSegmentDto struct {
	ID         string `json:"Id"`
	ItemID     string `json:"ItemId"`
	Type       string `json:"Type"`
	StartTicks int64  `json:"StartTicks"`
	EndTicks   int64  `json:"EndTicks"`
}

// MediaSegmentList is the answer to GET /MediaSegments/{itemId}.
type MediaSegmentList struct {
	Items            []MediaSegmentDto `json:"Items"`
	TotalRecordCount int               `json:"TotalRecordCount"`
	StartIndex       int               `json:"StartIndex"`
}

// segmentsOf maps what workers found to Jellyfin's segment types: the intro is
// an "Intro" and the credits are an "Outro". types limits the answer; empty
// means all.
func segmentsOf(id uuid.UUID, f markerjobs.Found, types []string) []MediaSegmentDto {
	out := []MediaSegmentDto{}
	add := func(kind string, s *markers.Span) {
		if s == nil || (len(types) > 0 && !slices.Contains(types, kind)) {
			return
		}
		out = append(out, MediaSegmentDto{
			ID: formatID(uuid.NewSHA1(id, []byte(kind))), ItemID: formatID(id), Type: kind,
			StartTicks: s.StartMs * ticksPerMs, EndTicks: s.EndMs * ticksPerMs,
		})
	}
	add("Intro", f.Intro)
	add("Outro", f.Credits)
	return out
}

func (a *api) mediaSegments(w http.ResponseWriter, r *http.Request, _ auth.Principal) {
	id, err := parseID(r.PathValue("itemId"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	file, err := a.Catalog.File(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if a.fail(w, r, err) {
		return
	}
	var found markerjobs.Found
	if a.Markers != nil && !file.Extra {
		if found, err = a.Markers.ForItem(r.Context(), file.ID, file.DurationMs); a.fail(w, r, err) {
			return
		}
	}
	items := segmentsOf(file.ID, found, r.URL.Query()["includeSegmentTypes"])
	httpserver.WriteJSON(w, http.StatusOK, MediaSegmentList{Items: items, TotalRecordCount: len(items)})
}

func (a *api) registerSegments(mux *http.ServeMux) {
	mux.HandleFunc("GET /mediasegments/{itemId}", a.requireUser(a.mediaSegments))
}
