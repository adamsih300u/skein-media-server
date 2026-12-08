package catalog

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/media"
)

// TestEditsSurviveRescanAndUndo checks that an admin's values stay through a
// rescan and a provider fetch, and that undoing them shows the latest of both.
func TestEditsSurviveRescanAndUndo(t *testing.T) {
	pool := dbtest.Fresh(t, 2)
	ctx := context.Background()
	s := NewStore(pool)
	q := dbq.New(pool)
	lib, id := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'TV', 'shows', '{/tv}')`, lib); err != nil {
		t.Fatal(err)
	}
	scan := func(name string) {
		t.Helper()
		if _, err := q.UpsertFolder(ctx, dbq.UpsertFolderParams{
			ID: id, LibraryID: lib, Kind: media.Series, Key: "/tv/x", Name: name, SortName: media.SortName(name),
		}); err != nil {
			t.Fatal(err)
		}
	}
	fetch := func(overview string) {
		t.Helper()
		if err := q.UpsertFetchedMetadata(ctx, dbq.UpsertFetchedMetadataParams{
			ItemID: id, LibraryID: lib, Fetched: media.Metadata{Overview: overview, Tagline: "tag"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	scan("Mathnet 1987")
	fetch("wrong plot")

	name, plot, year := "The Mathnet", "", int32(1987)
	if _, err := s.SetEdit(ctx, id, media.ItemEdit{Name: &name, Year: &year, MetadataEdit: media.MetadataEdit{Overview: &plot}}); err != nil {
		t.Fatal(err)
	}
	scan("Mathnet (renamed on disk)")
	fetch("another plot")
	ed, err := s.Editor(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if *ed.Current.Name != name || *ed.Current.SortName != "mathnet" || *ed.Current.Year != year ||
		*ed.Current.Overview != "" || *ed.Current.Tagline != "tag" {
		t.Errorf("after rescan: %q %q %q %q", *ed.Current.Name, *ed.Current.SortName, *ed.Current.Overview, *ed.Current.Tagline)
	}
	if ed.Edited.SortName != nil || ed.Edited.Name == nil {
		t.Error("a derived sort name must not count as edited")
	}

	ed, err = s.SetEdit(ctx, id, media.ItemEdit{})
	if err != nil {
		t.Fatal(err)
	}
	if *ed.Current.Name != "Mathnet (renamed on disk)" || ed.Current.Year != nil || *ed.Current.Overview != "another plot" {
		t.Errorf("after undo: %q %v %q", *ed.Current.Name, ed.Current.Year, *ed.Current.Overview)
	}
}
