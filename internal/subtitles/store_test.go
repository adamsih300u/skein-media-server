package subtitles

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adamsih300u/skein/internal/media"
	"github.com/adamsih300u/skein/internal/transcode"
)

// fakeFFmpeg writes one line per track. It fails a read that includes the
// broken track, and waits for gate when there is one.
type fakeFFmpeg struct {
	reads  atomic.Int32
	broken int
	err    error
	gate   chan struct{}
}

func (f *fakeFFmpeg) SubtitleFile(context.Context, string) ([]byte, error) { return nil, nil }

func (f *fakeFFmpeg) Subtitles(_ string, outs []transcode.SubtitleOut) error {
	f.reads.Add(1)
	if f.gate != nil {
		<-f.gate
	}
	if f.err != nil {
		return f.err
	}
	for _, o := range outs {
		if o.Index == f.broken {
			return errors.New("exit status 1")
		}
		if err := os.WriteFile(o.Path, fmt.Appendf(nil, "track %d", o.Index), 0o600); err != nil {
			return err
		}
	}
	return nil
}

var twoTracks = media.Streams{
	{Index: 2, Type: media.Subtitle, Codec: "subrip"},
	{Index: 3, Type: media.Subtitle, Codec: "subrip"},
}

func video(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "a.mkv")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func wantTrack(t *testing.T, s *Service, path string, index int) {
	t.Helper()
	got, err := s.Fetch(context.Background(), twoTracks, path, index)
	if want := fmt.Sprintf("track %d", index); err != nil || string(got) != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}

func TestOneReadServesEveryTrackAndSurvivesARestart(t *testing.T) {
	path, cache, ff := video(t, "one"), t.TempDir(), &fakeFFmpeg{}
	s := newService(ff, cache)
	wantTrack(t, s, path, 2)
	wantTrack(t, s, path, 3)
	wantTrack(t, newService(ff, cache), path, 2)
	if n := ff.reads.Load(); n != 1 {
		t.Errorf("read the file %d times, want 1", n)
	}
	if err := os.WriteFile(path, []byte("longer"), 0o600); err != nil {
		t.Fatal(err)
	}
	wantTrack(t, s, path, 2)
	if n := ff.reads.Load(); n != 2 {
		t.Errorf("a changed file must be read again: %d reads, want 2", n)
	}
	if kept, _ := filepath.Glob(filepath.Join(cache, "subtitles", "*", "*-*")); len(kept) != 1 {
		t.Errorf("kept %d versions, want 1: %v", len(kept), kept)
	}
}

func TestABrokenTrackDoesNotHideTheOthers(t *testing.T) {
	s := newService(&fakeFFmpeg{broken: 3}, t.TempDir())
	wantTrack(t, s, video(t, "one"), 2)
}

func TestATimeoutIsNotTriedAgain(t *testing.T) {
	ff := &fakeFFmpeg{err: context.DeadlineExceeded}
	s := newService(ff, t.TempDir())
	if _, err := s.Fetch(context.Background(), twoTracks, video(t, "one"), 2); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v, want the timeout", err)
	}
	if n := ff.reads.Load(); n != 1 {
		t.Errorf("read %d times, want 1", n)
	}
}

func TestTheReadOutlivesAViewerWhoLeaves(t *testing.T) {
	path, ff := video(t, "one"), &fakeFFmpeg{gate: make(chan struct{})}
	s := newService(ff, t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := s.Fetch(ctx, twoTracks, path, 2); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want the viewer's own deadline", err)
	}
	close(ff.gate)
	wantTrack(t, s, path, 3)
	if n := ff.reads.Load(); n != 1 {
		t.Errorf("read %d times, want 1", n)
	}
}
