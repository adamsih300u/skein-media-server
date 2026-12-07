package scanhook

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/catalog"
	"github.com/adamsih300u/skein/internal/db"
)

// delay lets a burst of imports finish, and a network share show them.
const delay = 30 * time.Second

// Queue asks for a scan of every library the events mean and returns their
// names. owner is the scan key's user, who library reads are made as.
func Queue(ctx context.Context, c *catalog.Store, owner uuid.UUID, events ...Event) ([]string, error) {
	// A scan key may queue any library, whatever its owner has hidden from view.
	ctx = db.WithScope(ctx, db.Scope{UserID: owner, AllLibraries: true})
	libs, err := c.Libraries(ctx)
	if err != nil {
		return nil, err
	}
	all := make([]Library, len(libs))
	for i, l := range libs {
		all[i] = Library{ID: l.ID, Name: l.Name, Kind: l.Kind, Paths: l.Paths}
	}
	names := []string{}
	for _, e := range events {
		for _, l := range Plan(e, all) {
			if slices.Contains(names, l.Name) {
				continue
			}
			if err := c.RequestScan(ctx, l.ID, delay); err != nil {
				return nil, err
			}
			names = append(names, l.Name)
		}
	}
	return names, nil
}
