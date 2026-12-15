package scanner

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/apitypes"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// batchSize is the most items saved in one batch. Small enough that new
// items show up in clients within seconds during a long scan.
const batchSize = 200

// writer saves one scan's video changes through the Store.
type writer struct {
	st    scanstore.Store
	lib   uuid.UUID
	known map[string]existing
}

func newBatch() apitypes.ScannerBatch {
	return apitypes.ScannerBatch{
		Folders: []apitypes.ScannerFolder{}, Items: []apitypes.ScannerMedia{}, TrackInfos: []apitypes.ScannerTrackInfo{},
		GroupInfos: []apitypes.ScannerGroupInfo{}, Books: []apitypes.ScannerBook{},
	}
}

// write saves one batch. Each batch carries the folders its items need, so
// batches share no state. Only drain calls it, from one goroutine.
func (w *writer) write(ctx context.Context, batch []probed) error {
	b := newBatch()
	sent := map[string]bool{}
	for _, p := range batch {
		w.add(&b, sent, p.e, p.r)
	}
	_, err := w.st.WriteBatch(ctx, w.lib, b)
	return err
}

func (w *writer) add(b *apitypes.ScannerBatch, sent map[string]bool, e entry, pr probeResult) {
	m := apitypes.ScannerMedia{
		Id: w.idOf(e.path), Kind: apitypes.ItemKind(e.kind), Key: e.path, Path: &e.path,
		Name: e.name, SortName: sortName(e.name), Year: e.year,
		IndexNumber: e.episode, ParentIndexNumber: e.season, AirDate: dateOf(e.airDate),
		SizeBytes: &e.size, Mtime: &e.mtime, DurationMs: pr.durationMs,
		Container: container(e.path), Width: pr.width, Height: pr.height, Streams: pr.streams,
	}
	if m.Streams == nil {
		m.Streams = media.Streams{}
	}
	if e.kind == media.Episode {
		w.addFolder(b, sent, e.seasonOf)
		season, series := e.seasonOf.key, e.series.key
		m.ParentKey, m.SeriesKey = &season, &series
	}
	b.Items = append(b.Items, m)
}

// addFolder adds a series or season, parents first, once per batch.
func (w *writer) addFolder(b *apitypes.ScannerBatch, sent map[string]bool, f *folder) {
	if sent[f.key] {
		return
	}
	sent[f.key] = true
	var parent *string
	if f.parent != nil {
		w.addFolder(b, sent, f.parent)
		pk := f.parent.key
		parent = &pk
	}
	b.Folders = append(b.Folders, apitypes.ScannerFolder{
		Id: w.idOf(f.key), Key: f.key, ParentKey: parent, Kind: apitypes.ItemKind(f.kind), Path: f.path,
		Name: f.name, SortName: sortName(f.name), Year: f.year, IndexNumber: f.index,
	})
}

// idOf is the ID the catalog already has for key, else a new one.
func (w *writer) idOf(key string) uuid.UUID {
	if old, ok := w.known[key]; ok {
		return old.id
	}
	return uuid.Must(uuid.NewV7())
}

// emptyKinds are the folders a removal clears when they hold nothing.
var emptyKinds = []apitypes.ItemKind{
	apitypes.ItemKind(media.Season), apitypes.ItemKind(media.Series), apitypes.ItemKind(media.Album),
	apitypes.ItemKind(media.Artist), apitypes.ItemKind(media.Book), apitypes.ItemKind(media.Author),
}

// removeMissing deletes items whose files are gone, then empty seasons, series, albums and artists.
func (s *Scanner) removeMissing(ctx context.Context, lib uuid.UUID, known map[string]existing, seen map[string]bool, g guard) (int64, error) {
	gone := []uuid.UUID{}
	for key, old := range known {
		if old.kind.Playable() && !seen[key] && !g.protects(key) {
			gone = append(gone, old.id)
		}
	}
	return s.st.Remove(ctx, lib, apitypes.ScannerRemove{ItemIds: gone, EmptyKinds: emptyKinds})
}

func container(path string) *string {
	c := strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")
	return &c
}
