package userlook

import (
	"context"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/auth"
	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/media"
)

// Source loads a person's stored look. *auth.Service is one.
type Source interface {
	Look(ctx context.Context, p auth.Principal) ([]byte, error)
}

// DefaultRow is whether a library has its own Home row before the person
// chooses: only a Videos library whose admin turned it on.
func DefaultRow(l catalog.Library) bool { return l.Kind == media.Videos && l.Options.HomeRow }

// Arrange loads the caller's look and lays out the libraries they can see.
func Arrange(ctx context.Context, src Source, libs []catalog.Library) (Look, []Slot, error) {
	p, _ := auth.FromContext(ctx)
	raw, err := src.Look(ctx, p)
	if err != nil {
		return Look{}, nil, err
	}
	look := Parse(raw)
	ids := make([]uuid.UUID, len(libs))
	rows := make(map[uuid.UUID]bool, len(libs))
	for i, l := range libs {
		ids[i] = l.ID
		rows[l.ID] = DefaultRow(l)
	}
	return look, look.Arrange(ids, func(id uuid.UUID) bool { return rows[id] }), nil
}

// Visible orders libs by the caller's layout and drops the ones they hide.
// The map says which libraries show a Recently added row on Home.
func Visible(ctx context.Context, src Source, libs []catalog.Library) ([]catalog.Library, map[uuid.UUID]bool, error) {
	_, slots, err := Arrange(ctx, src, libs)
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[uuid.UUID]catalog.Library, len(libs))
	for _, l := range libs {
		byID[l.ID] = l
	}
	rows := make(map[uuid.UUID]bool, len(slots))
	out := make([]catalog.Library, 0, len(slots))
	for _, sl := range slots {
		if sl.Hidden {
			continue
		}
		out = append(out, byID[sl.LibraryID])
		rows[sl.LibraryID] = sl.HomeRow
	}
	return out, rows, nil
}
