package langjobs_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/adamsih300u/skein/internal/db/dbtest"
	"github.com/adamsih300u/skein/internal/hear"
	"github.com/adamsih300u/skein/internal/langjobs"
)

// TestResume stops the engine part way, retries, and checks that only the
// unheard audio is sent and no word is counted twice.
func TestResume(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg not installed")
	}
	pool := dbtest.Fresh(t, 4)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	video := filepath.Join(t.TempDir(), "Film (2020).mkv")
	if out, err := exec.Command(ffmpeg, "-v", "error", "-f", "lavfi", "-i", "color=s=64x64:d=20", "-f", "lavfi",
		"-i", "sine=d=20", "-c:v", "mpeg4", "-c:a", "aac", video).CombinedOutput(); err != nil {
		t.Fatalf("%s", out)
	}
	library, item := uuid.New(), uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO libraries (id, name, kind, paths) VALUES ($1, 'Movies', 'movies', ARRAY['/x'])`, library); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO items (id, library_id, kind, key, name, sort_name, path, size_bytes, duration_ms, streams)
		VALUES ($1, $2, 'movie', 'film', 'Film', 'film', $3, 1, 20000, '[{"index":1,"type":"audio","codec":"aac","channels":1}]')`, item, library, video); err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var sent []int64
	speech := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/transcribe" {
			return
		}
		n, _ := io.Copy(io.Discard, r.Body)
		mu.Lock()
		sent = append(sent, n)
		first := len(sent) == 1
		mu.Unlock()
		if first {
			io.WriteString(w, `{"s":12000,"e":12400,"w":"one","p":0.9}`+"\n"+`{"error":"stopped"}`+"\n")
			return
		}
		// Timed from where the audio resumes (7400 ms): the saved word again, then a new one.
		io.WriteString(w, `{"s":4600,"e":5000,"w":"one","p":0.9}`+"\n"+`{"s":8000,"e":8400,"w":"two","p":0.9}`+"\n"+`{"done":true}`+"\n")
	}))
	defer speech.Close()
	s := langjobs.New(pool, hear.Local{FFmpeg: ffmpeg, Scratch: t.TempDir(), Speech: hear.NewSpeech(speech.URL), Node: "test"})
	work, stop := context.WithCancel(ctx)
	defer stop()
	go langjobs.NewWorker(s, ffmpeg).Run(work)

	run := func(want string) string {
		if _, err := s.Queue(ctx, item); err != nil {
			t.Fatal(err)
		}
		for {
			var state, heard string
			if err := pool.QueryRow(ctx, `SELECT state, heard::text FROM language_jobs WHERE item_id = $1`, item).Scan(&state, &heard); err != nil {
				t.Fatal(err)
			}
			if state == want {
				return heard
			}
			select {
			case <-ctx.Done():
				t.Fatalf("job is %s, want %s", state, want)
			case <-time.After(200 * time.Millisecond):
			}
		}
	}
	run("failed")
	heard := run("done")
	if strings.Count(heard, `"one"`) != 1 || !strings.Contains(heard, `"s": 15400`) {
		t.Fatalf("heard %s", heard)
	}
	mu.Lock()
	defer mu.Unlock()
	// 7.4 s of the 20 s are skipped, give or take the length the encoder adds.
	if skipped := sent[0] - sent[1]; skipped != 7400*32 {
		t.Fatalf("sent %v bytes", sent)
	}
}
