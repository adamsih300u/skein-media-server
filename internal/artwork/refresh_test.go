package artwork

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/providers"
)

func movieJob(t *testing.T, dir string, opts media.LibraryOptions) ItemJob {
	t.Helper()
	file := filepath.Join(dir, "Heat (1995)", "Heat (1995).mkv")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	return ItemJob{
		ID: uuid.New(), Opts: opts,
		Target: providers.Target{Kind: media.Movie, Name: "Heat", Year: 1995, IDs: media.ProviderIDs{TMDB: "949"}},
		Place:  placement{kind: media.Movie, path: file, roots: []string{dir}},
	}
}

func TestPreferLocalMakesNoProviderCall(t *testing.T) {
	reg, h, calls := fakeTMDB(t)
	store := newMemStore()
	r := &Refresher{Providers: reg, Store: store, HTTP: h, DataDir: t.TempDir()}
	j := movieJob(t, t.TempDir(), media.DefaultLibraryOptions())
	for _, k := range media.WantedImages[media.Movie] {
		store.put(dbq.ItemImage{ItemID: j.ID, Kind: k, Source: media.SourceLocal, Location: media.LocationLocal, Path: "/m/" + string(k) + ".jpg"})
	}
	n, err := r.Item(context.Background(), j)
	if err != nil || n != 0 || calls.Load() != 0 {
		t.Fatalf("saved %d err %v provider calls %d", n, err, calls.Load())
	}
	// A refresh keeps local art too while prefer_local_art is on.
	j.Force = true
	if n, _ := r.Item(context.Background(), j); n != 0 || calls.Load() != 0 {
		t.Fatalf("forced refresh replaced local art: saved %d calls %d", n, calls.Load())
	}
}

func TestFillsGapsCentrally(t *testing.T) {
	reg, h, _ := fakeTMDB(t)
	store := newMemStore()
	data := t.TempDir()
	r := &Refresher{Providers: reg, Store: store, HTTP: h, DataDir: data}
	j := movieJob(t, t.TempDir(), media.DefaultLibraryOptions())
	store.put(dbq.ItemImage{ItemID: j.ID, Kind: media.ImagePrimary, Source: media.SourceLocal, Location: media.LocationLocal, Path: "/m/poster.jpg"})
	n, err := r.Item(context.Background(), j)
	if err != nil || n != 1 {
		t.Fatalf("saved %d err %v", n, err)
	}
	bg := store.get(j.ID, media.ImageBackdrop)
	if bg == nil || bg.Location != media.LocationCentral || !strings.HasPrefix(bg.Path, filepath.Join(data, "metadata")) {
		t.Fatalf("backdrop %+v", bg)
	}
	if _, err := os.Stat(bg.Path); err != nil {
		t.Fatal(err)
	}
	if p := store.get(j.ID, media.ImagePrimary); p.Source != media.SourceLocal {
		t.Fatalf("local poster replaced: %+v", p)
	}
}

func seasonJob(seriesDir string, opts media.LibraryOptions) ItemJob {
	return ItemJob{
		ID: uuid.New(), Opts: opts,
		Target: providers.Target{Kind: media.Season, Season: 1, IDs: media.ProviderIDs{TMDB: "1438"}},
		Place:  placement{kind: media.Season, seriesDir: seriesDir, season: 1},
	}
}

func TestSeasonPosterSavedNextToMedia(t *testing.T) {
	reg, h, _ := fakeTMDB(t)
	store := newMemStore()
	series := t.TempDir()
	opts := media.DefaultLibraryOptions()
	opts.ImageStore = media.StoreMedia
	r := &Refresher{Providers: reg, Store: store, HTTP: h, DataDir: t.TempDir()}
	j := seasonJob(series, opts)
	if n, err := r.Item(context.Background(), j); err != nil || n != 1 {
		t.Fatalf("saved %d err %v", n, err)
	}
	p := store.get(j.ID, media.ImagePrimary)
	want := filepath.Join(series, "season01-poster.jpg")
	if p == nil || p.Path != want || p.Location != media.LocationMedia {
		t.Fatalf("got %+v, want %s", p, want)
	}
	// Skein may replace its own file on a forced refresh.
	j.Force = true
	store.imgs[j.ID][0].RemoteUrl = "old"
	if n, err := r.Item(context.Background(), j); err != nil || n != 1 {
		t.Fatalf("re-save own file: %d %v", n, err)
	}
}

func TestNeverOverwritesForeignFile(t *testing.T) {
	reg, h, _ := fakeTMDB(t)
	store := newMemStore()
	series := t.TempDir()
	foreign := filepath.Join(series, "season01-poster.jpg")
	if err := os.WriteFile(foreign, []byte("sonarr's"), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := media.DefaultLibraryOptions()
	opts.ImageStore = media.StoreMedia
	data := t.TempDir()
	r := &Refresher{Providers: reg, Store: store, HTTP: h, DataDir: data}
	j := seasonJob(series, opts)
	if _, err := r.Item(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(foreign); string(b) != "sonarr's" {
		t.Fatal("foreign file overwritten")
	}
	if p := store.get(j.ID, media.ImagePrimary); p == nil || p.Location != media.LocationCentral {
		t.Fatalf("want central fallback, got %+v", p)
	}
}

func TestLockedNeverReplaced(t *testing.T) {
	reg, h, calls := fakeTMDB(t)
	store := newMemStore()
	r := &Refresher{Providers: reg, Store: store, HTTP: h, DataDir: t.TempDir()}
	j := seasonJob(t.TempDir(), media.DefaultLibraryOptions())
	j.Force = true
	store.put(dbq.ItemImage{ItemID: j.ID, Kind: media.ImagePrimary, Source: media.SourceTMDB, Location: media.LocationCentral, Path: "/picked.jpg", Locked: true})
	if n, err := r.Item(context.Background(), j); err != nil || n != 0 || calls.Load() != 0 {
		t.Fatalf("saved %d err %v calls %d", n, err, calls.Load())
	}
	if p := store.get(j.ID, media.ImagePrimary); p.Path != "/picked.jpg" {
		t.Fatalf("locked image replaced: %+v", p)
	}
}

func TestFallsThroughUnusableDownload(t *testing.T) {
	reg, h, _ := fakeTMDB(t)
	store := newMemStore()
	r := &Refresher{Providers: reg, Store: store, HTTP: h, DataDir: t.TempDir()}
	j := movieJob(t, t.TempDir(), media.DefaultLibraryOptions())
	j.Target.IDs.TMDB = "950"
	if _, err := r.Item(context.Background(), j); err != nil {
		t.Fatal(err)
	}
	if bg := store.get(j.ID, media.ImageBackdrop); bg == nil || !strings.HasSuffix(bg.RemoteUrl, "/good.jpg") {
		t.Fatalf("backdrop %+v", bg)
	}
}

func TestFetchMissingOffDoesNothing(t *testing.T) {
	reg, h, calls := fakeTMDB(t)
	opts := media.DefaultLibraryOptions()
	opts.FetchMissingArt = false
	r := &Refresher{Providers: reg, Store: newMemStore(), HTTP: h, DataDir: t.TempDir()}
	if n, _ := r.Item(context.Background(), movieJob(t, t.TempDir(), opts)); n != 0 || calls.Load() != 0 {
		t.Fatalf("saved %d calls %d", n, calls.Load())
	}
}
