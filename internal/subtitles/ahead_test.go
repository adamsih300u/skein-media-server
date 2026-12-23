package subtitles

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/adamsih300u/skein/internal/media"
)

func ahead(s *Service, streams media.Streams, paths ...string) *Ahead {
	return &Ahead{
		Subtitles: s,
		List: func(context.Context) (out []Title, _ error) {
			for _, p := range paths {
				out = append(out, Title{Path: p, Streams: streams})
			}
			return out, nil
		},
		Watching: func(context.Context) (bool, error) { return false, nil },
	}
}

func TestASweepReadsAheadOnceAndAgainAfterAChange(t *testing.T) {
	path, ff := video(t, "one"), &fakeFFmpeg{}
	s := newService(ff, t.TempDir())
	a := ahead(s, twoTracks, path, "/gone.mkv")
	a.sweep(t.Context())
	a.sweep(t.Context())
	wantTrack(t, s, path, 3)
	if n := ff.reads.Load(); n != 1 {
		t.Errorf("read %d times, want 1", n)
	}
	if err := os.WriteFile(path, []byte("longer"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.sweep(t.Context())
	if n := ff.reads.Load(); n != 2 {
		t.Errorf("a changed file: read %d times, want 2", n)
	}
}

func TestASweepTriesABrokenFileOnce(t *testing.T) {
	ff := &fakeFFmpeg{err: context.DeadlineExceeded}
	a := ahead(newService(ff, t.TempDir()), twoTracks, video(t, "one"))
	a.sweep(t.Context())
	a.sweep(t.Context())
	if n := ff.reads.Load(); n != 1 {
		t.Errorf("read %d times, want 1", n)
	}
}

func TestASweepSkipsVideosWithoutTextTracks(t *testing.T) {
	ff := &fakeFFmpeg{}
	bitmap := media.Streams{{Index: 2, Type: media.Subtitle, Codec: "hdmv_pgs_subtitle"}}
	ahead(newService(ff, t.TempDir()), bitmap, video(t, "one")).sweep(t.Context())
	if n := ff.reads.Load(); n != 0 {
		t.Errorf("read %d times, want 0", n)
	}
}

func TestASweepWaitsForViewers(t *testing.T) {
	ff := &fakeFFmpeg{}
	a := ahead(newService(ff, t.TempDir()), twoTracks, video(t, "one"))
	ctx, cancel := context.WithCancel(t.Context())
	a.Watching = func(context.Context) (bool, error) {
		cancel() // the server stops while someone still watches
		return true, nil
	}
	if _, err := a.prepare(ctx, Title{Path: video(t, "two"), Streams: twoTracks}); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want canceled", err)
	}
	if n := ff.reads.Load(); n != 0 {
		t.Errorf("read %d times while someone watched", n)
	}
}
