package langjobs_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbq"
	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langjobs"
	"github.com/adamsih300u/skein/internal/scanner"
	"github.com/adamsih300u/skein/internal/scanstore"
)

// TestAnalyseAndMute runs a title through the queue with a stand-in speech
// engine, then checks that the filter ffmpeg is given silences the word. The
// title starts without subtitles and gets them afterwards.
func TestAnalyseAndMute(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	pool := dbtest.Fresh(t, 4)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	root := t.TempDir()
	video := filepath.Join(root, "Film (2020).mkv")
	srt := filepath.Join(root, "Film (2020).en.srt")
	if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "color=s=64x64:d=6", "-f", "lavfi",
		"-i", "sine=d=6", "-c:v", "mpeg4", "-c:a", "aac", video).CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	library := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', ARRAY[$2])`, library, root); err != nil {
		t.Fatal(err)
	}
	q := dbq.New(pool)
	lib, err := q.GetLibrary(ctx, library)
	if err != nil {
		t.Fatal(err)
	}
	if err := scanner.New(scanstore.NewLocal(pool, ""), scanner.Options{}).Scan(ctx, scanstore.LibraryOf(lib), &scanner.Progress{}); err != nil {
		t.Fatal(err)
	}
	var item, user uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM items WHERE kind = 'movie'`).Scan(&item); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO users (id, name, password_hash, language_filter) VALUES (gen_random_uuid(), 'kid', 'x', true) RETURNING id`).Scan(&user); err != nil {
		t.Fatal(err)
	}

	var heard atomic.Int32
	speech := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := io.Copy(io.Discard, r.Body)
		if r.URL.Path == "/transcribe" {
			heard.Add(1)
			if n < 5*32000 {
				t.Errorf("got %d bytes of audio", n)
			}
			io.WriteString(w, `{"s":2400,"e":2700,"w":"shit.","p":0.9}`+"\n"+`{"done":true}`+"\n")
		}
	}))
	defer speech.Close()
	s := langjobs.New(pool, hear.Local{FFmpeg: ffmpeg, Scratch: t.TempDir(), Speech: hear.NewSpeech(speech.URL), Node: "test"})

	got, err := s.ForPlayback(ctx, user, item)
	if err != nil || got.Mark != langjobs.NotFiltered {
		t.Fatalf("before analysis: %+v %v", got, err)
	}
	if n, err := s.Queue(ctx, item); err != nil || n != 1 {
		t.Fatalf("queued %d %v", n, err)
	}
	work, stop := context.WithCancel(ctx)
	defer stop()
	worker := langjobs.NewWorker(s, ffmpeg)
	go worker.Run(work)
	for got.Mark != langjobs.Filtered {
		select {
		case <-ctx.Done():
			jobs, _ := s.Jobs(context.Background())
			t.Fatalf("never finished: %+v", jobs)
		case <-time.After(200 * time.Millisecond):
		}
		if got, err = s.ForPlayback(ctx, user, item); err != nil {
			t.Fatal(err)
		}
	}
	// The sure word is muted with its padding, not the whole line.
	if got.AudioFilter != "volume=0:enable='between(t,2.200,2.900)'" {
		t.Fatalf("filter %q", got.AudioFilter)
	}
	// The person's choice for one playback: off plays the title unfiltered, on
	// follows the account, and an account that is off stays off.
	off, on := false, true
	if p, err := s.ForPlaybackAs(ctx, user, item, &off); err != nil || p.Mark != langjobs.NotFiltered || p.AudioFilter != "" {
		t.Fatalf("override off: %+v %v", p, err)
	}
	if p, err := s.ForPlaybackAs(ctx, user, item, &on); err != nil || p.Mark != langjobs.Filtered || p.AudioFilter != got.AudioFilter {
		t.Fatalf("override on: %+v %v", p, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET language_filter = false WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}
	if p, err := s.ForPlaybackAs(ctx, user, item, &on); err != nil || p.Mark != langjobs.Off {
		t.Fatalf("account off, override on: %+v %v", p, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET language_filter = true WHERE id = $1`, user); err != nil {
		t.Fatal(err)
	}
	level := func(from string) string {
		out, err := exec.Command(ffmpeg, "-ss", from, "-copyts", "-i", video, "-t", "0.3", "-vn",
			"-af", got.AudioFilter+",volumedetect", "-f", "null", "-").CombinedOutput()
		if err != nil {
			t.Fatalf("%s", out)
		}
		_, after, _ := strings.Cut(string(out), "mean_volume: ")
		v, _, _ := strings.Cut(after, " dB")
		return v
	}
	if muted, loud := level("2.4"), level("4"); !strings.HasPrefix(muted, "-9") || strings.HasPrefix(loud, "-9") {
		t.Fatalf("muted %s dB, elsewhere %s dB", muted, loud)
	}
	if jobs, err := s.Jobs(ctx); err != nil || !jobs[0].NoSubtitles {
		t.Fatalf("not flagged: %+v %v", jobs, err)
	}
	// A subtitle file added later applies without hearing the title again. It
	// has a word the engine missed, so that line is muted.
	if err := os.WriteFile(srt, []byte("1\n00:00:02,000 --> 00:00:03,000\nOh, shit.\n\n2\n00:00:04,500 --> 00:00:05,500\nShit.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := worker.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	later, err := s.ForPlayback(ctx, user, item)
	if err != nil || strings.Count(later.AudioFilter, "between") != 2 || heard.Load() != 1 {
		t.Fatalf("with subtitles: %+v, heard %d times, %v", later, heard.Load(), err)
	}
	if jobs, err := s.Jobs(ctx); err != nil || jobs[0].NoSubtitles {
		t.Fatalf("still flagged: %+v %v", jobs, err)
	}
	// Taking the category away applies at once, without a new analysis.
	if _, err := s.SaveSettings(ctx, langjobs.Settings{}); err != nil {
		t.Fatal(err)
	}
	if got, err = s.ForPlayback(ctx, user, item); err != nil || got.AudioFilter != "" || got.Mark != langjobs.Filtered {
		t.Fatalf("after emptying the list: %+v %v", got, err)
	}
}
